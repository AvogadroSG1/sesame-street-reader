package mcpserver

import "github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"

// faultHook runs at the start of a measurement. It is nil in every shipped
// binary. Only a build with the mcpfault tag sets it, so a host cannot reach it.
// The stdout purity tests use that build to force a handler panic and a stray
// write to the process stdout.
var faultHook func(env hostenv.Env)
