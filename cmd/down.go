package cmd

import (
	"fmt"
	"time"

	"github.com/kantahoshino/qube/internal/backend"
	"github.com/kantahoshino/qube/internal/config"
	"github.com/kantahoshino/qube/internal/state"
	"github.com/spf13/cobra"
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Stop the development environment",
	Long:  `Stops all running containers for this project.`,
	RunE:  runDown,
}

func init() {
	rootCmd.AddCommand(downCmd)
}

func runDown(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	b, err := backend.Detect()
	if err != nil {
		return err
	}

	fmt.Printf("Stopping %s...\n", cfg.Name)

	if err := b.Down(cfg.Name); err != nil {
		return err
	}

	s, _ := state.Load()
	if s != nil {
		s.State = "stopped"
		s.StoppedAt = time.Now()
		_ = state.Save(s)
	}

	fmt.Printf("%s stopped.\n", cfg.Name)
	return nil
}
