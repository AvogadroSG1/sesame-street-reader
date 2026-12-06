package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	defaultUVEnv = "packaging/windows/uv.env"
	// uvZipName is the uv release asset bundled into the Release Artifact.
	uvZipName = "uv-x86_64-pc-windows-msvc.zip"
)

// minUVVersion is the oldest uv the Sidecar provisioning supports.
var minUVVersion = [3]int{0, 6, 8}

var (
	envKeyPattern   = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	envValuePattern = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)
	semverPattern   = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	sha256Pattern   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// uvLicences are vendored beside uv.env and copied into the zip's uv\ folder.
var uvLicences = []string{"LICENSE-MIT", "LICENSE-APACHE"}

// uvPin is the parsed packaging/windows/uv.env.
type uvPin struct {
	Version  string
	ZipSHA   string
	Licences []string // absolute or env-relative paths of the vendored licences
}

func runCheckUVPin(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("check-uv-pin", flag.ContinueOnError)
	envPath := fs.String("env", defaultUVEnv, "path to uv.env")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	pin, err := loadUVPin(*envPath)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "uv %s %s sha256 %s\n", pin.Version, uvZipName, pin.ZipSHA)
	return err
}

// loadUVPin reads and validates uv.env and checks that the vendored licences
// beside it exist and are non-empty.
func loadUVPin(path string) (uvPin, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return uvPin{}, err
	}
	vars, err := parseEnv(data)
	if err != nil {
		return uvPin{}, fmt.Errorf("%s: %w", path, err)
	}
	pin := uvPin{Version: vars["UV_VERSION"], ZipSHA: vars["UV_ZIP_SHA256"]}
	if err := checkUVVersion(pin.Version); err != nil {
		return uvPin{}, fmt.Errorf("%s: UV_VERSION: %w", path, err)
	}
	if err := checkSHA256(pin.ZipSHA); err != nil {
		return uvPin{}, fmt.Errorf("%s: UV_ZIP_SHA256: %w", path, err)
	}
	dir := filepath.Dir(path)
	for _, name := range uvLicences {
		licence := filepath.Join(dir, name)
		info, err := os.Stat(licence)
		switch {
		case err != nil:
			return uvPin{}, fmt.Errorf("vendored uv licence: %w", err)
		case !info.Mode().IsRegular():
			return uvPin{}, fmt.Errorf("vendored uv licence %s is not a regular file", licence)
		case info.Size() == 0:
			return uvPin{}, fmt.Errorf("vendored uv licence %s is empty", licence)
		}
		pin.Licences = append(pin.Licences, licence)
	}
	return pin, nil
}

// parseEnv parses shell-sourceable KEY=VALUE lines. Blank lines and lines
// starting with # are ignored. Values must be literal (no quotes, spaces or
// expansions) so that sourcing and this parser always agree. Only the
// UV_VERSION and UV_ZIP_SHA256 keys are accepted, each exactly once.
func parseEnv(data []byte) (map[string]string, error) {
	if bytes.HasPrefix(data, []byte("\xEF\xBB\xBF")) {
		return nil, errors.New("uv.env starts with a UTF-8 byte-order mark; save it as UTF-8 without BOM")
	}
	known := map[string]bool{"UV_VERSION": true, "UV_ZIP_SHA256": true}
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
	for key := range known {
		if _, ok := vars[key]; !ok {
			return nil, fmt.Errorf("missing %s", key)
		}
	}
	return vars, nil
}

// checkUVVersion requires a plain X.Y.Z semver at or above minUVVersion.
func checkUVVersion(v string) error {
	parts, err := parseSemver(v)
	if err != nil {
		return err
	}
	for i := range parts {
		if parts[i] != minUVVersion[i] {
			if parts[i] < minUVVersion[i] {
				return fmt.Errorf("%s is older than the minimum %d.%d.%d", v, minUVVersion[0], minUVVersion[1], minUVVersion[2])
			}
			return nil
		}
	}
	return nil
}

func parseSemver(v string) ([3]int, error) {
	m := semverPattern.FindStringSubmatch(v)
	if m == nil {
		return [3]int{}, fmt.Errorf("%q is not a X.Y.Z version", v)
	}
	var parts [3]int
	for i := range parts {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return [3]int{}, fmt.Errorf("%q: %w", v, err)
		}
		parts[i] = n
	}
	return parts, nil
}

var errBadSHA256 = errors.New("want 64 lowercase hex characters")

func checkSHA256(h string) error {
	if !sha256Pattern.MatchString(h) {
		return fmt.Errorf("%q: %w", h, errBadSHA256)
	}
	return nil
}
