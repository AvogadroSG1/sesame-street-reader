package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// bundleEntry is one file of an MCPB Bundle.
type bundleEntry struct {
	name string // slash-separated path inside the archive
	mode os.FileMode
}

// bundleEntries is the exact, ordered content of a bundle for p. The uv sits
// at server/uv/<uv>, so the bundled executable finds it relative to itself.
func bundleEntries(p platform) []bundleEntry {
	return []bundleEntry{
		{"manifest.json", 0o644},
		{"server/" + p.Exe, 0o755},
		{"server/uv/" + p.UV, 0o755},
		{"server/uv/LICENSE-MIT", 0o644},
		{"server/uv/LICENSE-APACHE", 0o644},
		{"LICENSE", 0o644},
		{"NOTICE", 0o644},
	}
}

// zipModTime is the fixed modification time of every entry, so that the same
// inputs always produce a byte-identical bundle.
var zipModTime = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// bundleInputs are the verified bytes of one bundle.
type bundleInputs struct {
	manifest []byte
	exe      []byte
	uv       []byte
	licences map[string][]byte // LICENSE-MIT, LICENSE-APACHE
	license  []byte            // repository LICENSE
	notice   []byte            // repository NOTICE
}

func (in bundleInputs) bytesFor(p platform, name string) ([]byte, bool) {
	switch name {
	case "manifest.json":
		return in.manifest, true
	case "server/" + p.Exe:
		return in.exe, true
	case "server/uv/" + p.UV:
		return in.uv, true
	case "server/uv/LICENSE-MIT":
		return in.licences["LICENSE-MIT"], true
	case "server/uv/LICENSE-APACHE":
		return in.licences["LICENSE-APACHE"], true
	case "LICENSE":
		return in.license, true
	case "NOTICE":
		return in.notice, true
	}
	return nil, false
}

// buildBundle writes the entries in order with fixed metadata. Every entry
// must be non-empty.
func buildBundle(p platform, in bundleInputs) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range bundleEntries(p) {
		body, _ := in.bytesFor(p, e.name)
		if len(body) == 0 {
			return nil, fmt.Errorf("bundle entry %s is empty", e.name)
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

func runAssemble(args []string, stdout io.Writer) error {
	fs := newFlagSet("assemble")
	platformName := fs.String("platform", "", "darwin-arm64 or windows-amd64")
	version := fs.String("version", "", "bundle version X.Y.Z (no leading v)")
	exe := fs.String("exe", "", "the cross-compiled sesame-street-reader executable")
	uvArchive := fs.String("uv-archive", "", "the downloaded official uv archive, checked against its pin")
	out := fs.String("out", "", "output directory for the bundle and its .sha256")
	root := fs.String("root", ".", "repository root holding LICENSE, NOTICE and packaging/")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *platformName == "" || *version == "" || *exe == "" || *uvArchive == "" || *out == "" {
		return fmt.Errorf("%w: --platform, --version, --exe, --uv-archive and --out are required", errUsage)
	}
	p, err := lookupPlatform(*platformName)
	if err != nil {
		return err
	}
	if !bundleVersionPattern.MatchString(*version) {
		return fmt.Errorf("%w: --version %q is not X.Y.Z", errUsage, *version)
	}
	pin, err := loadPins(*root)
	if err != nil {
		return err
	}
	in, err := loadInputs(p, pin, *root, *exe, *uvArchive)
	if err != nil {
		return err
	}
	if in.manifest, err = buildManifest(p, *version).marshal(); err != nil {
		return err
	}
	data, err := buildBundle(p, in.bundleInputs)
	if err != nil {
		return err
	}
	// Check what is about to ship before anything is written.
	if err := checkBundle(data, p, pin, in.uvArchiveBytes, *root); err != nil {
		return fmt.Errorf("the assembled bundle failed its own checks: %w", err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	bundlePath := filepath.Join(*out, p.BundleFile)
	if err := writeFileAtomic(bundlePath, data); err != nil {
		return err
	}
	sum := sha256Hex(data) + "  " + p.BundleFile + "\n"
	if err := writeFileAtomic(bundlePath+".sha256", []byte(sum)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "assembled %s (%d entries, uv %s)\n%s", bundlePath, len(bundleEntries(p)), pin.Version, sum)
	return err
}

// assembleInputs is bundleInputs plus the archive the uv came from.
type assembleInputs struct {
	bundleInputs
	uvArchiveBytes []byte
}

// loadInputs reads and checks every non-manifest input of a bundle. The uv
// archive is verified against its pin before it is opened.
func loadInputs(p platform, pin pins, root, exe, uvArchive string) (assembleInputs, error) {
	var in assembleInputs
	var err error
	if in.exe, err = readRegularFile(exe); err != nil {
		return in, fmt.Errorf("executable: %w", err)
	}
	if err := checkArchitecture(in.exe, p); err != nil {
		return in, fmt.Errorf("executable %s: %w", exe, err)
	}
	if in.uvArchiveBytes, err = os.ReadFile(uvArchive); err != nil {
		return in, fmt.Errorf("uv archive: %w", err)
	}
	if in.uv, err = verifiedUV(in.uvArchiveBytes, p, pin); err != nil {
		return in, fmt.Errorf("uv archive %s: %w", uvArchive, err)
	}
	if err := checkArchitecture(in.uv, p); err != nil {
		return in, fmt.Errorf("uv from %s: %w", uvArchive, err)
	}
	in.licences = map[string][]byte{}
	for _, licence := range pin.Licences {
		if in.licences[filepath.Base(licence)], err = readRegularFile(licence); err != nil {
			return in, fmt.Errorf("uv licence: %w", err)
		}
	}
	if in.license, err = readRegularFile(filepath.Join(root, "LICENSE")); err != nil {
		return in, err
	}
	if in.notice, err = readRegularFile(filepath.Join(root, "NOTICE")); err != nil {
		return in, err
	}
	return in, nil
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

// writeFileAtomic writes data beside name and renames it into place, so a
// failed write never leaves a partial file.
func writeFileAtomic(name string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), filepath.Base(name)+".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(tmp.Name())
		return werr
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), name); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

func runVerify(args []string, stdout io.Writer) error {
	fs := newFlagSet("verify")
	platformName := fs.String("platform", "", "darwin-arm64 or windows-amd64")
	bundle := fs.String("bundle", "", "the .mcpb file (its .sha256 must sit beside it)")
	uvArchive := fs.String("uv-archive", "", "the official uv archive the bundled uv must match")
	root := fs.String("root", ".", "repository root holding LICENSE, NOTICE and packaging/")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if *platformName == "" || *bundle == "" || *uvArchive == "" {
		return fmt.Errorf("%w: --platform, --bundle and --uv-archive are required", errUsage)
	}
	p, err := lookupPlatform(*platformName)
	if err != nil {
		return err
	}
	pin, err := loadPins(*root)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(*bundle)
	if err != nil {
		return err
	}
	archive, err := os.ReadFile(*uvArchive)
	if err != nil {
		return fmt.Errorf("uv archive: %w", err)
	}
	checkErr := checkBundle(data, p, pin, archive, *root)
	hash, sumErr := checkSHA256File(data, *bundle)
	if err := errors.Join(checkErr, sumErr); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "verified %s: %d entries, uv %s, sha256 %s\n", *bundle, len(bundleEntries(p)), pin.Version, hash)
	return err
}

// checkBundle validates the archive: readable and CRC-clean, exactly the
// expected entries, a correct manifest, the right architecture for the
// executable and uv, the pinned uv, and the licences.
func checkBundle(data []byte, p platform, pin pins, uvArchive []byte, root string) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("not a valid zip: %w", err)
	}
	files, err := readEntries(zr, p)
	if err != nil {
		return err
	}
	var problems []string
	add := func(err error) {
		if err != nil {
			problems = append(problems, err.Error())
		}
	}
	add2 := func(label string, err error) {
		if err != nil {
			problems = append(problems, label+": "+err.Error())
		}
	}
	_, err = checkManifest(files["manifest.json"], p)
	add(err)
	add2("server/"+p.Exe, checkArchitecture(files["server/"+p.Exe], p))
	uvName := "server/uv/" + p.UV
	add2(uvName, checkArchitecture(files[uvName], p))
	wantUV, err := verifiedUV(uvArchive, p, pin)
	if err != nil {
		problems = append(problems, "uv archive: "+err.Error())
	} else if !bytes.Equal(files[uvName], wantUV) {
		problems = append(problems, fmt.Sprintf("%s is not the uv %s from %s: it hashes to %s, the archive's uv to %s",
			uvName, pin.Version, p.UVArchive, sha256Hex(files[uvName]), sha256Hex(wantUV)))
	}
	for _, licence := range pin.Licences {
		want, err := os.ReadFile(licence)
		if err != nil {
			add(err)
			continue
		}
		if !bytes.Equal(files["server/uv/"+filepath.Base(licence)], want) {
			problems = append(problems, fmt.Sprintf("server/uv/%s differs from the vendored %s", filepath.Base(licence), licence))
		}
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		want, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			add(err)
			continue
		}
		if !bytes.Equal(files[name], want) {
			problems = append(problems, name+" differs from the repository's")
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// readEntries requires exactly bundleEntries(p), each once, regular and
// non-empty, with CRC-checked content, and executables marked executable. It
// returns every entry's bytes.
func readEntries(zr *zip.Reader, p platform) (map[string][]byte, error) {
	want := map[string]bundleEntry{}
	for _, e := range bundleEntries(p) {
		want[e.name] = e
	}
	seen := map[string]int{}
	files := map[string][]byte{}
	var problems []string
	for _, f := range zr.File {
		seen[f.Name]++
		entry, ok := want[f.Name]
		switch {
		case !ok:
			problems = append(problems, "unexpected entry "+f.Name)
			continue
		case seen[f.Name] > 1:
			problems = append(problems, "duplicate entry "+f.Name)
			continue
		case !f.Mode().IsRegular():
			problems = append(problems, fmt.Sprintf("entry %s is not a regular file (mode %v)", f.Name, f.Mode()))
			continue
		case entry.mode&0o111 != 0 && f.Mode()&0o111 == 0:
			problems = append(problems, fmt.Sprintf("entry %s is not marked executable (mode %v)", f.Name, f.Mode()))
		}
		body, err := readZipEntry(f)
		if err != nil {
			problems = append(problems, fmt.Sprintf("entry %s: %v", f.Name, err))
			continue
		}
		files[f.Name] = body
	}
	for _, e := range bundleEntries(p) {
		if seen[e.name] == 0 {
			problems = append(problems, "missing entry "+e.name)
		}
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("want exactly %d entries: %s", len(want), strings.Join(problems, "; "))
	}
	return files, nil
}

func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(rc, 2*maxUVBytes))
	if closeErr := rc.Close(); err == nil {
		err = closeErr
	}
	if err == nil && len(body) == 0 {
		err = errors.New("empty")
	}
	return body, err
}

// checkSHA256File compares data's hash with the sha256sum file beside
// bundlePath and returns the hash.
func checkSHA256File(data []byte, bundlePath string) (string, error) {
	sumPath := bundlePath + ".sha256"
	sumData, err := os.ReadFile(sumPath)
	if err != nil {
		return "", fmt.Errorf("sha256 file: %w", err)
	}
	want, err := parseSHA256Sum(sumData, filepath.Base(bundlePath))
	if err != nil {
		return "", fmt.Errorf("sha256 file %s: %w", sumPath, err)
	}
	got := sha256Hex(data)
	if got != want {
		return "", fmt.Errorf("sha256 mismatch: %s hashes to %s but %s names %s", bundlePath, got, sumPath, want)
	}
	return got, nil
}

// parseSHA256Sum reads one sha256sum line, "<hex>  <name>", and requires the
// name to match.
func parseSHA256Sum(data []byte, name string) (string, error) {
	line := strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
	hash, got, ok := strings.Cut(line, "  ")
	switch {
	case !ok || strings.ContainsAny(line, "\r\n"):
		return "", errors.New(`want one line "<sha256>  <name>"`)
	case checkSHA256(hash) != nil:
		return "", checkSHA256(hash)
	case got != name:
		return "", fmt.Errorf("names %q, want %q", got, name)
	}
	return hash, nil
}
