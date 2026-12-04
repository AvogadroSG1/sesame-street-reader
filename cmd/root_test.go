package cmd

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRootCommandRegistersAnalyzeCommand(t *testing.T) {
	command := RootCommand()
	if command.Name() != "sesame-street-reader" {
		t.Fatalf("root command name = %q, want %q", command.Name(), "sesame-street-reader")
	}

	want := map[string]bool{
		"analyze":    true,
		"cogload":    true,
		"sidecar":    true,
		"vocabulary": true,
	}
	got := map[string]bool{}
	for name := range want {
		found, _, err := command.Find([]string{name})
		got[name] = err == nil && found.Name() == name
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("registered commands (-want +got):\n%s", diff)
	}
}
