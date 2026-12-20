package mcpserver

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/settings"
)

// The Target Values builder is shared: update_target_values returns the same
// result after an edit and checks its size before it writes. These tests pin
// its inclusive boundaries on synthetic payloads, so they hold on every OS
// whatever length of path the file system allows. The limits are typed from
// decision 18.
const (
	builderTextLimit   = 20480
	builderResultLimit = 65536
)

func builderShape(modern bool, meta mcp.Meta) shape {
	return shape{modern: modern, impl: &mcp.Implementation{Name: "sesame-street-reader", Version: "test"}, extra: meta}
}

func targetsWithPath(pad int) preferences.PreferencesPayload {
	long := strings.Repeat("p", pad)
	return preferences.PreferencesPayload{
		Files:   []preferences.File{{Source: "project", Path: long}},
		Targets: map[string]any{"mean_sentence_length": preferences.Target{Value: 11.0, Source: "project", Path: "x"}},
	}
}

func TestTargetValuesResultTextBoundary(t *testing.T) {
	for _, modern := range []bool{true, false} {
		sh := builderShape(modern, nil)
		res, _, err := sh.targetValuesResult(targetsWithPath(0), nil)
		if err != nil {
			t.Fatal(err)
		}
		_, base := sh.sizes(res)
		for _, tc := range []struct {
			total int
			fits  bool
		}{{builderTextLimit - 1, true}, {builderTextLimit, true}, {builderTextLimit + 1, false}} {
			res, fits, err := sh.targetValuesResult(targetsWithPath(tc.total-base), nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, text := sh.sizes(res); text != tc.total {
				t.Fatalf("modern=%v: text bytes = %d, want %d", modern, text, tc.total)
			}
			if fits != tc.fits {
				t.Errorf("modern=%v: %d text bytes: fits = %v, want %v", modern, tc.total, fits, tc.fits)
			}
		}
	}
}

func TestTargetValuesResultResultBoundary(t *testing.T) {
	for _, modern := range []bool{true, false} {
		build := func(pad int) (*mcp.CallToolResult, bool, shape) {
			sh := builderShape(modern, mcp.Meta{"padding": strings.Repeat("m", pad)})
			res, fits, err := sh.targetValuesResult(targetsWithPath(10), nil)
			if err != nil {
				t.Fatal(err)
			}
			return res, fits, sh
		}
		res, _, sh := build(0)
		base, _ := sh.sizes(res)
		for _, tc := range []struct {
			total int
			fits  bool
		}{{builderResultLimit - 1, true}, {builderResultLimit, true}, {builderResultLimit + 1, false}} {
			res, fits, sh := build(tc.total - base)
			if got, _ := sh.sizes(res); got != tc.total {
				t.Fatalf("modern=%v: result bytes = %d, want %d", modern, got, tc.total)
			}
			if fits != tc.fits {
				t.Errorf("modern=%v: %d result bytes: fits = %v, want %v", modern, tc.total, fits, tc.fits)
			}
		}
	}
}

func TestVocabularySetsResultTextBoundary(t *testing.T) {
	sets := func(pad int) []settings.VocabularySet {
		return []settings.VocabularySet{{Name: "team", Source: "repo", Mode: "extend", Path: strings.Repeat("p", pad)}}
	}
	sh := builderShape(true, nil)
	res, _, err := sh.vocabularySetsResult(sets(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, base := sh.sizes(res)
	for _, tc := range []struct {
		total int
		fits  bool
	}{{builderTextLimit - 1, true}, {builderTextLimit, true}, {builderTextLimit + 1, false}} {
		res, fits, err := sh.vocabularySetsResult(sets(tc.total-base), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, text := sh.sizes(res); text != tc.total || fits != tc.fits {
			t.Errorf("%d text bytes (got %d): fits = %v, want %v", tc.total, text, fits, tc.fits)
		}
	}
}

// An empty result lists nothing and still encodes arrays and objects, as the CLI
// prints them.
func TestEmptyListsEncodeAsEmptyCollections(t *testing.T) {
	sh := builderShape(false, nil)
	res, _, err := sh.targetValuesResult(preferences.PreferencesPayload{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Content[0].(*mcp.TextContent).Text; got != `{"files":[],"targets":{}}` {
		t.Errorf("empty Target Values = %s", got)
	}
	res, _, err = sh.vocabularySetsResult(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Content[0].(*mcp.TextContent).Text; got != `{"sets":[]}` {
		t.Errorf("empty Vocabulary Sets = %s", got)
	}
}
