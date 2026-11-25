package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// Exit codes follow the Unix conventions documented in AGENTS.md and the CLI
// skill: 0 success, 1 runtime or I/O failure, 2 usage error.
const (
	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2
)

// usageError marks invalid flags, arguments, or metric names so they exit 2.
type usageError struct {
	err error
}

func (e usageError) Error() string {
	return e.err.Error()
}

func (e usageError) Unwrap() error {
	return e.err
}

// usageFlagError reports a flag-parsing failure as a usage error, so unknown
// flags and malformed values exit with exitUsage.
func usageFlagError(_ *cobra.Command, err error) error {
	return usageError{err: err}
}

// newUsageError wraps a formatted message as a usage error.
func newUsageError(format string, args ...any) error {
	return usageError{err: fmt.Errorf(format, args...)}
}

// ExitCode maps an error returned by Execute to a process exit status.
func ExitCode(err error) int {
	if err == nil {
		return exitSuccess
	}
	var usage usageError
	if errors.As(err, &usage) {
		return exitUsage
	}
	return exitFailure
}
