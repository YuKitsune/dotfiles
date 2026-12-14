package plan

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/yukitsune/dotfiles/internal/system"
	"github.com/yukitsune/dotfiles/internal/ui"
)

// Status is the result of a group.
type Status string

const (
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Skipped   Status = "skipped"
)

// Result is the result of one group.
type Result struct {
	Group  string
	Status Status
}

// Runner runs the steps of a plan.
type Runner struct {
	// Dir is the root of the dotfiles repository. Commands run in this directory.
	Dir string

	// Profile is the profile of this machine ("personal" or "work").
	Profile string
}

// RunSteps runs the steps in sequence. It stops at the first step that fails.
func (r *Runner) RunSteps(steps []Step) error {
	for _, step := range steps {
		if err := r.runStep(step); err != nil {
			ui.Failure(fmt.Sprintf("%s: %v", step.label(), err))
			return err
		}
	}
	return nil
}

// RunGroup runs all of the steps of a group.
// If a step fails, the runner continues with the next step, and the group fails.
func (r *Runner) RunGroup(group Group) Result {
	ui.Header(group.Name)

	status := Succeeded
	for _, step := range group.Steps {
		if err := r.runStep(step); err != nil {
			ui.Failure(fmt.Sprintf("%s: %v", step.label(), err))
			status = Failed
		}
	}

	return Result{Group: group.Name, Status: status}
}

func (r *Runner) runStep(step Step) error {
	label := step.label()

	if step.Profile != "" && step.Profile != r.Profile {
		ui.Muted(fmt.Sprintf("%s (only for the %s profile)", label, step.Profile))
		return nil
	}

	if step.UnlessInstalled != "" && system.IsInstalled(step.UnlessInstalled) {
		ui.Muted(fmt.Sprintf("%s (%s is already installed)", label, step.UnlessInstalled))
		return nil
	}

	switch {
	case len(step.Run) > 0:
		args := expandAll(step.Run)
		return r.interactive(label, func() error {
			return system.Run(r.Dir, args[0], args[1:]...)
		})

	case step.Shell != "":
		return r.interactive(label, func() error {
			return system.Shell(r.Dir, step.Shell)
		})

	case step.Registry != nil:
		return r.quiet(label, "reg", step.Registry.args()...)

	case step.Feature != "":
		return r.interactive(label, func() error {
			return system.Run(r.Dir, "dism.exe", "/online", "/enable-feature", "/featurename:"+step.Feature, "/all", "/norestart")
		})

	case len(step.VSCodeExtensions) > 0:
		return r.installVSCodeExtensions(step.VSCodeExtensions)

	default:
		return errors.New("the step does not have an action")
	}
}

// interactive runs an action that can show output or ask for input, such as a password.
func (r *Runner) interactive(label string, action func() error) error {
	ui.Step(label)
	if err := action(); err != nil {
		return err
	}
	ui.Success(label)
	return nil
}

// quiet runs a command and shows its output only if it fails.
func (r *Runner) quiet(label string, name string, args ...string) error {
	out, err := system.Output(r.Dir, name, args...)
	if err != nil {
		ui.Output(out)
		return err
	}
	ui.Success(label)
	return nil
}

func (r *Runner) installVSCodeExtensions(extensions []string) error {
	command := []string{"code"}
	if !system.IsInstalled("code") {
		if !system.IsInstalled("flatpak") || exec.Command("flatpak", "info", "com.visualstudio.code").Run() != nil {
			ui.Warning("VS Code is not installed. The extensions are skipped.")
			return nil
		}
		command = []string{"flatpak", "run", "com.visualstudio.code"}
	}

	for _, extension := range extensions {
		args := append(append([]string{}, command[1:]...), "--install-extension", extension)
		err := r.interactive("Install "+extension, func() error {
			return system.Run(r.Dir, command[0], args...)
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func expandAll(values []string) []string {
	expanded := make([]string, len(values))
	for i, value := range values {
		expanded[i] = os.ExpandEnv(value)
	}
	return expanded
}
