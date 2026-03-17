package docker

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kantahoshino/qube/internal/config"
	"github.com/kantahoshino/qube/internal/registry"
)

const (
	qubeDir      = ".qube"
	generatedDir = ".qube/generated"
	composeFile  = ".qube/generated/docker-compose.yml"
)

type DockerBackend struct{}

func New() (*DockerBackend, error) {
	return &DockerBackend{}, nil
}

func (d *DockerBackend) Up(cfg *config.QubeConfig, tools []registry.ResolvedPackage, services []registry.ResolvedPackage) error {
	if err := os.MkdirAll(generatedDir, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", generatedDir, err)
	}

	compose := generateCompose(cfg.Name, tools, services)
	if err := os.WriteFile(composeFile, []byte(compose), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", composeFile, err)
	}

	if len(services) > 0 {
		cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", cfg.Name, "up", "-d")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("docker compose up failed: %w", err)
		}
	}

	return nil
}

func (d *DockerBackend) Down(projectName string) error {
	if _, err := os.Stat(composeFile); os.IsNotExist(err) {
		return fmt.Errorf("no compose file found; is the environment running?")
	}
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "down")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (d *DockerBackend) Destroy(projectName string) error {
	if _, err := os.Stat(composeFile); err == nil {
		cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "down", "-v", "--remove-orphans")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("docker compose down failed: %w", err)
		}
	}
	if err := os.RemoveAll(qubeDir); err != nil {
		return fmt.Errorf("failed to remove %s: %w", qubeDir, err)
	}
	return nil
}

func (d *DockerBackend) IsRunning(projectName string) (bool, error) {
	if _, err := os.Stat(composeFile); os.IsNotExist(err) {
		return false, nil
	}
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "ps", "--format", "{{.State}}")
	out, err := cmd.Output()
	if err != nil {
		return false, nil
	}
	return strings.Contains(string(out), "running"), nil
}

func (d *DockerBackend) Exec(projectName string, command []string) error {
	if _, err := os.Stat(composeFile); os.IsNotExist(err) {
		return fmt.Errorf("no compose file found; run 'qube up' first")
	}

	// Find first service to exec into
	svcName, err := firstService(projectName)
	if err != nil {
		return err
	}

	args := []string{"compose", "-f", composeFile, "-p", projectName, "exec", svcName}
	args = append(args, command...)
	cmd := exec.Command("docker", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (d *DockerBackend) Shell(projectName string) error {
	return d.Exec(projectName, []string{"sh", "-c", "command -v bash >/dev/null && exec bash || exec sh"})
}

func firstService(projectName string) (string, error) {
	cmd := exec.Command("docker", "compose", "-f", composeFile, "-p", projectName, "ps", "--format", "{{.Service}}")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to list services: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return "", fmt.Errorf("no running services found")
	}
	return lines[0], nil
}

func generateCompose(projectName string, tools []registry.ResolvedPackage, services []registry.ResolvedPackage) string {
	var b strings.Builder
	b.WriteString("services:\n")

	for _, svc := range services {
		b.WriteString(fmt.Sprintf("  %s:\n", svc.Name))
		b.WriteString(fmt.Sprintf("    image: %s\n", svc.DockerImage))
		b.WriteString(fmt.Sprintf("    ports:\n      - \"%d:%d\"\n", svc.Port, svc.Port))

		if len(svc.EnvVars) > 0 {
			b.WriteString("    environment:\n")
			for k, v := range svc.EnvVars {
				// Only pass docker-internal env vars (credentials, not URLs with localhost)
				if isDockerEnv(svc.Name, k) {
					b.WriteString(fmt.Sprintf("      %s: %s\n", k, v))
				}
			}
		}

		b.WriteString("    restart: unless-stopped\n")
	}

	// Tool container with all tools mounted
	if len(tools) > 0 {
		cwd, _ := os.Getwd()
		b.WriteString("  devtools:\n")
		b.WriteString(fmt.Sprintf("    image: %s\n", tools[0].DockerImage))
		b.WriteString("    working_dir: /workspace\n")
		b.WriteString(fmt.Sprintf("    volumes:\n      - %s:/workspace\n", filepath.ToSlash(cwd)))
		b.WriteString("    command: sleep infinity\n")
		b.WriteString("    restart: unless-stopped\n")
	}

	return b.String()
}

func isDockerEnv(pkgName, key string) bool {
	// Filter out host-facing env vars (URLs with localhost)
	switch pkgName {
	case "postgres":
		return key != "DATABASE_URL" && key != "POSTGRES_HOST" && key != "POSTGRES_PORT"
	case "mysql":
		return key != "DATABASE_URL" && key != "MYSQL_HOST" && key != "MYSQL_PORT"
	case "redis":
		return key != "REDIS_URL" && key != "REDIS_HOST" && key != "REDIS_PORT"
	case "mongo":
		return key != "MONGO_URL" && key != "MONGO_HOST" && key != "MONGO_PORT"
	}
	return true
}
