package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/ssbean/dots/internal/config"
	"github.com/ssbean/dots/internal/linker"
	"github.com/ssbean/dots/internal/packages"
)

var linkCmd = &cobra.Command{
	Use:   "link <package> [package...]",
	Short: "Symlink packages to your home directory",
	Long: `Create symlinks from packages in your dotfiles repository to your home directory.

Example:
  dots link vim           # Link single package
  dots link vim zsh git   # Link multiple packages
  dots link -n vim        # Dry run - show what would happen
  dots link -f vim        # Force - backup existing files and link`,
	Args: cobra.MinimumNArgs(1),
	RunE: runLink,
}

func init() {
	rootCmd.AddCommand(linkCmd)
}

func runLink(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	targetDir := target
	if targetDir == "" {
		targetDir = ""  // Linker will use $HOME
	}

	l := linker.New(targetDir, cfg.BackupDir)
	l.DryRun = dryRun
	l.Force = force

	for _, pkgName := range args {
		pkg, err := packages.Get(cfg.Repo, pkgName)
		if err != nil {
			return err
		}

		if dryRun {
			fmt.Printf("Would link package %s:\n", pkgName)
		} else {
			fmt.Printf("Linking package %s:\n", pkgName)
		}

		results, err := l.Link(pkg)
		if err != nil {
			return fmt.Errorf("linking %s: %w", pkgName, err)
		}

		printResults(results)
		fmt.Println()
	}

	return nil
}

func printResults(results []linker.Result) {
	for _, r := range results {
		symbol := "✓"
		if r.Error != nil {
			symbol = "✗"
		} else if r.Action == "skip" {
			symbol = "○"
		}

		msg := r.Message
		if r.Error != nil {
			msg = r.Error.Error()
		}

		fmt.Printf("  %s %s → %s\n", symbol, r.Target, msg)
	}
}
