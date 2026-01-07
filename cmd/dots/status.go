package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/ssbean/dots/internal/config"
	"github.com/ssbean/dots/internal/linker"
	"github.com/ssbean/dots/internal/packages"
)

var statusCmd = &cobra.Command{
	Use:   "status [package...]",
	Short: "Show link status for packages",
	Long: `Show the link status for packages in your dotfiles repository.

If no packages are specified, shows status for all packages.

Example:
  dots status           # Show status for all packages
  dots status vim       # Show status for specific package`,
	RunE: runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	targetDir := target
	if targetDir == "" {
		targetDir = ""  // Linker will use $HOME
	}

	l := linker.New(targetDir, cfg.BackupDir)

	// Get packages to check
	var pkgsToCheck []packages.Package
	if len(args) == 0 {
		// Check all packages
		pkgs, err := packages.Discover(cfg.Repo)
		if err != nil {
			return fmt.Errorf("discovering packages: %w", err)
		}
		pkgsToCheck = pkgs
	} else {
		// Check specific packages
		for _, name := range args {
			pkg, err := packages.Get(cfg.Repo, name)
			if err != nil {
				return err
			}
			pkgsToCheck = append(pkgsToCheck, *pkg)
		}
	}

	if len(pkgsToCheck) == 0 {
		fmt.Println("No packages found")
		return nil
	}

	for _, pkg := range pkgsToCheck {
		results, err := l.Status(&pkg)
		if err != nil {
			return fmt.Errorf("checking status for %s: %w", pkg.Name, err)
		}

		// Count statuses
		linked := 0
		missing := 0
		conflicts := 0
		for _, r := range results {
			switch r.Action {
			case "linked":
				linked++
			case "missing":
				missing++
			case "conflict", "error":
				conflicts++
			}
		}

		// Print summary
		symbol := "✓"
		if conflicts > 0 {
			symbol = "!"
		} else if missing > 0 {
			symbol = "○"
		}

		fmt.Printf("%s %s: %d linked, %d missing, %d conflicts\n",
			symbol, pkg.Name, linked, missing, conflicts)

		// Print details if there are issues or if checking specific packages
		if conflicts > 0 || len(args) > 0 {
			for _, r := range results {
				if r.Action != "linked" || len(args) > 0 {
					printStatusResult(r)
				}
			}
		}
	}

	return nil
}

func printStatusResult(r linker.Result) {
	symbol := ""
	switch r.Action {
	case "linked":
		symbol = "  ✓"
	case "missing":
		symbol = "  ○"
	case "conflict":
		symbol = "  !"
	case "error":
		symbol = "  ✗"
	}

	msg := r.Message
	if r.Error != nil {
		msg = r.Error.Error()
	}

	fmt.Printf("%s %s: %s\n", symbol, r.Target, msg)
}
