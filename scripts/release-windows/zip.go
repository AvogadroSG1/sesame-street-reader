package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// releaseEntry is one file of the Release Artifact.
type releaseEntry struct {
	name string // slash-separated path inside the zip
	mode os.FileMode
}

// releaseEntries is the exact, ordered content of the Release Artifact. The
// spec omits uvx.exe, uvw.exe and VERSIONINFO on purpose.
var releaseEntries = []releaseEntry{
	{name: "sesame-street-reader.exe", mode: 0o755},
	{name: "LICENSE", mode: 0o644},
	{name: "NOTICE", mode: 0o644},
	{name: "uv/uv.exe", mode: 0o755},
	{name: "uv/LICENSE-MIT", mode: 0o644},
	{name: "uv/LICENSE-APACHE", mode: 0o644},
}

// zipModTime is the fixed modification time of every entry, so that the same
// inputs always produce a byte-identical zip.
var zipModTime = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

func runAssembleZip(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("assemble-zip", flag.ContinueOnError)
	exe := fs.String("exe", "", "cross-compiled sesame-street-reader.exe")
	uvExe := fs.String("uv-exe", "", "uv.exe extracted from the verified, pinned uv zip")
	out := fs.String("out", "", "output directory for the zip and its .sha256")
	root := fs.String("root", ".", "repository root holding LICENSE, NOTICE and "+defaultUVEnv)
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *exe == "" || *uvExe == "" || *out == "" {
		return fmt.Errorf("%w: --exe, --uv-exe and --out are required", errUsage)
	}
	pin, err := loadUVPin(filepath.Join(*root, defaultUVEnv))
	if err != nil {
		return err
	}
	sources := map[string]string{
		"sesame-street-reader.exe": *exe,
		"LICENSE":                  filepath.Join(*root, "LICENSE"),
		"NOTICE":                   filepath.Join(*root, "NOTICE"),
		"uv/uv.exe":                *uvExe,
	}
	for _, licence := range pin.Licences {
		sources["uv/"+filepath.Base(licence)] = licence
	}
	data, err := buildReleaseZip(sources)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	zipPath := filepath.Join(*out, releaseZipName)
	if err := writeFileAtomic(zipPath, data); err != nil {
		return err
	}
	sum := sha256Line(data, releaseZipName)
	if err := writeFileAtomic(zipPath+".sha256", []byte(sum)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "assembled %s (%d entries)\n%s", zipPath, len(releaseEntries), sum)
	return err
}

// buildReleaseZip writes releaseEntries in order, reading each from sources.
// Every entry is non-empty and has fixed metadata.
func buildReleaseZip(sources map[string]string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range releaseEntries {
		src, ok := sources[e.name]
		if !ok {
			return nil, fmt.Errorf("no source for zip entry %s", e.name)
		}
		body, err := readRegularFile(src)
		if err != nil {
			return nil, fmt.Errorf("zip entry %s: %w", e.name, err)
		}
		hdr := &zip.FileHeader{Name: e.name, Method: zip.Deflate, Modified: zipModTime}
		hdr.SetMode(e.mode)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readRegularFile(name string) ([]byte, error) {
	info, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%s is empty", name)
	}
	return data, nil
}

// sha256Line returns a sha256sum text-mode line: lowercase hex, two spaces,
// the name and a newline.
func sha256Line(data []byte, name string) string {
	return sha256Hex(data) + "  " + name + "\n"
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func runVerifyZip(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("verify-zip", flag.ContinueOnError)
	zipPath := fs.String("zip", "", "path to "+releaseZipName+" (its .sha256 must sit beside it)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *zipPath == "" {
		return fmt.Errorf("%w: --zip is required", errUsage)
	}
	data, err := os.ReadFile(*zipPath)
	if err != nil {
		return err
	}
	entryErr := checkReleaseEntries(data)
	hash, sumErr := checkSHA256File(data, *zipPath)
	if err := errors.Join(entryErr, sumErr); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "verified %s: %d entries, sha256 %s\n", *zipPath, len(releaseEntries), hash)
	return err
}

// checkReleaseEntries requires exactly the releaseEntries names, each once,
// with readable (CRC-checked) content. It names every extra, duplicate and
// missing entry.
func checkReleaseEntries(data []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("not a valid zip: %w", err)
	}
	want := map[string]bool{}
	for _, e := range releaseEntries {
		want[e.name] = true
	}
	seen := map[string]int{}
	var problems []string
	for _, f := range zr.File {
		seen[f.Name]++
		switch {
		case !want[f.Name]:
			problems = append(problems, "unexpected entry "+f.Name)
		case seen[f.Name] > 1:
			problems = append(problems, "duplicate entry "+f.Name)
		default:
			if err := readZipEntry(f); err != nil {
				problems = append(problems, fmt.Sprintf("entry %s: %v", f.Name, err))
			}
		}
	}
	for _, e := range releaseEntries {
		if seen[e.name] == 0 {
			problems = append(problems, "missing entry "+e.name)
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("want exactly %d entries: %s", len(releaseEntries), strings.Join(problems, "; "))
	}
	return nil
}

func readZipEntry(f *zip.File) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	n, err := io.Copy(io.Discard, rc)
	if closeErr := rc.Close(); err == nil {
		err = closeErr
	}
	if err == nil && n == 0 {
		err = errors.New("empty")
	}
	return err
}

// checkSHA256File compares data's hash with the sha256sum file beside
// zipPath and returns the hash.
func checkSHA256File(data []byte, zipPath string) (string, error) {
	sumPath := zipPath + ".sha256"
	sumData, err := os.ReadFile(sumPath)
	if err != nil {
		return "", fmt.Errorf("sha256 file: %w", err)
	}
	want, err := parseSHA256Sum(sumData, filepath.Base(zipPath))
	if err != nil {
		return "", fmt.Errorf("sha256 file %s: %w", sumPath, err)
	}
	got := sha256Hex(data)
	if got != want {
		return "", fmt.Errorf("sha256 mismatch: %s hashes to %s but %s names %s", zipPath, got, sumPath, want)
	}
	return got, nil
}

func runVerifyUVZip(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("verify-uv-zip", flag.ContinueOnError)
	zipPath := fs.String("zip", "", "downloaded "+uvZipName)
	envPath := fs.String("env", defaultUVEnv, "path to uv.env")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *zipPath == "" {
		return fmt.Errorf("%w: --zip is required", errUsage)
	}
	pin, err := loadUVPin(*envPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(*zipPath)
	if err != nil {
		return err
	}
	if got := sha256Hex(data); got != pin.ZipSHA {
		return fmt.Errorf("%s has sha256 %s, but UV_ZIP_SHA256 in %s pins %s for uv %s", *zipPath, got, *envPath, pin.ZipSHA, pin.Version)
	}
	_, err = fmt.Fprintf(stdout, "verified %s: uv %s sha256 %s\n", *zipPath, pin.Version, pin.ZipSHA)
	return err
}

func runExtractUV(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("extract-uv", flag.ContinueOnError)
	zipPath := fs.String("zip", "", "verified "+uvZipName)
	out := fs.String("out", "", "path to write uv.exe to")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *zipPath == "" || *out == "" {
		return fmt.Errorf("%w: --zip and --out are required", errUsage)
	}
	data, err := os.ReadFile(*zipPath)
	if err != nil {
		return err
	}
	body, name, err := extractUVExe(data)
	if err != nil {
		return fmt.Errorf("%s: %w", *zipPath, err)
	}
	if err := writeFileAtomic(*out, body); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "extracted %s to %s\n", name, *out)
	return err
}

// extractUVExe returns the single uv.exe in the official uv zip, found at
// any depth (the official zip has it at the top level).
func extractUVExe(data []byte) ([]byte, string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, "", fmt.Errorf("not a valid zip: %w", err)
	}
	var matches []*zip.File
	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, `\`, "/")
		if !f.FileInfo().IsDir() && path.Base(name) == "uv.exe" {
			matches = append(matches, f)
		}
	}
	if len(matches) != 1 {
		names := make([]string, 0, len(matches))
		for _, f := range matches {
			names = append(names, f.Name)
		}
		sort.Strings(names)
		return nil, "", fmt.Errorf("want exactly one uv.exe, found %d %q", len(matches), names)
	}
	rc, err := matches[0].Open()
	if err != nil {
		return nil, "", err
	}
	body, err := io.ReadAll(rc)
	if closeErr := rc.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", matches[0].Name, err)
	}
	if len(body) == 0 {
		return nil, "", fmt.Errorf("%s is empty", matches[0].Name)
	}
	return body, matches[0].Name, nil
}
