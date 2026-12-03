//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package preferences

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestNonregularFIFODoesNotBlock(t *testing.T) {
	if os.Getenv("PREFERENCES_FIFO_CHILD") == "1" {
		home := authoringHome(t)
		dir := filepath.Join(home, "project")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, filename)
		if err := syscall.Mkfifo(path, 0o600); err != nil {
			t.Fatalf("mkfifo: %v", err)
		}
		if _, err := ParseFile(path); err == nil {
			t.Fatal("ParseFile accepted FIFO")
		}
		scope := WriteScope{DirSet: true, Dir: dir}
		if _, err := Set(scope, []string{"mtld=1"}); err == nil {
			t.Fatal("Set accepted FIFO")
		}
		if _, _, err := Unset(scope, []string{"mtld"}, false); err == nil {
			t.Fatal("Unset accepted FIFO")
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestNonregularFIFODoesNotBlock$")
	cmd.Env = append(os.Environ(), "PREFERENCES_FIFO_CHILD=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("FIFO check timed out: %v\n%s", ctx.Err(), out)
	}
	if err != nil {
		t.Fatalf("FIFO subprocess failed: %v\n%s", err, out)
	}
}
