package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The bundled uv pins. The Windows pin predates the MCPB Bundles and belongs to
// scripts/release-windows. The macOS pin sits beside it, and the two MUST name
// the same uv version.
const (
	windowsPinFile = "packaging/windows/uv.env"
	macosPinFile   = "packaging/macos/uv.env"
	// uvWindowsArchive and uvDarwinArchive are the official uv release assets.
	uvWindowsArchive = "uv-x86_64-pc-windows-msvc.zip"
	uvDarwinArchive  = "uv-aarch64-apple-darwin.tar.gz"
)

// uvLicences are vendored beside the Windows pin. Both bundles ship them.
var uvLicences = []string{"LICENSE-MIT", "LICENSE-APACHE"}

// minUVVersion is the oldest uv the Sidecar provisioning supports. It mirrors
// scripts/release-windows, which owns the Windows pin.
var minUVVersion = [3]int{0, 6, 8}

var (
	envKeyPattern   = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	envValuePattern = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)
	semverPattern   = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	sha256Pattern   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// pins is the uv both bundles ship: one version, one verified archive hash per
// platform, and the licences vendored beside the Windows pin.
type pins struct {
	Version       string
	WindowsSHA256 string // of uv-x86_64-pc-windows-msvc.zip
	DarwinSHA256  string // of uv-aarch64-apple-darwin.tar.gz
	Licences      []string
}

// loadPins reads both pin files under root and fails when they drift: when
// either is invalid, when their UV_VERSION values differ, or when a vendored
// licence is missing or empty.
func loadPins(root string) (pins, error) {
	winPath := filepath.Join(root, filepath.FromSlash(windowsPinFile))
	macPath := filepath.Join(root, filepath.FromSlash(macosPinFile))
	win, err := loadPinFile(winPath, "UV_ZIP_SHA256")
	if err != nil {
		return pins{}, err
	}
	mac, err := loadPinFile(macPath, "UV_TGZ_SHA256")
	if err != nil {
		return pins{}, err
	}
	if win.version != mac.version {
		return pins{}, fmt.Errorf("the uv pins drifted: %s pins uv %s but %s pins uv %s; bump both files in one pull request",
			windowsPinFile, win.version, macosPinFile, mac.version)
	}
	p := pins{Version: win.version, WindowsSHA256: win.hash, DarwinSHA256: mac.hash}
	for _, name := range uvLicences {
		licence := filepath.Join(filepath.Dir(winPath), name)
		info, err := os.Stat(licence)
		switch {
		case err != nil:
			return pins{}, fmt.Errorf("vendored uv licence: %w", err)
		case !info.Mode().IsRegular():
			return pins{}, fmt.Errorf("vendored uv licence %s is not a regular file", licence)
		case info.Size() == 0:
			return pins{}, fmt.Errorf("vendored uv licence %s is empty", licence)
		}
		p.Licences = append(p.Licences, licence)
	}
	return p, nil
}

type pinFile struct{ version, hash string }

// loadPinFile parses one pin file, which holds UV_VERSION and hashKey.
func loadPinFile(path, hashKey string) (pinFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return pinFile{}, err
	}
	vars, err := parseEnv(data, "UV_VERSION", hashKey)
	if err != nil {
		return pinFile{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := checkUVVersion(vars["UV_VERSION"]); err != nil {
		return pinFile{}, fmt.Errorf("%s: UV_VERSION: %w", path, err)
	}
	if err := checkSHA256(vars[hashKey]); err != nil {
		return pinFile{}, fmt.Errorf("%s: %s: %w", path, hashKey, err)
	}
	return pinFile{version: vars["UV_VERSION"], hash: vars[hashKey]}, nil
}

// parseEnv parses shell-sourceable KEY=VALUE lines. Blank lines and lines
// starting with # are ignored. Values are literals without quotes, spaces or
// expansions, so sourcing the file and this parser always agree. Only the
// named keys are accepted, each exactly once.
func parseEnv(data []byte, keys ...string) (map[string]string, error) {
	if bytes.HasPrefix(data, []byte("\xEF\xBB\xBF")) {
		return nil, errors.New("starts with a UTF-8 byte-order mark; save it as UTF-8 without BOM")
	}
	known := map[string]bool{}
	for _, k := range keys {
		known[k] = true
	}
	vars := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		switch {
		case !ok:
			return nil, fmt.Errorf("line %d: want KEY=VALUE, got %q", n, line)
		case !envKeyPattern.MatchString(key):
			return nil, fmt.Errorf("line %d: invalid key %q", n, key)
		case !known[key]:
			return nil, fmt.Errorf("line %d: unknown key %s", n, key)
		case !envValuePattern.MatchString(value):
			return nil, fmt.Errorf("line %d: %s value %q must be a literal without quotes or spaces", n, key, value)
		}
		if _, dup := vars[key]; dup {
			return nil, fmt.Errorf("line %d: duplicate key %s", n, key)
		}
		vars[key] = value
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for _, key := range keys {
		if _, ok := vars[key]; !ok {
			return nil, fmt.Errorf("missing %s", key)
		}
	}
	return vars, nil
}

// checkUVVersion requires a plain X.Y.Z semver at or above minUVVersion.
func checkUVVersion(v string) error {
	m := semverPattern.FindStringSubmatch(v)
	if m == nil {
		return fmt.Errorf("%q is not a X.Y.Z version", v)
	}
	for i, min := range minUVVersion {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return fmt.Errorf("%q: %w", v, err)
		}
		if n != min {
			if n < min {
				return fmt.Errorf("%s is older than the minimum %d.%d.%d", v, minUVVersion[0], minUVVersion[1], minUVVersion[2])
			}
			return nil
		}
	}
	return nil
}

var errBadSHA256 = errors.New("want 64 lowercase hex characters")

func checkSHA256(h string) error {
	if !sha256Pattern.MatchString(h) {
		return fmt.Errorf("%q: %w", h, errBadSHA256)
	}
	return nil
}

func runCheckUVPins(args []string, stdout io.Writer) error {
	fs := newFlagSet("check-uv-pins")
	root := fs.String("root", ".", "repository root holding packaging/")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	p, err := loadPins(*root)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "uv %s: %s sha256 %s, %s sha256 %s\n",
		p.Version, uvWindowsArchive, p.WindowsSHA256, uvDarwinArchive, p.DarwinSHA256)
	return err
}
