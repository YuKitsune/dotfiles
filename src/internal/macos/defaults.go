package macos

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
)

// domainExists returns true if the domain has defaults.
// "defaults read" fails if the app has not written its defaults yet.
func domainExists(domain string) bool {
	return exec.Command("defaults", "read", domain).Run() == nil
}

// writeDefault writes one default with "defaults write".
func writeDefault(d Default) error {
	args, err := defaultsArgs(d)
	if err != nil {
		return err
	}

	out, err := exec.Command("defaults", args...).CombinedOutput()
	if err != nil {
		return &commandError{output: string(out), err: err}
	}
	return nil
}

// defaultsArgs returns the arguments for "defaults write".
func defaultsArgs(d Default) ([]string, error) {
	args := []string{"write", d.Domain, d.Key}

	if d.Plist != "" {
		return append(args, d.Plist), nil
	}

	if dict, ok := d.Value.(map[string]any); ok {
		args = append(args, "-dict-add")

		keys := make([]string, 0, len(dict))
		for key := range dict {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			value, err := defaultsValue(dict[key])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			args = append(args, key)
			args = append(args, value...)
		}
		return args, nil
	}

	value, err := defaultsValue(d.Value)
	if err != nil {
		return nil, err
	}
	return append(args, value...), nil
}

// defaultsValue returns the type flag and the value for one scalar value.
func defaultsValue(value any) ([]string, error) {
	switch v := value.(type) {
	case bool:
		return []string{"-bool", strconv.FormatBool(v)}, nil
	case int:
		return []string{"-int", strconv.Itoa(v)}, nil
	case float64:
		return []string{"-float", strconv.FormatFloat(v, 'f', -1, 64)}, nil
	case string:
		return []string{"-string", os.ExpandEnv(v)}, nil
	default:
		return nil, fmt.Errorf("the value type %T is not supported", value)
	}
}
