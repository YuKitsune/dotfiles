package macos

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Names of the apps that have their own section.
const (
	FinderApp = "Finder"
	DockApp   = "Dock"
)

// Config is the content of darwin/configure.yaml.
type Config struct {
	Finder *FinderConfig `yaml:"finder"`
	Dock   *DockConfig   `yaml:"dock"`
	Apps   []AppConfig   `yaml:"apps"`
}

// AppConfig is all of the settings of one app.
type AppConfig struct {
	// App is the name of the application, for example "Safari". The CLI uses it to restart and open the app.
	App string `yaml:"app"`

	Settings `yaml:",inline"`
}

// FinderConfig is the settings of Finder.
type FinderConfig struct {
	Settings `yaml:",inline"`

	// Favorites are the folders to add to the end of the Finder sidebar favourites, in sequence.
	Favorites []Favorite `yaml:"favorites"`
}

// DockConfig is the settings of the Dock.
type DockConfig struct {
	Settings `yaml:",inline"`

	// Items replaces all of the Dock items, in sequence.
	Items []DockItem `yaml:"items"`
}

// Settings are the settings that all apps can have.
type Settings struct {
	// Domain is the defaults domain that the app creates when it starts for the first time.
	// If it is set, and the domain does not exist, the CLI skips the app.
	Domain string `yaml:"domain"`

	// Restart quits the app after its settings change, and opens it again. Only if the app is running.
	Restart bool `yaml:"restart"`

	// RequiresFullDiskAccess makes sure that the terminal has Full Disk Access before the settings are applied.
	RequiresFullDiskAccess bool `yaml:"requiresFullDiskAccess"`

	Defaults []Default `yaml:"defaults"`

	// Commands run after the defaults are written. The CLI expands environment variables, such as $HOME, in each argument.
	Commands [][]string `yaml:"commands"`
}

// Default is one key and value in a defaults domain.
type Default struct {
	Domain string
	Key    string

	// Value is the value to write. The YAML type of the value sets the defaults type:
	// a boolean is -bool, an integer is -int, a decimal number is -float, and a string is -string.
	// A map is -dict-add, which adds its keys to the dictionary and keeps the other keys.
	Value any

	// Plist is a value in the property list format. In YAML, it is a string with the !plist tag.
	Plist string
}

// UnmarshalYAML reads a default from a map with a domain, a key, and a value.
func (d *Default) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: a default must be a map with a domain, a key, and a value", node.Line)
	}

	for i := 0; i < len(node.Content); i += 2 {
		keyNode := node.Content[i]
		valueNode := node.Content[i+1]

		switch keyNode.Value {
		case "domain":
			d.Domain = valueNode.Value
		case "key":
			d.Key = valueNode.Value
		case "value":
			if valueNode.Tag == "!plist" {
				d.Plist = valueNode.Value
			} else if err := valueNode.Decode(&d.Value); err != nil {
				return fmt.Errorf("line %d: %w", valueNode.Line, err)
			}
		default:
			return fmt.Errorf("line %d: field %s not found in type macos.Default", keyNode.Line, keyNode.Value)
		}
	}

	return nil
}

// DockItem is one application or folder in the Dock.
// In YAML, it is a path, or a map with a path and a profile.
type DockItem struct {
	Path string `yaml:"path"`

	// Profile adds the item only for this profile ("personal" or "work").
	Profile string `yaml:"profile"`
}

// UnmarshalYAML reads a dock item from a path, or from a map.
func (d *DockItem) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		d.Path = node.Value
		return nil
	}

	// dockItem has the same fields, but not this method. This prevents an infinite loop.
	type dockItem DockItem
	return node.Decode((*dockItem)(d))
}

// Favorite is one folder in the Finder sidebar favourites.
type Favorite struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
}

// Load reads and validates darwin/configure.yaml.
func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var config Config
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}

	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("%s is not valid: %w", path, err)
	}

	return &config, nil
}

func (c *Config) validate() error {
	seen := map[string]bool{}

	if c.Finder != nil {
		if err := c.Finder.Settings.validate(FinderApp); err != nil {
			return err
		}
		seen[strings.ToLower(FinderApp)] = true
	}

	if c.Dock != nil {
		if err := c.Dock.Settings.validate(DockApp); err != nil {
			return err
		}
		seen[strings.ToLower(DockApp)] = true
	}

	for i, app := range c.Apps {
		if app.App == "" {
			return fmt.Errorf("app %d does not have a name", i+1)
		}

		key := strings.ToLower(app.App)
		if seen[key] {
			return fmt.Errorf("%s is in the file more than one time", app.App)
		}
		seen[key] = true

		if err := app.Settings.validate(app.App); err != nil {
			return err
		}
	}

	return nil
}

func (s Settings) validate(app string) error {
	for i, d := range s.Defaults {
		if d.Domain == "" || d.Key == "" {
			return fmt.Errorf("%s: default %d must have a domain and a key", app, i+1)
		}
		if d.Value == nil && d.Plist == "" {
			return fmt.Errorf("%s: %s %s does not have a value", app, d.Domain, d.Key)
		}
	}

	for _, command := range s.Commands {
		if len(command) == 0 {
			return errors.New(app + ": a command is empty")
		}
	}

	return nil
}
