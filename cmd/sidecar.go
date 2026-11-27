package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

// sidecarPythonEnv names the environment variable that gives the Python
// interpreter of the syntax sidecar.
const sidecarPythonEnv = "SESAME_SIDECAR_PYTHON"

// sidecarDataDirEnv names the XDG Base Directory variable for user data.
const sidecarDataDirEnv = "XDG_DATA_HOME"

// sidecarMissingReason is why the syntax metrics are unavailable when no
// interpreter is configured.
const sidecarMissingReason = "the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'mise run setup'"

// startSyntax returns the analyzer option that gives the syntax parser, and a
// function that stops the sidecar. With no interpreter set, the option makes the
// syntax metrics unavailable with the install reason. Otherwise the sidecar starts
// on the first batch of Sentences, so a document with no Sentences never starts it.
func startSyntax() (cogload.Option, func()) {
	python := resolveSidecarPython()
	if python == "" {
		return cogload.WithSyntaxUnavailable(sidecarMissingReason), func() {}
	}
	parser := &lazySidecar{python: python}
	return cogload.WithSyntaxParser(parser), parser.stop
}

// resolveSidecarPython returns the configured sidecar Python interpreter,
// preferring SESAME_SIDECAR_PYTHON and falling back to the user-level
// installed sidecar when present.
func resolveSidecarPython() string {
	if python := os.Getenv(sidecarPythonEnv); python != "" {
		return python
	}
	return defaultSidecarPython()
}

// defaultSidecarPython returns the installed user-level sidecar Python
// interpreter (<data dir>/sesame-street-reader/sidecar/.venv/bin/python)
// if it exists as a non-directory file, or "" otherwise. The data dir is
// $XDG_DATA_HOME when set to an absolute path, and ~/.local/share otherwise.
func defaultSidecarPython() string {
	base := os.Getenv(sidecarDataDirEnv)
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "share")
	}
	candidate := filepath.Join(base, "sesame-street-reader", "sidecar", ".venv", "bin", "python")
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

// lazySidecar is the cogload syntax parser backed by the Python sidecar. It starts
// the sidecar on the first parse, including the probe for an empty document.
type lazySidecar struct {
	python string
	client syntaxSidecarClient
}

// ParseWithSpans sends a batch and its matched Immutable Term and masked Code Span /
// URL ranges to the sidecar. Each step runs inside a span from the shared tracer.
// A failure is reported as the sidecar failing, which is the reason the metrics show.
func (p *lazySidecar) ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]cogload.SyntaxSpan) ([]cogload.SyntaxResult, error) {
	if p.client == nil {
		client, err := p.start(ctx)
		if err != nil {
			return nil, err
		}
		p.client = client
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

	results, err := p.client.ParseWithSpans(ctx, sentences, convertSpans(immutableSpans), convertSpans(codeSpans))
	if err != nil {
		return nil, failed(span, err)
	}
	out := make([]cogload.SyntaxResult, len(results))
	for i, result := range results {
		out[i].ActionUnits = result.ActionUnits
		out[i].Fragment = result.Fragment
		out[i].GlinerError = result.GlinerError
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
				Start:      entity.Start,
				End:        entity.End,
				Score:      entity.Score,
			})
		}
	}
	return out, nil
}

// Capabilities reports the sidecar's model-backed capabilities after it starts.
func (p *lazySidecar) Capabilities() sidecar.Capabilities {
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

// start runs the sidecar and waits for its model to load, inside its own span.
func (p *lazySidecar) start(ctx context.Context) (*sidecar.Client, error) {
	ctx, span := tracer().Start(ctx, "cogload.syntax.start")
	defer span.End()
	client, err := sidecar.Start(ctx, sidecar.Config{Python: p.python})
	if err != nil {
		return nil, failed(span, err)
	}
	return client, nil
}

// stop stops the sidecar, if it was started. A failure to stop is a warning only.
func (p *lazySidecar) stop() {
	if p.client == nil {
		return
	}
	if err := p.client.Close(); err != nil {
		rootCmd.PrintErrln("warning: stop the Python sidecar:", err)
	}
}

// failed records err on the span and returns it as the sidecar failing.
func failed(span trace.Span, err error) error {
	err = fmt.Errorf("the Python sidecar failed: %w", err)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	return err
}
