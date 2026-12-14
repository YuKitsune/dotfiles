package cli

import (
	"github.com/spf13/cobra"
	"github.com/yukitsune/dotfiles/internal/plan"
	"github.com/yukitsune/dotfiles/internal/sshkeys"
	"github.com/yukitsune/dotfiles/internal/ui"
)

func newApplyCommand(opts *options) *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Installs packages, creates symlinks, and configures this machine.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := opts.environment()
			if err != nil {
				return err
			}

			if err := runPlan(env, packagesFile, "Which package groups do you want to install?", nil, all); err != nil {
				return err
			}

			if err := link(env); err != nil {
				return err
			}

			return configure(env, nil, all)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "run all of the groups, and do not ask")
	return cmd
}

func newPackagesCommand(opts *options) *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:   "packages [group...]",
		Short: "Installs the packages in the packages.yaml file of this platform.",
		Long: "Installs the packages in the packages.yaml file of this platform.\n" +
			"If you do not give group names, the CLI asks which groups to install.",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := opts.environment()
			if err != nil {
				return err
			}
			return runPlan(env, packagesFile, "Which package groups do you want to install?", args, all)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "install all of the groups, and do not ask")
	return cmd
}

func newConfigureCommand(opts *options) *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:   "configure [group...]",
		Short: "Applies the settings in the configure.yaml file of this platform.",
		Long: "Applies the settings in the configure.yaml file of this platform.\n" +
			"Give group names, or on macOS, app names (for example: dotfiles configure Finder \"System Settings\").\n" +
			"If you do not give names, the CLI asks which ones to configure.",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := opts.environment()
			if err != nil {
				return err
			}
			return configure(env, args, all)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "configure all of the groups, and do not ask")
	return cmd
}

func newDumpCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "dump",
		Short: "Writes the packages that are installed on this machine to this repository.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := opts.environment()
			if err != nil {
				return err
			}

			p, err := loadPlan(env, packagesFile)
			if err != nil || p == nil {
				return err
			}

			if len(p.Dump) == 0 {
				ui.Muted("There are no dump steps for this platform")
				return nil
			}

			ui.Header("dump")
			runner := &plan.Runner{Dir: env.dir, Profile: env.profile}
			return runner.RunSteps(p.Dump)
		},
	}
}

func newSSHKeysCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "ssh-keys",
		Short: "Imports an SSH key from Bitwarden.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ui.Header("ssh-keys")
			return sshkeys.Import()
		},
	}
}
