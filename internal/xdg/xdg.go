// Package xdg finds the user's configuration directory as the XDG Base
// Directory spec places it, which Git and todo both read from.
package xdg

import (
	"os"
	"path/filepath"
)

// ConfigHome is $XDG_CONFIG_HOME, or ~/.config in home without it.
func ConfigHome(home string) string {
	if config := os.Getenv("XDG_CONFIG_HOME"); config != "" {
		return config
	}
	return filepath.Join(home, ".config")
}
