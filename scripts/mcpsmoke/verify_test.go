package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func passingGate(t *testing.T) bundleFixture {
	t.Helper()
	fastPolling(t)
	b := makeBundle(t, nil)
	if _, err := Gate(t.Context(), gateOptions(t, b, "ok")); err != nil {
		t.Fatalf("gate: %v", err)
	}
	return b
}

func TestVerifyTestedAcceptsTheBytesTheGateTested(t *testing.T) {
	b := passingGate(t)
	if err := VerifyTested(hostPlatform(), b.path, b.version); err != nil {
		t.Fatalf("verify-tested: %v", err)
	}
}

func TestVerifyTestedRejectsBytesThatChangedAfterTheGate(t *testing.T) {
	b := passingGate(t)
	data, _ := os.ReadFile(b.path)
	data[0] ^= 0xff
	if err := os.WriteFile(b.path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyTested(hostPlatform(), b.path, b.version); err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("err = %v, want a sha256 mismatch", err)
	}
}

func TestVerifyTestedRejectsAChecksumThatWasRewrittenToMatch(t *testing.T) {
	b := passingGate(t)
	data, _ := os.ReadFile(b.path)
	data[0] ^= 0xff
	writeBundleFiles(t, b.path, data) // bundle and .sha256 agree, the gate result does not
	err := VerifyTested(hostPlatform(), b.path, b.version)
	if err == nil || !strings.Contains(err.Error(), "not the bytes the gate tested") {
		t.Fatalf("err = %v, want the gate hash to disagree", err)
	}
}

func TestVerifyTestedRejectsMissingOrFailedOrMismatchedGateResults(t *testing.T) {
	rewrite := func(t *testing.T, b bundleFixture, edit func(*GateResult)) {
		t.Helper()
		var r GateResult
		raw, _ := os.ReadFile(b.path + ".gate.json")
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		edit(&r)
		out, _ := json.Marshal(r)
		if err := os.WriteFile(b.path+".gate.json", out, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name string
		edit func(t *testing.T, b bundleFixture)
		want string
	}{
		{"no gate result", func(t *testing.T, b bundleFixture) { _ = os.Remove(b.path + ".gate.json") }, "gate result"},
		{"setup did not pass", func(t *testing.T, b bundleFixture) { rewrite(t, b, func(r *GateResult) { r.Setup = "fail" }) }, "setup"},
		{"repair did not pass", func(t *testing.T, b bundleFixture) { rewrite(t, b, func(r *GateResult) { r.Repair = "" }) }, "repair"},
		{"fewer than thirteen metrics", func(t *testing.T, b bundleFixture) { rewrite(t, b, func(r *GateResult) { r.Metrics = 12 }) }, "13"},
		{"another version", func(t *testing.T, b bundleFixture) { rewrite(t, b, func(r *GateResult) { r.Version = "9.9.9" }) }, "version"},
		{"another platform", func(t *testing.T, b bundleFixture) {
			other := "windows-amd64"
			if hostPlatform() == other {
				other = "darwin-arm64"
			}
			rewrite(t, b, func(r *GateResult) { r.Platform = other })
		}, "platform"},
		{"no checksum companion", func(t *testing.T, b bundleFixture) { _ = os.Remove(b.path + ".sha256") }, "sha256"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := passingGate(t)
			tc.edit(t, b)
			err := VerifyTested(hostPlatform(), b.path, b.version)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want a failure mentioning %q", err, tc.want)
			}
		})
	}
}
