// Package hosttest builds the fake Codex and Pi command lines that registration
// tests run against. It is for tests only.
package hosttest

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
)

const fakePackage = "github.com/AvogadroSG1/sesame-street-reader/internal/hostreg/fakehost"

var (
	buildOnce sync.Once
	builtPath string
	buildErr  error
	buildDir  string
)

// Build compiles the fake host once per process and returns the path of the
// binary. The caller copies it under each host name with Install.
func Build() (string, error) {
	buildOnce.Do(func() {
		buildDir, buildErr = os.MkdirTemp("", "ssr-fakehost")
		if buildErr != nil {
			return
		}
		builtPath = filepath.Join(buildDir, "fakehost"+exeSuffix())
		out, err := exec.Command("go", "build", "-o", builtPath, fakePackage).CombinedOutput()
		if err != nil {
			buildErr = fmt.Errorf("build the fake host: %v\n%s", err, out)
		}
	})
	return builtPath, buildErr
}

// Cleanup removes the build output. Call it from TestMain after the run.
func Cleanup() {
	if buildDir != "" {
		_ = os.RemoveAll(buildDir)
	}
}

// Install copies the fake host into dir under name (codex or pi) and returns
// the file's path.
func Install(dir, name string) (string, error) {
	src, err := Build()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, name+exeSuffix())
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return "", err
	}
	return dst, out.Close()
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}
