package mcpserver

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// maxDocumentBytes is the Document input limit: 1 MiB, from the file access
// boundary decision.
const maxDocumentBytes = 1 << 20

// toolError is a failure the host sees as a tool result with isError. Its text
// states the problem and how to recover.
type toolError struct {
	problem string
	hint    string
}

func (e *toolError) Error() string { return e.problem + " " + e.hint }

func newToolError(problem, hint string) *toolError { return &toolError{problem: problem, hint: hint} }

// readDocument reads the Document at path. By default access is read-only under
// the startup directory; Folder Grants widen or narrow it in a later slice. A
// relative path resolves from the startup directory. The file must be a regular
// UTF-8 text file of at most 1 MiB with no NUL byte.
func readDocument(env hostenv.Env, startDir, path string) (string, []byte, error) {
	if strings.TrimSpace(path) == "" {
		return "", nil, newToolError("path is empty.", "Pass the Markdown file to measure as path.")
	}
	abs, err := env.Abs(path)
	if err != nil {
		return "", nil, newToolError("path cannot be resolved.", "Pass an absolute path or a path relative to the folder the server started in.")
	}
	if err := insideStartDir(startDir, abs); err != nil {
		return "", nil, err
	}
	file, err := os.Open(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil, newToolError(fmt.Sprintf("file not found: %s.", display(path)), "Check the path, then call measure_document again.")
		}
		return "", nil, newToolError(fmt.Sprintf("file cannot be read: %s.", display(path)), "Check the path and permissions, then call measure_document again.")
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", nil, newToolError(fmt.Sprintf("not a regular file: %s.", display(path)), "Pass the path of a Markdown file, not a directory.")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxDocumentBytes+1))
	if err != nil {
		return "", nil, newToolError(fmt.Sprintf("file cannot be read: %s.", display(path)), "Check the path and permissions, then call measure_document again.")
	}
	if len(data) > maxDocumentBytes {
		return "", nil, newToolError("the Document is larger than 1 MiB.", "Measure a smaller excerpt of the Document.")
	}
	if !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
		return "", nil, newToolError("the file is not UTF-8 text.", "Pass a Markdown file saved as UTF-8 without NUL bytes.")
	}
	return abs, data, nil
}

// insideStartDir rejects a path that resolves, links included, outside the
// startup directory.
func insideStartDir(startDir, abs string) error {
	denied := newToolError("path is outside the folder this server may read.", "Pass a path inside the folder the server started in.")
	base, err := filepath.EvalSymlinks(startDir)
	if err != nil {
		return denied
	}
	target, err := filepath.EvalSymlinks(abs)
	if err != nil {
		// A missing file resolves through its parent so the denial still applies.
		parent, perr := filepath.EvalSymlinks(filepath.Dir(abs))
		if perr != nil {
			return denied
		}
		target = filepath.Join(parent, filepath.Base(abs))
	}
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return denied
	}
	return nil
}

// display shortens a caller-supplied path for an error message.
func display(path string) string {
	const limit = 200
	path = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return '?'
		}
		return r
	}, path)
	if len(path) > limit {
		return path[:limit] + "..."
	}
	return path
}
