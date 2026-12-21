// Package syntaxsidecar starts the Python Sidecar lazily and hands it to the
// analyzer as its syntax parser. It reads its environment and directories from
// an explicit hostenv.Env, writes nothing to the process streams, and reports
// its one warning to a writer the caller gives.
package syntaxsidecar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// instrumentationName scopes the tracer. It matches the command layer's, so the
// spans share one scope.
const instrumentationName = "github.com/AvogadroSG1/sesame-street-reader"

func tracer() trace.Tracer { return otel.Tracer(instrumentationName) }

// MissingReason is why the syntax metrics are unavailable when no interpreter is
// configured.
const MissingReason = "the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'"

// HonorDaemonEnv is whether SESAME_SIDECAR_NO_DAEMON and
// SESAME_SIDECAR_IDLE_TIMEOUT apply. Windows has no daemon, so it ignores them.
const HonorDaemonEnv = runtime.GOOS != Windows

// Options says where the Sidecar lives and how a start reports.
type Options struct {
	// Env supplies the variables and directories. The zero value is the process
	// environment.
	Env hostenv.Env
	// PackagedRoot is the directory a packaged build keeps its Sidecar in.
	PackagedRoot string
	// Warn receives the warning printed when the Sidecar does not stop cleanly.
	// Nil discards it. It is never the process stdout.
	Warn io.Writer
	// Connect replaces the real connection. Tests set it.
	Connect func(context.Context, sidecar.Config) (Client, error)
	// Reuse, when set, grants this call one exclusive turn of the Sidecar and
	// keeps a healthy private child between calls. The CLI leaves it nil, so its
	// Sidecar lifetime is unchanged.
	Reuse *Reuse
}

// Start returns the analyzer option that gives the syntax parser, and a function
// that stops the sidecar. With no interpreter set, the option makes the syntax
// metrics unavailable with the install reason. Otherwise the sidecar starts in
// parallel with the analyzer's Go-only work.
func Start(ctx context.Context, opts Options) (cogload.Option, func()) {
	python, childEnv := ResolvePython(opts.Env, opts.PackagedRoot)
	if python == "" {
		return cogload.WithSyntaxUnavailable(MissingReason), func() {}
	}
	cfg := ConfigFor(opts.Env, python, HonorDaemonEnv)
	if childEnv != nil {
		cfg.Env = childEnv
	} else if !opts.Env.IsProcess() {
		env := opts.Env
		cfg.Env = &env
	}
	// Both the CLI and the MCP server put the managed revision in the daemon key,
	// so they share one daemon per revision.
	root := ManagedRootFor(opts.Env, opts.PackagedRoot, python)
	if root != "" {
		cfg.Revision = sidecarsetup.Revision(root)
	}
	connect := opts.Connect
	if connect == nil {
		connect = defaultConnect
	}
	guarded := guardWorker(root, connect)
	start := func(ctx context.Context) (Client, error) {
		ctx, span := tracer().Start(ctx, "cogload.syntax.start")
		defer span.End()
		var client Client
		var err error
		if opts.Reuse != nil {
			client, err = opts.Reuse.Acquire(ctx, Target{Config: cfg, Refresh: refreshRevision(root), Live: setupLive(root), Connect: guarded})
		} else {
			client, err = guarded(ctx, cfg)
		}
		if err != nil {
			return nil, failed(span, err)
		}
		recordJobFallback(span, client)
		return client, nil
	}
	parser := prestartSidecar(ctx, opts.Warn, start)
	return cogload.WithSyntaxParser(parser), parser.stop
}

// refreshRevision re-reads the managed revision of root into a Config. A nil
// function means there is no managed root to read.
func refreshRevision(root string) func(sidecar.Config) sidecar.Config {
	if root == "" {
		return nil
	}
	return func(cfg sidecar.Config) sidecar.Config {
		cfg.Revision = sidecarsetup.Revision(root)
		return cfg
	}
}

// setupLive returns a check of whether an installer owns root. A root that
// cannot be read is not live, as before.
func setupLive(root string) func() bool {
	if root == "" {
		return nil
	}
	return func() bool {
		snap, err := sidecarsetup.Status(root)
		return err == nil && snap.Live
	}
}

// guardWorker makes every start or dial of a worker at root claim the root
// first. While an installer owns it the call fails without starting Python or
// dialling a daemon, and until the worker is ready no installer may change the
// files it loads its models from.
func guardWorker(root string, connect func(context.Context, sidecar.Config) (Client, error)) func(context.Context, sidecar.Config) (Client, error) {
	if root == "" {
		return connect
	}
	return func(ctx context.Context, cfg sidecar.Config) (Client, error) {
		guard, err := sidecarsetup.EnterWorker(root)
		if errors.Is(err, sidecarsetup.ErrSetupLive) {
			return nil, &UnavailableError{Reason: setupReason}
		}
		if err != nil {
			return nil, err
		}
		defer guard.Ready()
		// The revision is read under the guard, so it is the one whose files the
		// worker loads: no installer can publish another until Ready.
		cfg.Revision = sidecarsetup.Revision(root)
		return connect(ctx, cfg)
	}
}

// ManagedRootFor returns the Sidecar root whose managed interpreter is python,
// or "" when python is an override or lies outside both roots. Install state,
// the installer lock and the revision are those of this root.
func ManagedRootFor(env hostenv.Env, packagedRoot, python string) string {
	if python == "" || env.Getenv(PythonEnv) != "" {
		return ""
	}
	packaged := PackagedRootFor(GOOS, packagedRoot)
	if packaged != "" && InstalledPythonFor(GOOS, packaged) == python {
		return packaged
	}
	user := UserRootFor(GOOS, env.Getenv, env.UserHomeDir)
	if user != "" && InstalledPythonFor(GOOS, user) == python {
		return user
	}
	return ""
}

// defaultConnect starts or reuses the sidecar.
func defaultConnect(ctx context.Context, cfg sidecar.Config) (Client, error) {
	client, err := sidecar.Connect(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// ResolvePython returns the Sidecar interpreter for env and the environment the
// Sidecar should run in. The returned environment is nil when it is env itself.
// It differs when the packaged or Windows user Sidecar keeps its models beside
// it, so SESAME_MODEL_CACHE defaults there. Nothing is set on the process.
func ResolvePython(env hostenv.Env, packagedRoot string) (string, *hostenv.Env) {
	var child *hostenv.Env
	setenv := func(key, value string) error {
		next := env
		if child != nil {
			next = *child
		}
		next = next.With(key, value)
		child = &next
		return nil
	}
	python := ResolvePythonFor(GOOS, env.Getenv, setenv, packagedRoot, UserRootFor(GOOS, env.Getenv, env.UserHomeDir))
	return python, child
}

// jobFallbackReporter is the part of *sidecar.Client that says whether the
// Windows Job Object could be set up.
type jobFallbackReporter interface {
	JobFallbackErr() error
}

// recordJobFallback records on span why the sidecar runs without a Windows Job
// Object. The sidecar still works, so the span keeps its status.
func recordJobFallback(span trace.Span, client Client) {
	reporter, ok := client.(jobFallbackReporter)
	if !ok {
		return
	}
	if err := reporter.JobFallbackErr(); err != nil {
		span.RecordError(err, trace.WithAttributes(attribute.Bool("cogload.syntax.job_fallback", true)))
	}
}

// ConfigFor builds the sidecar configuration. Only when honorDaemonEnv is set do
// SESAME_SIDECAR_NO_DAEMON and SESAME_SIDECAR_IDLE_TIMEOUT apply; otherwise they
// are not read at all, and the sidecar runs over stdio.
func ConfigFor(env hostenv.Env, python string, honorDaemonEnv bool) sidecar.Config {
	cfg := sidecar.Config{Python: python}
	if honorDaemonEnv {
		cfg.UseDaemon = useDaemon(env)
		cfg.IdleTimeout = idleTimeout(env)
	}
	return cfg
}

func useDaemon(env hostenv.Env) bool {
	switch strings.ToLower(strings.TrimSpace(env.Getenv(NoDaemonEnv))) {
	case "1", "true", "yes":
		return false
	default:
		return true
	}
}

func idleTimeout(env hostenv.Env) time.Duration {
	value := strings.TrimSpace(env.Getenv(IdleTimeoutEnv))
	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds > 0 && int64(seconds) <= (1<<63-1)/int64(time.Second) {
			return time.Duration(seconds) * time.Second
		}
		return 0
	}
	if timeout, err := time.ParseDuration(value); err == nil && timeout > 0 {
		return timeout
	}
	return 0
}

// Client is the sidecar client surface used by the lazy parser.
type Client interface {
	ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]sidecar.Span) ([]sidecar.Result, error)
	Capabilities() sidecar.Capabilities
	Close() error
}

// lazySidecar awaits the already-starting sidecar on its first parse, including
// the probe for an empty document.
type lazySidecar struct {
	startDone   <-chan struct{}
	cancelStart context.CancelFunc
	client      Client // published by closing startDone
	startErr    error  // published by closing startDone
	stopOnce    sync.Once
	warn        io.Writer // receives the stop warning; nil discards it
}

func prestartSidecar(ctx context.Context, warn io.Writer, connect func(context.Context) (Client, error)) *lazySidecar {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	p := &lazySidecar{startDone: done, cancelStart: cancel, warn: warn}
	go func() {
		defer close(done)
		p.client, p.startErr = connect(ctx)
	}()
	return p
}

// ParseWithSpans sends a batch and its matched Immutable Term and masked Code Span /
// URL ranges to the sidecar. Each step runs inside a span from the shared tracer.
// A failure is reported as the sidecar failing, which is the reason the metrics show.
func (p *lazySidecar) ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]cogload.SyntaxSpan) ([]cogload.SyntaxResult, error) {
	client, err := p.start(ctx)
	if err != nil {
		return nil, err
	}
	if len(sentences) == 0 {
		return nil, nil
	}

	ctx, span := tracer().Start(ctx, "cogload.syntax.parse")
	defer span.End()
	span.SetAttributes(attribute.Int("cogload.syntax.sentences", len(sentences)))

	convertSpans := func(input [][]cogload.SyntaxSpan) [][]sidecar.Span {
		if input == nil {
			return nil
		}
		out := make([][]sidecar.Span, len(input))
		for i, spans := range input {
			out[i] = make([]sidecar.Span, len(spans))
			for j, item := range spans {
				out[i][j] = sidecar.Span{Start: item.Start, End: item.End}
			}
		}
		return out
	}

	results, err := client.ParseWithSpans(ctx, sentences, convertSpans(immutableSpans), convertSpans(codeSpans))
	if err != nil {
		return nil, failed(span, err)
	}
	out := make([]cogload.SyntaxResult, len(results))
	for i, result := range results {
		out[i].ActionUnits = result.ActionUnits
		out[i].Fragment = result.Fragment
		out[i].GlinerError = result.GlinerError
		out[i].ControlFlow = cogload.ControlFlow{
			CondClauses:  result.ControlFlow.CondClauses,
			WhenClauses:  result.ControlFlow.WhenClauses,
			MaxCondDepth: result.ControlFlow.MaxCondDepth,
			ElseBranches: result.ControlFlow.ElseBranches,
			RetryLoops:   result.ControlFlow.RetryLoops,
			ParallelOps:  result.ControlFlow.ParallelOps,
		}
		out[i].StateTransitions = convertStateTransitions(result.StateTransitions)
		out[i].EntityInteractions = convertEntityInteractions(result.EntityInteractions)
		for _, enumeration := range result.InlineEnumerations {
			out[i].InlineEnumerations = append(out[i].InlineEnumerations, cogload.InlineEnumeration{
				Start: enumeration.Start,
				End:   enumeration.End,
				Items: enumeration.Items,
			})
		}
		for _, unit := range result.TUnits {
			out[i].TUnits = append(out[i].TUnits, cogload.SyntaxTUnit{
				Clauses: unit.Clauses,
				Start:   unit.Start,
				End:     unit.End,
			})
		}
		if result.NsubjSpan != nil {
			out[i].NsubjSpan = &cogload.SyntaxSpan{
				Start: result.NsubjSpan.Start,
				End:   result.NsubjSpan.End,
			}
		}
		for _, entity := range result.Entities {
			out[i].Entities = append(out[i].Entities, cogload.EntitySpan{
				Text:       entity.Text,
				Normalized: entity.Normalized,
				Label:      entity.Label,
				Start:      entity.Start,
				End:        entity.End,
				Score:      entity.Score,
			})
		}
	}
	return out, nil
}

func convertStateTransitions(in sidecar.StateTransitions) cogload.StateTransitions {
	var out cogload.StateTransitions
	if len(in.FromTo) > 0 {
		out.FromTo = make([]cogload.StateTransitionFromTo, len(in.FromTo))
		for i, item := range in.FromTo {
			out.FromTo[i] = cogload.StateTransitionFromTo{
				From:         cogload.SyntaxSpan{Start: item.From.Start, End: item.From.End},
				To:           cogload.SyntaxSpan{Start: item.To.Start, End: item.To.End},
				HasStateNoun: item.HasStateNoun,
			}
		}
	}
	if len(in.ToState) > 0 {
		out.ToState = make([]cogload.StateTransitionTo, len(in.ToState))
		for i, item := range in.ToState {
			out.ToState[i] = cogload.StateTransitionTo{
				To:           cogload.SyntaxSpan{Start: item.To.Start, End: item.To.End},
				HasStateNoun: item.HasStateNoun,
			}
		}
	}
	if len(in.EarsWhile) > 0 {
		out.EarsWhile = make([]cogload.StateTransitionState, len(in.EarsWhile))
		for i, item := range in.EarsWhile {
			out.EarsWhile[i] = cogload.StateTransitionState{
				State: cogload.SyntaxSpan{Start: item.State.Start, End: item.State.End},
			}
		}
	}
	if len(in.LifecycleOps) > 0 {
		out.LifecycleOps = make([]cogload.StateTransitionState, len(in.LifecycleOps))
		for i, item := range in.LifecycleOps {
			out.LifecycleOps[i] = cogload.StateTransitionState{
				State: cogload.SyntaxSpan{Start: item.State.Start, End: item.State.End},
				Exit:  item.Exit,
			}
		}
	}
	return out
}

func convertEntityInteractions(in []sidecar.EntityInteraction) []cogload.EntityInteraction {
	if len(in) == 0 {
		return nil
	}
	out := make([]cogload.EntityInteraction, len(in))
	for i, item := range in {
		converted := cogload.EntityInteraction{
			Predicate:      item.Predicate,
			SubjectPronoun: item.SubjectPronoun,
			PredicateGroup: item.PredicateGroup,
		}
		if item.SubjectSpan != nil {
			converted.SubjectSpan = &cogload.SyntaxSpan{Start: item.SubjectSpan.Start, End: item.SubjectSpan.End}
		}
		if len(item.ObjectSpans) > 0 {
			converted.ObjectSpans = make([]cogload.SyntaxSpan, len(item.ObjectSpans))
			for j, sp := range item.ObjectSpans {
				converted.ObjectSpans[j] = cogload.SyntaxSpan{Start: sp.Start, End: sp.End}
			}
		}
		if len(item.RecipientSpans) > 0 {
			converted.RecipientSpans = make([]cogload.SyntaxSpan, len(item.RecipientSpans))
			for j, sp := range item.RecipientSpans {
				converted.RecipientSpans[j] = cogload.SyntaxSpan{Start: sp.Start, End: sp.End}
			}
		}
		out[i] = converted
	}
	return out
}

// Capabilities reports the sidecar's model-backed capabilities after it starts.
func (p *lazySidecar) Capabilities() sidecar.Capabilities {
	if p.startDone != nil {
		select {
		case <-p.startDone:
		default:
			return sidecar.Capabilities{}
		}
	}
	if p.client == nil {
		return sidecar.Capabilities{}
	}
	return p.client.Capabilities()
}

// SyntaxCapabilities reports the independent models available to cogload.
func (p *lazySidecar) SyntaxCapabilities() cogload.SyntaxCapabilities {
	capabilities := p.Capabilities()
	return cogload.SyntaxCapabilities{
		Spacy:  syntaxModelCapability(capabilities.Spacy),
		Gliner: syntaxModelCapability(capabilities.Gliner),
	}
}

func syntaxModelCapability(capability sidecar.ModelCapability) cogload.SyntaxModelCapability {
	return cogload.SyntaxModelCapability{
		Available: capability.Available,
		Model:     capability.Model,
		Revision:  capability.Revision,
		Reason:    capability.Reason,
	}
}

// start awaits the published startup outcome without consuming it.
func (p *lazySidecar) start(ctx context.Context) (Client, error) {
	if p.startDone != nil {
		select {
		case <-p.startDone:
			return p.client, p.startErr
		default:
		}
		select {
		case <-p.startDone:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return p.client, p.startErr
}

// stop cancels and joins startup, then closes any client it acquired.
func (p *lazySidecar) stop() {
	p.stopOnce.Do(func() {
		if p.cancelStart != nil {
			p.cancelStart()
			<-p.startDone
		}
		if p.client != nil {
			if err := p.client.Close(); err != nil && p.warn != nil {
				_, _ = fmt.Fprintln(p.warn, "warning: stop the Python sidecar:", err)
			}
		}
	})
}

// failed records err on the span and returns it as the sidecar failing.
func failed(span trace.Span, err error) error {
	var unavailable *UnavailableError
	if !errors.As(err, &unavailable) {
		// A deliberate decision not to use the Sidecar is not a failure of it.
		err = fmt.Errorf("the Python sidecar failed: %w", err)
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	return err
}
