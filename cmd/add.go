package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/config"
	"github.com/kantahoshino/qube/internal/registry"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <package>",
	Short: "Add a package to the project",
	Long:  `Adds a package to qube.yaml. The package must be in the registry.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	pkgName := args[0]

	info, err := registry.Lookup(pkgName)
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	for _, p := range cfg.Packages {
		if p == pkgName {
			return fmt.Errorf("package %s is already added", pkgName)
		}
	}

	cfg.Packages = append(cfg.Packages, pkgName)
	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Printf("Added %s (%s)\n", info.Name, info.Type)
	return nil
}
