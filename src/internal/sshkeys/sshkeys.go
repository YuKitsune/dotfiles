// Package sshkeys imports SSH keys from Bitwarden.
package sshkeys

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yukitsune/dotfiles/internal/system"
	"github.com/yukitsune/dotfiles/internal/ui"
)

// sshKeyItemType is the Bitwarden item type for SSH keys.
const sshKeyItemType = 5

type item struct {
	Name   string  `json:"name"`
	Type   int     `json:"type"`
	SSHKey *sshKey `json:"sshKey"`
}

type sshKey struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

// Import asks the user for an SSH key in Bitwarden, and writes it to ~/.ssh.
func Import() error {
	if !system.IsInstalled("bw") {
		return errors.New("the Bitwarden CLI (bw) is not installed. Run: dotfiles apply")
	}

	status, err := status()
	if err != nil {
		return err
	}

	if status == "unauthenticated" {
		ui.Step("Logging in to Bitwarden")
		if err := system.Run("", "bw", "login"); err != nil {
			return err
		}
	}

	session, err := unlock()
	if err != nil {
		return err
	}

	keys, err := listKeys(session)
	if err != nil {
		return err
	}

	key, err := selectKey(keys)
	if err != nil {
		return err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	return write(filepath.Join(home, ".ssh"), key)
}

func status() (string, error) {
	out, err := exec.Command("bw", "status").Output()
	if err != nil {
		return "", fmt.Errorf("cannot get the Bitwarden status: %w", err)
	}

	var result struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return "", fmt.Errorf("cannot read the Bitwarden status: %w", err)
	}
	return result.Status, nil
}

func unlock() (string, error) {
	ui.Step("Unlocking Bitwarden")

	// bw writes the password prompt to the standard error stream, and the session key to the standard output stream.
	cmd := exec.Command("bw", "unlock", "--raw")
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot unlock Bitwarden: %w", err)
	}

	session := strings.TrimSpace(string(out))
	if session == "" {
		return "", errors.New("cannot unlock Bitwarden")
	}
	return session, nil
}

func listKeys(session string) ([]item, error) {
	var out []byte
	err := ui.Spin("Fetching SSH keys from Bitwarden", func() error {
		var err error
		out, err = exec.Command("bw", "list", "items", "--session", session).Output()
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list the Bitwarden items: %w", err)
	}

	var items []item
	if err := json.Unmarshal(out, &items); err != nil {
		return nil, fmt.Errorf("cannot read the Bitwarden items: %w", err)
	}

	var keys []item
	for _, i := range items {
		if i.Type == sshKeyItemType && i.SSHKey != nil {
			keys = append(keys, i)
		}
	}

	if len(keys) == 0 {
		return nil, errors.New("there are no SSH key items in Bitwarden")
	}
	return keys, nil
}

func selectKey(keys []item) (item, error) {
	if len(keys) == 1 {
		return keys[0], nil
	}

	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = key.Name
	}

	name, err := ui.Select("Which SSH key do you want to import?", names)
	if err != nil {
		return item{}, err
	}

	for _, key := range keys {
		if key.Name == name {
			return key, nil
		}
	}
	return item{}, fmt.Errorf("there is no SSH key with the name %q", name)
}

func write(sshDir string, key item) error {
	name := fileName(key.Name)
	if key.SSHKey.PrivateKey == "" {
		return fmt.Errorf("%s does not have a private key", name)
	}

	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		return err
	}

	target := filepath.Join(sshDir, name)
	if _, err := os.Stat(target); err == nil {
		if !ui.Confirm(name+" already exists in "+target+". Overwrite?", "", "Overwrite", "Skip") {
			ui.Muted("Skipping " + name)
			return nil
		}
	}

	if err := writeFile(target, key.SSHKey.PrivateKey, 0o600); err != nil {
		return err
	}

	if key.SSHKey.PublicKey != "" {
		if err := writeFile(target+".pub", key.SSHKey.PublicKey, 0o644); err != nil {
			return err
		}
	}

	ui.Success("Wrote " + target)
	return nil
}

// writeFile writes the content with a trailing newline, and sets the permissions also when the file exists.
func writeFile(path string, content string, perm os.FileMode) error {
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return err
	}
	return os.Chmod(path, perm)
}

// fileName changes all of the characters that are not letters, digits, "_", or "-" to "_".
func fileName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			return r
		default:
			return '_'
		}
	}, name)
}
