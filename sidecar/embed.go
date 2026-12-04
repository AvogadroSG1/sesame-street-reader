// Package sidecarenv holds the files that define the Python sidecar
// environment, so the binary can provision that environment without a source
// checkout.
package sidecarenv

import "embed"

// PrefetchScript names the script that caches the pinned models.
const PrefetchScript = "prefetch_gliner.py"

// Names lists the embedded files in the order they are written.
var Names = []string{"pyproject.toml", "uv.lock", ".python-version", PrefetchScript}

// Files holds the uv project definition, its lock, the Python version pin and
// the model prefetch script.
//
//go:embed pyproject.toml uv.lock .python-version prefetch_gliner.py
var Files embed.FS
