// Package system runs commands and does other tasks that are different on each operating system.
package system

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Run runs a command in dir. The command uses the standard input, output, and error streams of the CLI.
func Run(dir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Output runs a command in dir and returns its combined output.
func Output(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Shell runs a script in dir. The script runs in PowerShell on Windows, and in sh on other systems.
func Shell(dir string, script string) error {
	if runtime.GOOS == "windows" {
		return Run(dir, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	}
	return Run(dir, "sh", "-c", script)
}

// IsInstalled returns true if the command is on the PATH.
func IsInstalled(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// IsRunning returns true if a process with this name is running.
func IsRunning(name string) bool {
	if runtime.GOOS == "windows" {
		image := name + ".exe"
		out, err := exec.Command("tasklist", "/NH", "/FI", "IMAGENAME eq "+image).Output()
		return err == nil && strings.Contains(strings.ToLower(string(out)), strings.ToLower(image))
	}
	return exec.Command("pgrep", "-x", name).Run() == nil
}

// Kill stops all of the processes with this name.
func Kill(name string) error {
	if runtime.GOOS == "windows" {
		return exec.Command("taskkill", "/F", "/IM", name+".exe").Run()
	}
	return exec.Command("killall", name).Run()
}

// Open opens a file, an application, or a URL with the default handler of the system.
func Open(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Run()
	case "windows":
		return exec.Command("cmd", "/c", "start", "", target).Run()
	default:
		return exec.Command("xdg-open", target).Run()
	}
}
