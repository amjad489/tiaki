package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/amjad489/tiaki/internal/finding"
)

func sampleFindings() []finding.Finding {
	return []finding.Finding{
		{CheckID: "a-pass", Title: "A", Status: finding.StatusPass, Severity: finding.SeverityLow, Limitation: "x"},
		{CheckID: "b-fail", Title: "B", Status: finding.StatusFail, Severity: finding.SeverityCritical, Limitation: "x"},
		{CheckID: "c-fail", Title: "C", Status: finding.StatusFail, Severity: finding.SeverityMedium, Limitation: "x"},
		{CheckID: "d-error", Title: "D", Status: finding.StatusError, Severity: finding.SeverityHigh, Limitation: "x"},
	}
}

func TestBuildSummary(t *testing.T) {
	r := Build("tiaki", "test", "123", "ap-southeast-2", "2026-01-01T00:00:00Z", sampleFindings())
	if r.Summary.Total != 4 || r.Summary.Passed != 1 || r.Summary.Failed != 2 || r.Summary.Errors != 1 {
		t.Errorf("summary counts wrong: %+v", r.Summary)
	}
	if r.Summary.Critical != 1 || r.Summary.Medium != 1 {
		t.Errorf("severity counts wrong: %+v", r.Summary)
	}
	if r.AssessmentType != "readiness assessment" {
		t.Errorf("assessment type must be fixed, got %q", r.AssessmentType)
	}
	if !strings.Contains(r.Disclaimer, "NOT a compliance certification") {
		t.Error("disclaimer must state it is not a certification")
	}
}

func TestBuildSortsFailuresFirst(t *testing.T) {
	r := Build("tiaki", "test", "123", "r", "t", sampleFindings())
	if r.Findings[0].Status != finding.StatusFail {
		t.Errorf("first finding should be a failure, got %s", r.Findings[0].Status)
	}
	// Critical failure must sort before the medium failure.
	if r.Findings[0].CheckID != "b-fail" {
		t.Errorf("critical failure should sort first, got %s", r.Findings[0].CheckID)
	}
}

func TestExitCode(t *testing.T) {
	fail := Build("t", "v", "1", "r", "t", sampleFindings())
	if fail.ExitCode() != 2 {
		t.Errorf("report with failures should exit 2, got %d", fail.ExitCode())
	}
	clean := Build("t", "v", "1", "r", "t", []finding.Finding{
		{CheckID: "ok", Status: finding.StatusPass, Limitation: "x"},
	})
	if clean.ExitCode() != 0 {
		t.Errorf("clean report should exit 0, got %d", clean.ExitCode())
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	r := Build("tiaki", "test", "123", "ap-southeast-2", "2026-01-01T00:00:00Z", sampleFindings())
	var buf bytes.Buffer
	if err := WriteJSON(&buf, r); err != nil {
		t.Fatal(err)
	}
	var back Report
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil {
		t.Fatalf("JSON did not round-trip: %v", err)
	}
	if back.Summary.Total != r.Summary.Total {
		t.Errorf("round-trip lost data: %d vs %d", back.Summary.Total, r.Summary.Total)
	}
}

func TestWriteHTMLContainsKeyContent(t *testing.T) {
	r := Build("tiaki", "test", "123456789012", "ap-southeast-2", "2026-01-01T00:00:00Z", sampleFindings())
	var buf bytes.Buffer
	if err := WriteHTML(&buf, r); err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	for _, want := range []string{"<!doctype html>", "123456789012", "readiness", "Limitation"} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML report missing %q", want)
		}
	}
}
