package vocabulary

import "embed"

// builtinFS holds the Vocabulary Sets that ship with the tool.
//
//go:embed builtin/*.toml
var builtinFS embed.FS

// builtinRoot is the directory within builtinFS that holds the starter sets.
const builtinRoot = "builtin"

// BuiltinLayer returns the layer of starter Vocabulary Sets embedded in the
// binary. It is the lowest layer of every run, so a user set of the same name
// appends to it, or replaces it when its mode is override.
func BuiltinLayer() Layer {
	return Layer{Source: SourceBuiltin, FS: builtinFS, Root: builtinRoot, Display: "built-in"}
}
