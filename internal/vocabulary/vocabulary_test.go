package vocabulary

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// writeFile writes content to dir/name, creating dir first, and returns the path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// setNames lists the Sets as "name:source", in order.
func setNames(v *Vocabulary) []string {
	var names []string
	for _, set := range v.Sets() {
		names = append(names, set.Name+":"+string(set.Source))
	}
	return names
}

func TestLoadParsesEverySetKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := writeFile(t, dir, "org.toml", `
mode = "override"
immutable = ["idempotency", "net dollar retention"]
identifiers = ["Order Service", "prod-west"]
entity_ignore = ["the Platform"]

[canonical]
failover = ["fail over", "fail-over"]
cache = ["store"]

[entities]
"Knowledge Layer" = ["KL", "knowledge layer"]
"Slack" = []
`)
	v, err := Load(DirLayer(SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	sets := v.Sets()
	if len(sets) != 1 {
		t.Fatalf("Sets() has %d sets, want 1", len(sets))
	}
	got := sets[0]
	want := Set{
		Name:         "org",
		Source:       SourceUser,
		Path:         path,
		Mode:         ModeOverride,
		Immutable:    []string{"idempotency", "net dollar retention"},
		Identifiers:  []string{"Order Service", "prod-west"},
		EntityIgnore: []string{"the Platform"},
		Canonical: []Canonical{
			{Term: "cache", Variants: []string{"store"}},
			{Term: "failover", Variants: []string{"fail over", "fail-over"}},
		},
		Entities: []Entity{
			{Name: "Knowledge Layer", Aliases: []string{"KL", "knowledge layer"}},
			{Name: "Slack", Aliases: []string{}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Set = %+v, want %+v", got, want)
	}
}

func TestLoadEmptyFileIsEmptyAppendSet(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir, "empty.toml", "")
	v, err := Load(DirLayer(SourceRepo, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	sets := v.Sets()
	if len(sets) != 1 || sets[0].Name != "empty" || sets[0].Mode != ModeAppend {
		t.Fatalf("Sets() = %+v, want one append set named empty", sets)
	}
	if len(v.Identifiers())+len(v.Canonicals())+len(v.Immutables())+len(v.Entities())+len(v.EntityIgnores()) != 0 {
		t.Fatalf("empty set has spellings")
	}
}

func TestLoadRejectsMalformedSetsNamingTheFile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		content string
		want    string // substring of the error, besides the file name
	}{
		{name: "unknown key", content: `colour = ["red"]`, want: `unknown top-level key "colour"`},
		{name: "dotted case-duplicate entities", content: "entities.Slack = [\"Team Chat\"]\nENTITIES.Slack = [\"Messaging\"]", want: `duplicate top-level key "ENTITIES"`},
		{name: "Unicode case-folded key", content: `"entitieſ" = "Slack"`, want: `unknown top-level key "entitieſ"`},
		{name: "list given as string", content: `immutable = "backlog"`, want: `last key "immutable"`},
		{name: "mode not a string", content: `mode = 1`, want: `last key "mode"`},
		{name: "unknown mode", content: `mode = "replace"`, want: `mode "replace"`},
		{name: "blank immutable term", content: `immutable = ["  "]`, want: "empty term"},
		{name: "blank identifier", content: `identifiers = [""]`, want: "empty term"},
		{name: "blank canonical term", content: "[canonical]\n\"\" = [\"x\"]\n", want: "empty term"},
		{name: "blank variant", content: "[canonical]\nqueue = [\" \"]\n", want: "empty term"},
		{name: "blank entity ignore", content: `entity_ignore = ["  "]`, want: "entity_ignore holds an empty term"},
		{name: "blank entity name", content: "[entities]\n\" \" = []\n", want: "entities holds an empty term"},
		{name: "blank entity alias", content: "[entities]\nSlack = [\"\"]\n", want: "entities holds an empty term"},
		{name: "canonical variants not a list", content: "[canonical]\nqueue = \"buffer\"\n", want: `last key "canonical.queue"`},
		{name: "entities is not a table", content: `entities = "Slack"`, want: "entities must be a table"},
		{name: "case-duplicate entity_ignore", content: "entity_ignore = [\"Slack\"]\nENTITY_IGNORE = []", want: `duplicate top-level key "ENTITY_IGNORE"`},
		{name: "malformed toml", content: `immutable = [`, want: "expected value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := writeFile(t, dir, "team.toml", tt.content)
			_, err := Load(DirLayer(SourceRepo, dir))
			if err == nil {
				t.Fatalf("Load() error = nil, want an error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error %q does not name %s", err, path)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadSkipsNonSetEntriesAndMissingDirectories(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir, "notes.txt", `not a set = [`)
	writeFile(t, dir, "real.toml", `identifiers = ["Order Service"]`)
	if err := os.MkdirAll(filepath.Join(dir, "folder.toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	v, err := Load(
		DirLayer(SourceUser, filepath.Join(dir, "missing")),
		DirLayer(SourceUser, dir),
		Layer{},
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := setNames(v), []string{"real:user"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sets = %v, want %v", got, want)
	}
}

func TestLoadLayering(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		user map[string]string // file name -> content, in the user layer
		repo map[string]string // file name -> content, in the repo layer
		want []string          // "name:source", in layer order
	}{
		{
			name: "different names all load",
			user: map[string]string{"org.toml": ``, "engineering.toml": ``},
			repo: map[string]string{"team.toml": ``},
			want: []string{"engineering:user", "org:user", "team:repo"},
		},
		{
			name: "append keeps both sets of one name",
			user: map[string]string{"org.toml": `identifiers = ["Order Service"]`},
			repo: map[string]string{"org.toml": `identifiers = ["Billing Hub"]`},
			want: []string{"org:user", "org:repo"},
		},
		{
			name: "override drops the lower set of that name only",
			user: map[string]string{"org.toml": ``, "engineering.toml": ``},
			repo: map[string]string{"org.toml": `mode = "override"`},
			want: []string{"engineering:user", "org:repo"},
		},
		{
			name: "override with nothing below keeps itself",
			repo: map[string]string{"org.toml": `mode = "override"`},
			want: []string{"org:repo"},
		},
		{
			name: "override does not drop a set of another name",
			user: map[string]string{"org.toml": ``},
			repo: map[string]string{"org.toml": `mode = "override"`, "team.toml": `mode = "override"`},
			want: []string{"org:repo", "team:repo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			var layers []Layer
			if tt.user != nil {
				layers = append(layers, DirLayer(SourceUser, writeAll(t, filepath.Join(root, "user"), tt.user)))
			}
			if tt.repo != nil {
				layers = append(layers, DirLayer(SourceRepo, writeAll(t, filepath.Join(root, "repo"), tt.repo)))
			}
			v, err := Load(layers...)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if got := setNames(v); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("sets = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoadLayersEntitiesAndEntityIgnore(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		repo string
		want []Set
	}{
		{
			name: "append combines entity and ignore lists",
			repo: `entity_ignore = ["the Platform"]
[entities]
"Platform Team" = ["PT"]
`,
			want: []Set{
				{
					Entities:     []Entity{{Name: "Knowledge Layer", Aliases: []string{"KL"}}},
					EntityIgnore: []string{"noise"},
				},
				{
					Entities:     []Entity{{Name: "Platform Team", Aliases: []string{"PT"}}},
					EntityIgnore: []string{"the Platform"},
				},
			},
		},
		{
			name: "override replaces lower entities and ignores",
			repo: `mode = "override"
entity_ignore = ["noise"]
[entities]
Slack = []
`,
			want: []Set{
				{
					Mode:         ModeOverride,
					Entities:     []Entity{{Name: "Slack", Aliases: []string{}}},
					EntityIgnore: []string{"noise"},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			user := writeAll(t, filepath.Join(root, "user"), map[string]string{
				"org.toml": `entity_ignore = ["noise"]
[entities]
"Knowledge Layer" = ["KL"]
`,
			})
			repo := writeAll(t, filepath.Join(root, "repo"), map[string]string{"org.toml": tt.repo})
			v, err := Load(DirLayer(SourceUser, user), DirLayer(SourceRepo, repo))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			got := v.Sets()
			if len(got) != len(tt.want) {
				t.Fatalf("Sets() has %d entries, want %d: %+v", len(got), len(tt.want), got)
			}
			for i := range tt.want {
				if !reflect.DeepEqual(got[i].Entities, tt.want[i].Entities) ||
					!reflect.DeepEqual(got[i].EntityIgnore, tt.want[i].EntityIgnore) {
					t.Errorf("Set %d entities/ignore = %+v / %v, want %+v / %v",
						i, got[i].Entities, got[i].EntityIgnore, tt.want[i].Entities, tt.want[i].EntityIgnore)
				}
			}
		})
	}
}

// writeAll writes each file into dir and returns dir.
func writeAll(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	for name, content := range files {
		writeFile(t, dir, name, content)
	}
	return dir
}

func TestLoadOverrideIsCheckedAfterMerge(t *testing.T) {
	t.Parallel()
	// The user org set holds "backlog" as Immutable and engineering maps it to a
	// canonical term. The repo org set overrides org, so the pair no longer
	// conflicts and the run goes on.
	root := t.TempDir()
	user := writeAll(t, filepath.Join(root, "user"), map[string]string{
		"engineering.toml": "[canonical]\nqueue = [\"backlog\"]\n",
		"org.toml":         `immutable = ["backlog"]`,
	})
	repo := writeAll(t, filepath.Join(root, "repo"), map[string]string{
		"org.toml": "mode = \"override\"\nimmutable = [\"ledger\"]\n",
	})
	if _, err := Load(DirLayer(SourceUser, user), DirLayer(SourceRepo, repo)); err != nil {
		t.Fatalf("Load() error = %v, want none after the override", err)
	}
}

func TestLoadConflicts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		user  map[string]string
		repo  map[string]string
		terms []string // substrings the error must contain, besides the two files
	}{
		{
			name:  "immutable in one set, variant in another",
			user:  map[string]string{"engineering.toml": "[canonical]\nqueue = [\"backlog\"]\n", "org.toml": `immutable = ["backlog"]`},
			terms: []string{"backlog", "Immutable"},
		},
		{
			name:  "immutable and variant in the same set",
			user:  map[string]string{"engineering.toml": "immutable = [\"Backlog\"]\n[canonical]\nqueue = [\"backlog\"]\n"},
			terms: []string{"backlog"},
		},
		{
			name:  "immutable term is a canonical term",
			user:  map[string]string{"engineering.toml": "[canonical]\nfailover = [\"fail over\"]\n", "org.toml": `immutable = ["Failover"]`},
			terms: []string{"Failover"},
		},
		{
			name:  "one variant under two canonical terms",
			user:  map[string]string{"engineering.toml": "[canonical]\nqueue = [\"buffer\"]\n", "org.toml": "[canonical]\ncache = [\"buffer\"]\n"},
			terms: []string{"buffer", "queue", "cache"},
		},
		{
			name:  "one variant under two canonical terms in one set",
			user:  map[string]string{"engineering.toml": "[canonical]\nqueue = [\"buffer\"]\ncache = [\"BUFFER\"]\n"},
			terms: []string{"buffer"},
		},
		{
			name:  "canonical term listed as a variant of another entry",
			user:  map[string]string{"engineering.toml": "[canonical]\nqueue = [\"buffer\"]\ncache = [\"queue\"]\n"},
			terms: []string{"queue"},
		},
		{
			name:  "canonical term of one set listed as a variant in another",
			user:  map[string]string{"engineering.toml": "[canonical]\nqueue = [\"backlog\"]\n", "org.toml": "[canonical]\ncache = [\"queue\"]\n"},
			terms: []string{"queue", "cache"},
		},
		{
			name:  "conflict in a repo set against a user set",
			user:  map[string]string{"engineering.toml": "[canonical]\nqueue = [\"buffer\"]\n"},
			repo:  map[string]string{"team.toml": "[canonical]\ncache = [\"buffer\"]\n"},
			terms: []string{"buffer"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			layers := []Layer{DirLayer(SourceUser, writeAll(t, filepath.Join(root, "user"), tt.user))}
			if tt.repo != nil {
				layers = append(layers, DirLayer(SourceRepo, writeAll(t, filepath.Join(root, "repo"), tt.repo)))
			}
			_, err := Load(layers...)
			if err == nil {
				t.Fatalf("Load() error = nil, want a conflict")
			}
			paths := conflictFiles(t, err)
			for _, path := range paths {
				if !strings.Contains(err.Error(), path) {
					t.Fatalf("error %q does not name %s", err, path)
				}
			}
			for _, term := range tt.terms {
				// The error shows each term as written, so compare ignoring case.
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(term)) {
					t.Fatalf("error %q does not contain %q", err, term)
				}
			}
		})
	}
}

// conflictFiles returns the two files of a conflict error. Each file is a
// full path under a test's temporary directory, so the paths are read from the
// error's own text: it names every file that the test wrote.
func conflictFiles(t *testing.T, err error) []string {
	t.Helper()
	var paths []string
	for _, field := range strings.Fields(err.Error()) {
		field = strings.Trim(field, ",.")
		if filepath.IsAbs(field) && strings.HasSuffix(field, ".toml") {
			paths = append(paths, field)
		}
	}
	if len(paths) < 2 {
		t.Fatalf("error %q names %d files, want 2", err, len(paths))
	}
	return paths
}

func TestLoadEntityConflicts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		files     map[string]string
		wantTerms []string
	}{
		{
			name: "different entities claim one case-folded alias",
			files: map[string]string{
				"org.toml": `[entities]
"Knowledge Layer" = ["KL"]
"Content Layer" = ["kl"]
`,
			},
			wantTerms: []string{"KL", "Knowledge Layer", "Content Layer"},
		},
		{
			name: "one entity name is another entity alias",
			files: map[string]string{
				"org.toml": `[entities]
"Knowledge Layer" = ["KL"]
"KL" = []
`,
			},
			wantTerms: []string{"KL"},
		},
		{
			name: "duplicate alias across files",
			files: map[string]string{
				"engineering.toml": "[entities]\nSlack = [\"Chat\"]\n",
				"org.toml":         "[entities]\nTeams = [\"chat\"]\n",
			},
			wantTerms: []string{"Chat", "Slack", "Teams"},
		},
		{
			name: "entity name conflicts with ignore in one file",
			files: map[string]string{
				"org.toml": "entity_ignore = [\"knowledge layer\"]\n[entities]\n\"Knowledge Layer\" = []\n",
			},
			wantTerms: []string{"Knowledge Layer", "entity_ignore"},
		},
		{
			name: "entity alias conflicts with ignore across files",
			files: map[string]string{
				"engineering.toml": "[entities]\nSlack = [\"Team Chat\"]\n",
				"org.toml":         "entity_ignore = [\"team   chat\"]\n",
			},
			wantTerms: []string{"Team Chat", "Slack", "entity_ignore"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := writeAll(t, t.TempDir(), tt.files)
			_, err := Load(DirLayer(SourceUser, dir))
			if err == nil {
				t.Fatal("Load() error = nil, want an Entity conflict")
			}
			for name := range tt.files {
				path := filepath.Join(dir, name)
				if count := strings.Count(err.Error(), path); count != 1 {
					t.Errorf("error %q names %s %d times, want once", err, path, count)
				}
			}
			for _, term := range tt.wantTerms {
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(term)) {
					t.Errorf("error %q does not contain %q", err, term)
				}
			}
		})
	}
}

func TestLoadAllowsEntityOverlapWithImmutableAndIdentifier(t *testing.T) {
	t.Parallel()
	dir := writeAll(t, t.TempDir(), map[string]string{
		"org.toml": `immutable = ["Content Ingestion"]
identifiers = ["Slack"]
[entities]
"Content Ingestion" = ["Ingestion Pipeline"]
Slack = []
`,
	})
	if _, err := Load(DirLayer(SourceUser, dir)); err != nil {
		t.Fatalf("Load() error = %v, want Entity overlap with immutable and identifier", err)
	}
}

func TestLoadAcceptsTheSameVariantUnderTheSameCanonicalTerm(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	user := writeAll(t, filepath.Join(root, "user"), map[string]string{
		"engineering.toml": "[canonical]\nfailover = [\"fail over\"]\n",
		"org.toml":         "[canonical]\nFailover = [\"Fail Over\", \"fail-over\"]\n",
		"more.toml":        "immutable = [\"idempotency\"]\n",
		"other.toml":       "immutable = [\"Idempotency\"]\n",
	})
	if _, err := Load(DirLayer(SourceUser, user)); err != nil {
		t.Fatalf("Load() error = %v, want none", err)
	}
}

func TestLoadTreatsDifferentSpellingsAsDifferentTerms(t *testing.T) {
	t.Parallel()
	// Matching compares the words of a term, so "fail-over" and "fail over" are
	// two spellings. They do not conflict even though they name the same idea.
	root := t.TempDir()
	user := writeAll(t, filepath.Join(root, "user"), map[string]string{
		"engineering.toml": "[canonical]\nfailover = [\"fail-over\"]\n",
		"org.toml":         "[canonical]\ncutover = [\"fail over\"]\n",
	})
	if _, err := Load(DirLayer(SourceUser, user)); err != nil {
		t.Fatalf("Load() error = %v, want none", err)
	}
}

func TestEntitiesUseOneCanonicalNamePerFoldedIdentity(t *testing.T) {
	t.Parallel()
	dir := writeAll(t, t.TempDir(), map[string]string{
		"org.toml": "[entities]\nSlack = [\"Team Chat\"]\nSLACK = [\"Messaging\"]\n",
	})
	v, err := Load(DirLayer(SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	got := v.Entities()
	want := []Spelling{
		{Words: []string{"team", "chat"}, Canonical: "Slack"},
		{Words: []string{"slack"}, Canonical: "Slack"},
		{Words: []string{"messaging"}, Canonical: "Slack"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Entities() = %+v, want %+v", got, want)
	}
}

func TestSpellings(t *testing.T) {
	t.Parallel()
	dir := writeAll(t, t.TempDir(), map[string]string{
		"org.toml": `
immutable = ["Net Dollar Retention"]
identifiers = ["Order Service"]
entity_ignore = ["the Platform", "Platform"]

[canonical]
Failover = ["Fail-Over", "fail over"]

[entities]
"Knowledge Layer" = ["KL", "knowledge layer"]
Slack = []
`,
	})
	v, err := Load(DirLayer(SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := v.Identifiers(), []Spelling{{Words: []string{"Order", "Service"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Identifiers() = %+v, want %+v", got, want)
	}
	if got, want := v.Immutables(), []Spelling{{Words: []string{"net", "dollar", "retention"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Immutables() = %+v, want %+v", got, want)
	}
	wantCanonicals := []Spelling{
		{Words: []string{"failover"}, Canonical: "failover"},
		{Words: []string{"fail-over"}, Canonical: "failover"},
		{Words: []string{"fail", "over"}, Canonical: "failover"},
	}
	if got := v.Canonicals(); !reflect.DeepEqual(got, wantCanonicals) {
		t.Errorf("Canonicals() = %+v, want %+v", got, wantCanonicals)
	}
	wantEntities := []Spelling{
		{Words: []string{"knowledge", "layer"}, Canonical: "Knowledge Layer"},
		{Words: []string{"kl"}, Canonical: "Knowledge Layer"},
		{Words: []string{"slack"}, Canonical: "Slack"},
	}
	if got := v.Entities(); !reflect.DeepEqual(got, wantEntities) {
		t.Errorf("Entities() = %+v, want %+v", got, wantEntities)
	}
	wantIgnores := []Spelling{
		{Words: []string{"the", "platform"}},
		{Words: []string{"platform"}},
	}
	if got := v.EntityIgnores(); !reflect.DeepEqual(got, wantIgnores) {
		t.Errorf("EntityIgnores() = %+v, want %+v", got, wantIgnores)
	}
}

func TestNilVocabularyHoldsNothing(t *testing.T) {
	t.Parallel()
	var v *Vocabulary
	if len(v.Sets())+len(v.Identifiers())+len(v.Canonicals())+len(v.Immutables())+len(v.Entities())+len(v.EntityIgnores()) != 0 {
		t.Fatal("nil Vocabulary holds terms")
	}
}

func TestFoldAndKey(t *testing.T) {
	t.Parallel()
	if got := Fold("Don’t"); got != "don't" {
		t.Errorf("Fold() = %q, want %q", got, "don't")
	}
	if got := Key("  Fail   Over "); got != "fail over" {
		t.Errorf("Key() = %q, want %q", got, "fail over")
	}
}

func TestUnicodeCaseFoldDistinguishesDottedAndASCIIIstanbul(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		got  string
		want string
	}{
		{name: "capital dotted I", got: Fold("İstanbul"), want: "i\u0307stanbul"},
		{name: "casefolded dotted I", got: Fold("i\u0307stanbul"), want: "i\u0307stanbul"},
		{name: "ASCII I", got: Fold("Istanbul"), want: "istanbul"},
		{name: "sharp S", got: Fold("Straße"), want: "strasse"},
		{name: "final sigma", got: Fold("ςΣ"), want: "σσ"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("Fold() = %q, want %q", tt.got, tt.want)
			}
		})
	}

	tests := []struct {
		name      string
		immutable string
		wantError bool
	}{
		{name: "dotted I casefold collision", immutable: "i\u0307stanbul", wantError: true},
		{name: "ASCII I remains distinct", immutable: "Istanbul"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeAll(t, t.TempDir(), map[string]string{
				"org.toml": `immutable = ["` + tt.immutable + `"]
[canonical]
"İstanbul" = ["variant"]
`,
			})
			_, err := Load(DirLayer(SourceUser, dir))
			if (err != nil) != tt.wantError {
				t.Fatalf("Load() error = %v, wantError %t", err, tt.wantError)
			}
		})
	}
}

func TestLoadSkipsEntriesThatAreNotSetFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir, "real.toml", `identifiers = ["Order Service"]`)
	// A directory named like a set, a symbolic link to a directory and a dangling
	// symbolic link are not sets, so none is an error.
	if err := os.MkdirAll(filepath.Join(dir, "folder.toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "target"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "target"), filepath.Join(dir, "linked.toml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "nowhere.toml"), filepath.Join(dir, "dangling.toml")); err != nil {
		t.Fatal(err)
	}
	v, err := Load(DirLayer(SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := setNames(v), []string{"real:user"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sets = %v, want %v", got, want)
	}
}

func TestLoadReadsBuiltinFileSystemLayer(t *testing.T) {
	t.Parallel()
	builtin := fstest.MapFS{
		"engineering.toml": {Data: []byte("[canonical]\nfailover = [\"fail over\"]\n")},
		"notes.txt":        {Data: []byte("not a set")},
	}
	layer := Layer{Source: SourceBuiltin, FS: builtin, Root: ".", Display: "built-in"}
	v, err := Load(layer)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	sets := v.Sets()
	if len(sets) != 1 || sets[0].Source != SourceBuiltin || sets[0].Path != filepath.Join("built-in", "engineering.toml") {
		t.Fatalf("Sets() = %+v, want one built-in set shown at built-in/engineering.toml", sets)
	}
	if len(v.Canonicals()) != 2 {
		t.Fatalf("Canonicals() has %d spellings, want 2", len(v.Canonicals()))
	}
}

func TestLoadBuiltinBelowUserOverride(t *testing.T) {
	t.Parallel()
	builtin := Layer{Source: SourceBuiltin, FS: fstest.MapFS{
		"org.toml": {Data: []byte(`identifiers = ["Order Service"]`)},
	}, Root: ".", Display: "built-in"}
	user := DirLayer(SourceUser, writeAll(t, t.TempDir(), map[string]string{
		"org.toml": "mode = \"override\"\nidentifiers = [\"Billing Hub\"]\n",
	}))
	v, err := Load(builtin, user)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := setNames(v), []string{"org:user"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sets = %v, want %v", got, want)
	}
}

func TestLoadAcceptsDottedEntitiesTableAndLegacyASCIICasing(t *testing.T) {
	t.Parallel()
	dir := writeAll(t, t.TempDir(), map[string]string{
		"org.toml": "Immutable = [\"ledger\"]\nentities.Slack = [\"Team Chat\"]\n",
	})
	v, err := Load(DirLayer(SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(v.Immutables()) != 1 {
		t.Fatalf("Immutables() = %d, want 1", len(v.Immutables()))
	}
	if len(v.Entities()) != 2 {
		t.Fatalf("Entities() = %d, want 2", len(v.Entities()))
	}
}

func TestLoadPreservesSetEntitiesFileOrder(t *testing.T) {
	t.Parallel()
	dir := writeAll(t, t.TempDir(), map[string]string{
		"org.toml": "[entities]\n\"Zeta\" = []\n\"Alpha\" = [\"A\"]\n\"Middle\" = []\n",
	})
	v, err := Load(DirLayer(SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	got := v.Sets()[0].Entities
	want := []Entity{
		{Name: "Zeta", Aliases: []string{}},
		{Name: "Alpha", Aliases: []string{"A"}},
		{Name: "Middle", Aliases: []string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Entities = %+v, want %+v", got, want)
	}
}
