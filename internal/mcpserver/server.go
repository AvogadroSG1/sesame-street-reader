// Package mcpserver serves the sesame-street-reader tools over the Model Context
// Protocol. A handler calls the measurement libraries directly. It never starts
// the CLI and never touches the process streams: the JSON-RPC transport owns the
// reader and writer it is given, and diagnostics go to the Err writer.
package mcpserver

import (
	"context"
	"fmt"
	"io"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver/tuning"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// ServerName is the implementation name reported to hosts.
const ServerName = "sesame-street-reader"

// Config says where the server runs. Every field is explicit: the server reads
// no process state of its own.
type Config struct {
	// Version is the release the binary was built from.
	Version string
	// Env carries the environment variables and the startup directory. Relative
	// tool paths resolve against its directory.
	Env hostenv.Env
	// StartDir is the absolute startup directory. It is the one read-only Folder
	// Grant when Grants is nil.
	StartDir string
	// Grants are the Folder Grants of this launch. Every read stays inside
	// them. Nil grants read-only access to StartDir.
	Grants *grants.Set
	// PackagedRoot is the directory a packaged build keeps its Sidecar in.
	PackagedRoot string
	// Err receives diagnostics: warnings and contained panics. It is never the
	// JSON-RPC stream. Nil discards them.
	Err io.Writer

	// Measure replaces the library measurement. It is a seam for Go tests of the
	// failure paths and is not reachable from a host. Nil uses measure.Measure.
	Measure func(context.Context, measure.Options, measure.Input) (measure.Result, error)
	// Connect replaces the real Sidecar connection. Tests set it.
	Connect func(context.Context, sidecar.Config) (syntaxsidecar.Client, error)
	// Launch starts an approved installer without waiting for it. Nil starts a
	// detached `sidecar install` of the running executable. It is a seam for Go
	// tests, which supply a controlled installer; a host cannot reach it.
	Launch sidecarsetup.Launcher
	// Executable is the absolute path of the running executable, which the
	// installer and the repair command use. Empty uses os.Executable.
	Executable string
	// ShellGOOS is the GOOS whose shell quotes the repair command. Empty uses the
	// build's. It is a seam for tests of the quoting.
	ShellGOOS string
	// ReuseClock replaces the clock of the Sidecar's queue wait and idle timer. It
	// is a seam for Go tests that must not wait 25 seconds or ten minutes, and a
	// host cannot reach it. Nil uses the real clock.
	ReuseClock syntaxsidecar.Clock
	// TuningAfterFunc replaces the idle timer used by a browser tuning session.
	// It is a seam for Go tests; nil uses the real clock.
	TuningAfterFunc func(time.Duration, func()) func() bool
	// OpenTuningBrowser replaces the platform browser launcher. Nil uses the
	// platform's detached URL opener.
	OpenTuningBrowser func(string) error
	// ResultMeta is added to the `_meta` of every capped tool result. It is a
	// seam for Go tests that must vary the encoded size of a result without
	// changing its text. It is not reachable from a host. Nil adds nothing.
	ResultMeta mcp.Meta
	// Tracer and Meter are the shared tracer and meter of the command. Nil uses
	// the global providers, which export nothing until a command installs them.
	Tracer trace.Tracer
	Meter  metric.Meter
}

// Server is an MCP server for the sesame-street-reader tools.
type Server struct {
	cfg  Config
	mode InstallMode
	mcp  *mcp.Server
	impl *mcp.Implementation
	// editMu serializes preference edits.
	editMu sync.Mutex
	// suppressed is set when the host declined or cancelled the setup prompt. It
	// lasts for the life of this server.
	suppressed atomic.Bool
	// reuse grants measurements one exclusive turn of the Sidecar and keeps the
	// private child between them. It lives as long as the server.
	reuse *syntaxsidecar.Reuse
	// tuning owns the one local browser session for this MCP server.
	tuning *tuning.Manager
	// epoch counts the approvals spent. A consent token binds to the epoch it was
	// issued in, so each approval starts at most one installation attempt.
	epoch atomic.Uint64
	// nonce makes the state a retry echoes specific to this server.
	nonce string
	// tel records one trace and the measurements of each dispatched tool call.
	tel *callTelemetry
	// inflight counts tool attempts that have not finished their accounting.
	inflight sync.WaitGroup
}

// New builds the server and registers its tools.
func New(cfg Config) *Server {
	if cfg.Err == nil {
		cfg.Err = io.Discard
	}
	if cfg.Measure == nil {
		cfg.Measure = measure.Measure
	}
	if cfg.Grants == nil {
		defaults, err := grants.New(cfg.StartDir, grants.Folders{})
		if err != nil {
			// No grant means no read: never fall back to a wider folder.
			_, _ = fmt.Fprintf(cfg.Err, "warning: %v; the server will read no files.\n", err)
			defaults = &grants.Set{}
		}
		cfg.Grants = defaults
	}
	value, set := cfg.Env.LookupEnv(InstallModeEnv)
	mode, warning := ParseInstallMode(value, set)
	if warning != "" {
		_, _ = fmt.Fprintln(cfg.Err, warning)
	}
	s := &Server{cfg: cfg, mode: mode, nonce: newNonce(), tel: newCallTelemetry(cfg.Tracer, cfg.Meter), reuse: syntaxsidecar.NewReuse(syntaxsidecar.ReuseOptions{Clock: cfg.ReuseClock}), impl: &mcp.Implementation{Name: ServerName, Version: cfg.Version}}
	s.tuning = tuning.New(tuning.Config{
		AfterFunc:   cfg.TuningAfterFunc,
		OpenBrowser: cfg.OpenTuningBrowser,
		MeanTUnitAvailable: func(ctx context.Context, markdown string) (bool, error) {
			result, err := s.cfg.Measure(ctx, measure.Options{
				Env:          s.cfg.Env,
				PackagedRoot: s.cfg.PackagedRoot,
				Warn:         s.cfg.Err,
				Connect:      s.cfg.Connect,
				Reuse:        s.reuse,
			}, measure.Input{Source: []byte(markdown)})
			if err != nil {
				return false, err
			}
			metric := result.Report.MeanTUnitLength
			return metric.Available && metric.TUnits > 0, nil
		},
	})
	caps := &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}}
	declareSkills(caps)
	s.mcp = mcp.NewServer(
		s.impl,
		&mcp.ServerOptions{
			Instructions: Instructions,
			Capabilities: caps,
			Logger:       nil,
		},
	)
	s.mcp.AddReceivingMiddleware(s.containPanics)
	// Added last, so it is outermost and sees what the others return.
	s.mcp.AddReceivingMiddleware(s.boundResults)
	// Outermost of all: the call trace starts before anything else looks at the
	// request and ends after every layer has shaped the response.
	s.mcp.AddReceivingMiddleware(s.observeCalls)
	s.addMeasureDocument()
	s.addMeasureSections()
	s.addListTargetValues()
	s.addListVocabularySets()
	s.addUpdateTargetValues()
	s.addStartTuningSession()
	s.addAwaitTuningAction()
	s.addPublishTuningTry()
	s.addReadWorkflow()
	s.addNativeSkills()
	return s
}

// Mode is the effective install mode.
func (s *Server) Mode() InstallMode { return s.mode }

// Run serves JSON-RPC over in and out until the host closes in. The transport is
// the only holder of both streams.
func (s *Server) Run(ctx context.Context, in io.ReadCloser, out io.WriteCloser) error {
	// When the host goes, queued and active Sidecar work ends and the children
	// this server owns are reaped. A shared daemon and an installer stay.
	defer s.Close()
	err := s.mcp.Run(ctx, &mcp.IOTransport{Reader: in, Writer: out})
	s.drain()
	return err
}

// drain waits a bounded time for tool attempts that were cancelled by a
// disconnect to finish their accounting, so each ends before the command
// flushes telemetry.
func (s *Server) drain() {
	done := make(chan struct{})
	go func() {
		s.inflight.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(drainWait):
	}
}

// Close stops the tuning session and Sidecar work this server owns. It cancels
// queued and active Sidecar work, closes children while leaving shared daemons
// and installers alone, and releases the Folder Grants it holds open. It is safe
// to call more than once.
func (s *Server) Close() {
	s.tuning.Close()
	s.reuse.Close()
	s.cfg.Grants.Close()
}

// MCP returns the underlying SDK server, for tests that connect in memory.
func (s *Server) MCP() *mcp.Server { return s.mcp }

// containPanics turns a panic in any method handler into a JSON-RPC error, so a
// bug never ends the server or writes outside the stream.
func (s *Server) containPanics(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (result mcp.Result, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logPanic(method, recovered)
				result = nil
				err = &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "internal error while handling " + method + "; the server is still running"}
			}
		}()
		return next(ctx, method, req)
	}
}

func (s *Server) logPanic(where string, recovered any) {
	_, _ = fmt.Fprintf(s.cfg.Err, "panic contained in %s: %v\n%s", where, recovered, debug.Stack())
}
