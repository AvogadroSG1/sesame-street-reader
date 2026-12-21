package mcpserver_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// The server owns no process state: streams, working directory and environment
// reach it as arguments. The test-only fault file is the one exception.
var banned = map[string]bool{
	"os.Stdin": true, "os.Stdout": true, "os.Stderr": true,
	"os.Getwd": true, "os.Chdir": true,
	"os.Getenv": true, "os.LookupEnv": true, "os.Environ": true,
	"fmt.Print": true, "fmt.Printf": true, "fmt.Println": true,
	"log.Print": true, "log.Printf": true, "log.Println": true, "log.Fatal": true, "log.Fatalf": true,
	"exec.Command": true, "exec.CommandContext": true,
}

func TestServerNamesNoProcessStreamOrCLI(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no Go files: %v", err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || file == "fault_mcpfault.go" {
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
			if ident, ok := selector.X.(*ast.Ident); ok && banned[ident.Name+"."+selector.Sel.Name] {
				t.Errorf("%s uses %s.%s: pass it in through Config instead", file, ident.Name, selector.Sel.Name)
			}
			return true
		})
	}
}
