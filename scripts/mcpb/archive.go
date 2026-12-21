package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

// maxUVBytes bounds how much one extracted uv binary may inflate to.
const maxUVBytes = 256 << 20

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// pinnedArchiveSHA returns the hash the pins give for p's uv archive.
func (p pins) pinnedArchiveSHA(target platform) string {
	if target.GOOS == "darwin" {
		return p.DarwinSHA256
	}
	return p.WindowsSHA256
}

// verifiedUV checks archive against the pinned SHA-256 and only then opens it,
// returning the uv binary inside. A wrong hash fails before extraction.
func verifiedUV(archive []byte, target platform, pin pins) ([]byte, error) {
	want := pin.pinnedArchiveSHA(target)
	if got := sha256Hex(archive); got != want {
		return nil, fmt.Errorf("%s has sha256 %s, but the pin for uv %s is %s", target.UVArchive, got, pin.Version, want)
	}
	return extractUV(archive, target)
}

// extractUV returns the single uv executable in an official uv archive: a
// tar.gz on macOS and a zip on Windows. uvx and every other entry are ignored.
func extractUV(archive []byte, target platform) ([]byte, error) {
	if target.GOOS == "darwin" {
		return extractUVFromTarGz(archive, target.UV)
	}
	return extractUVFromZip(archive, target.UV)
}

func extractUVFromTarGz(archive []byte, name string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("not a valid gzip archive: %w", err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	var found [][]byte
	var names []string
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read the tar archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg || path.Base(hdr.Name) != name {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(tr, maxUVBytes+1))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", hdr.Name, err)
		}
		if len(body) > maxUVBytes {
			return nil, fmt.Errorf("%s is larger than %d bytes", hdr.Name, maxUVBytes)
		}
		found = append(found, body)
		names = append(names, hdr.Name)
	}
	return single(found, names, name)
}

func extractUVFromZip(archive []byte, name string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("not a valid zip: %w", err)
	}
	var found [][]byte
	var names []string
	for _, f := range zr.File {
		entry := strings.ReplaceAll(f.Name, `\`, "/")
		if f.FileInfo().IsDir() || path.Base(entry) != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		body, err := io.ReadAll(io.LimitReader(rc, maxUVBytes+1))
		if closeErr := rc.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		if len(body) > maxUVBytes {
			return nil, fmt.Errorf("%s is larger than %d bytes", f.Name, maxUVBytes)
		}
		found = append(found, body)
		names = append(names, f.Name)
	}
	return single(found, names, name)
}

func single(found [][]byte, names []string, want string) ([]byte, error) {
	if len(found) != 1 {
		sort.Strings(names)
		return nil, fmt.Errorf("want exactly one %s, found %d %q", want, len(found), names)
	}
	if len(found[0]) == 0 {
		return nil, fmt.Errorf("%s is empty", names[0])
	}
	return found[0], nil
}
