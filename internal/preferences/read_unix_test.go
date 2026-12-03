//go:build unix

package preferences

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWriteDirectoryPermissionsUnderUmask022(t *testing.T) {
	if os.Getenv("PREFERENCES_DIR_UMASK_CHILD") == "1" {
		home := authoringHome(t)

		// Init creates user dir at 0700 and project hidden dir at 0755 under umask 022.
		userPath, created, err := Init(WriteScope{})
		if err != nil || !created {
			t.Fatalf("Init user: %v %v", created, err)
		}
		info, err := os.Stat(filepath.Dir(userPath))
		if err != nil || info.Mode().Perm() != 0o700 {
			t.Fatalf("init user dir mode = %o, err = %v; want 0700", info.Mode().Perm(), err)
		}

		// Set also creates a fresh user dir at 0700.
		altConfig := filepath.Join(home, "config2")
		t.Setenv("XDG_CONFIG_HOME", altConfig)
		userSetPath, err := Set(WriteScope{}, []string{"mtld=50"})
		if err != nil {
			t.Fatal(err)
		}
		info, err = os.Stat(filepath.Dir(userSetPath))
		if err != nil || info.Mode().Perm() != 0o700 {
			t.Fatalf("set user dir mode = %o, err = %v; want 0700", info.Mode().Perm(), err)
		}

		// Init creates project hidden dir at 0755.
		projInit := filepath.Join(home, "proj-init")
		if err := os.Mkdir(projInit, 0o755); err != nil {
			t.Fatal(err)
		}
		projInitPath, created, err := Init(WriteScope{DirSet: true, Dir: projInit})
		if err != nil || !created {
			t.Fatalf("Init project: %v %v", created, err)
		}
		info, err = os.Stat(filepath.Dir(projInitPath))
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Fatalf("init project dir mode = %o, err = %v; want 0755", info.Mode().Perm(), err)
		}

		// Set creates project hidden dir at 0755.
		projSet := filepath.Join(home, "proj-set")
		if err := os.Mkdir(projSet, 0o755); err != nil {
			t.Fatal(err)
		}
		projSetPath, err := Set(WriteScope{DirSet: true, Dir: projSet}, []string{"mtld=50"})
		if err != nil {
			t.Fatal(err)
		}
		info, err = os.Stat(filepath.Dir(projSetPath))
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Fatalf("set project dir mode = %o, err = %v; want 0755", info.Mode().Perm(), err)
		}

		// Existing directory modes are left unchanged.
		projExisting := filepath.Join(home, "proj-existing")
		existingHidden := filepath.Join(projExisting, ".sesame-street-reader")
		if err := os.MkdirAll(existingHidden, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(existingHidden, 0o750); err != nil {
			t.Fatal(err)
		}
		if _, err := Set(WriteScope{DirSet: true, Dir: projExisting}, []string{"mtld=60"}); err != nil {
			t.Fatal(err)
		}
		info, err = os.Stat(existingHidden)
		if err != nil || info.Mode().Perm() != 0o750 {
			t.Fatalf("existing dir mode changed to %o, err = %v; want 0750", info.Mode().Perm(), err)
		}
		return
	}
	cmd := exec.Command("sh", "-c", `umask 022; exec "$1" -test.run '^TestWriteDirectoryPermissionsUnderUmask022$'`, "sh", os.Args[0])
	cmd.Env = append(os.Environ(), "PREFERENCES_DIR_UMASK_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("dir umask subprocess: %v\n%s", err, out)
	}
}
