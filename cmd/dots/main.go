package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Global flags
	dryRun bool
	force  bool
	target string
)

var rootCmd = &cobra.Command{
	Use:   "dots",
	Short: "A simple symlink-based dotfiles manager",
	Long: `dots is a dotfiles manager that creates symlinks from a dotfiles
repository to your home directory, similar to GNU stow.

Example:
  dots init ~/dotfiles     # Set your dotfiles repo location
  dots list                # List available packages
  dots link vim            # Symlink vim package to ~
  dots status              # Show what's linked`,
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&dryRun, "dry-run", "n", false, "Show what would happen without making changes")
	rootCmd.PersistentFlags().BoolVarP(&force, "force", "f", false, "Overwrite existing files (backs up first)")
	rootCmd.PersistentFlags().StringVarP(&target, "target", "t", "", "Target directory (default: $HOME)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
