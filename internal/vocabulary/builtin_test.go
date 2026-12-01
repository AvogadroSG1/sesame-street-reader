package vocabulary

import (
	"reflect"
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
