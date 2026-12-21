package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestReportNamesEveryFailingChannel(t *testing.T) {
	var out bytes.Buffer
	err := Report(&out, []ChannelResult{
		{"homebrew", "success"}, {"scoop", "failure"}, {"install-script", "cancelled"},
	})
	if err == nil {
		t.Fatal("a failing channel must fail the report")
	}
	for _, want := range []string{"Failing channels: scoop, install-script", "PASS homebrew", "FAIL scoop (failure)", "FAIL install-script (cancelled)"} {
		if !strings.Contains(out.String()+err.Error(), want) {
			t.Errorf("report lacks %q:\n%s%v", want, out.String(), err)
		}
	}
}

func TestReportTreatsASkippedChannelAsNeitherPassNorFailure(t *testing.T) {
	var out bytes.Buffer
	if err := Report(&out, []ChannelResult{{"homebrew", "success"}, {"scoop", "skipped"}}); err != nil {
		t.Fatalf("report: %v", err)
	}
	if !strings.Contains(out.String(), "SKIP scoop") || strings.Contains(out.String(), "Failing") {
		t.Errorf("report:\n%s", out.String())
	}
}

func TestReportTreatsAnUnknownResultAsAFailure(t *testing.T) {
	if err := Report(&bytes.Buffer{}, []ChannelResult{{"homebrew", ""}}); err == nil {
		t.Fatal("an empty result must fail")
	}
}

func TestParseChannelResults(t *testing.T) {
	got, err := parseChannelResults([]string{"homebrew=success", "scoop=failure"})
	if err != nil || len(got) != 2 || got[1] != (ChannelResult{"scoop", "failure"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := parseChannelResults([]string{"homebrew"}); err == nil {
		t.Fatal("want an error for a missing result")
	}
	if _, err := parseChannelResults(nil); err == nil {
		t.Fatal("want an error for no channels")
	}
}
