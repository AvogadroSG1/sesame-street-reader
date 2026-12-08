//go:build windows

package preferences_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// On Windows, os.UserConfigDir is %APPDATA%, and it never reads XDG_CONFIG_HOME.

func TestUserPreferencesResolveUnderAppDataOnWindows(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	appData := filepath.Join(home, "AppData", "Roaming")
	t.Setenv("APPDATA", appData)
	for _, xdg := range []string{"", `relative\config`, "relative/config"} {
		t.Run("xdg="+xdg, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", xdg)
			if got, err := preferences.ConfigDir(); err != nil || got != appData {
				t.Fatalf("ConfigDir = %q, %v, want %%APPDATA%% %q", got, err, appData)
			}
			if got, err := preferences.UserFile(); err != nil || got != userPath(appData) {
				t.Fatalf("UserFile = %q, %v, want %q", got, err, userPath(appData))
			}
		})
	}
}

func TestAbsoluteXDGConfigHomeWinsOverAppDataOnWindows(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	config := filepath.Join(home, "xdg-config")
	t.Setenv("XDG_CONFIG_HOME", config)
	if got, err := preferences.ConfigDir(); err != nil || got != config {
		t.Fatalf("ConfigDir = %q, %v, want absolute XDG_CONFIG_HOME %q", got, err, config)
	}
	if got, err := preferences.UserFile(); err != nil || got != userPath(config) {
		t.Fatalf("UserFile = %q, %v, want %q", got, err, userPath(config))
	}
}

func TestLoadForPathReadsUserPreferencesFromAppDataOnWindows(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	appData := filepath.Join(home, "AppData", "Roaming")
	t.Setenv("APPDATA", appData)
	t.Setenv("XDG_CONFIG_HOME", "")
	user := writeFile(t, userPath(appData), "targets.mtld = 80\n")
	repo := filepath.Join(home, "work", "repo")
	writeFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
	project := writeFile(t, projectPath(repo), "targets.max_sentence_length = 28\n")
	doc := writeFile(t, filepath.Join(repo, "doc.md"), "Text.\n")

	got, err := preferences.LoadForPath(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []preferences.File{{Source: "user", Path: user}, {Source: "project", Path: project}}
	if !reflect.DeepEqual(got.Files, want) {
		t.Fatalf("files = %#v, want %#v", got.Files, want)
	}
	requireTarget(t, got, "mtld", float64(80), "user", user)
	requireTarget(t, got, "max_sentence_length", int64(28), "project", project)
}
