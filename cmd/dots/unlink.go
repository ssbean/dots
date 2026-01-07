package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/ssbean/dots/internal/config"
	"github.com/ssbean/dots/internal/linker"
	"github.com/ssbean/dots/internal/packages"
)

var unlinkCmd = &cobra.Command{
	Use:   "unlink <package> [package...]",
	Short: "Remove symlinks for packages",
	Long: `Remove symlinks that were created by 'dots link'.

Only removes symlinks that point to files in your dotfiles repository.
Does not remove regular files or symlinks pointing elsewhere.

Example:
  dots unlink vim           # Unlink single package
  dots unlink vim zsh git   # Unlink multiple packages
  dots unlink -n vim        # Dry run - show what would happen`,
	Args: cobra.MinimumNArgs(1),
	RunE: runUnlink,
}

func init() {
	rootCmd.AddCommand(unlinkCmd)
}

func runUnlink(cmd *cobra.Command, args []string) error {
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

	for _, pkgName := range args {
		pkg, err := packages.Get(cfg.Repo, pkgName)
		if err != nil {
			return err
		}

		if dryRun {
			fmt.Printf("Would unlink package %s:\n", pkgName)
		} else {
			fmt.Printf("Unlinking package %s:\n", pkgName)
		}

		results, err := l.Unlink(pkg)
		if err != nil {
			return fmt.Errorf("unlinking %s: %w", pkgName, err)
		}

		printResults(results)
		fmt.Println()
	}

	return nil
}
