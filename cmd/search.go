package cmd

import (
	"fmt"

	"github.com/kantahoshino/qube/internal/registry"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search available packages",
	Long:  `Searches the package registry. Without a query, lists all available packages.`,
	RunE:  runSearch,
}

func init() {
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	var results []registry.PackageInfo

	if len(args) > 0 {
		results = registry.Search(args[0])
	} else {
		results = registry.All()
	}

	if len(results) == 0 {
		fmt.Println("No packages found.")
		return nil
	}

	fmt.Println("Available packages:")
	for _, info := range results {
		typeStr := string(info.Type)
		if info.Type == registry.PackageService && info.DefaultPort > 0 {
			typeStr = fmt.Sprintf("%s :%d", typeStr, info.DefaultPort)
		}
		fmt.Printf("  %-20s %s\n", info.Name, typeStr)
	}
	return nil
}
