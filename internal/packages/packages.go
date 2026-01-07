package packages

import (
	"fmt"
	"os"
	"path/filepath"
)

// Package represents a dotfiles package (a directory in the repo)
type Package struct {
	Name string
	Path string
}

// Discover finds all packages in the dotfiles repo
func Discover(repoPath string) ([]Package, error) {
	entries, err := os.ReadDir(repoPath)
	if err != nil {
		return nil, fmt.Errorf("reading repo directory: %w", err)
	}

	var packages []Package
	for _, entry := range entries {
		// Skip hidden files/dirs and non-directories
		if !entry.IsDir() || entry.Name()[0] == '.' {
			continue
		}

		packages = append(packages, Package{
			Name: entry.Name(),
			Path: filepath.Join(repoPath, entry.Name()),
		})
	}

	return packages, nil
}

// Get returns a specific package by name
func Get(repoPath, name string) (*Package, error) {
	pkgPath := filepath.Join(repoPath, name)

	info, err := os.Stat(pkgPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("package %q not found", name)
		}
		return nil, fmt.Errorf("checking package: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", name)
	}

	return &Package{
		Name: name,
		Path: pkgPath,
	}, nil
}

// Files returns all files in a package (recursively)
func (p *Package) Files() ([]string, error) {
	var files []string

	err := filepath.Walk(p.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Get path relative to package root
		rel, err := filepath.Rel(p.Path, path)
		if err != nil {
			return err
		}

		files = append(files, rel)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walking package: %w", err)
	}

	return files, nil
}
