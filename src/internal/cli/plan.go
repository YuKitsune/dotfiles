package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/yukitsune/dotfiles/internal/plan"
	"github.com/yukitsune/dotfiles/internal/ui"
)

const (
	packagesFile  = "packages.yaml"
	configureFile = "configure.yaml"
)

// loadPlan reads a plan file from the directory of the current platform.
// It returns nil if the platform does not have the file.
func loadPlan(env *environment, fileName string) (*plan.Plan, error) {
	path := filepath.Join(env.dir, runtime.GOOS, fileName)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		ui.Muted(fmt.Sprintf("There is no %s for %s", fileName, runtime.GOOS))
		return nil, nil
	}
	return plan.Load(path)
}

// runPlan runs the selected groups of a plan file.
// If names is empty and all is false, the user selects the groups.
func runPlan(env *environment, fileName string, title string, names []string, all bool) error {
	p, err := loadPlan(env, fileName)
	if err != nil || p == nil {
		return err
	}

	groups, err := selectGroups(p, title, names, all)
	if err != nil {
		return err
	}

	runner := &plan.Runner{Dir: env.dir, Profile: env.profile}
	results := make([]result, 0, len(groups))
	for _, group := range groups {
		r := runner.RunGroup(group)
		results = append(results, result{name: r.Group, status: string(r.Status)})
	}

	return showResults("Group", results)
}

func selectGroups(p *plan.Plan, title string, names []string, all bool) ([]plan.Group, error) {
	if len(names) > 0 {
		return p.Select(names)
	}

	if all || len(p.Groups) <= 1 {
		return p.Groups, nil
	}

	options := make([]ui.Option, len(p.Groups))
	for i, group := range p.Groups {
		label := group.Name
		if group.Description != "" {
			label += " - " + group.Description
		}
		options[i] = ui.Option{Label: label, Value: group.Name}
	}

	selected, err := ui.MultiSelect(title, options)
	if err != nil {
		return nil, err
	}
	return p.Select(selected)
}

// result is the result of one group or app.
type result struct {
	name string

	// status is "succeeded", "failed", or "skipped".
	status string
}

// showResults shows a summary table, and returns an error if a result failed.
func showResults(title string, results []result) error {
	if len(results) == 0 {
		return nil
	}

	failed := 0
	rows := make([][]string, len(results))
	for i, r := range results {
		rows[i] = []string{r.name, statusText(r.status)}
		if r.status == "failed" {
			failed++
		}
	}

	ui.Summary([]string{title, "Result"}, rows)

	if failed > 0 {
		return fmt.Errorf("%d of %d failed", failed, len(results))
	}
	return nil
}

func statusText(status string) string {
	switch status {
	case "succeeded":
		return "✓ succeeded"
	case "failed":
		return "✗ failed"
	default:
		return "· skipped"
	}
}
