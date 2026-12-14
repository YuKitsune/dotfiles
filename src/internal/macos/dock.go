// Package macos changes macOS settings that are not simple defaults, such as the Dock items and the Finder favourites.
package macos

import (
	"bytes"
	"encoding/xml"
	"net/url"
	"os/exec"
	"strings"
)

// SetDock replaces all of the Dock items. Applications go in the applications part of the Dock,
// and folders go in the part next to the Trash. The Dock shows the change only after it restarts.
func SetDock(apps []string, folders []string) error {
	appTiles := make([]string, len(apps))
	for i, app := range apps {
		appTiles[i] = dockTile(app, "file-tile")
	}

	folderTiles := make([]string, len(folders))
	for i, folder := range folders {
		folderTiles[i] = dockTile(folder, "directory-tile")
	}

	if err := writeArray("com.apple.dock", "persistent-apps", appTiles); err != nil {
		return err
	}
	return writeArray("com.apple.dock", "persistent-others", folderTiles)
}

// IsApp returns true if the path is an application bundle.
func IsApp(path string) bool {
	return strings.HasSuffix(strings.TrimSuffix(path, "/"), ".app")
}

// dockTile returns the property list XML for one Dock item.
// _CFURLStringType 15 means that _CFURLString is a file URL.
func dockTile(path string, tileType string) string {
	fileURL := url.URL{Scheme: "file", Path: strings.TrimSuffix(path, "/") + "/"}

	return "<dict>" +
		"<key>tile-data</key><dict>" +
		"<key>file-data</key><dict>" +
		"<key>_CFURLString</key><string>" + escape(fileURL.String()) + "</string>" +
		"<key>_CFURLStringType</key><integer>15</integer>" +
		"</dict>" +
		"</dict>" +
		"<key>tile-type</key><string>" + tileType + "</string>" +
		"</dict>"
}

// writeArray replaces an array default. "defaults write" reads each item as property list XML.
func writeArray(domain string, key string, items []string) error {
	args := append([]string{"write", domain, key, "-array"}, items...)
	out, err := exec.Command("defaults", args...).CombinedOutput()
	if err != nil {
		return &commandError{output: string(out), err: err}
	}
	return nil
}

func escape(text string) string {
	var buffer bytes.Buffer
	xml.EscapeText(&buffer, []byte(text))
	return buffer.String()
}

type commandError struct {
	output string
	err    error
}

func (e *commandError) Error() string {
	output := strings.TrimSpace(e.output)
	if output == "" {
		return e.err.Error()
	}
	return e.err.Error() + ": " + output
}
