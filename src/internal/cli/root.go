// Package cli contains the Cobra commands of the dotfiles CLI.
package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/yukitsune/dotfiles/internal/profile"
	"github.com/yukitsune/dotfiles/internal/ui"
)

type options struct {
	dir string
}

// environment is the data that most commands need.
type environment struct {
	// dir is the root of the dotfiles repository.
	dir string

	// profile is the profile of this machine ("personal" or "work").
	profile string
}

// Execute runs the CLI.
func Execute() error {
	// Windows does not set HOME. The YAML files use $HOME, so set it here.
	if os.Getenv("HOME") == "" {
		if home, err := os.UserHomeDir(); err == nil {
			os.Setenv("HOME", home)
		}
	}

	err := newRootCommand().Execute()
	if err != nil {
		ui.Error(err.Error())
	}
	return err
}

func newRootCommand() *cobra.Command {
	opts := &options{}

	cmd := &cobra.Command{
		Use:           "dotfiles",
		Short:         "Installs packages, creates symlinks, and configures this machine.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.PersistentFlags().StringVar(&opts.dir, "dir", os.Getenv("DOTFILES"),
		"path to the dotfiles repository (the default is $DOTFILES, or the current directory)")

	cmd.AddCommand(
		newApplyCommand(opts),
		newPackagesCommand(opts),
		newConfigureCommand(opts),
		newLinkCommand(opts),
		newDumpCommand(opts),
		newSSHKeysCommand(),
	)

	return cmd
}

// environment finds the repository and reads the profile.
func (o *options) environment() (*environment, error) {
	dir := o.dir
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		dir = wd
	}

	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(filepath.Join(dir, "symlinks.yaml")); err != nil {
		return nil, fmt.Errorf("%s is not the dotfiles repository. Use --dir, or set DOTFILES", dir)
	}

	p, err := profile.Load(dir)
	if err != nil {
		return nil, err
	}

	// Shell steps can read the profile from this variable.
	os.Setenv("DOTFILES_PROFILE", p)

	return &environment{dir: dir, profile: p}, nil
}
