// Package plan reads the platform YAML files (for example, linux/packages.yaml) and runs them.
package plan

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Plan is the content of one platform YAML file.
type Plan struct {
	// Groups are the sets of steps that the user can select.
	Groups []Group `yaml:"groups"`

	// Dump steps write the state of this machine back to the repository.
	Dump []Step `yaml:"dump"`
}

// Group is a named set of steps, such as the packages from one package manager.
type Group struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`

	Steps []Step `yaml:"steps"`
}

// Step is one action. Each step must set exactly one action field.
type Step struct {
	// Name is the text that the CLI shows for the step. If it is empty, the CLI makes a name from the action.
	Name string `yaml:"name"`

	// Profile makes the step run only for this profile ("personal" or "work").
	Profile string `yaml:"profile"`

	// UnlessInstalled skips the step if this command is on the PATH.
	UnlessInstalled string `yaml:"unlessInstalled"`

	// Run runs a command with arguments. The CLI expands environment variables, such as $HOME, in each argument.
	Run []string `yaml:"run"`

	// Shell runs a script in sh (macOS and Linux) or PowerShell (Windows).
	Shell string `yaml:"shell"`

	// Registry writes a Windows registry value.
	Registry *Registry `yaml:"registry"`

	// Feature enables a Windows optional feature.
	Feature string `yaml:"feature"`

	// VSCodeExtensions installs Visual Studio Code extensions.
	VSCodeExtensions []string `yaml:"vscodeExtensions"`
}

// Registry is a value to write with "reg add".
type Registry struct {
	Key   string `yaml:"key"`
	Name  string `yaml:"name"`
	Type  string `yaml:"type"`
	Value string `yaml:"value"`
}

// Load reads and validates a plan file.
func Load(path string) (*Plan, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var plan Plan
	if err := decoder.Decode(&plan); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}

	if err := plan.validate(); err != nil {
		return nil, fmt.Errorf("%s is not valid: %w", path, err)
	}

	return &plan, nil
}

// Select returns the groups with these names, in the order of the plan.
func (p *Plan) Select(names []string) ([]Group, error) {
	wanted := map[string]bool{}
	for _, name := range names {
		wanted[name] = true
	}

	var groups []Group
	for _, group := range p.Groups {
		if wanted[group.Name] {
			groups = append(groups, group)
			delete(wanted, group.Name)
		}
	}

	if len(wanted) > 0 {
		var unknown []string
		for name := range wanted {
			unknown = append(unknown, name)
		}
		return nil, fmt.Errorf("unknown groups: %s", strings.Join(unknown, ", "))
	}

	return groups, nil
}

func (p *Plan) validate() error {
	names := map[string]bool{}
	for _, group := range p.Groups {
		if group.Name == "" {
			return errors.New("a group does not have a name")
		}
		if names[group.Name] {
			return fmt.Errorf("there is more than one group with the name %q", group.Name)
		}
		names[group.Name] = true

		if err := validateSteps(group.Steps); err != nil {
			return fmt.Errorf("group %q: %w", group.Name, err)
		}
	}

	if err := validateSteps(p.Dump); err != nil {
		return fmt.Errorf("dump: %w", err)
	}

	return nil
}

func validateSteps(steps []Step) error {
	for i, step := range steps {
		if err := step.validate(); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, step.label(), err)
		}
	}
	return nil
}

func (s Step) validate() error {
	actions := []bool{
		len(s.Run) > 0,
		s.Shell != "",
		s.Registry != nil,
		s.Feature != "",
		len(s.VSCodeExtensions) > 0,
	}

	count := 0
	for _, set := range actions {
		if set {
			count++
		}
	}
	if count != 1 {
		return fmt.Errorf("the step must have exactly one action, not %d", count)
	}

	return nil
}

// label returns the text that the CLI shows for the step.
func (s Step) label() string {
	if s.Name != "" {
		return s.Name
	}

	switch {
	case len(s.Run) > 0:
		return strings.Join(s.Run, " ")
	case s.Shell != "":
		firstLine, _, _ := strings.Cut(strings.TrimSpace(s.Shell), "\n")
		return firstLine
	case s.Registry != nil:
		return s.Registry.Key + `\` + s.Registry.Name
	case s.Feature != "":
		return "Enable the Windows feature " + s.Feature
	case len(s.VSCodeExtensions) > 0:
		return "Install VS Code extensions"
	default:
		return "unknown step"
	}
}
