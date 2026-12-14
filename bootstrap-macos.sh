#!/usr/bin/env bash

set -e

# Set the profile.
# This runs first, and without gum. Nothing later in this script should
# depend on it existing yet.
if [[ -f .env ]]; then
    echo "📄 .env file exists"
else
    echo "🤔 Is this a personal machine, or a work machine?"
    select profile in "personal" "work"; do
        case $profile in
            personal|work) break ;;
            *) echo "Please choose 1 or 2." ;;
        esac
    done
    echo "PROFILE=$profile" > .env
    echo "📄 .env file created"
fi

# Check if the Xcode Command Line Tools are installed.
# Note: `command -v xcode-select` is not a valid check. The `xcode-select`
# binary exists on macOS even before the Command Line Tools are installed.
if ! xcode-select -p &> /dev/null; then
    # Install the Xcode Command Line Tools
    echo "Installing Xcode Command Line Tools..."
    xcode-select --install

    # `xcode-select --install` opens a GUI installer and returns at once.
    # Wait for the install to finish before we use `git`, `brew`, or other
    # tools that need it.
    echo "Waiting for the Xcode Command Line Tools installation to finish..."
    echo "Please complete the steps in the pop-up window."
    until xcode-select -p &> /dev/null; do
        sleep 5
    done
    echo "Xcode Command Line Tools installed."
else
    echo "Xcode Command Line Tools are already installed."
fi

# Accept the Xcode license if the full Xcode app is the active developer
# directory. Xcode can be present with the license not accepted (for example,
# after an update), and brew/cargo/go builds fail without it.
# `xcodebuild` is part of Xcode, not the Command Line Tools. If only the
# Command Line Tools are installed, it fails and stops this script. The
# Command Line Tools installer asks you to accept its own license.
if [[ "$(xcode-select -p)" == *.app/* ]]; then
    sudo xcodebuild -license accept
fi

# Update the Command Line Tools if they're behind the OS. A stale version can
# fail to link against a newer SDK (e.g. `ld: tapi error: malformed file` / `unknown architecture`),
# which breaks `cargo install` further down.
echo "Checking for Command Line Tools updates..."
CLT_LABEL=$(softwareupdate --list 2>/dev/null | awk -F': ' '/Label: Command Line Tools/{print $2}' | tail -n1)
if [ -n "$CLT_LABEL" ]; then
    echo "Installing update: $CLT_LABEL"
    sudo softwareupdate --install "$CLT_LABEL"
else
    echo "Command Line Tools are up to date."
fi

# Install Rosetta 2 for macOS on Apple Silicon
if [[ "$(uname -m)" == "arm64" ]]; then
    echo "Checking and installing Rosetta 2..."
    # Not fatal: this can exit non-zero even when there's nothing to do
    # (e.g. Rosetta is already installed), and shouldn't abort the script.
    softwareupdate --install-rosetta --agree-to-license || true
else
    echo "Not an Apple Silicon system. Skipping Rosetta 2 installation."
fi

# Check if Homebrew is installed
if ! command -v brew &> /dev/null; then
    # Install Homebrew
    echo "Installing Homebrew..."
    /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/master/install.sh)"

    # Persist the Homebrew shell setup to .zprofile so it is available in new
    # terminals right away. Do not wait for `task create-symlinks` to link
    # the dotfiles .zshrc, as that step runs later, in `task apply`.
    BREW_SHELLENV_LINE='eval "$(/opt/homebrew/bin/brew shellenv)"'
    if ! grep -qF "$BREW_SHELLENV_LINE" "$HOME/.zprofile" 2>/dev/null; then
        echo "$BREW_SHELLENV_LINE" >> "$HOME/.zprofile"
    fi
else
    echo "Homebrew is already installed."
fi

# Load brew onto PATH unconditionally, regardless of whether it was just
# installed or already present. Without this, re-running this script in a
# shell that hasn't picked up the updated .zprofile yet would make every
# `command -v` check below fail and re-install everything from scratch,
# even though it's already on disk.
eval "$(/opt/homebrew/bin/brew shellenv)"

# Check if gum is installed
if ! command -v gum &> /dev/null; then
    # Install gum using Homebrew
    echo "Installing gum..."
    brew install gum
else
    echo "gum is already installed."
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    # Install Go using Homebrew
    echo "Installing Go..."
    brew install go
else
    echo "Go is already installed."
fi

# Install the dotfiles CLI into $(go env GOPATH)/bin.
# Persist that directory on the PATH in .zprofile, the same as Homebrew above.
echo "Installing the dotfiles CLI..."
go -C src install ./cmd/dotfiles
GO_BIN_LINE='export PATH="$(go env GOPATH)/bin:$PATH"'
if ! grep -qF "$GO_BIN_LINE" "$HOME/.zprofile" 2>/dev/null; then
    echo "$GO_BIN_LINE" >> "$HOME/.zprofile"
fi

echo ""
echo "🚀 Bootstrap complete!"
echo ""
echo "⚠️  Important: Reload your shell to apply PATH changes:"
echo "   Run: exec zsh"
echo "   Or open a new terminal window"
echo ""
echo "Then run: dotfiles apply"
