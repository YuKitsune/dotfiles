package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/yukitsune/dotfiles/internal/symlink"
	"github.com/yukitsune/dotfiles/internal/ui"
)

func newLinkCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "link",
		Short: "Creates symlinks to the config files in this repository.",
		Long: "Creates symlinks to the config files in this repository, so that their applications can read them.\n" +
			"The CLI reads symlinks.yaml, and then the symlinks.yaml file of this platform.\n" +
			"If a file is at a destination, the CLI moves it to ~/.dotfile_backup.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := opts.environment()
			if err != nil {
				return err
			}
			return link(env)
		},
	}
}

func link(env *environment) error {
	ui.Header("symlinks")

	files := []string{
		filepath.Join(env.dir, "symlinks.yaml"),
		filepath.Join(env.dir, runtime.GOOS, "symlinks.yaml"),
	}

	var links []symlink.Link
	for _, file := range files {
		fileLinks, err := symlink.Load(file)
		if err != nil {
			return err
		}
		links = append(links, fileLinks...)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	backupDir := filepath.Join(home, ".dotfile_backup")

	failed := 0
	for _, l := range links {
		result, err := symlink.Create(env.dir, backupDir, l)
		if err != nil {
			ui.Failure(fmt.Sprintf("%s: %v", result.Destination, err))
			if runtime.GOOS == "windows" {
				ui.Muted("On Windows, symlinks need Developer Mode or an administrator terminal.")
			}
			failed++
			continue
		}

		if result.Backup != "" {
			ui.Warning(fmt.Sprintf("Moved %s to %s", result.Destination, result.Backup))
		}

		switch result.Status {
		case symlink.Created:
			ui.Success(fmt.Sprintf("%s → %s", result.Destination, result.Source))
		case symlink.Unchanged:
			ui.Muted(fmt.Sprintf("%s is already linked", result.Destination))
		case symlink.SourceMissing:
			ui.Muted(fmt.Sprintf("%s does not exist", result.Source))
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d of %d symlinks failed", failed, len(links))
	}
	return nil
}
