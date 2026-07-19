// Package report models a completed scan and renders it as JSON, coloured
// terminal output, or a self-contained HTML document.
package report

import (
	"github.com/amjad489/tiaki/internal/controls"
	"github.com/amjad489/tiaki/internal/finding"
)

// Report is the full result of a scan. It is the canonical structure that the
// JSON renderer serialises verbatim; the terminal and HTML renderers derive
// their views from it.
type Report struct {
	// Tool identifies the producing tool and version for provenance.
	Tool    string `json:"tool"`
	Version string `json:"version"`
	// AssessmentType is deliberately fixed to make the tool's scope explicit
	// in every artifact it produces.
	AssessmentType string `json:"assessment_type"`
	// CatalogVersion is the NZISM/PSR mapping revision used.
	CatalogVersion string `json:"catalog_version"`
	// AccountID is the assessed AWS account.
	AccountID string `json:"account_id"`
	// Region is the primary region scanned.
	Region string `json:"region"`
	// GeneratedAt is an RFC3339 timestamp supplied by the caller.
	GeneratedAt string `json:"generated_at"`
	// Summary aggregates statuses for quick triage.
	Summary Summary `json:"summary"`
	// Findings are all results, pre-sorted for presentation.
	Findings []finding.Finding `json:"findings"`
	// Disclaimer restates the readiness-not-certification boundary.
	Disclaimer string `json:"disclaimer"`
}

// Summary counts findings by status and severity.
type Summary struct {
	Total    int `json:"total"`
	Passed   int `json:"passed"`
	Failed   int `json:"failed"`
	Warnings int `json:"warnings"`
	Errors   int `json:"errors"`
	Info     int `json:"info"`

	Critical int `json:"critical_failures"`
	High     int `json:"high_failures"`
	Medium   int `json:"medium_failures"`
	Low      int `json:"low_failures"`
}

// DisclaimerText is embedded in every report.
const DisclaimerText = "This is an AUTOMATED TECHNICAL READINESS ASSESSMENT for selected NZISM and PSR " +
	"information-security controls. It is NOT a compliance certification. Automated checks cannot verify " +
	"policies, staff practices, data classification, physical security, or legal compliance. Control mappings " +
	"are indicative and versioned; interpret findings with a qualified assessor."

// Build assembles a Report from raw findings, computing the summary and sorting
// the findings for presentation.
func Build(tool, version, accountID, region, generatedAt string, findings []finding.Finding) Report {
	finding.SortFindings(findings)
	s := Summary{Total: len(findings)}
	for _, f := range findings {
		switch f.Status {
		case finding.StatusPass:
			s.Passed++
		case finding.StatusWarn:
			s.Warnings++
		case finding.StatusError:
			s.Errors++
		case finding.StatusInfo:
			s.Info++
		case finding.StatusFail:
			s.Failed++
			switch f.Severity {
			case finding.SeverityCritical:
				s.Critical++
			case finding.SeverityHigh:
				s.High++
			case finding.SeverityMedium:
				s.Medium++
			case finding.SeverityLow:
				s.Low++
			}
		}
	}
	return Report{
		Tool:           tool,
		Version:        version,
		AssessmentType: "readiness assessment",
		CatalogVersion: controls.CatalogVersion,
		AccountID:      accountID,
		Region:         region,
		GeneratedAt:    generatedAt,
		Summary:        s,
		Findings:       findings,
		Disclaimer:     DisclaimerText,
	}
}

// ExitCode returns a conventional CLI exit code: non-zero when there are
// failures or errored checks, so CI can gate on it. Passes/info/warn are 0.
func (r Report) ExitCode() int {
	if r.Summary.Failed > 0 {
		return 2
	}
	if r.Summary.Errors > 0 {
		return 1
	}
	return 0
}
