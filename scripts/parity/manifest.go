package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// readManifest returns the documents a manifest lists: one repo-relative,
// forward-slash path per line. Blank lines and lines starting with # are
// skipped, and so is anything after a " #" on a line.
func readManifest(file string) ([]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	return parseManifest(string(data))
}

func parseManifest(text string) ([]string, error) {
	var docs []string
	seen := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		if cut := strings.Index(line, " #"); cut >= 0 {
			line = line[:cut]
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, `\`) || path.IsAbs(line) || path.Clean(line) != line || strings.HasPrefix(line, "../") {
			return nil, fmt.Errorf("manifest line %d: %q is not a clean repo-relative forward-slash path", i+1, line)
		}
		if seen[line] {
			return nil, fmt.Errorf("manifest line %d: %q is listed twice", i+1, line)
		}
		seen[line] = true
		docs = append(docs, line)
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("manifest lists no documents")
	}
	return docs, nil
}

// manifestFlags registers the flags that pick a manifest.
type manifestFlags struct {
	file string
	full bool
}

func (m *manifestFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&m.file, "manifest", "", "manifest file (default "+defaultManifest+")")
	fs.BoolVar(&m.full, "full", false, "use the full corpus manifest ("+fullManifest+")")
}

func (m *manifestFlags) path(root string) (string, error) {
	switch {
	case m.file != "" && m.full:
		return "", fmt.Errorf("--manifest and --full are mutually exclusive")
	case m.file != "":
		return m.file, nil
	case m.full:
		return filepath.Join(root, filepath.FromSlash(fullManifest)), nil
	default:
		return filepath.Join(root, filepath.FromSlash(defaultManifest)), nil
	}
}

func runManifest(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("manifest", flag.ContinueOnError)
	var m manifestFlags
	m.register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("manifest takes no arguments")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	file, err := m.path(root)
	if err != nil {
		return err
	}
	docs, err := readManifest(file)
	if err != nil {
		return err
	}
	for _, doc := range docs {
		_, _ = fmt.Fprintln(stdout, doc)
	}
	return nil
}

// captureName is the base file name a document's outputs are recorded under:
// its repo-relative path with every "/" replaced by "__".
func captureName(doc string) string {
	return strings.ReplaceAll(doc, "/", "__")
}
