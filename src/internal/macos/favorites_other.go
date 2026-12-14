//go:build !darwin

package macos

import "errors"

// AddFavorite is only available on macOS.
func AddFavorite(name string, path string) error {
	return errors.New("Finder favourites are only available on macOS")
}
