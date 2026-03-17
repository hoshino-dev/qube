package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/config"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <package>",
	Short: "Remove a package from the project",
	Long:  `Removes a package from qube.yaml.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

func runRemove(cmd *cobra.Command, args []string) error {
	pkgName := args[0]

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	found := false
	var updated []string
	for _, p := range cfg.Packages {
		if p == pkgName {
			found = true
			continue
		}
		updated = append(updated, p)
	}

	if !found {
		return fmt.Errorf("package %s is not in qube.yaml", pkgName)
	}

	cfg.Packages = updated
	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Printf("Removed %s\n", pkgName)
	return nil
}
