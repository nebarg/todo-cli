package xdg

import (
	"path/filepath"
	"testing"
)

func TestConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	if got, want := ConfigHome("/home/me"), filepath.Join("/home/me", ".config"); got != want {
		t.Errorf("without XDG_CONFIG_HOME, ConfigHome = %q, want %q", got, want)
	}
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if got := ConfigHome("/home/me"); got != "/xdg" {
		t.Errorf("with XDG_CONFIG_HOME, ConfigHome = %q, want /xdg", got)
	}
}
