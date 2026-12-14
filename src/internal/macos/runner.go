package macos

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/yukitsune/dotfiles/internal/system"
	"github.com/yukitsune/dotfiles/internal/ui"
)

const (
	fullDiskAccessSettings = "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"
	fullDiskAccessMessage  = "Full Disk Access is required. In System Settings, use \"+\" to add Terminal and Ghostty " +
		"(from /Applications), and enable Full Disk Access for both. " +
		"Full Disk Access applies only after the app restarts. Quit and reopen the terminal, and then run dotfiles configure again."
)

// Status is the result of an app.
type Status string

const (
	Succeeded Status = "succeeded"
	Failed    Status = "failed"

	// Skipped means that the domain of the app does not exist yet, because the app has not started for the first time.
	Skipped Status = "skipped"
)

// Runner applies the settings in a Config.
type Runner struct {
	// Profile is the profile of this machine ("personal" or "work").
	Profile string
}

// RunApp applies all of the settings of an app, and then restarts the app if necessary.
// If an action fails, the runner continues with the next action, and the app fails.
func (r *Runner) RunApp(app AppConfig) Status {
	return r.run(app.App, app.Settings, nil)
}

// RunFinder applies the settings of Finder, and adds the Finder sidebar favourites.
func (r *Runner) RunFinder(finder FinderConfig) Status {
	return r.run(FinderApp, finder.Settings, func(p *progress) {
		for _, favorite := range finder.Favorites {
			p.check("Add "+favorite.Name+" to the Finder favourites", addFavorite(favorite))
		}
	})
}

// RunDock applies the settings of the Dock, and replaces all of the Dock items.
func (r *Runner) RunDock(dock DockConfig) Status {
	return r.run(DockApp, dock.Settings, func(p *progress) {
		if len(dock.Items) > 0 {
			p.check("Dock items", r.setDock(dock.Items))
		}
	})
}

// run applies the settings of an app. The CLI runs extra, if it is not nil, after the defaults and before the commands.
func (r *Runner) run(app string, settings Settings, extra func(p *progress)) Status {
	ui.Header(app)

	if settings.RequiresFullDiskAccess && !hasFullDiskAccess() {
		ui.Warning(fullDiskAccessMessage)
		if err := system.Open(fullDiskAccessSettings); err != nil {
			ui.Failure(fmt.Sprintf("Cannot open System Settings: %v", err))
		}
		ui.Failure("Full Disk Access is not available")
		return Failed
	}

	if settings.Domain != "" && !domainExists(settings.Domain) {
		ui.Muted(settings.Domain + " does not exist yet. Skipping " + app + ".")
		return Skipped
	}

	p := &progress{status: Succeeded}

	for _, d := range settings.Defaults {
		p.check(d.Domain+" "+d.Key, writeDefault(d))
	}

	if extra != nil {
		extra(p)
	}

	for _, command := range settings.Commands {
		p.check(strings.Join(command, " "), runCommand(command))
	}

	if settings.Restart {
		restart(app)
	}

	return p.status
}

// progress keeps the status of an app while its actions run.
type progress struct {
	status Status
}

// check shows the result of an action. If the action failed, the app fails.
func (p *progress) check(label string, err error) {
	if err != nil {
		ui.Failure(fmt.Sprintf("%s: %v", label, err))
		p.status = Failed
		return
	}
	ui.Success(label)
}

func (r *Runner) setDock(items []DockItem) error {
	var apps, folders []string
	for _, item := range items {
		if item.Profile != "" && item.Profile != r.Profile {
			continue
		}

		path := os.ExpandEnv(item.Path)
		if _, err := os.Stat(path); err != nil {
			ui.Warning(path + " does not exist. It is not added to the Dock.")
			continue
		}

		if IsApp(path) {
			apps = append(apps, path)
		} else {
			folders = append(folders, path)
		}
	}

	return SetDock(apps, folders)
}

func addFavorite(favorite Favorite) error {
	path := os.ExpandEnv(favorite.Path)
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return AddFavorite(favorite.Name, path)
}

func runCommand(command []string) error {
	args := make([]string, len(command))
	for i, arg := range command {
		args[i] = os.ExpandEnv(arg)
	}
	return system.Run("", args[0], args[1:]...)
}

// restart quits the app and opens it again, if it is running.
func restart(app string) {
	if !system.IsRunning(app) {
		return
	}

	if !ui.Confirm("Restart "+app+"?", app+" uses the new settings only after it restarts.", "Restart", "Skip") {
		ui.Warning(app + " was not restarted. It may use the old settings until it restarts.")
		return
	}

	if err := system.Kill(app); err != nil {
		ui.Failure(fmt.Sprintf("Quit %s: %v", app, err))
		return
	}

	// launchd opens some apps again without help, such as the Dock and Finder.
	// Wait for this before the CLI opens the app.
	time.Sleep(time.Second)
	if !system.IsRunning(app) {
		if err := exec.Command("open", "-g", "-a", app).Run(); err != nil {
			ui.Failure(fmt.Sprintf("Open %s: %v", app, err))
			return
		}
	}

	ui.Success("Restarted " + app)
}

// hasFullDiskAccess returns true if the CLI can read ~/Library/Safari.
// macOS blocks reading this directory unless the terminal has Full Disk Access.
func hasFullDiskAccess() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	_, err = os.ReadDir(home + "/Library/Safari")
	return err == nil
}
