package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
)

// document builds a measured Document with every metric a plain number, then
// replaces one metric's raw JSON.
func documentWith(key, raw string) map[string]json.RawMessage {
	doc := map[string]json.RawMessage{}
	for _, k := range metricKeys {
		doc[k] = json.RawMessage("1.5")
	}
	if raw != "" {
		doc[key] = json.RawMessage(raw)
	}
	return doc
}

func TestCountMetricsAcceptsNumbersObjectsAndOkStatus(t *testing.T) {
	doc := documentWith("mtld", `{"status":"ok","value":42,"eligible_words":120}`)
	doc["max_sentence_length"] = json.RawMessage(`{"words":20,"line":3}`)
	ok, problems := countMetrics(doc)
	if ok != 13 || len(problems) != 0 {
		t.Fatalf("ok = %d, problems = %v, want 13 and none", ok, problems)
	}
}

func TestCountMetricsRejectsValuesThatAreNotAMeasurement(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"null", `null`, "null"},
		{"empty object", `{}`, "empty"},
		{"empty status", `{"status":""}`, "status"},
		{"status of the wrong type", `{"status":7}`, "status"},
		{"null status", `{"status":null}`, "status"},
		{"unavailable", `{"status":"unavailable","reason":"no model"}`, "unavailable"},
		{"too short", `{"status":"too_short"}`, "too_short"},
		{"a string", `"1.5"`, "not a number or object"},
		{"a boolean", `true`, "not a number or object"},
		{"an array", `[1]`, "not a number or object"},
		{"malformed", `{"status":`, "malformed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, problems := countMetrics(documentWith("entity_layer_churn", tc.raw))
			if ok != 12 {
				t.Errorf("ok = %d, want 12 (the bad metric must not count)", ok)
			}
			if len(problems) != 1 || !strings.Contains(problems[0], "entity_layer_churn") || !strings.Contains(problems[0], tc.want) {
				t.Errorf("problems = %v, want one naming entity_layer_churn and %q", problems, tc.want)
			}
		})
	}
}

func TestCountMetricsRejectsAMissingMetric(t *testing.T) {
	doc := documentWith("", "")
	delete(doc, "list_as_prose")
	ok, problems := countMetrics(doc)
	if ok != 12 || len(problems) != 1 || !strings.Contains(problems[0], "list_as_prose: missing") {
		t.Fatalf("ok = %d, problems = %v", ok, problems)
	}
}

// The smoke sample is measured by the real analyzer, not the stand-in. MTLD
// reports too_short under its minimum eligible Words, and a smoke check needs
// it ok.
func TestSampleTextIsLongEnoughForTheRealMTLD(t *testing.T) {
	report, err := cogload.New().Analyze(context.Background(), []byte(sampleText))
	if err != nil {
		t.Fatal(err)
	}
	if report.MTLD.Status != cogload.MTLDOK {
		t.Fatalf("MTLD status = %q with %d eligible words, want ok; lengthen sampleText", report.MTLD.Status, report.MTLD.EligibleWords)
	}
	short, err := cogload.New().Analyze(context.Background(), []byte("# Smoke check\n\nThe cat sat on the mat.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if short.MTLD.Status != cogload.MTLDTooShort {
		t.Fatalf("a short text reported MTLD %q, want too_short", short.MTLD.Status)
	}
}
