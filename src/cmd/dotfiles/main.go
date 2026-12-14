package main

import (
	"os"

	"github.com/yukitsune/dotfiles/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
