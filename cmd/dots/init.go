package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/ssbean/dots/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init <path>",
	Short: "Initialize dots with your dotfiles repository path",
	Long: `Set the path to your dotfiles repository.

Example:
  dots init ~/dotfiles
  dots init /path/to/my/dotfiles`,
	Args: cobra.ExactArgs(1),
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	repoPath := args[0]

	// Expand ~ if present
	if len(repoPath) > 0 && repoPath[0] == '~' {
		home := os.Getenv("HOME")
		repoPath = filepath.Join(home, repoPath[1:])
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(repoPath)
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	// Verify path exists and is a directory
	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s", absPath)
		}
		return fmt.Errorf("checking path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path is not a directory: %s", absPath)
	}

	// Create and save config
	cfg := &config.Config{
		Repo:      absPath,
		BackupDir: config.DefaultBackupDir(),
	}

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Initialized dots with repository: %s\n", absPath)
	fmt.Printf("Config saved to: %s\n", config.DefaultConfigPath())
	return nil
}
