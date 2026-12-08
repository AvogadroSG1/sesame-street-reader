//go:build windows

package vocabulary

import (
	"path/filepath"
	"testing"
)

// On Windows, os.UserConfigDir is %APPDATA%, and it never reads XDG_CONFIG_HOME.

func TestUserDirUsesAppDataOnWindows(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	want := filepath.Join(appData, "sesame-street-reader", "vocabulary")
	for _, xdg := range []string{"", `relative\config`, "relative/config"} {
		t.Run("xdg="+xdg, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", xdg)
			dir, err := UserDir()
			if err != nil {
				t.Fatalf("UserDir() error = %v", err)
			}
			if dir != want {
				t.Fatalf("UserDir() = %s, want %s under %%APPDATA%%", dir, want)
			}
		})
	}
}

func TestUserDirPrefersAbsoluteXDGConfigHomeOverAppDataOnWindows(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	dir, err := UserDir()
	if err != nil {
		t.Fatalf("UserDir() error = %v", err)
	}
	if want := filepath.Join(config, "sesame-street-reader", "vocabulary"); dir != want {
		t.Fatalf("UserDir() = %s, want %s: an absolute XDG_CONFIG_HOME wins", dir, want)
	}
}

func TestUserDirFailsWithoutAppDataOnWindows(t *testing.T) {
	t.Setenv("APPDATA", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	if dir, err := UserDir(); err == nil {
		t.Fatalf("UserDir() = %s, want an error when %%APPDATA%% and XDG_CONFIG_HOME are unset", dir)
	}
}

func TestUserLayerLoadsSetsFromAppDataOnWindows(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("XDG_CONFIG_HOME", "")
	dir := filepath.Join(appData, "sesame-street-reader", "vocabulary")
	path := writeFile(t, dir, "team.toml", "immutable = [\"idempotency\"]\n")

	layer, err := UserLayer()
	if err != nil {
		t.Fatalf("UserLayer() error = %v", err)
	}
	if layer.Source != SourceUser || layer.Display != dir {
		t.Fatalf("UserLayer() = %+v, want user layer at %s", layer, dir)
	}
	v, err := Load(layer)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	sets := v.Sets()
	if len(sets) != 1 || sets[0].Name != "team" || sets[0].Path != path || sets[0].Source != SourceUser {
		t.Fatalf("Sets() = %+v, want the user set team at %s", sets, path)
	}
}
