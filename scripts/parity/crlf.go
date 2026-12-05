package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// toCRLF converts every line ending to CRLF. Existing CRLF endings are kept,
// so the conversion is idempotent.
func toCRLF(data []byte) []byte {
	lf := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n"))
}

// copyCRLFTree builds a repo-like copy of the documents under dst with CRLF
// line endings: every manifest document, the whole cascade fixture tree, and
// any Project Config or project Vocabulary Set in a document's ancestor
// directories. An empty .git directory marks dst as the repo root, so the
// preferences cascade and the vocabulary search stop there exactly as they
// stop at the checkout's root.
func copyCRLFTree(repoRoot, dst string, docs []string) error {
	if err := os.MkdirAll(filepath.Join(dst, ".git"), 0o755); err != nil {
		return err
	}
	files := map[string]bool{}
	for _, doc := range docs {
		files[doc] = true
		for dir := path.Dir(doc); ; dir = path.Dir(dir) {
			for _, cfg := range []string{
				"cogload-preferences.toml",
				".sesame-street-reader/cogload-preferences.toml",
			} {
				files[path.Join(dir, cfg)] = true
			}
			vocab := path.Join(dir, ".sesame-street-reader/vocabulary")
			entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(vocab)))
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			for _, entry := range entries {
				files[path.Join(vocab, entry.Name())] = true
			}
			if dir == "." {
				break
			}
		}
	}
	cascade := filepath.Join(repoRoot, filepath.FromSlash(cascadeDir))
	err := filepath.WalkDir(cascade, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(repoRoot, p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = true
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for rel := range files {
		if err := copyCRLF(filepath.Join(repoRoot, filepath.FromSlash(rel)), filepath.Join(dst, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	return nil
}

// copyCRLF copies one regular file with CRLF line endings. A missing source
// is skipped; it is how optional config files are probed.
func copyCRLF(src, dst string) error {
	info, err := os.Stat(src)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dst, toCRLF(data), 0o644); err != nil {
		return fmt.Errorf("write CRLF copy: %w", err)
	}
	return nil
}
