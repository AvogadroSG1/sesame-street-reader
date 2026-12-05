package vocabulary

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuiltinLayerLoadsTheStarterEngineeringSet(t *testing.T) {
	t.Parallel()
	v, err := Load(BuiltinLayer())
	if err != nil {
		t.Fatalf("Load(BuiltinLayer()) error = %v", err)
	}
	sets := v.Sets()
	if len(sets) != 1 {
		t.Fatalf("Sets() has %d sets, want 1", len(sets))
	}
	got := sets[0]
	if got.Name != "engineering" || got.Source != SourceBuiltin || got.Mode != ModeAppend {
		t.Fatalf("Set = %+v, want an append set named engineering from built-in", got)
	}
	if got.Path != "built-in/engineering.toml" {
		t.Fatalf("Set.Path = %q, want built-in/engineering.toml", got.Path)
	}
}

func TestBuiltinLayerIsExtendedByAUserSetOfTheSameName(t *testing.T) {
	t.Parallel()
	user := DirLayer(SourceUser, writeAll(t, t.TempDir(), map[string]string{
		"engineering.toml": `identifiers = ["Order Service"]`,
	}))
	v, err := Load(BuiltinLayer(), user)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := setNames(v), []string{"engineering:built-in", "engineering:user"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sets = %v, want %v", got, want)
	}
}

func TestBuiltinLayerIsReplacedByAnOverrideSet(t *testing.T) {
	t.Parallel()
	user := DirLayer(SourceUser, writeAll(t, t.TempDir(), map[string]string{
		"engineering.toml": "mode = \"override\"\nidentifiers = [\"Order Service\"]\n",
	}))
	v, err := Load(BuiltinLayer(), user)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := setNames(v), []string{"engineering:user"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sets = %v, want %v", got, want)
	}
}

// windowsJoin stands in for filepath.Join on Windows, so the separator choice
// is checked on every OS.
func windowsJoin(elem ...string) string {
	return strings.Join(elem, `\`)
}

func TestJoinDisplayUsesAForwardSlashForTheBuiltinLayer(t *testing.T) {
	t.Parallel()
	got := joinDisplay(BuiltinLayer(), "engineering.toml", windowsJoin)
	if got != "built-in/engineering.toml" {
		t.Fatalf("joinDisplay(built-in) = %q, want built-in/engineering.toml", got)
	}
	if strings.Contains(got, `\`) {
		t.Fatalf("joinDisplay(built-in) = %q, want no backslash", got)
	}
}

func TestJoinDisplayUsesTheNativeJoinForALayerOnDisk(t *testing.T) {
	t.Parallel()
	for _, source := range []Source{SourceUser, SourceRepo} {
		layer := Layer{Source: source, Display: `C:\Users\me\vocabulary`}
		got := joinDisplay(layer, "engineering.toml", windowsJoin)
		if want := `C:\Users\me\vocabulary\engineering.toml`; got != want {
			t.Fatalf("joinDisplay(%s) = %q, want %q", source, got, want)
		}
	}
}

func TestDisplayPathJoinsALayerOnDiskWithFilepathJoin(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("home", "me", "vocabulary")
	got := displayPath(DirLayer(SourceUser, dir), "engineering.toml")
	if want := filepath.Join(dir, "engineering.toml"); got != want {
		t.Fatalf("displayPath(user) = %q, want %q", got, want)
	}
	if got := displayPath(BuiltinLayer(), "engineering.toml"); got != "built-in/engineering.toml" {
		t.Fatalf("displayPath(built-in) = %q, want built-in/engineering.toml", got)
	}
}
