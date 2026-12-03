//go:build unix

package preferences_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func TestUnixWritableDirectoryCeiling(t *testing.T) {
	home, config := isolatedHome(t)
	user := writeFile(t, userPath(config), "targets.mtld = 80\n")

	for _, tc := range []struct {
		name string
		mode os.FileMode
	}{
		{"group-writable", 0o775},
		{"other-writable", 0o757},
		{"world-writable", 0o777},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shared := filepath.Join(home, tc.name)
			if err := os.MkdirAll(shared, 0o755); err != nil {
				t.Fatal(err)
			}
			// Put both a .git marker and a config in the shared directory;
			// neither may be trusted.
			writeFile(t, filepath.Join(shared, ".git", "HEAD"), "ref: refs/heads/main\n")
			writeFile(t, filepath.Join(shared, filename), "targets.mean_sentence_length = 99\n")

			// A private directory directly inside the shared ancestor does not
			// trust the shared ancestor's .git or config, falling back to local only.
			mid := filepath.Join(shared, "mid")
			leaf := filepath.Join(mid, "leaf")
			writeFile(t, filepath.Join(mid, filename), "targets.max_sentence_length = 44\n")
			localCfg := writeFile(t, filepath.Join(leaf, filename), "targets.clauses_per_t_unit = 1.8\n")
			doc := writeFile(t, filepath.Join(leaf, "doc.md"), "text")

			// A repo rooted below the shared directory still cascades within itself.
			repo := filepath.Join(shared, "repo")
			repoSub := filepath.Join(repo, "docs")
			writeFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
			repoCfg := writeFile(t, filepath.Join(repo, filename), "targets.mean_sentence_length = 18\n")
			subCfg := writeFile(t, filepath.Join(repoSub, filename), "targets.max_sentence_length = 28\n")
			repoDoc := writeFile(t, filepath.Join(repoSub, "doc.md"), "text")

			// A document directly in the shared directory does not load the shared config.
			sharedDoc := writeFile(t, filepath.Join(shared, "doc.md"), "text")

			if err := os.Chmod(shared, tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(shared, 0o755) })

			got, err := preferences.LoadForPath(doc)
			if err != nil {
				t.Fatal(err)
			}
			wantFiles := []preferences.File{
				{Source: "user", Path: user},
				{Source: "project", Path: localCfg},
			}
			if !reflect.DeepEqual(got.Files, wantFiles) {
				t.Fatalf("leaf under shared files = %#v, want %#v", got.Files, wantFiles)
			}
			requireTarget(t, got, "mtld", float64(80), "user", user)
			requireTarget(t, got, "clauses_per_t_unit", 1.8, "project", localCfg)
			if _, ok := got.Get("mean_sentence_length"); ok {
				t.Error("loaded config from writable ancestor")
			}
			if _, ok := got.Get("max_sentence_length"); ok {
				t.Error("loaded intermediate config when writable ancestor blocked boundary")
			}

			gotRepo, err := preferences.LoadForPath(repoDoc)
			if err != nil {
				t.Fatal(err)
			}
			wantRepoFiles := []preferences.File{
				{Source: "user", Path: user},
				{Source: "project", Path: repoCfg},
				{Source: "project", Path: subCfg},
			}
			if !reflect.DeepEqual(gotRepo.Files, wantRepoFiles) {
				t.Fatalf("repo under shared files = %#v, want %#v", gotRepo.Files, wantRepoFiles)
			}
			requireTarget(t, gotRepo, "mean_sentence_length", float64(18), "project", repoCfg)
			requireTarget(t, gotRepo, "max_sentence_length", int64(28), "project", subCfg)

			gotShared, err := preferences.LoadForPath(sharedDoc)
			if err != nil {
				t.Fatal(err)
			}
			wantSharedFiles := []preferences.File{{Source: "user", Path: user}}
			if !reflect.DeepEqual(gotShared.Files, wantSharedFiles) {
				t.Fatalf("shared dir files = %#v, want %#v", gotShared.Files, wantSharedFiles)
			}
		})
	}
}
