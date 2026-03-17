package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/backend"
	"github.com/kantahoshino/qube/internal/config"
	"github.com/spf13/cobra"
)

var destroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Destroy the development environment",
	Long:  `Stops all containers, removes volumes, and deletes the .qube directory.`,
	RunE:  runDestroy,
}

func init() {
	rootCmd.AddCommand(destroyCmd)
}

func runDestroy(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	b, err := backend.Detect()
	if err != nil {
		return err
	}

	fmt.Printf("Destroying %s...\n", cfg.Name)

	if err := b.Destroy(cfg.Name); err != nil {
		return err
	}

	fmt.Printf("%s destroyed.\n", cfg.Name)
	return nil
}
