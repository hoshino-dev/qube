package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kantahoshino/qube/internal/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new qube project",
	Long:  `Creates a qube.yaml configuration file in the current directory.`,
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	if _, err := os.Stat(config.ConfigFile); err == nil {
		return fmt.Errorf("%s already exists", config.ConfigFile)
	}

	reader := bufio.NewReader(os.Stdin)

	defaultName := filepath.Base(mustGetwd())
	fmt.Printf("Project name (%s): ", defaultName)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = defaultName
	}

	cfg := &config.QubeConfig{
		Name:     name,
		Packages: []string{},
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Printf("Created %s\n", config.ConfigFile)
	fmt.Println("Add packages with: qube add <package>")
	return nil
}

func mustGetwd() string {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return dir
}
