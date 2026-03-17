package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/backend"
	"github.com/kantahoshino/qube/internal/config"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [command...]",
	Short: "Run a command in the environment",
	Long:  `Executes a one-shot command inside the running container.`,
	Args:  cobra.MinimumNArgs(1),
	RunE:  runRun,
}

func init() {
	rootCmd.AddCommand(runCmd)
}

func runRun(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	b, err := backend.Detect()
	if err != nil {
		return err
	}

	running, err := b.IsRunning(cfg.Name)
	if err != nil {
		return err
	}
	if !running {
		return fmt.Errorf("environment is not running; run 'qube up' first")
	}

	return b.Exec(cfg.Name, args)
}
