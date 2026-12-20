package cmd

import (
	"fmt"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// The variables that place the Sidecar. The syntax-sidecar package owns them.
const (
	sidecarPythonEnv  = syntaxsidecar.PythonEnv
	sidecarDataDirEnv = syntaxsidecar.DataDirEnv
)

// failed records err on the span and returns it as the sidecar failing.
func failed(span trace.Span, err error) error {
	err = fmt.Errorf("the Python sidecar failed: %w", err)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	return err
}
