package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/backend"
	"github.com/kantahoshino/qube/internal/config"
	"github.com/kantahoshino/qube/internal/state"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the environment status",
	Long:  `Displays the current state of the development environment.`,
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	s, err := state.Load()
	if err != nil {
		return err
	}
	if s == nil {
		fmt.Printf("Project: %s\n", cfg.Name)
		fmt.Println("State:   not initialized (run 'qube up')")
		return nil
	}

	b, _ := backend.Detect()
	running := false
	if b != nil {
		running, _ = b.IsRunning(cfg.Name)
	}

	liveState := s.State
	if s.State == "running" && !running {
		liveState = "stopped (containers not running)"
	}

	fmt.Printf("Project:  %s\n", s.ProjectName)
	fmt.Printf("State:    %s\n", liveState)
	fmt.Printf("Backend:  %s\n", s.Backend)
	fmt.Printf("Packages: %v\n", s.Packages)
	if !s.StartedAt.IsZero() {
		fmt.Printf("Started:  %s\n", s.StartedAt.Format("2006-01-02 15:04:05"))
	}
	if !s.StoppedAt.IsZero() {
		fmt.Printf("Stopped:  %s\n", s.StoppedAt.Format("2006-01-02 15:04:05"))
	}
	return nil
}
