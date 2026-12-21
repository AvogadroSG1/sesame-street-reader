//go:build unix

package grants_test

import (
	"errors"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

func TestWritableAnywhereBoundRejectsFIFO(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "pipe")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	set, err := grants.New(t.TempDir(), grants.Folders{WritableAnywhere: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	resolved, err := set.Resolve(fifo)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := resolved.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()
	if _, err := bound.ReadFile(fifo, 1024); !errors.Is(err, grants.ErrNotRegular) {
		t.Errorf("ReadFile on FIFO = %v, want ErrNotRegular", err)
	}
}
