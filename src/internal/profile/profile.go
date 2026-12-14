// Package profile reads and writes the profile of this machine. The profile is "personal" or "work".
package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/yukitsune/dotfiles/internal/ui"
)

const (
	Personal = "personal"
	Work     = "work"
)

// Load reads the profile from the .env file in dir.
// If the file does not exist, Load asks the user for the profile and writes the file.
func Load(dir string) (string, error) {
	path := filepath.Join(dir, ".env")

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return create(path)
	}
	if err != nil {
		return "", err
	}

	for _, line := range strings.Split(string(data), "\n") {
		value, found := strings.CutPrefix(strings.TrimSpace(line), "PROFILE=")
		if !found {
			continue
		}
		if value != Personal && value != Work {
			return "", fmt.Errorf("the PROFILE value in %s must be %q or %q, not %q", path, Personal, Work, value)
		}
		return value, nil
	}

	return "", fmt.Errorf("%s does not contain a PROFILE value", path)
}

func create(path string) (string, error) {
	value, err := ui.Select("Is this a personal machine, or a work machine?", []string{Personal, Work})
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(path, []byte("PROFILE="+value+"\n"), 0o644); err != nil {
		return "", err
	}

	ui.Success(".env file created")
	return value, nil
}
