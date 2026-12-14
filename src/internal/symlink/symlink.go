// Package symlink creates the symlinks from the symlinks.yaml files.
package symlink

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Link is one symlink. Source is relative to the root of the repository, or absolute.
// The CLI expands environment variables, such as $HOME, in both fields.
type Link struct {
	Source      string `yaml:"source"`
	Destination string `yaml:"destination"`
}

type file struct {
	Links []Link `yaml:"links"`
}

// Status is the result of one link.
type Status int

const (
	// Created means that the symlink was created.
	Created Status = iota

	// Unchanged means that the symlink was already correct.
	Unchanged

	// SourceMissing means that the source does not exist, so the symlink was not created.
	SourceMissing
)

// Result is the result of one link.
type Result struct {
	Source      string
	Destination string
	Status      Status

	// Backup is the path of the file that was at the destination before. It is empty if there was no file.
	Backup string
}

// Load reads the links from a symlinks.yaml file. If the file does not exist, Load returns no links.
func Load(path string) ([]Link, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}
	return f.Links, nil
}

// Create creates the symlink from the destination to the source.
// If a different file is at the destination, Create moves it into backupDir.
// If a different symlink is at the destination, Create replaces it.
func Create(dir string, backupDir string, link Link) (Result, error) {
	source := os.ExpandEnv(link.Source)
	if !filepath.IsAbs(source) {
		source = filepath.Join(dir, source)
	}
	destination := filepath.Clean(os.ExpandEnv(link.Destination))

	result := Result{Source: source, Destination: destination}

	if _, err := os.Stat(source); errors.Is(err, fs.ErrNotExist) {
		result.Status = SourceMissing
		return result, nil
	} else if err != nil {
		return result, err
	}

	info, err := os.Lstat(destination)
	switch {
	case err == nil && info.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(destination)
		if err != nil {
			return result, err
		}
		if target == source {
			result.Status = Unchanged
			return result, nil
		}
		if err := os.Remove(destination); err != nil {
			return result, err
		}

	case err == nil:
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			return result, err
		}
		backup := filepath.Join(backupDir, filepath.Base(source)+"-backup-"+time.Now().Format("2006-01-02_15-04-05"))
		if err := os.Rename(destination, backup); err != nil {
			return result, err
		}
		result.Backup = backup

	case !errors.Is(err, fs.ErrNotExist):
		return result, err
	}

	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return result, err
	}

	if err := os.Symlink(source, destination); err != nil {
		return result, err
	}

	result.Status = Created
	return result, nil
}
