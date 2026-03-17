package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/config"
	"github.com/kantahoshino/qube/internal/registry"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List packages in the project",
	Long:  `Shows all packages defined in qube.yaml with their type.`,
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.Packages) == 0 {
		fmt.Println("No packages. Add one with: qube add <package>")
		return nil
	}

	fmt.Printf("Packages in %s:\n", cfg.Name)
	for _, name := range cfg.Packages {
		info, err := registry.Lookup(name)
		if err != nil {
			fmt.Printf("  %-20s (unknown)\n", name)
			continue
		}
		typeStr := string(info.Type)
		if info.Type == registry.PackageService && info.DefaultPort > 0 {
			typeStr = fmt.Sprintf("%s :%d", typeStr, info.DefaultPort)
		}
		fmt.Printf("  %-20s %s\n", info.Name, typeStr)
	}
	return nil
}
