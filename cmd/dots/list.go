package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/ssbean/dots/internal/config"
	"github.com/ssbean/dots/internal/packages"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available packages in your dotfiles repository",
	Long: `List all packages (directories) in your dotfiles repository.

Example:
  dots list`,
	RunE: runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pkgs, err := packages.Discover(cfg.Repo)
	if err != nil {
		return fmt.Errorf("discovering packages: %w", err)
	}

	if len(pkgs) == 0 {
		fmt.Println("No packages found in", cfg.Repo)
		return nil
	}

	fmt.Printf("Packages in %s:\n\n", cfg.Repo)
	for _, pkg := range pkgs {
		files, _ := pkg.Files()
		fmt.Printf("  %s (%d files)\n", pkg.Name, len(files))
	}

	return nil
}
