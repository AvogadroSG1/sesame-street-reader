package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

// sidecarPythonEnv names the environment variable that gives the Python
// interpreter of the syntax sidecar.
const sidecarPythonEnv = "SESAME_SIDECAR_PYTHON"

const sidecarNoDaemonEnv = "SESAME_SIDECAR_NO_DAEMON"
const sidecarIdleTimeoutEnv = "SESAME_SIDECAR_IDLE_TIMEOUT"

// sidecarDataDirEnv names the XDG Base Directory variable for user data.
const sidecarDataDirEnv = "XDG_DATA_HOME"

// sidecarMissingReason is why the syntax metrics are unavailable when no
// interpreter is configured.
const sidecarMissingReason = "the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'"

// startSyntax returns the analyzer option that gives the syntax parser, and a
// function that stops the sidecar. With no interpreter set, the option makes the
// syntax metrics unavailable with the install reason. Otherwise the sidecar
// starts in parallel with the analyzer's Go-only work.
func startSyntax(ctx context.Context) (cogload.Option, func()) {
	python := resolveSidecarPython()
	if python == "" {
		return cogload.WithSyntaxUnavailable(sidecarMissingReason), func() {}
	}
	cfg := sidecarConfig(python, honorSidecarDaemonEnv)
	parser := prestartSidecar(ctx, func(ctx context.Context) (syntaxSidecarClient, error) {
		ctx, span := tracer().Start(ctx, "cogload.syntax.start")
		defer span.End()
		client, err := connectSidecar(ctx, cfg)
		if err != nil {
			return nil, failed(span, err)
		}
		recordJobFallback(span, client)
		return client, nil
	})
	return cogload.WithSyntaxParser(parser), parser.stop
}

// connectSidecar starts or reuses the sidecar. Tests replace it.
var connectSidecar = func(ctx context.Context, cfg sidecar.Config) (syntaxSidecarClient, error) {
	client, err := sidecar.Connect(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// jobFallbackReporter is the part of *sidecar.Client that says whether the
// Windows Job Object could be set up.
type jobFallbackReporter interface {
	JobFallbackErr() error
}

// recordJobFallback records on span why the sidecar runs without a Windows Job
// Object. The sidecar still works, so the span keeps its status.
func recordJobFallback(span trace.Span, client syntaxSidecarClient) {
	reporter, ok := client.(jobFallbackReporter)
	if !ok {
		return
	}
	if err := reporter.JobFallbackErr(); err != nil {
		span.RecordError(err, trace.WithAttributes(attribute.Bool("cogload.syntax.job_fallback", true)))
	}
}

// sidecarConfig builds the sidecar configuration. Only when honorDaemonEnv is
// set do SESAME_SIDECAR_NO_DAEMON and SESAME_SIDECAR_IDLE_TIMEOUT apply;
// otherwise they are not read at all, and the sidecar runs over stdio.
func sidecarConfig(python string, honorDaemonEnv bool) sidecar.Config {
	cfg := sidecar.Config{Python: python}
	if honorDaemonEnv {
		cfg.UseDaemon = useSidecarDaemon()
		cfg.IdleTimeout = sidecarIdleTimeout()
	}
	return cfg
}

func useSidecarDaemon() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(sidecarNoDaemonEnv))) {
	case "1", "true", "yes":
		return false
	default:
		return true
	}
}

func sidecarIdleTimeout() time.Duration {
	value := strings.TrimSpace(os.Getenv(sidecarIdleTimeoutEnv))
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

// resolveSidecarPython returns the sidecar Python interpreter. It prefers
// SESAME_SIDECAR_PYTHON, then the sidecar a packaged build installed, then the
// user-level sidecar. A packaged sidecar keeps its models beside it, so
// choosing it also points SESAME_MODEL_CACHE there unless that is already set.
func resolveSidecarPython() string {
	if python := os.Getenv(sidecarPythonEnv); python != "" {
		return python
	}
	if python := installedSidecarPython(sidecarRoot); python != "" {
		if os.Getenv(sidecarModelCacheEnv) == "" {
			_ = os.Setenv(sidecarModelCacheEnv, filepath.Join(sidecarRoot, "models"))
		}
		return python
	}
	return installedSidecarPython(userSidecarRoot())
}

// userSidecarRoot returns <data dir>/sesame-street-reader, or "" when there is
// no home directory. The data dir is $XDG_DATA_HOME when set to an absolute
// path, and ~/.local/share otherwise.
func userSidecarRoot() string {
	base := os.Getenv(sidecarDataDirEnv)
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "sesame-street-reader")
}

// installedSidecarPython returns <root>/sidecar/.venv/bin/python if it exists
// as a non-directory file, or "" otherwise.
func installedSidecarPython(root string) string {
	if root == "" {
		return ""
	}
	candidate := filepath.Join(root, "sidecar", ".venv", "bin", "python")
	info, err := os.Stat(candidate)
	if err != nil || info.IsDir() {
		return ""
	}
	return candidate
}

// syntaxSidecarClient is the sidecar client surface used by lazySidecar.
type syntaxSidecarClient interface {
	ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]sidecar.Span) ([]sidecar.Result, error)
	Capabilities() sidecar.Capabilities
	Close() error
}

// lazySidecar awaits the already-starting sidecar on its first parse, including
// the probe for an empty document.
type lazySidecar struct {
	startDone   <-chan struct{}
	cancelStart context.CancelFunc
	client      syntaxSidecarClient // published by closing startDone
	startErr    error               // published by closing startDone
	stopOnce    sync.Once
}

func prestartSidecar(ctx context.Context, connect func(context.Context) (syntaxSidecarClient, error)) *lazySidecar {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	p := &lazySidecar{startDone: done, cancelStart: cancel}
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
func (p *lazySidecar) start(ctx context.Context) (syntaxSidecarClient, error) {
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
			if err := p.client.Close(); err != nil {
				rootCmd.PrintErrln("warning: stop the Python sidecar:", err)
			}
		}
	})
}

// failed records err on the span and returns it as the sidecar failing.
func failed(span trace.Span, err error) error {
	err = fmt.Errorf("the Python sidecar failed: %w", err)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	return err
}
