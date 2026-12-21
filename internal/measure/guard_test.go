package measure_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// banned lists the calls and values an extracted path must not use: the process
// streams, and the process environment and working directory read implicitly.
// Streams, directories and variables arrive as arguments instead.
var banned = map[string]bool{
	"os.Stdin": true, "os.Stdout": true, "os.Stderr": true,
	"os.Getwd": true, "os.Chdir": true,
	"os.Getenv": true, "os.LookupEnv": true, "os.Setenv": true, "os.Unsetenv": true, "os.Environ": true,
	"os.UserHomeDir": true, "os.UserConfigDir": true, "os.UserCacheDir": true,
	"filepath.Abs": true,
	"fmt.Print":    true, "fmt.Printf": true, "fmt.Println": true,
	"log.Print": true, "log.Printf": true, "log.Println": true, "log.Fatal": true, "log.Fatalf": true,
}

// Package hostenv is the one place that may read the process environment: it is
// the boundary that turns the process into a value.
var extractedPackages = []string{
	"measure", "settings", "syntaxsidecar", "vocabulary", "preferences", "sidecar",
}

func TestExtractedPackagesNameNoProcessStreamOrImplicitEnvironment(t *testing.T) {
	for _, pkg := range extractedPackages {
		files, err := filepath.Glob(filepath.Join("..", pkg, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no Go files for package %s: %v", pkg, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(parsed, func(node ast.Node) bool {
				selector, ok := node.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkgIdent, ok := selector.X.(*ast.Ident)
				if !ok {
					return true
				}
				if name := pkgIdent.Name + "." + selector.Sel.Name; banned[name] {
					t.Errorf("%s uses %s: pass it in through hostenv.Env or a writer argument", file, name)
				}
				return true
			})
		}
	}
}
