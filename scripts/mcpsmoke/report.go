package main

import (
	"fmt"
	"io"
	"strings"
)

// ChannelResult is the conclusion of one post-release smoke job, as GitHub
// reports it: success, failure, cancelled or skipped.
type ChannelResult struct {
	Channel string
	Result  string
}

// Report prints one line per channel and fails, naming every failing channel,
// unless each channel passed or was skipped on purpose.
func Report(w io.Writer, results []ChannelResult) error {
	var failing []string
	for _, r := range results {
		switch r.Result {
		case "success":
			_, _ = fmt.Fprintf(w, "PASS %s\n", r.Channel)
		case "skipped":
			_, _ = fmt.Fprintf(w, "SKIP %s\n", r.Channel)
		default:
			_, _ = fmt.Fprintf(w, "FAIL %s (%s)\n", r.Channel, r.Result)
			failing = append(failing, r.Channel)
		}
	}
	if len(failing) > 0 {
		list := strings.Join(failing, ", ")
		_, _ = fmt.Fprintf(w, "Failing channels: %s\n", list)
		return fmt.Errorf("failing channels: %s", list)
	}
	return nil
}

func parseChannelResults(args []string) ([]ChannelResult, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("%w: give at least one <channel>=<result>", errUsage)
	}
	var out []ChannelResult
	for _, arg := range args {
		channel, result, ok := strings.Cut(arg, "=")
		if !ok || channel == "" {
			return nil, fmt.Errorf("%w: %q is not <channel>=<result>", errUsage, arg)
		}
		out = append(out, ChannelResult{Channel: channel, Result: result})
	}
	return out, nil
}
