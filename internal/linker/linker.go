package linker

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ssbean/dots/internal/packages"
)

// Result represents the result of a link/unlink operation
type Result struct {
	Action  string // "link", "unlink", "skip", "backup"
	Source  string
	Target  string
	Message string
	Error   error
}

// Linker handles symlink operations
type Linker struct {
	TargetDir string
	BackupDir string
	DryRun    bool
	Force     bool
}

// New creates a new Linker with default home directory target
func New(targetDir, backupDir string) *Linker {
	if targetDir == "" {
		targetDir = os.Getenv("HOME")
	}
	return &Linker{
		TargetDir: targetDir,
		BackupDir: backupDir,
	}
}

// Link creates symlinks for all files in a package
func (l *Linker) Link(pkg *packages.Package) ([]Result, error) {
	files, err := pkg.Files()
	if err != nil {
		return nil, err
	}

	var results []Result
	for _, file := range files {
		source := filepath.Join(pkg.Path, file)
		target := filepath.Join(l.TargetDir, file)

		result := l.linkFile(source, target)
		results = append(results, result)
	}

	return results, nil
}

// Unlink removes symlinks for all files in a package
func (l *Linker) Unlink(pkg *packages.Package) ([]Result, error) {
	files, err := pkg.Files()
	if err != nil {
		return nil, err
	}

	var results []Result
	for _, file := range files {
		source := filepath.Join(pkg.Path, file)
		target := filepath.Join(l.TargetDir, file)

		result := l.unlinkFile(source, target)
		results = append(results, result)
	}

	return results, nil
}

// Status checks the link status for all files in a package
func (l *Linker) Status(pkg *packages.Package) ([]Result, error) {
	files, err := pkg.Files()
	if err != nil {
		return nil, err
	}

	var results []Result
	for _, file := range files {
		source := filepath.Join(pkg.Path, file)
		target := filepath.Join(l.TargetDir, file)

		result := l.checkStatus(source, target)
		results = append(results, result)
	}

	return results, nil
}

func (l *Linker) linkFile(source, target string) Result {
	result := Result{
		Source: source,
		Target: target,
	}

	// Check if target already exists
	targetInfo, err := os.Lstat(target)
	if err == nil {
		// Target exists
		if targetInfo.Mode()&os.ModeSymlink != 0 {
			// It's a symlink - check if it points to our source
			linkTarget, err := os.Readlink(target)
			if err == nil && linkTarget == source {
				result.Action = "skip"
				result.Message = "already linked"
				return result
			}
		}

		// Target exists and is not our symlink
		if !l.Force {
			result.Action = "skip"
			result.Error = fmt.Errorf("target exists (use --force to overwrite)")
			return result
		}

		// Backup existing file
		backupResult := l.backupFile(target)
		if backupResult.Error != nil {
			return backupResult
		}
		results := []Result{backupResult}
		_ = results // We'd typically collect these
	}

	// Ensure parent directory exists
	targetDir := filepath.Dir(target)
	if !l.DryRun {
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			result.Action = "link"
			result.Error = fmt.Errorf("creating directory: %w", err)
			return result
		}
	}

	// Create symlink
	if l.DryRun {
		result.Action = "link"
		result.Message = "would link"
		return result
	}

	// Remove existing target if we got here with force
	if l.Force {
		os.Remove(target)
	}

	if err := os.Symlink(source, target); err != nil {
		result.Action = "link"
		result.Error = fmt.Errorf("creating symlink: %w", err)
		return result
	}

	result.Action = "link"
	result.Message = "linked"
	return result
}

func (l *Linker) unlinkFile(source, target string) Result {
	result := Result{
		Source: source,
		Target: target,
	}

	// Check if target exists and is a symlink pointing to source
	targetInfo, err := os.Lstat(target)
	if os.IsNotExist(err) {
		result.Action = "skip"
		result.Message = "not linked"
		return result
	}
	if err != nil {
		result.Action = "unlink"
		result.Error = fmt.Errorf("checking target: %w", err)
		return result
	}

	if targetInfo.Mode()&os.ModeSymlink == 0 {
		result.Action = "skip"
		result.Message = "not a symlink"
		return result
	}

	linkTarget, err := os.Readlink(target)
	if err != nil {
		result.Action = "unlink"
		result.Error = fmt.Errorf("reading symlink: %w", err)
		return result
	}

	if linkTarget != source {
		result.Action = "skip"
		result.Message = "symlink points elsewhere"
		return result
	}

	// Remove symlink
	if l.DryRun {
		result.Action = "unlink"
		result.Message = "would unlink"
		return result
	}

	if err := os.Remove(target); err != nil {
		result.Action = "unlink"
		result.Error = fmt.Errorf("removing symlink: %w", err)
		return result
	}

	result.Action = "unlink"
	result.Message = "unlinked"
	return result
}

func (l *Linker) checkStatus(source, target string) Result {
	result := Result{
		Source: source,
		Target: target,
	}

	targetInfo, err := os.Lstat(target)
	if os.IsNotExist(err) {
		result.Action = "missing"
		result.Message = "not linked"
		return result
	}
	if err != nil {
		result.Action = "error"
		result.Error = err
		return result
	}

	if targetInfo.Mode()&os.ModeSymlink == 0 {
		result.Action = "conflict"
		result.Message = "file exists (not a symlink)"
		return result
	}

	linkTarget, err := os.Readlink(target)
	if err != nil {
		result.Action = "error"
		result.Error = err
		return result
	}

	if linkTarget == source {
		result.Action = "linked"
		result.Message = "ok"
		return result
	}

	result.Action = "conflict"
	result.Message = fmt.Sprintf("symlink points to %s", linkTarget)
	return result
}

func (l *Linker) backupFile(path string) Result {
	result := Result{
		Action: "backup",
		Target: path,
	}

	if l.BackupDir == "" {
		result.Error = fmt.Errorf("no backup directory configured")
		return result
	}

	// Create backup path with timestamp
	timestamp := time.Now().Format("20060102-150405")
	relPath, _ := filepath.Rel(l.TargetDir, path)
	backupPath := filepath.Join(l.BackupDir, timestamp, relPath)

	if l.DryRun {
		result.Message = fmt.Sprintf("would backup to %s", backupPath)
		return result
	}

	// Ensure backup directory exists
	if err := os.MkdirAll(filepath.Dir(backupPath), 0755); err != nil {
		result.Error = fmt.Errorf("creating backup directory: %w", err)
		return result
	}

	// Move file to backup
	if err := os.Rename(path, backupPath); err != nil {
		result.Error = fmt.Errorf("backing up file: %w", err)
		return result
	}

	result.Message = fmt.Sprintf("backed up to %s", backupPath)
	return result
}
