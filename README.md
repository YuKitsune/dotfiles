
# YuKitsune's Dotfiles

These are the dotfiles I use for my development environments.

## What's all this then?

- My `brew` dependencies including: applications, fonts, etc.
- My macOS configuration
- My shell configuration
- My Visual Studio Code configuration

## Setup

```sh
# Pre-requisite for git and brew
xcode-select --install

# Clone the repo
DOTFILES="$HOME/Code/github.com/YuKitsune/dotfiles"
mkdir -p $DOTFILES
git clone https://github.com/yukitsune/dotfiles $DOTFILES
cd $DOTFILES

# Install brew, gum, Go, and the dotfiles CLI
./bootstrap-macos.sh
# or
./bootstrap-ubuntu.sh
# or, on Windows
./bootstrap.ps1
```

Open a new terminal window (or `source ~/.zprofile` on macOS / `source ~/.bashrc` on Ubuntu) so `brew`, `go`, and `dotfiles` are on your `PATH`.

```sh
# Windows only: uninstall bloatware before the next step re-adds some of it
dotfiles configure debloat

# Install everything and apply all configuration
dotfiles apply
```

You may need to reload the shell after running this.

Once this is done, you'll need to fix the git remote for the dotfiles repo, as it was cloned using HTTPS.

```sh
git remote set-url origin git@github.com:yukitsune/dotfiles.git
```

## The dotfiles CLI

The `dotfiles` CLI (the Go code is in `src/`) replaces the old Taskfiles and scripts.
It works on macOS, Linux, and Windows.

| Command | What it does |
| --- | --- |
| `dotfiles apply` | Runs `packages`, `link`, and then `configure`. |
| `dotfiles packages [group...]` | Installs the packages in `<platform>/packages.yaml`. |
| `dotfiles configure [group or app...]` | Applies the settings in `<platform>/configure.yaml`. On macOS, give app names, such as `Finder`. |
| `dotfiles link` | Creates the symlinks in `symlinks.yaml` and `<platform>/symlinks.yaml`. |
| `dotfiles dump` | Writes the installed packages back to this repository. |
| `dotfiles ssh-keys` | Imports an SSH key from Bitwarden. |

`<platform>` is `darwin`, `linux`, or `windows`.
If you do not give names, the CLI asks which ones to run. Use `--all` to run all of them.
The comments at the top of each YAML file describe the step format.

The CLI finds the repository from `--dir`, then `$DOTFILES`, then the current directory.
It reads the profile (`personal` or `work`) from `.env`. If `.env` does not exist, the CLI asks for the profile.

After you change the CLI, install it again:

```sh
go -C src install ./cmd/dotfiles
```
