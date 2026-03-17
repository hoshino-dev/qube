package cmd

import (
	"fmt"
	"time"

	"github.com/kantahoshino/qube/internal/backend"
	"github.com/kantahoshino/qube/internal/config"
	"github.com/kantahoshino/qube/internal/env"
	"github.com/kantahoshino/qube/internal/registry"
	"github.com/kantahoshino/qube/internal/state"
	"github.com/spf13/cobra"
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Start the development environment",
	Long:  `Reads qube.yaml, resolves packages, generates docker-compose.yml, and starts services.`,
	RunE:  runUp,
}

func init() {
	rootCmd.AddCommand(upCmd)
}

func runUp(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.Packages) == 0 {
		return fmt.Errorf("no packages defined in qube.yaml; add packages with: qube add <package>")
	}

	tools, services, err := registry.Resolve(cfg.Packages)
	if err != nil {
		return err
	}

	b, err := backend.Detect()
	if err != nil {
		return err
	}

	fmt.Printf("Starting %s...\n", cfg.Name)

	if err := b.Up(cfg, tools, services); err != nil {
		return err
	}

	if len(services) > 0 {
		if err := env.Generate(services); err != nil {
			return err
		}
		fmt.Printf("Environment variables written to %s\n", env.EnvFile)
	}

	if err := state.Save(&state.Status{
		ProjectName: cfg.Name,
		State:       "running",
		Backend:     "docker",
		Packages:    cfg.Packages,
		StartedAt:   time.Now(),
	}); err != nil {
		return err
	}

	fmt.Printf("%s is up and running!\n", cfg.Name)
	return nil
}
