package cli

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/yukitsune/dotfiles/internal/macos"
	"github.com/yukitsune/dotfiles/internal/ui"
)

const configureTitle = "Which of these do you want to configure?"

// configure applies the settings of this platform.
// macOS uses its own file format (darwin/configure.yaml). The other platforms use the plan format.
func configure(env *environment, names []string, all bool) error {
	if runtime.GOOS == "darwin" {
		return configureMacOS(env, names, all)
	}
	return runPlan(env, configureFile, configureTitle, names, all)
}

// macOSTask is one app that the user can select in configure on macOS.
type macOSTask struct {
	name string
	run  func() macos.Status
}

func configureMacOS(env *environment, names []string, all bool) error {
	config, err := macos.Load(filepath.Join(env.dir, "darwin", configureFile))
	if err != nil {
		return err
	}

	runner := &macos.Runner{Profile: env.profile}
	tasks, err := selectTasks(macOSTasks(config, runner), names, all)
	if err != nil {
		return err
	}

	results := make([]result, 0, len(tasks))
	var skipped []string
	for _, task := range tasks {
		status := task.run()
		results = append(results, result{name: task.name, status: string(status)})
		if status == macos.Skipped {
			skipped = append(skipped, strconv.Quote(task.name))
		}
	}

	err = showResults("App", results)

	if len(skipped) > 0 {
		ui.Warning("Some apps have not started for the first time. Open them, complete their onboarding, and then run:")
		ui.Output("dotfiles configure " + strings.Join(skipped, " "))
	}

	return err
}

// macOSTasks returns Finder, the Dock, and then the other apps.
func macOSTasks(config *macos.Config, runner *macos.Runner) []macOSTask {
	var tasks []macOSTask

	if config.Finder != nil {
		tasks = append(tasks, macOSTask{name: macos.FinderApp, run: func() macos.Status { return runner.RunFinder(*config.Finder) }})
	}

	if config.Dock != nil {
		tasks = append(tasks, macOSTask{name: macos.DockApp, run: func() macos.Status { return runner.RunDock(*config.Dock) }})
	}

	for _, app := range config.Apps {
		tasks = append(tasks, macOSTask{name: app.App, run: func() macos.Status { return runner.RunApp(app) }})
	}

	return tasks
}

func selectTasks(tasks []macOSTask, names []string, all bool) ([]macOSTask, error) {
	if all {
		return tasks, nil
	}

	if len(names) == 0 {
		options := make([]ui.Option, len(tasks))
		for i, task := range tasks {
			options[i] = ui.Option{Label: task.name, Value: task.name}
		}

		selected, err := ui.MultiSelect(configureTitle, options)
		if err != nil {
			return nil, err
		}
		names = selected
	}

	return tasksNamed(tasks, names)
}

// tasksNamed returns the tasks that have these names, in the order of the tasks. The match ignores case.
func tasksNamed(tasks []macOSTask, names []string) ([]macOSTask, error) {
	wanted := map[string]string{}
	for _, name := range names {
		wanted[strings.ToLower(name)] = name
	}

	var selected []macOSTask
	for _, task := range tasks {
		key := strings.ToLower(task.name)
		if _, ok := wanted[key]; ok {
			selected = append(selected, task)
			delete(wanted, key)
		}
	}

	if len(wanted) > 0 {
		var unknown []string
		for _, name := range wanted {
			unknown = append(unknown, name)
		}
		return nil, fmt.Errorf("unknown apps: %s", strings.Join(unknown, ", "))
	}

	return selected, nil
}
