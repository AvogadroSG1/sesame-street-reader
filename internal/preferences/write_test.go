package preferences

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func authoringHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	return home
}

func TestTemplateInitAndKeepEntries(t *testing.T) {
	home := authoringHome(t)
	path, created, err := Init(WriteScope{})
	if err != nil || !created {
		t.Fatalf("Init: %s %v %v", path, created, err)
	}
	values, err := ParseFile(path)
	if err != nil || len(values) != 0 {
		t.Fatalf("template values: %v, %v", values, err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, metric := range Metrics {
		_, leaf, nested := strings.Cut(metric.Key, ".")
		if !nested {
			leaf = metric.Key
		}
		if !strings.Contains(string(contents), "# "+leaf+" = <") {
			t.Errorf("missing %s", metric.Key)
		}
	}
	if !strings.Contains(string(contents), "do not preserve comments") {
		t.Fatal("missing rewrite warning")
	}
	_, created, err = Init(WriteScope{})
	if err != nil || created {
		t.Fatalf("existing: %v %v", created, err)
	}
	project := filepath.Join(home, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	visible := filepath.Join(project, filename)
	if err := os.Mkdir(visible, 0o755); err != nil {
		t.Fatal(err)
	}
	got, created, err := Init(WriteScope{Dir: project, DirSet: true})
	if err != nil || created || got != visible {
		t.Fatalf("existing directory: %s %v %v", got, created, err)
	}
	if err := os.Remove(visible); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(project, "missing"), visible); err != nil {
		t.Fatal(err)
	}
	_, created, err = Init(WriteScope{Dir: project, DirSet: true})
	if err != nil || created {
		t.Fatalf("dangling symlink: %v %v", created, err)
	}
}

func TestCanonicalRoundTripAndUnset(t *testing.T) {
	home := authoringHome(t)
	project := filepath.Join(home, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	scope := WriteScope{Dir: project, DirSet: true}
	path, err := Set(scope, []string{"entity_layer_churn.transition_rate=0.35", "max_sentence_length=28", "paragraph_length.max=90", "mtld=80", "mean_sentence_length=18.5", "flesch_kincaid_grade=-3", "list_as_prose=-0.0"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "[targets]\nmean_sentence_length = 18.5\nflesch_kincaid_grade = -3.0\nmax_sentence_length = 28\nmtld = 80.0\nlist_as_prose = 0.0\n\n[targets.paragraph_length]\nmax = 90\n\n[targets.entity_layer_churn]\ntransition_rate = 0.35\n"
	if string(data) != want {
		t.Fatalf("canonical:\n%s\nwant:\n%s", data, want)
	}
	values, err := ParseFile(path)
	if err != nil || !reflect.DeepEqual(values, map[string]any{"entity_layer_churn.transition_rate": 0.35, "max_sentence_length": int64(28), "paragraph_length.max": int64(90), "mtld": 80.0, "mean_sentence_length": 18.5, "flesch_kincaid_grade": -3.0, "list_as_prose": 0.0}) {
		t.Fatalf("round trip: %v %v", values, err)
	}
	_, changed, err := Unset(scope, []string{"paragraph_length", "entity_layer_churn"}, false)
	if err != nil || !changed {
		t.Fatalf("unset composite: %v %v", changed, err)
	}
	values, err = ParseFile(path)
	if err != nil || len(values) != 5 {
		t.Fatalf("remaining: %v %v", values, err)
	}
	before, _ := os.ReadFile(path)
	_, changed, err = Unset(scope, []string{"paragraph_length"}, false)
	after, _ := os.ReadFile(path)
	if err != nil || changed || string(before) != string(after) {
		t.Fatalf("no-op rewrote file: %v %v", changed, err)
	}
	_, changed, err = Unset(scope, nil, true)
	if err != nil || !changed {
		t.Fatalf("unset all: %v %v", changed, err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "[targets]\n" {
		t.Fatalf("empty file %q", data)
	}
	_, changed, err = Unset(scope, nil, true)
	if err != nil || changed {
		t.Fatalf("empty no-op: %v %v", changed, err)
	}
}

func TestSetValidationIsAtomic(t *testing.T) {
	authoringHome(t)
	path, err := Set(WriteScope{}, []string{"mtld=50"})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	for _, args := range [][]string{{}, {"bad"}, {"=1"}, {"mtld="}, {"MTLD=2"}, {"paragraph_length=1"}, {"mtld=1", "mtld=2"}, {"mtld=30", "max_sentence_length=28.0"}, {"max_sentence_length=-1"}, {"max_sentence_length=0x12"}, {"max_sentence_length=0x1F"}, {"max_sentence_length=9_0"}, {"mtld=0x1p4"}, {"mtld=1_000"}, {"mtld=5_0.0"}, {"mtld= 5"}, {"mtld=5 "}, {"mtld=1e"}, {"nominalization_density=101"}, {"entity_layer_churn.transition_rate=1.1"}, {"mtld=NaN"}, {"mtld=+Inf"}, {"mtld=-Inf"}} {
		_, err := Set(WriteScope{}, args)
		var usage *UsageError
		if !errors.As(err, &usage) {
			t.Errorf("%v: expected usage error, got %v", args, err)
		}
		after, _ := os.ReadFile(path)
		if string(after) != string(before) {
			t.Fatalf("%v modified file", args)
		}
	}
	for _, tt := range []struct {
		keys []string
		all  bool
	}{{nil, false}, {[]string{"mtld"}, true}, {[]string{"MTLD"}, false}, {[]string{"mtld", "mtld"}, false}, {[]string{"paragraph_length", "paragraph_length"}, false}} {
		_, _, err := Unset(WriteScope{}, tt.keys, tt.all)
		var usage *UsageError
		if !errors.As(err, &usage) {
			t.Errorf("unset %v: %v", tt, err)
		}
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatal("invalid unset modified file")
	}
	_, err = Set(WriteScope{}, []string{"mtld=" + strings.Repeat("9", 400)})
	if err == nil {
		t.Fatal("overflow accepted")
	}

	// Invalid set assignments and unset of a missing file leave no new config directory.
	freshHome := authoringHome(t)
	userDir := filepath.Join(freshHome, "config", "sesame-street-reader")
	if _, err := Set(WriteScope{}, []string{"mtld=bad"}); err == nil {
		t.Fatal("accepted invalid user set")
	}
	if _, err := os.Lstat(userDir); !os.IsNotExist(err) {
		t.Fatalf("invalid user set created directory: %v", err)
	}
	if _, changed, err := Unset(WriteScope{}, []string{"mtld"}, false); err != nil || changed {
		t.Fatalf("missing user unset = %v, %v", changed, err)
	}
	if _, err := os.Lstat(userDir); !os.IsNotExist(err) {
		t.Fatalf("missing user unset created directory: %v", err)
	}
	proj := filepath.Join(freshHome, "fresh-project")
	if err := os.Mkdir(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	projHidden := filepath.Join(proj, ".sesame-street-reader")
	if _, err := Set(WriteScope{DirSet: true, Dir: proj}, []string{"max_sentence_length=0x1F"}); err == nil {
		t.Fatal("accepted hex integer in set")
	}
	if _, err := os.Lstat(projHidden); !os.IsNotExist(err) {
		t.Fatalf("invalid project set created directory: %v", err)
	}
	if _, changed, err := Unset(WriteScope{DirSet: true, Dir: proj}, []string{"mtld"}, false); err != nil || changed {
		t.Fatalf("missing project unset = %v, %v", changed, err)
	}
	if _, err := os.Lstat(projHidden); !os.IsNotExist(err) {
		t.Fatalf("missing project unset created directory: %v", err)
	}
}

func TestReachAndPlacement(t *testing.T) {
	home := authoringHome(t)
	project := filepath.Join(home, "work")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	userDir := filepath.Join(home, "config", "sesame-street-reader")
	_, _, err := Init(WriteScope{DirSet: true, Dir: userDir})
	var usageErr *UsageError
	if !errors.As(err, &usageErr) {
		t.Fatalf("missing user directory: expected usage error, got %v", err)
	}
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(home, "config-link")
	if err := os.Symlink(userDir, alias); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []WriteScope{{DirSet: true}, {User: true, DirSet: true, Dir: project}, {Visible: true}, {DirSet: true, Dir: home}, {DirSet: true, Dir: userDir}, {DirSet: true, Dir: alias}} {
		_, _, err := Init(scope)
		var usage *UsageError
		if !errors.As(err, &usage) {
			t.Errorf("%+v: expected usage error, got %v", scope, err)
		}
	}
	if err := os.Mkdir(filepath.Join(home, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, created, err := Init(WriteScope{DirSet: true, Dir: home}); err != nil || !created {
		t.Fatalf("git home: %v %v", created, err)
	}
	for _, path := range []string{filepath.Join(home, "missing"), filepath.Join(home, "file")} {
		if strings.HasSuffix(path, "file") {
			if err := os.WriteFile(path, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if _, _, err := Init(WriteScope{DirSet: true, Dir: path}); err == nil {
			t.Errorf("%s accepted", path)
		}
	}
	scope := WriteScope{DirSet: true, Dir: project}
	path, changed, err := Unset(scope, []string{"mtld"}, false)
	if err != nil || changed {
		t.Fatalf("missing unset: %v %v", changed, err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("created missing target: %v", err)
	}
	path, _, err = Init(scope)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Set(WriteScope{DirSet: true, Dir: project, Visible: true}, []string{"mtld=1"}); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("hidden visible conflict: %v", err)
	}
	visible := filepath.Join(project, filename)
	if err := os.Mkdir(visible, 0o755); err != nil {
		t.Fatal(err)
	}
	_, _, err = Init(scope)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), visible) {
		t.Fatalf("collision: %v", err)
	}
}

func TestWriteAtomicFailureAndSymlink(t *testing.T) {
	home := authoringHome(t)
	target := filepath.Join(home, "directory")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(target, "marker")
	if err := os.WriteFile(marker, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeCanonical(target, map[string]any{"mtld": 1.0}, nil); err == nil {
		t.Fatal("rename onto directory succeeded")
	}
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != "untouched" {
		t.Fatalf("marker changed: %q %v", data, err)
	}
	matches, _ := filepath.Glob(filepath.Join(home, ".cogload-preferences-*.tmp"))
	if len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v", matches)
	}
	file := filepath.Join(home, "actual.toml")
	initial := "[targets]\nmtld = 1\n"
	if err := os.WriteFile(file, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(home, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(project, filename)
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	scope := WriteScope{DirSet: true, Dir: project}
	for name, op := range map[string]func() error{
		"set":   func() error { _, err := Set(scope, []string{"mtld=2"}); return err },
		"unset": func() error { _, _, err := Unset(scope, []string{"mtld"}, false); return err },
	} {
		if err := op(); err == nil || !strings.Contains(err.Error(), "is a symlink; refusing to write") {
			t.Fatalf("%s on valid leaf symlink error = %v", name, err)
		}
	}
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link replaced: %v %v", info, err)
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != initial {
		t.Fatalf("destination modified: %q %v", got, err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "missing.toml"), link); err != nil {
		t.Fatal(err)
	}
	for name, op := range map[string]func() error{
		"set":   func() error { _, err := Set(scope, []string{"mtld=2"}); return err },
		"unset": func() error { _, _, err := Unset(scope, []string{"mtld"}, false); return err },
	} {
		if err := op(); err == nil || !strings.Contains(err.Error(), "is a symlink; refusing to write") {
			t.Fatalf("%s on dangling leaf symlink error = %v", name, err)
		}
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("dangling link changed: %v %v", info, err)
	}
}

func TestWritePermissionsAndUmask(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes and umask do not apply on Windows")
	}
	if os.Getenv("PREFERENCES_UMASK_CHILD") == "1" {
		authoringHome(t)
		path, err := Set(WriteScope{}, []string{"mtld=1"})
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("created mode: %v %v", info, err)
		}
		if _, err := Set(WriteScope{}, []string{"mtld=2"}); err != nil {
			t.Fatal(err)
		}
		info, err = os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("rewritten mode: %v %v", info, err)
		}
		if _, changed, err := Unset(WriteScope{}, []string{"mtld"}, false); err != nil || !changed {
			t.Fatalf("unset: %v %v", changed, err)
		}
		info, err = os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("unset mode: %v %v", info, err)
		}
		return
	}
	cmd := exec.Command("sh", "-c", `umask 077; exec "$1" -test.run '^TestWritePermissionsAndUmask$'`, "sh", os.Args[0])
	cmd.Env = append(os.Environ(), "PREFERENCES_UMASK_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("umask subprocess: %v\n%s", err, out)
	}
}

func TestWriteRejectsManagedParentLinksInvalidTOMLAndOversized(t *testing.T) {
	home := authoringHome(t)
	outside := filepath.Join(home, "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatal(err)
	}

	// Project managed parent (.sesame-street-reader) symlink or non-dir is rejected
	// even when --visible is requested.
	for _, kind := range []string{"valid-link", "dangling-link", "regular-file"} {
		t.Run("project-parent/"+kind, func(t *testing.T) {
			proj := filepath.Join(home, "proj-"+kind)
			if err := os.Mkdir(proj, 0o755); err != nil {
				t.Fatal(err)
			}
			managed := filepath.Join(proj, ".sesame-street-reader")
			switch kind {
			case "valid-link":
				if err := os.Symlink(outside, managed); err != nil {
					t.Fatal(err)
				}
			case "dangling-link":
				if err := os.Symlink(filepath.Join(home, "nowhere"), managed); err != nil {
					t.Fatal(err)
				}
			case "regular-file":
				if err := os.WriteFile(managed, []byte("not-a-dir"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for _, visible := range []bool{false, true} {
				scope := WriteScope{DirSet: true, Dir: proj, Visible: visible}
				if _, _, err := Init(scope); err == nil || !strings.Contains(err.Error(), "must be a real directory") {
					t.Errorf("Init(visible=%v) = %v; want real directory error", visible, err)
				}
				if _, err := Set(scope, []string{"mtld=50"}); err == nil || !strings.Contains(err.Error(), "must be a real directory") {
					t.Errorf("Set(visible=%v) = %v; want real directory error", visible, err)
				}
				if _, _, err := Unset(WriteScope{DirSet: true, Dir: proj}, []string{"mtld"}, false); err == nil || !strings.Contains(err.Error(), "must be a real directory") {
					t.Errorf("Unset = %v; want real directory error", err)
				}
			}
			if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
				t.Fatalf("outside directory modified: %v %v", entries, err)
			}
		})
	}

	// User managed parent (<config dir>/sesame-street-reader) symlink or non-dir is rejected.
	for _, kind := range []string{"valid-link", "dangling-link", "regular-file"} {
		t.Run("user-parent/"+kind, func(t *testing.T) {
			cfg := filepath.Join(home, "xdg-"+kind)
			if err := os.Mkdir(cfg, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("XDG_CONFIG_HOME", cfg)
			managed := filepath.Join(cfg, "sesame-street-reader")
			switch kind {
			case "valid-link":
				if err := os.Symlink(outside, managed); err != nil {
					t.Fatal(err)
				}
			case "dangling-link":
				if err := os.Symlink(filepath.Join(home, "nowhere"), managed); err != nil {
					t.Fatal(err)
				}
			case "regular-file":
				if err := os.WriteFile(managed, []byte("not-a-dir"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, _, err := Init(WriteScope{}); err == nil || !strings.Contains(err.Error(), "must be a real directory") {
				t.Errorf("Init user = %v; want real directory error", err)
			}
			if _, err := Set(WriteScope{}, []string{"mtld=50"}); err == nil || !strings.Contains(err.Error(), "must be a real directory") {
				t.Errorf("Set user = %v; want real directory error", err)
			}
			if _, _, err := Unset(WriteScope{}, []string{"mtld"}, false); err == nil || !strings.Contains(err.Error(), "must be a real directory") {
				t.Errorf("Unset user = %v; want real directory error", err)
			}
		})
	}

	t.Run("explicit-dir-and-xdg-aliases", func(t *testing.T) {
		realDir := filepath.Join(home, "real-proj")
		dirAlias := filepath.Join(home, "proj-alias")
		if err := os.Mkdir(realDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(realDir, dirAlias); err != nil {
			t.Fatal(err)
		}
		if _, err := Set(WriteScope{DirSet: true, Dir: dirAlias}, []string{"mtld=1e-05", "mean_sentence_length=1e+21", "flesch_kincaid_grade=20.0"}); err != nil {
			t.Fatalf("Set via --dir alias: %v", err)
		}
		loaded, err := ParseFile(filepath.Join(realDir, ".sesame-street-reader", filename))
		if err != nil || loaded["mtld"] != 1e-5 || loaded["mean_sentence_length"] != 1e21 || loaded["flesch_kincaid_grade"] != 20.0 {
			t.Fatalf("reloaded compact floats = %#v, %v", loaded, err)
		}
		raw, err := os.ReadFile(filepath.Join(realDir, ".sesame-street-reader", filename))
		if err != nil {
			t.Fatal(err)
		}
		wantCanonical := "[targets]\nmean_sentence_length = 1e+21\nflesch_kincaid_grade = 20.0\nmtld = 1e-05\n"
		if string(raw) != wantCanonical {
			t.Fatalf("canonical compact floats:\n%s\nwant:\n%s", raw, wantCanonical)
		}

		realXDG := filepath.Join(home, "real-xdg")
		xdgAlias := filepath.Join(home, "xdg-alias")
		if err := os.Mkdir(realXDG, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(realXDG, xdgAlias); err != nil {
			t.Fatal(err)
		}
		t.Setenv("XDG_CONFIG_HOME", xdgAlias)
		if _, err := Set(WriteScope{}, []string{"mtld=55"}); err != nil {
			t.Fatalf("Set via XDG alias: %v", err)
		}
	})

	t.Run("invalid-toml-unchanged", func(t *testing.T) {
		badDir := filepath.Join(home, "bad-toml")
		if err := os.Mkdir(badDir, 0o755); err != nil {
			t.Fatal(err)
		}
		badPath := filepath.Join(badDir, filename)
		badBytes := "[targets]\nparagraph_length = { mean = 65 }\nparagraph_length.max = 90\n"
		if err := os.WriteFile(badPath, []byte(badBytes), 0o600); err != nil {
			t.Fatal(err)
		}
		badScope := WriteScope{DirSet: true, Dir: badDir}
		if _, err := Set(badScope, []string{"mtld=50"}); err == nil || !strings.Contains(err.Error(), badPath) {
			t.Fatalf("Set on invalid inline-table extension = %v; want error naming %s", err, badPath)
		}
		if _, _, err := Unset(badScope, []string{"mtld"}, false); err == nil || !strings.Contains(err.Error(), badPath) {
			t.Fatalf("Unset on invalid inline-table extension = %v; want error naming %s", err, badPath)
		}
		if after, err := os.ReadFile(badPath); err != nil || string(after) != badBytes {
			t.Fatalf("invalid file modified: %q %v", after, err)
		}
	})

	t.Run("oversized-unchanged", func(t *testing.T) {
		bigDir := filepath.Join(home, "oversized")
		if err := os.Mkdir(bigDir, 0o755); err != nil {
			t.Fatal(err)
		}
		bigPath := filepath.Join(bigDir, filename)
		body := "[targets]\nmtld = 50\n"
		bigBytes := body + "#" + strings.Repeat("a", (1<<20)-len(body)-1) + "\n"
		if err := os.WriteFile(bigPath, []byte(bigBytes), 0o600); err != nil {
			t.Fatal(err)
		}
		bigScope := WriteScope{DirSet: true, Dir: bigDir}
		if _, err := Set(bigScope, []string{"mtld=60"}); err == nil || !strings.Contains(err.Error(), bigPath) || !strings.Contains(err.Error(), "1048576") {
			t.Fatalf("Set on oversized = %v; want path and 1048576", err)
		}
		if _, _, err := Unset(bigScope, []string{"mtld"}, false); err == nil || !strings.Contains(err.Error(), bigPath) || !strings.Contains(err.Error(), "1048576") {
			t.Fatalf("Unset on oversized = %v; want path and 1048576", err)
		}
		if after, err := os.ReadFile(bigPath); err != nil || string(after) != bigBytes {
			t.Fatalf("oversized file modified: len=%d err=%v", len(after), err)
		}
	})
}

func TestWriteConcurrentPlacementCleanup(t *testing.T) {
	home := authoringHome(t)
	dir := filepath.Join(home, "project")
	if err := os.MkdirAll(filepath.Join(dir, ".sesame-street-reader"), 0o755); err != nil {
		t.Fatal(err)
	}
	hidden := filepath.Join(dir, ".sesame-street-reader", filename)
	visible := filepath.Join(dir, filename)
	for _, path := range []string{hidden, visible} {
		if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	info, err := os.Stat(hidden)
	if err != nil {
		t.Fatal(err)
	}
	err = (WriteScope{DirSet: true, Dir: dir}).checkPlacement(hidden, info)
	if err == nil || !strings.Contains(err.Error(), hidden) || !strings.Contains(err.Error(), visible) {
		t.Fatalf("collision: %v", err)
	}
	if _, err := os.Lstat(hidden); !os.IsNotExist(err) {
		t.Fatalf("created entry remains: %v", err)
	}
	data, err := os.ReadFile(visible)
	if err != nil || string(data) != "keep" {
		t.Fatalf("rival changed: %q %v", data, err)
	}
}

func TestReachCaseInsensitiveMissingUserDirectory(t *testing.T) {
	home := authoringHome(t)
	config := filepath.Join(home, "config")
	if err := os.Mkdir(config, 0o755); err != nil {
		t.Fatal(err)
	}
	upper := filepath.Join(config, "SESAME-STREET-READER")
	_, _, err := Init(WriteScope{DirSet: true, Dir: upper})
	var usage *UsageError
	if caseInsensitiveDir(config) {
		if !errors.As(err, &usage) || !strings.Contains(err.Error(), "--user") {
			t.Fatalf("case-folded path: %v", err)
		}
	} else if err == nil || errors.As(err, &usage) {
		t.Fatalf("case-sensitive missing path: %v", err)
	}
}

func TestWriteResolvedParentDirectory(t *testing.T) {
	home := authoringHome(t)
	first, second := filepath.Join(home, "first"), filepath.Join(home, "second")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filename), []byte("[targets]\nmtld = 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(home, "link")
	if err := os.Symlink(first, link); err != nil {
		t.Fatal(err)
	}
	values, resolved, info, err := readTarget(filepath.Join(link, filename))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(second, link); err != nil {
		t.Fatal(err)
	}
	values["mtld"] = 3.0
	if _, err := writeCanonical(resolved, values, info); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]float64{first: 3, second: 1} {
		got, err := ParseFile(filepath.Join(dir, filename))
		if err != nil || got["mtld"] != want {
			t.Fatalf("%s: %v %v", dir, got, err)
		}
	}
	missing := filepath.Join(link, "new.toml")
	_, resolved, info, err = readTarget(missing)
	if err != nil || info != nil {
		t.Fatalf("missing: %v %v", info, err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(first, link); err != nil {
		t.Fatal(err)
	}
	if _, err := writeCanonical(resolved, map[string]any{"mtld": 4.0}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(second, "new.toml")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(first, "new.toml")); !os.IsNotExist(err) {
		t.Fatalf("created in retargeted directory: %v", err)
	}
}

func TestWriteRejectsChangedDestination(t *testing.T) {
	home := authoringHome(t)
	for _, kind := range []string{"removed", "replaced", "symlink", "appeared"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(home, kind)
			var info os.FileInfo
			if kind != "appeared" {
				if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
					t.Fatal(err)
				}
				old, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = old.Close() }()
				info, err = os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				// Capture the file ID while the old file exists; Windows loads it lazily.
				_ = os.SameFile(info, info)
				if runtime.GOOS == "windows" {
					// Windows cannot remove a file that is still open.
					_ = old.Close()
				}
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
			switch kind {
			case "replaced", "appeared":
				if err := os.WriteFile(path, []byte("new"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Symlink(filepath.Join(home, "elsewhere"), path); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := writeCanonical(path, map[string]any{"mtld": 1.0}, info); err == nil {
				t.Fatalf("accepted %s destination", kind)
			}
			if kind == "replaced" || kind == "appeared" {
				data, err := os.ReadFile(path)
				if err != nil || string(data) != "new" {
					t.Fatalf("changed replacement: %q %v", data, err)
				}
			}
		})
	}
}

// setHome points the home directory at home on every OS: HOME on Unix and
// USERPROFILE, which os.UserHomeDir reads, on Windows.
func setHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}
