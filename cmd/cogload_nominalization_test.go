package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

// cogloadNominalizationOutput is the part of the --json object these tests read.
type cogloadNominalizationOutput struct {
	Document struct {
		NominalizationDensity struct {
			UntaggedSentences *int             `json:"untagged_sentences"`
			Top               []map[string]any `json:"top"`
			DensestBlock      map[string]any   `json:"densest_block"`
		} `json:"nominalization_density"`
	} `json:"document"`
	Blocks []struct {
		NominalizationDensity map[string]any `json:"nominalization_density"`
	} `json:"blocks"`
}

func TestCogloadJSONNominalizationWithNoNominalizations(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "The cat sat on the mat.\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var got cogloadNominalizationOutput
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	density := got.Document.NominalizationDensity
	if density.UntaggedSentences == nil || *density.UntaggedSentences != 0 {
		t.Errorf("untagged_sentences = %v, want 0", density.UntaggedSentences)
	}
	if density.Top == nil || len(density.Top) != 0 {
		t.Errorf("top = %v, want an empty list", density.Top)
	}
	if density.DensestBlock != nil {
		t.Errorf("densest_block = %v, want it left out", density.DensestBlock)
	}
	if len(got.Blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(got.Blocks))
	}
	block := got.Blocks[0].NominalizationDensity
	if block["status"] != "too_short" {
		t.Errorf("block status = %v, want too_short", block["status"])
	}
	if _, ok := block["value"]; ok {
		t.Errorf("too_short block has a value: %v", block)
	}
}

func TestCogloadTableShowsNominalizationBasis(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md",
		"The team made a decision about the deployment last week. The station is in the city. Scalability was a requirement for the whole platform.\n\n"+
			"We like the decision.\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	want := "5 of 28 words; 0 exempt; top: decision (2), deployment (1), requirement (1), scalability (1); densest block line 1 (16.67)"
	if !strings.Contains(out, want) {
		t.Errorf("table does not contain the Nominalization basis %q:\n%s", want, out)
	}
	if strings.Contains(out, "untagged") {
		t.Errorf("table mentions untagged sentences when there are none:\n%s", out)
	}
}
