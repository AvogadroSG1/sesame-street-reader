package preferences

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// editWorld is a home folder with a user config directory and a project folder.
type editWorld struct {
	root, project string
	env           hostenv.Env
	bound         *grants.Bound
}

func newEditWorld(t *testing.T) editWorld {
	t.Helper()
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	env := hostenv.New(project, map[string]string{
		"HOME": root, "USERPROFILE": root, "XDG_CONFIG_HOME": filepath.Join(root, "config"),
		"AppData": filepath.Join(root, "appdata"), "LocalAppData": filepath.Join(root, "localappdata"),
	})
	bound, err := grants.OpenBound(project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(bound.Close)
	return editWorld{root: root, project: project, env: env, bound: bound}
}

func (w editWorld) userFile(t *testing.T) string {
	t.Helper()
	path, err := UserFileIn(w.env)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustEdit(t *testing.T, set map[string]any, unset ...string) Edit {
	t.Helper()
	edit, err := NewEdit(set, unset)
	if err != nil {
		t.Fatalf("NewEdit(%v, %v): %v", set, unset, err)
	}
	return edit
}

// Every rule of the request fails before anything is read, as a usage error.
func TestNewEditValidatesTheWholeChange(t *testing.T) {
	for _, tc := range []struct {
		name  string
		set   map[string]any
		unset []string
		want  string
	}{
		{"empty", nil, nil, "empty"},
		{"unknown set key", map[string]any{"mtld": 50.0, "bogus": 1.0}, nil, `unknown target "bogus"`},
		{"composite cannot be set", map[string]any{"paragraph_length": 3.0}, nil, `unknown target "paragraph_length"`},
		{"unknown unset key", nil, []string{"bogus"}, `unknown target "bogus"`},
		{"string value", map[string]any{"mtld": "50"}, nil, "must be a finite number"},
		{"negative", map[string]any{"mtld": -1.0}, nil, "outside its valid range"},
		{"percent too large", map[string]any{"list_as_prose": 100.5}, nil, "outside its valid range"},
		{"rate too large", map[string]any{"entity_layer_churn.transition_rate": 1.5}, nil, "outside its valid range"},
		{"fraction for an integer", map[string]any{"max_sentence_length": 15.5}, nil, "must be a whole number"},
		{"overlap", map[string]any{"mtld": 50.0}, []string{"mtld"}, "in both set and unset"},
		{"composite unset overlaps a child", map[string]any{"paragraph_length.max": 40.0}, []string{"paragraph_length"}, "in both set and unset"},
		{"duplicate unset", nil, []string{"mtld", "mtld"}, "duplicate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewEdit(tc.set, tc.unset)
			var usageErr *UsageError
			if !errors.As(err, &usageErr) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewEdit error = %v, want a usage error containing %q", err, tc.want)
			}
		})
	}
	// Valid edge values: integers written as numbers, zero, a negative grade, a composite unset.
	if _, err := NewEdit(map[string]any{"max_sentence_length": 15.0, "flesch_kincaid_grade": -2.5, "mtld": 0.0, "list_as_prose": 100.0}, []string{"paragraph_length", "entity_layer_churn"}); err != nil {
		t.Fatalf("a valid change failed: %v", err)
	}
}

// The file an edit writes is the file the CLI writes for the same edit.
func TestEditWritesTheBytesTheCLIWrites(t *testing.T) {
	for _, tc := range []struct {
		name    string
		initial string
		set     map[string]any
		unset   []string
		cliSet  []string
		cliKeys []string
	}{
		{"new file", "", map[string]any{"mean_sentence_length": 15.0, "paragraph_length.max": 40.0}, nil, []string{"mean_sentence_length=15", "paragraph_length.max=40"}, nil},
		{"set and unset", "[targets]\nmtld = 40.0\nmax_sentence_length = 28\n", map[string]any{"mean_sentence_length": 15.0}, []string{"max_sentence_length"}, []string{"mean_sentence_length=15"}, []string{"max_sentence_length"}},
		{"composite unset", "[targets]\nmtld = 40.0\n\n[targets.paragraph_length]\nmean = 3.0\nmax = 9\n", map[string]any{"list_as_prose": 5.0}, []string{"paragraph_length"}, []string{"list_as_prose=5"}, []string{"paragraph_length"}},
		{"unset only", "[targets]\n# a comment\nmtld = 40.0\n", nil, []string{"mtld"}, nil, []string{"mtld"}},
		{"integer in float form", "", map[string]any{"max_sentence_length": 22.0, "flesch_kincaid_grade": -3.0}, nil, []string{"max_sentence_length=22", "flesch_kincaid_grade=-3"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newEditWorld(t)
			viaTool := filepath.Join(w.project, "tool")
			viaCLI := filepath.Join(w.project, "cli")
			for _, dir := range []string{viaTool, viaCLI} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if tc.initial != "" {
					put(t, filepath.Join(dir, ".sesame-street-reader", filename), tc.initial)
				}
			}
			pending, err := PlanProject(w.env, w.bound, viaTool, mustEdit(t, tc.set, tc.unset...))
			if err != nil {
				t.Fatal(err)
			}
			if err := pending.Commit(); err != nil {
				t.Fatal(err)
			}
			scope := WriteScope{Env: w.env, DirSet: true, Dir: viaCLI}
			if len(tc.cliSet) > 0 {
				if _, err := Set(scope, tc.cliSet); err != nil {
					t.Fatal(err)
				}
			}
			if len(tc.cliKeys) > 0 {
				if _, _, err := Unset(scope, tc.cliKeys, false); err != nil {
					t.Fatal(err)
				}
			}
			got, err := os.ReadFile(filepath.Join(viaTool, ".sesame-street-reader", filename))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(viaCLI, ".sesame-street-reader", filename))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Errorf("tool wrote\n%s\nCLI wrote\n%s", got, want)
			}
		})
	}
}

// The user file too, through the same writer the CLI's --user uses.
func TestEditUserWritesTheBytesTheCLIWrites(t *testing.T) {
	tool, cli := newEditWorld(t), newEditWorld(t)
	for _, w := range []editWorld{tool, cli} {
		put(t, w.userFile(t), "[targets]\nmtld = 40.0\nmax_sentence_length = 28\n")
	}
	pending, err := PlanUser(tool.env, mustEdit(t, map[string]any{"mean_sentence_length": 15.0}, "max_sentence_length"))
	if err != nil {
		t.Fatal(err)
	}
	if err := pending.Commit(); err != nil {
		t.Fatal(err)
	}
	scope := WriteScope{Env: cli.env, User: true}
	if _, err := Set(scope, []string{"mean_sentence_length=15"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Unset(scope, []string{"max_sentence_length"}, false); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(tool.userFile(t))
	want, _ := os.ReadFile(cli.userFile(t))
	if string(got) != string(want) || len(got) == 0 {
		t.Errorf("tool wrote\n%s\nCLI wrote\n%s", got, want)
	}
}

// The values computed before the write are the values listed after it.
func TestEffectiveBeforeTheWriteEqualsTheListingAfter(t *testing.T) {
	w := newEditWorld(t)
	put(t, w.userFile(t), "[targets]\nlist_as_prose = 5.0\nmtld = 40.0\n")
	put(t, filepath.Join(w.project, filename), "[targets]\nmax_sentence_length = 28\nmean_sentence_length = 20.0\n")
	inner := filepath.Join(w.project, "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		dir  string // empty is User Preferences
		edit Edit
	}{
		"new inner file":      {inner, mustEdit(t, map[string]any{"mean_sentence_length": 11.0, "paragraph_length.max": 30.0})},
		"existing visible":    {w.project, mustEdit(t, map[string]any{"mtld": 99.0}, "max_sentence_length")},
		"user":                {"", mustEdit(t, map[string]any{"list_as_prose": 9.0}, "mtld")},
		"unset of nothing":    {inner, mustEdit(t, nil, "mtld")},
		"unset of everything": {w.project, mustEdit(t, nil, "max_sentence_length", "mean_sentence_length")},
	} {
		t.Run(name, func(t *testing.T) {
			var pending *Pending
			var err error
			if tc.dir == "" {
				pending, err = PlanUser(w.env, tc.edit)
			} else {
				pending, err = PlanProject(w.env, w.bound, tc.dir, tc.edit)
			}
			if err != nil {
				t.Fatal(err)
			}
			before, shortenedBefore, err := pending.Effective(w.env)
			if err != nil {
				t.Fatal(err)
			}
			if err := pending.Commit(); err != nil {
				t.Fatal(err)
			}
			var after PreferencesPayload
			var shortenedAfter bool
			if tc.dir == "" {
				after, err = LoadUserIn(w.env)
			} else {
				after, shortenedAfter, err = LoadForPathBounded(w.env, w.bound, tc.dir)
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) || shortenedBefore != shortenedAfter {
				t.Errorf("computed before the write:\n%+v\nlisted after it:\n%+v", before, after)
			}
		})
	}
}

// An unset of keys that are not there writes nothing and creates nothing.
func TestUnsetOfMissingKeysCreatesNoFileOrFolder(t *testing.T) {
	w := newEditWorld(t)
	for _, plan := range []func() (*Pending, error){
		func() (*Pending, error) { return PlanProject(w.env, w.bound, w.project, mustEdit(t, nil, "mtld")) },
		func() (*Pending, error) { return PlanUser(w.env, mustEdit(t, nil, "mtld")) },
	} {
		pending, err := plan()
		if err != nil {
			t.Fatal(err)
		}
		if pending.Writes() {
			t.Error("an unset of a missing file plans a write")
		}
		if err := pending.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(w.project)
	if len(entries) != 0 {
		t.Errorf("the project folder gained %d entries", len(entries))
	}
	if _, err := os.Lstat(filepath.Dir(w.userFile(t))); !os.IsNotExist(err) {
		t.Errorf("the user config folder exists: %v", err)
	}
}

type snapshot map[string]string

// snap records every entry below dir with its content, mode and, for a file,
// its modification time.
func snap(t *testing.T, dir string) snapshot {
	t.Helper()
	out := snapshot{}
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		content := ""
		if info.Mode().IsRegular() {
			data, _ := os.ReadFile(path)
			content = string(data)
		}
		stamp := info.ModTime().Format(time.RFC3339Nano)
		if info.IsDir() {
			// A folder's own time moves whenever its temporary file comes and goes.
			stamp = ""
		}
		out[rel] = info.Mode().String() + "|" + stamp + "|" + content
		return nil
	})
	return out
}

// A failure at either step of the replacement leaves the original byte for byte,
// removes the temporary file and removes a folder the call created. The seam is
// the writer's own two steps, injected as the failure a full disk or a lost
// rename would be.
func TestFailedWriteLeavesTheOriginalIntact(t *testing.T) {
	for _, step := range []string{"write", "rename"} {
		for _, tc := range []struct {
			name    string
			initial string // empty: no file yet
			user    bool
		}{
			{"project existing", "[targets]\nmtld = 40.0\n", false},
			{"project new", "", false},
			{"user existing", "[targets]\nmtld = 40.0\n", true},
			{"user new", "", true},
		} {
			t.Run(step+"/"+tc.name, func(t *testing.T) {
				w := newEditWorld(t)
				file := filepath.Join(w.project, ".sesame-street-reader", filename)
				if tc.user {
					file = w.userFile(t)
				}
				if tc.initial != "" {
					put(t, file, tc.initial)
				}
				before := snap(t, w.root)
				edit := mustEdit(t, map[string]any{"mean_sentence_length": 15.0}, "mtld")
				var pending *Pending
				var err error
				if tc.user {
					pending, err = PlanUser(w.env, edit)
				} else {
					pending, err = PlanProject(w.env, w.bound, w.project, edit)
				}
				if err != nil {
					t.Fatal(err)
				}
				injected := errors.New("disk full")
				commitFault = func(got string) error {
					if got == step {
						return injected
					}
					return nil
				}
				t.Cleanup(func() { commitFault = nil })
				if err := pending.Commit(); !errors.Is(err, injected) {
					t.Fatalf("Commit error = %v, want the injected failure", err)
				}
				if after := snap(t, w.root); !reflect.DeepEqual(before, after) {
					t.Errorf("the tree changed after a failed write\nbefore: %v\n after: %v", before, after)
				}
			})
		}
	}
}

// A link anywhere in the destination is refused and nothing outside the folder
// is touched. The links point outside the granted folder, and one case points
// inside it, because a write never follows any link.
func TestPlanProjectRefusesLinkedDestinations(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("link creation needs a privilege on Windows")
	}
	for _, tc := range []struct {
		name  string
		build func(t *testing.T, w editWorld, outside string) (dir string)
	}{
		{"preferences file links out", func(t *testing.T, w editWorld, outside string) string {
			put(t, filepath.Join(outside, "real.toml"), "[targets]\nmtld = 40.0\n")
			if err := os.MkdirAll(filepath.Join(w.project, ".sesame-street-reader"), 0o755); err != nil {
				t.Fatal(err)
			}
			link(t, filepath.Join(outside, "real.toml"), filepath.Join(w.project, ".sesame-street-reader", filename))
			return w.project
		}},
		{"visible file links out", func(t *testing.T, w editWorld, outside string) string {
			put(t, filepath.Join(outside, "real.toml"), "[targets]\nmtld = 40.0\n")
			link(t, filepath.Join(outside, "real.toml"), filepath.Join(w.project, filename))
			return w.project
		}},
		{"preferences directory links out", func(t *testing.T, w editWorld, outside string) string {
			link(t, outside, filepath.Join(w.project, ".sesame-street-reader"))
			return w.project
		}},
		{"preferences file links inside", func(t *testing.T, w editWorld, outside string) string {
			put(t, filepath.Join(w.project, "real.toml"), "[targets]\nmtld = 40.0\n")
			if err := os.MkdirAll(filepath.Join(w.project, ".sesame-street-reader"), 0o755); err != nil {
				t.Fatal(err)
			}
			link(t, filepath.Join(w.project, "real.toml"), filepath.Join(w.project, ".sesame-street-reader", filename))
			return w.project
		}},
		{"directory passes through a link", func(t *testing.T, w editWorld, outside string) string {
			if err := os.MkdirAll(filepath.Join(w.project, "real"), 0o755); err != nil {
				t.Fatal(err)
			}
			link(t, filepath.Join(w.project, "real"), filepath.Join(w.project, "alias"))
			return filepath.Join(w.project, "alias")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newEditWorld(t)
			outside := filepath.Join(w.root, "outside")
			if err := os.MkdirAll(outside, 0o755); err != nil {
				t.Fatal(err)
			}
			dir := tc.build(t, w, outside)
			before := snap(t, w.root)
			_, err := PlanProject(w.env, w.bound, dir, mustEdit(t, map[string]any{"mean_sentence_length": 15.0}))
			if !errors.Is(err, ErrLinked) {
				t.Fatalf("PlanProject error = %v, want ErrLinked", err)
			}
			if after := snap(t, w.root); !reflect.DeepEqual(before, after) {
				t.Errorf("the tree changed\nbefore: %v\n after: %v", before, after)
			}
		})
	}
}

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

// A directory outside the granted folder is an escape, and so is a missing one
// a missing error.
func TestPlanProjectRefusesOutsideAndMissingDirectories(t *testing.T) {
	w := newEditWorld(t)
	edit := mustEdit(t, map[string]any{"mtld": 50.0})
	if _, err := PlanProject(w.env, w.bound, w.root, edit); !errors.Is(err, grants.ErrEscapes) {
		t.Errorf("a directory above the folder: %v, want ErrEscapes", err)
	}
	if _, err := PlanProject(w.env, w.bound, filepath.Join(w.project, "missing"), edit); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing directory: %v, want not exist", err)
	}
	put(t, filepath.Join(w.project, "file.txt"), "x")
	if _, err := PlanProject(w.env, w.bound, filepath.Join(w.project, "file.txt"), edit); err == nil {
		t.Error("a file as the directory was planned")
	}
	if entries, _ := os.ReadDir(w.project); len(entries) != 1 {
		t.Errorf("the project folder holds %d entries, want only file.txt", len(entries))
	}
}

func TestPlanProjectWithAnywhereBound(t *testing.T) {
	w := newEditWorld(t)
	other := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	set, err := grants.New(w.project, grants.Folders{WritableAnywhere: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	resolved, err := set.Resolve(other)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := resolved.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()

	edit := mustEdit(t, map[string]any{"mtld": 52.0})
	pending, err := PlanProject(w.env, bound, other, edit)
	if err != nil {
		t.Fatalf("PlanProject anywhere: %v", err)
	}
	if err := pending.Commit(); err != nil {
		t.Fatalf("Commit anywhere: %v", err)
	}
	if _, err := os.Stat(filepath.Join(other, ".sesame-street-reader", filename)); err != nil {
		t.Fatalf("written file missing: %v", err)
	}

	if _, err := PlanProject(w.env, bound, filepath.Join(other, "missing"), edit); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing dir = %v, want ErrNotExist", err)
	}
	notDir := filepath.Join(other, "file.txt")
	put(t, notDir, "x")
	if _, err := PlanProject(w.env, bound, notDir, edit); err == nil {
		t.Error("file as directory was planned")
	}
	if runtime.GOOS == "windows" {
		return
	}
	alias := filepath.Join(filepath.Dir(other), "alias")
	link(t, other, alias)
	if _, err := PlanProject(w.env, bound, alias, edit); !errors.Is(err, ErrLinked) {
		t.Errorf("symlinked dir = %v, want ErrLinked", err)
	}

	// A symlinked parent directory aliasing HOME must still be refused by identity.
	usersDir := filepath.Join(t.TempDir(), "users")
	homeDir := filepath.Join(usersDir, "alice")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	usersAlias := filepath.Join(t.TempDir(), "link-to-users")
	link(t, usersDir, usersAlias)
	homeAlias := filepath.Join(usersAlias, "alice")
	homeEnv := hostenv.New(other, map[string]string{
		"HOME":            homeDir,
		"USERPROFILE":     homeDir,
		"XDG_CONFIG_HOME": filepath.Join(w.root, "config"),
		"AppData":         filepath.Join(w.root, "appdata"),
		"LocalAppData":    filepath.Join(w.root, "localappdata"),
	})
	var usageErr *UsageError
	if _, err := PlanProject(homeEnv, bound, homeAlias, edit); !errors.As(err, &usageErr) || !strings.Contains(err.Error(), "HOME") {
		t.Errorf("symlinked-parent HOME alias = %v, want UsageError naming HOME", err)
	}
	if _, err := os.Stat(filepath.Join(homeDir, ".sesame-street-reader")); !os.IsNotExist(err) {
		t.Errorf("HOME was modified via symlinked parent: %v", err)
	}

	// Swapping dir itself to a symlink between PlanProject and Commit must fail.
	swapDir := filepath.Join(t.TempDir(), "swap-proj")
	outsideTarget := filepath.Join(t.TempDir(), "outside-target")
	if err := os.MkdirAll(swapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	swapPending, err := PlanProject(w.env, bound, swapDir, edit)
	if err != nil {
		t.Fatalf("PlanProject swapDir: %v", err)
	}
	if err := os.Remove(swapDir); err != nil {
		t.Fatal(err)
	}
	link(t, outsideTarget, swapDir)
	if err := swapPending.Commit(); !errors.Is(err, ErrLinked) {
		t.Errorf("Commit after dir swapped to symlink = %v, want ErrLinked", err)
	}
	if entries, _ := os.ReadDir(outsideTarget); len(entries) != 0 {
		t.Errorf("outside target written via swapped dir symlink: %v", entries)
	}

	// Swapping .sesame-street-reader to an escaping symlink between PlanProject
	// and Commit must be blocked by os.Root confinement.
	hiddenSwapDir := filepath.Join(t.TempDir(), "hidden-swap")
	hiddenReal := filepath.Join(hiddenSwapDir, ".sesame-street-reader")
	escapeTarget := filepath.Join(t.TempDir(), "escape-target")
	if err := os.MkdirAll(hiddenReal, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(escapeTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	hiddenPending, err := PlanProject(w.env, bound, hiddenSwapDir, edit)
	if err != nil {
		t.Fatalf("PlanProject hiddenSwapDir: %v", err)
	}
	if err := os.Remove(hiddenReal); err != nil {
		t.Fatal(err)
	}
	link(t, escapeTarget, hiddenReal)
	if err := hiddenPending.Commit(); !errors.Is(err, grants.ErrEscapes) {
		t.Errorf("Commit after .sesame-street-reader swapped to escaping symlink = %v, want ErrEscapes", err)
	}
	if entries, _ := os.ReadDir(escapeTarget); len(entries) != 0 {
		t.Errorf("escape target written via swapped .sesame-street-reader symlink: %v", entries)
	}
}

// Both files at once, or an invalid existing file, refuse the edit unchanged.
func TestPlanProjectRefusesAConflictAndAnInvalidFile(t *testing.T) {
	w := newEditWorld(t)
	put(t, filepath.Join(w.project, filename), "[targets]\nmtld = 40.0\n")
	put(t, filepath.Join(w.project, ".sesame-street-reader", filename), "[targets]\nmtld = 41.0\n")
	edit := mustEdit(t, map[string]any{"mtld": 50.0})
	if _, err := PlanProject(w.env, w.bound, w.project, edit); err == nil || !strings.Contains(err.Error(), "conflicting project preferences") {
		t.Errorf("conflict error = %v", err)
	}
	other := filepath.Join(w.project, "other")
	put(t, filepath.Join(other, filename), "[targets]\nbogus = 1\n")
	if _, err := PlanProject(w.env, w.bound, other, edit); err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("invalid file error = %v", err)
	}
}

// The Git root probe of a HOME folder stays inside the bound: a .git link that
// leaves the folder is no proof of a Git root.
func TestPlanProjectProbesGitInsideTheBoundWhenTheFolderIsHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	w := newEditWorld(t)
	outside := filepath.Join(w.root, "elsewhere")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(w.project, ".git")); err != nil {
		t.Fatal(err)
	}
	env := hostenv.New(w.project, map[string]string{
		"HOME": w.project, "USERPROFILE": w.project, "XDG_CONFIG_HOME": filepath.Join(w.root, "config"),
		"AppData": filepath.Join(w.root, "appdata"), "LocalAppData": filepath.Join(w.root, "localappdata"),
	})
	_, err := PlanProject(env, w.bound, w.project, mustEdit(t, map[string]any{"mean_sentence_length": 15.0}))
	if !errors.Is(err, grants.ErrEscapes) {
		t.Fatalf("PlanProject error = %v, want ErrEscapes from the contained .git probe", err)
	}
}

// failingOps reports a fixed error for one lstat path.
type failingOps struct {
	diskOps
	path string
	err  error
}

func (f failingOps) lstat(path string) (os.FileInfo, error) {
	if path == f.path {
		return nil, f.err
	}
	return os.Lstat(path)
}

// A rival that cannot be inspected reports why, as WriteScope does, instead of
// claiming a conflict.
func TestPendingCheckPlacementKeepsAnInspectionError(t *testing.T) {
	dir := t.TempDir()
	hidden := filepath.Join(dir, ".sesame-street-reader", filename)
	visible := filepath.Join(dir, filename)
	put(t, hidden, "x")
	created, err := os.Stat(hidden)
	if err != nil {
		t.Fatal(err)
	}
	denied := os.ErrPermission
	pending := &Pending{dir: dir, path: hidden}
	err = pending.checkPlacement(failingOps{path: visible, err: denied}, created)
	if !errors.Is(err, denied) || strings.Contains(err.Error(), "conflicting project preferences") {
		t.Fatalf("checkPlacement = %v, want the inspection error", err)
	}
	if _, statErr := os.Lstat(hidden); !os.IsNotExist(statErr) {
		t.Fatalf("the file just created remains: %v", statErr)
	}
}

func TestNewEditJSONNumberEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  string
		raw  json.Number
		want any
	}{
		{"exact int above 2^53", "max_sentence_length", "9007199254740993", int64(9007199254740993)},
		{"max int64", "paragraph_length.max", "9223372036854775807", int64(math.MaxInt64)},
		{"negative zero int", "max_sentence_length", "-0", int64(0)},
		{"negative zero decimal int", "max_sentence_length", "-0.0", int64(0)},
		{"zero with huge exponent int", "max_sentence_length", "0e99999999", int64(0)},
		{"whole decimal int", "max_sentence_length", "18.0", int64(18)},
		{"exact decimal above 2^53", "max_sentence_length", "9007199254740993.0", int64(9007199254740993)},
		{"scientific integer", "max_sentence_length", "1e2", int64(100)},
		{"scientific max int64", "max_sentence_length", "9.223372036854775807e18", int64(math.MaxInt64)},
		{"scientific negative exp whole", "max_sentence_length", "1200e-2", int64(12)},
		{"fractional mantissa positive exp whole", "max_sentence_length", "0.0012e4", int64(12)},
		{"long compensating negative exp", "max_sentence_length", json.Number("9007199254740993" + strings.Repeat("0", 100000) + "e-100000"), int64(9007199254740993)},
		{"long compensating positive exp", "paragraph_length.max", json.Number("0." + strings.Repeat("0", 100000) + "9223372036854775807e100019"), int64(math.MaxInt64)},
		{"small float", "prose_comparison", "0.00125", float64(0.00125)},
		{"negative zero float", "prose_comparison", "-0.0", float64(0)},
		{"negative grade float", "flesch_kincaid_grade", "-2.5", float64(-2.5)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edit, err := NewEdit(map[string]any{tc.key: tc.raw}, nil)
			if err != nil {
				t.Fatalf("NewEdit(%s=%q): %v", tc.key, tc.raw, err)
			}
			got := edit.set[tc.key]
			if got != tc.want {
				t.Fatalf("edit.set[%q] = %#v (%T), want %#v (%T)", tc.key, got, got, tc.want, tc.want)
			}
			if f, ok := got.(float64); ok && f == 0 && math.Signbit(f) {
				t.Fatalf("edit.set[%q] preserved negative zero", tc.key)
			}
		})
	}

	for _, tc := range []struct {
		name string
		key  string
		raw  json.Number
		want string
	}{
		{"empty", "max_sentence_length", "", "must be a finite number"},
		{"NaN", "prose_comparison", "NaN", "must be a finite number"},
		{"Inf", "prose_comparison", "Inf", "must be a finite number"},
		{"fraction literal", "prose_comparison", "1/2", "must be a finite number"},
		{"leading whitespace", "max_sentence_length", " 18", "must be a finite number"},
		{"trailing whitespace", "max_sentence_length", "18 ", "must be a finite number"},
		{"leading plus", "max_sentence_length", "+18", "must be a finite number"},
		{"hex", "max_sentence_length", "0x10", "must be a finite number"},
		{"underscore", "max_sentence_length", "1_000", "must be a finite number"},
		{"leading zero", "max_sentence_length", "01", "must be a finite number"},
		{"leading dot", "prose_comparison", ".5", "must be a finite number"},
		{"trailing dot", "prose_comparison", "1.", "must be a finite number"},
		{"incomplete exp", "max_sentence_length", "1e", "must be a finite number"},
		{"float overflow", "prose_comparison", "1e500", "must be a finite number"},
		{"float out of range", "list_as_prose", "100.5", "outside its valid range"},
		{"int64 overflow +1", "max_sentence_length", "9223372036854775808", "outside its valid range"},
		{"scientific int64 overflow", "max_sentence_length", "9.223372036854775808e18", "outside its valid range"},
		{"huge integer", "max_sentence_length", "99999999999999999999999999999", "outside its valid range"},
		{"hostile positive exponent", "max_sentence_length", "1e99999999", "outside its valid range"},
		{"hostile huge exponent", "max_sentence_length", "1e99999999999999999999999", "outside its valid range"},
		{"negative int", "max_sentence_length", "-1", "outside its valid range"},
		{"negative fraction", "max_sentence_length", "-1.5", "outside its valid range"},
		{"fraction above 2^53", "max_sentence_length", "9007199254740993.5", "must be a whole number"},
		{"scientific fraction", "max_sentence_length", "1200e-3", "must be a whole number"},
		{"hostile negative exponent", "max_sentence_length", "1e-99999999", "must be a whole number"},
		{"long compensating exp fraction", "max_sentence_length", json.Number("9007199254740993" + strings.Repeat("0", 100000) + "e-100001"), "must be a whole number"},
		{"long compensating exp overflow", "max_sentence_length", json.Number("9007199254740993" + strings.Repeat("0", 100000) + "e-99990"), "outside its valid range"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewEdit(map[string]any{tc.key: tc.raw}, nil)
			var usageErr *UsageError
			if !errors.As(err, &usageErr) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewEdit(%s=%q) err = %v, want UsageError containing %q", tc.key, tc.raw, err, tc.want)
			}
		})
	}
}

func TestCanonicalJSONInt64(t *testing.T) {
	longCompensating := "9007199254740993" + strings.Repeat("0", 100000) + "e-100000"
	if got, ok := CanonicalJSONInt64(longCompensating); !ok || got != 9007199254740993 {
		t.Fatalf("CanonicalJSONInt64(longCompensating) = (%d, %v), want (9007199254740993, true)", got, ok)
	}
	if got, ok := CanonicalJSONInt64("-0.0"); !ok || got != 0 {
		t.Fatalf("CanonicalJSONInt64(-0.0) = (%d, %v), want (0, true)", got, ok)
	}
	for _, bad := range []string{"", "9223372036854775808", "9007199254740993.5", "1e99999999", "1e-99999999", `"50"`, "true"} {
		if got, ok := CanonicalJSONInt64(bad); ok {
			t.Errorf("CanonicalJSONInt64(%q) = (%d, true), want (_, false)", bad, got)
		}
	}
}
