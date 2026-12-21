package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// VerifyTested is the last check before publication: the bundle about to be
// attested and uploaded is the one the gate tested. It recomputes the hash of
// the bytes, and requires the .sha256 companion and the passing gate result to
// agree with it, for this platform and release version.
func VerifyTested(platformName, bundle, version string) error {
	p, err := lookupPlatform(platformName)
	if err != nil {
		return err
	}
	if filepath.Base(bundle) != p.BundleFile {
		return fmt.Errorf("%s is not named %s", bundle, p.BundleFile)
	}
	data, err := os.ReadFile(bundle)
	if err != nil {
		return err
	}
	if _, err := checkChecksumFile(data, bundle); err != nil {
		return err
	}
	raw, err := os.ReadFile(gateResultPath(bundle))
	if err != nil {
		return fmt.Errorf("no gate result for %s, so it was not tested: %w", p.BundleFile, err)
	}
	var result GateResult
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&result); err != nil {
		return fmt.Errorf("gate result: %w", err)
	}
	sum := sha256.Sum256(data)
	switch got := hex.EncodeToString(sum[:]); {
	case result.Platform != p.Name:
		return fmt.Errorf("gate result is for platform %q, want %q", result.Platform, p.Name)
	case result.Bundle != p.BundleFile:
		return fmt.Errorf("gate result is for %q, want %q", result.Bundle, p.BundleFile)
	case result.Version != version:
		return fmt.Errorf("gate result is for version %q, want %q", result.Version, version)
	case result.Setup != "pass":
		return fmt.Errorf("gate setup did not pass: %q", result.Setup)
	case result.Repair != "pass":
		return fmt.Errorf("gate repair did not pass: %q", result.Repair)
	case result.Metrics != len(metricKeys):
		return fmt.Errorf("gate saw %d metrics ok, want %d", result.Metrics, len(metricKeys))
	case result.SHA256 != got:
		return fmt.Errorf("%s hashes to %s, which is not the bytes the gate tested (%s)", p.BundleFile, got, result.SHA256)
	}
	return nil
}
