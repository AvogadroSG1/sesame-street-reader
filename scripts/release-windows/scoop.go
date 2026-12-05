package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultScoopTemplate = "packaging/windows/scoop/sesame-street-reader.json"
	releaseZipName       = "sesame-street-reader_windows_amd64.zip"
	versionPlaceholder   = "{{VERSION}}"
	sha256Placeholder    = "{{SHA256}}"
	releaseURLPrefix     = "https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v"
)

func runRenderScoop(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("render-scoop", flag.ContinueOnError)
	version := fs.String("version", "", "release tag or version (vX.Y.Z or X.Y.Z)")
	sha := fs.String("sha256", "", "SHA-256 of "+releaseZipName)
	shaFile := fs.String("sha256-file", "", "sha256sum-format file for "+releaseZipName)
	template := fs.String("template", defaultScoopTemplate, "Scoop manifest template")
	out := fs.String("out", "", "rendered manifest path")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *version == "" || *out == "" || (*sha == "" && *shaFile == "") {
		return fmt.Errorf("%w: --version, --out and one of --sha256 or --sha256-file are required", errUsage)
	}
	v, err := normalizeVersion(*version)
	if err != nil {
		return err
	}
	hash, err := resolveSHA256(*sha, *shaFile)
	if err != nil {
		return err
	}
	tmpl, err := os.ReadFile(*template)
	if err != nil {
		return err
	}
	rendered, err := renderScoop(tmpl, v, hash)
	if err != nil {
		return fmt.Errorf("%s: %w", *template, err)
	}
	if err := writeFileAtomic(*out, rendered); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "rendered Scoop manifest %s for %s\n", *out, v)
	return err
}

// normalizeVersion turns a release tag (vX.Y.Z) or version (X.Y.Z) into
// X.Y.Z and refuses anything else, such as "latest" or pre-release tags.
func normalizeVersion(tag string) (string, error) {
	v := strings.TrimPrefix(tag, "v")
	if _, err := parseSemver(v); err != nil {
		return "", fmt.Errorf("version %q: want vX.Y.Z or X.Y.Z", tag)
	}
	return v, nil
}

// resolveSHA256 validates --sha256 and/or the hash read from --sha256-file;
// when both are given they must agree.
func resolveSHA256(flagHash, file string) (string, error) {
	if flagHash != "" {
		if err := checkSHA256(flagHash); err != nil {
			return "", fmt.Errorf("--sha256: %w", err)
		}
	}
	if file == "" {
		return flagHash, nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	fileHash, err := parseSHA256Sum(data, releaseZipName)
	if err != nil {
		return "", fmt.Errorf("%s: %w", file, err)
	}
	if flagHash != "" && flagHash != fileHash {
		return "", fmt.Errorf("--sha256 %s does not match %s in %s", flagHash, fileHash, file)
	}
	return fileHash, nil
}

// parseSHA256Sum reads a sha256sum-format file holding exactly one entry,
// "<hex>  <name>" (text mode) or "<hex> *<name>" (binary mode), for name.
func parseSHA256Sum(data []byte, name string) (string, error) {
	var entries []string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if line := strings.TrimRight(sc.Text(), "\r"); strings.TrimSpace(line) != "" {
			entries = append(entries, line)
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	if len(entries) != 1 {
		return "", fmt.Errorf("want exactly one sha256sum entry, got %d", len(entries))
	}
	hash, file, ok := strings.Cut(entries[0], " ")
	if !ok {
		return "", fmt.Errorf("want \"<sha256>  %s\", got %q", name, entries[0])
	}
	if err := checkSHA256(hash); err != nil {
		return "", err
	}
	file = strings.TrimPrefix(file, " ")
	file = strings.TrimPrefix(file, "*")
	if file != name {
		return "", fmt.Errorf("entry names %q, want %q", file, name)
	}
	return hash, nil
}

// renderScoop substitutes the placeholders and checks that the result is a
// complete, valid manifest for version and hash.
func renderScoop(tmpl []byte, version, hash string) ([]byte, error) {
	for _, p := range []string{versionPlaceholder, sha256Placeholder} {
		if !bytes.Contains(tmpl, []byte(p)) {
			return nil, fmt.Errorf("template has no %s placeholder", p)
		}
	}
	out := bytes.ReplaceAll(tmpl, []byte(versionPlaceholder), []byte(version))
	out = bytes.ReplaceAll(out, []byte(sha256Placeholder), []byte(hash))
	if i := bytes.Index(out, []byte("{{")); i >= 0 {
		end := min(len(out), i+32)
		return nil, fmt.Errorf("unresolved placeholder near %q", out[i:end])
	}
	if err := checkManifest(out, version, hash); err != nil {
		return nil, err
	}
	return out, nil
}

// scoopManifest holds the fields renderScoop verifies after substitution.
type scoopManifest struct {
	Version      string                     `json:"version"`
	Architecture map[string]json.RawMessage `json:"architecture"`
	Bin          string                     `json:"bin"`
	Persist      json.RawMessage            `json:"persist"`
}

type scoopArch struct {
	URL  string `json:"url"`
	Hash string `json:"hash"`
}

func checkManifest(data []byte, version, hash string) error {
	if !json.Valid(data) {
		return errors.New("rendered manifest is not valid JSON")
	}
	var m scoopManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("rendered manifest: %w", err)
	}
	if m.Version != version {
		return fmt.Errorf("rendered version is %q, want %q", m.Version, version)
	}
	if len(m.Architecture) != 1 || m.Architecture["64bit"] == nil {
		return errors.New("manifest must define architecture.64bit only")
	}
	var arch scoopArch
	if err := json.Unmarshal(m.Architecture["64bit"], &arch); err != nil {
		return fmt.Errorf("architecture.64bit: %w", err)
	}
	wantURL := releaseURLPrefix + version + "/" + releaseZipName
	if arch.URL != wantURL {
		return fmt.Errorf("architecture.64bit.url is %q, want %q", arch.URL, wantURL)
	}
	if arch.Hash != hash {
		return fmt.Errorf("architecture.64bit.hash is %q, want %q", arch.Hash, hash)
	}
	if m.Bin != "sesame-street-reader.exe" {
		return fmt.Errorf("bin is %q, want \"sesame-street-reader.exe\"", m.Bin)
	}
	if m.Persist != nil {
		return errors.New("manifest must not define persist")
	}
	return nil
}

// writeFileAtomic writes data to a temporary file beside path and renames it
// into place, so readers never see a partial manifest.
func writeFileAtomic(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(0o644); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
