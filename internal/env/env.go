package env

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/kantahoshino/qube/internal/registry"
)

const EnvFile = ".qube/env"

func Generate(services []registry.ResolvedPackage) error {
	if err := os.MkdirAll(".qube", 0755); err != nil {
		return fmt.Errorf("failed to create .qube: %w", err)
	}

	var lines []string
	for _, svc := range services {
		lines = append(lines, fmt.Sprintf("# %s", svc.Name))
		keys := sortedKeys(svc.EnvVars)
		for _, k := range keys {
			lines = append(lines, fmt.Sprintf("%s=%s", k, svc.EnvVars[k]))
		}
		lines = append(lines, "")
	}

	content := strings.Join(lines, "\n")
	if err := os.WriteFile(EnvFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", EnvFile, err)
	}
	return nil
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
