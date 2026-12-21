package mcpserver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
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
	// size marks a valid request that a size limit stopped. Telemetry reports it
	// as a size error instead of reading the message.
	size bool
}

func (e *toolError) Error() string { return e.problem + " " + e.hint }

func newToolError(problem, hint string) *toolError { return &toolError{problem: problem, hint: hint} }

// newSizeError is a tool error for a valid request that no result within the
// size limits can answer.
func newSizeError(problem, hint string) *toolError {
	return &toolError{problem: problem, hint: hint, size: true}
}

// noteSize reports a size-limit failure to the attempt's telemetry. Handlers of
// every tool run under it, so a typed error never needs its message read.
func noteSize[In any](handler func(context.Context, *mcp.CallToolRequest, In) (*mcp.CallToolResult, any, error)) func(context.Context, *mcp.CallToolRequest, In) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		result, out, err := handler(ctx, req, in)
		var failure *toolError
		if errors.As(err, &failure) && failure.size {
			noteOf(ctx).SizeLimit()
		}
		return result, out, err
	}
}

// denied is the recovery text for a path no Folder Grant allows. It names the
// folders the server may read and offers inline text.
func denied(what string, set *grants.Set) *toolError {
	hint := "Pass a path inside a folder the server may read, or pass the Markdown as text."
	if what == "directory" {
		hint = "Pass a directory inside a folder the server may read, or omit directory."
	}
	return deniedWith(what, hint, set)
}

// deniedWith is denied with the tool's own first sentence of advice. The
// listing tools take no inline text and no optional directory.
func deniedWith(what, hint string, set *grants.Set) *toolError {
	if dirs := set.Dirs(); len(dirs) > 0 {
		hint += " Readable folders: " + display(strings.Join(dirs, ", ")) + "."
	}
	return newToolError(what+" is outside the folder this server may read.", hint)
}

// resolveInside returns the Folder Grant that governs path. A relative path
// resolves from the startup directory. Nothing is opened or measured yet.
func resolveInside(env hostenv.Env, set *grants.Set, what, path string, deny func() *toolError) (grants.Resolved, *toolError) {
	abs, err := env.Abs(path)
	if err != nil {
		return grants.Resolved{}, newToolError(what+" cannot be resolved.", "Pass an absolute "+what+" or one relative to the folder the server started in.")
	}
	resolved, err := set.Resolve(abs)
	if err != nil {
		return grants.Resolved{}, deny()
	}
	return resolved, nil
}

// readDocument reads the Document at path. Access is limited to the Folder
// Grants: a path outside every grant, or a link that leaves its grant, is
// denied before the file is read. A relative path resolves from the startup
// directory. The file must be a regular UTF-8 text file of at most 1 MiB with no
// NUL byte.
func readDocument(env hostenv.Env, set *grants.Set, path string) (grants.Resolved, []byte, error) {
	if strings.TrimSpace(path) == "" {
		return grants.Resolved{}, nil, newToolError("path is empty.", "Pass the Markdown file to measure as path.")
	}
	resolved, terr := resolveInside(env, set, "path", path, func() *toolError { return denied("path", set) })
	if terr != nil {
		return grants.Resolved{}, nil, terr
	}
	bound, err := resolved.Open()
	if err != nil {
		return grants.Resolved{}, nil, newToolError(fmt.Sprintf("file cannot be read: %s.", display(path)), "Check the path and permissions, then call measure_document again.")
	}
	defer bound.Close()
	data, err := bound.ReadFile(resolved.Abs, maxDocumentBytes)
	switch {
	case errors.Is(err, grants.ErrEscapes):
		return grants.Resolved{}, nil, denied("path", set)
	case errors.Is(err, os.ErrNotExist):
		return grants.Resolved{}, nil, newToolError(fmt.Sprintf("file not found: %s.", display(path)), "Check the path, then call measure_document again.")
	case errors.Is(err, grants.ErrNotRegular):
		return grants.Resolved{}, nil, newToolError(fmt.Sprintf("not a regular file: %s.", display(path)), "Pass the path of a Markdown file, not a directory.")
	case errors.Is(err, grants.ErrTooLarge):
		return grants.Resolved{}, nil, newToolError("the Document is larger than 1 MiB.", "Measure a smaller excerpt of the Document.")
	case err != nil:
		return grants.Resolved{}, nil, newToolError(fmt.Sprintf("file cannot be read: %s.", display(path)), "Check the path and permissions, then call measure_document again.")
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return grants.Resolved{}, nil, newToolError("the file is not UTF-8 text.", "Pass a Markdown file saved as UTF-8 without NUL bytes.")
	}
	return resolved, data, nil
}

// checkText applies the Document limits to inline text: at most 1 MiB of UTF-8
// bytes, valid UTF-8, no NUL byte.
func checkText(text string) error {
	if len(text) > maxDocumentBytes {
		return newToolError("the Document is larger than 1 MiB.", "Measure a smaller excerpt of the Document.")
	}
	if !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
		return newToolError("the text is not UTF-8 text.", "Pass Markdown as UTF-8 text without NUL bytes.")
	}
	return nil
}

// dirWords are the recovery hints around a directory argument. They differ by
// tool: the measure tools take an optional directory for inline text, the
// listing tools take a required one.
type dirWords struct {
	empty, denied, notFound, unreadable, notDir string
}

var (
	// measureDirWords belong to the optional directory of inline text.
	measureDirWords = dirWords{
		empty:      "Pass a folder, or omit directory to skip project settings.",
		denied:     "Pass a directory inside a folder the server may read, or omit directory.",
		notFound:   "Check the folder, or omit directory to skip project settings.",
		unreadable: "Check the folder and permissions, then call measure_document again.",
		notDir:     "Pass the folder the Document lives in, not a file.",
	}
	// listDirWords belong to the required directory of list_vocabulary_sets.
	listDirWords = dirWords{
		empty:      "Pass the folder where the Document lives or will be written.",
		denied:     "Pass a directory inside a folder the server may read.",
		notFound:   "Check the folder, then call list_vocabulary_sets again.",
		unreadable: "Check the folder and permissions, then call list_vocabulary_sets again.",
		notDir:     "Pass the folder where the Document lives or will be written, not a file.",
	}
)

// readDirectory resolves the folder that selects project settings for inline
// text. It must be an existing directory inside a Folder Grant.
func readDirectory(env hostenv.Env, set *grants.Set, dir string) (grants.Resolved, error) {
	return readDirectoryWith(env, set, dir, measureDirWords)
}

// readDirectoryWith is readDirectory with the recovery hints of one tool.
func readDirectoryWith(env hostenv.Env, set *grants.Set, dir string, words dirWords) (grants.Resolved, error) {
	if strings.TrimSpace(dir) == "" {
		return grants.Resolved{}, newToolError("directory is empty.", words.empty)
	}
	deny := func() *toolError { return deniedWith("directory", words.denied, set) }
	resolved, terr := resolveInside(env, set, "directory", dir, deny)
	if terr != nil {
		return grants.Resolved{}, terr
	}
	bound, err := resolved.Open()
	if err != nil {
		return grants.Resolved{}, newToolError(fmt.Sprintf("directory cannot be read: %s.", display(dir)), words.unreadable)
	}
	defer bound.Close()
	info, err := bound.Stat(resolved.Abs)
	switch {
	case errors.Is(err, grants.ErrEscapes):
		return grants.Resolved{}, deny()
	case errors.Is(err, os.ErrNotExist):
		return grants.Resolved{}, newToolError(fmt.Sprintf("directory not found: %s.", display(dir)), words.notFound)
	case err != nil:
		return grants.Resolved{}, newToolError(fmt.Sprintf("directory cannot be read: %s.", display(dir)), words.unreadable)
	case !info.IsDir():
		return grants.Resolved{}, newToolError(fmt.Sprintf("not a directory: %s.", display(dir)), words.notDir)
	}
	return resolved, nil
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
