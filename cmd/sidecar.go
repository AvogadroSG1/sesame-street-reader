package cmd

import (
	"context"
	"fmt"
	"os"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

// sidecarPythonEnv names the environment variable that gives the Python
// interpreter of the syntax sidecar.
const sidecarPythonEnv = "SESAME_SIDECAR_PYTHON"

// sidecarMissingReason is why the syntax metrics are unavailable when no
// interpreter is configured.
const sidecarMissingReason = "the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'mise run setup'"

// startSyntax returns the analyzer option that gives the syntax parser, and a
// function that stops the sidecar. With no interpreter set, the option makes the
// syntax metrics unavailable with the install reason. Otherwise the sidecar starts
// on the first batch of Sentences, so a document with no Sentences never starts it.
func startSyntax() (cogload.Option, func()) {
	python := os.Getenv(sidecarPythonEnv)
	if python == "" {
		return cogload.WithSyntaxUnavailable(sidecarMissingReason), func() {}
	}
	parser := &lazySidecar{python: python}
	return cogload.WithSyntaxParser(parser), parser.stop
}

// lazySidecar is the cogload syntax parser backed by the Python sidecar. It starts
// the sidecar on its first batch and keeps it for the rest of the run.
type lazySidecar struct {
	python string
	client *sidecar.Client
}

// Parse sends the batch to the sidecar, starting it first when needed. Each step
// runs inside a span from the shared tracer. A failure is reported as the sidecar
// failing, which is the reason the metrics show.
func (p *lazySidecar) Parse(ctx context.Context, sentences []string) ([]cogload.SyntaxResult, error) {
	if p.client == nil {
		client, err := p.start(ctx)
		if err != nil {
			return nil, err
		}
		p.client = client
	}

	ctx, span := tracer().Start(ctx, "cogload.syntax.parse")
	defer span.End()
	span.SetAttributes(attribute.Int("cogload.syntax.sentences", len(sentences)))

	results, err := p.client.Parse(ctx, sentences)
	if err != nil {
		return nil, failed(span, err)
	}
	out := make([]cogload.SyntaxResult, len(results))
	for i, result := range results {
		out[i].Fragment = result.Fragment
		for _, unit := range result.TUnits {
			out[i].TUnits = append(out[i].TUnits, cogload.SyntaxTUnit{
				Clauses: unit.Clauses,
				Start:   unit.Start,
				End:     unit.End,
			})
		}
	}
	return out, nil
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
