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

# Update package lists
echo "Updating package lists..."
sudo apt-get update

# Install build-essential and basic tools
if ! dpkg -s build-essential &> /dev/null; then
    echo "Installing build-essential..."
    sudo apt-get install -y build-essential curl git wget
else
    echo "build-essential is already installed."
fi

# Check if Homebrew is installed
if ! command -v brew &> /dev/null; then
    echo "Installing Homebrew..."
    /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

    # Add Homebrew to PATH
    echo 'eval "$(/home/linuxbrew/.linuxbrew/bin/brew shellenv)"' >> ~/.bashrc
    eval "$(/home/linuxbrew/.linuxbrew/bin/brew shellenv)"
else
    echo "Homebrew is already installed."
fi

# Check if gum is installed
if ! command -v gum &> /dev/null; then
    echo "Installing gum..."
    sudo mkdir -p /etc/apt/keyrings
    curl -fsSL https://repo.charm.sh/apt/gpg.key | sudo gpg --dearmor -o /etc/apt/keyrings/charm.gpg
    echo "deb [signed-by=/etc/apt/keyrings/charm.gpg] https://repo.charm.sh/apt/ * *" | sudo tee /etc/apt/sources.list.d/charm.list
    sudo apt-get update && sudo apt-get install -y gum
else
    echo "gum is already installed."
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Installing Go..."
    brew install go
else
    echo "Go is already installed."
fi

# Install the dotfiles CLI into $(go env GOPATH)/bin, and add that directory to the PATH.
echo "Installing the dotfiles CLI..."
go -C src install ./cmd/dotfiles
GO_BIN_LINE='export PATH="$(go env GOPATH)/bin:$PATH"'
if ! grep -qF "$GO_BIN_LINE" ~/.bashrc 2>/dev/null; then
    echo "$GO_BIN_LINE" >> ~/.bashrc
fi

echo ""
echo "🚀 Bootstrap complete!"
echo ""
echo "⚠️  Important: Reload your shell to apply PATH changes:"
echo "   Run: exec bash"
echo "   Or open a new terminal window"
echo ""
echo "Then run: dotfiles apply"
