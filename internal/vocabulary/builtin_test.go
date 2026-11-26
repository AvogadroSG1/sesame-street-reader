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
	wantImmutable := []string{
		"abstraction", "availability", "idempotency", "latency", "throughput",
		"backpressure", "retention", "concurrency", "consistency", "durability",
		"encryption", "authentication", "authorization", "replication",
		"serialization", "virtualization", "orchestration", "observability",
		"telemetry", "redundancy", "partition tolerance", "SLA", "SLO", "SLI",
	}
	if !reflect.DeepEqual(got.Immutable, wantImmutable) {
		t.Fatalf("Immutable = %q, want %q", got.Immutable, wantImmutable)
	}
	wantIdentifiers := []string{"gRPC", "OAuth2", "HTTP/2", "Node.js", "C++", "C#", ".NET"}
	if !reflect.DeepEqual(got.Identifiers, wantIdentifiers) {
		t.Fatalf("Identifiers = %q, want %q", got.Identifiers, wantIdentifiers)
	}
}

func TestBuiltinLayerHoldsNoCanonicalEntries(t *testing.T) {
	t.Parallel()
	v, err := Load(BuiltinLayer())
	if err != nil {
		t.Fatalf("Load(BuiltinLayer()) error = %v", err)
	}
	if n := len(v.Sets()[0].Canonical); n != 0 {
		t.Fatalf("built-in set has %d canonical entries, want none", n)
	}
	if n := len(v.Canonicals()); n != 0 {
		t.Fatalf("Canonicals() has %d spellings, want none", n)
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
