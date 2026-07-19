// Package finding defines the core result types produced by every Tiaki check.
//
// A Finding is deliberately verbose: alongside the machine-readable status it
// carries human-facing evidence, remediation guidance, the mapped NZISM/PSR
// control(s), and an explicit statement of what the automated check *cannot*
// verify. That last field is a first-class requirement of this project — Tiaki
// produces a "readiness assessment", never a "compliance certification".
package finding

import (
	"sort"

	"github.com/amjad489/tiaki/internal/controls"
)

// Severity ranks the risk of a failed check. It is independent of Status: a
// check that Passes still records the Severity it *would* have carried, which
// keeps reporting consistent and lets consumers weight results.
type Severity string

const (
	SeverityCritical Severity = "CRITICAL"
	SeverityHigh     Severity = "HIGH"
	SeverityMedium   Severity = "MEDIUM"
	SeverityLow      Severity = "LOW"
	SeverityInfo     Severity = "INFO"
)

// rank orders severities from most to least urgent for sorting.
func (s Severity) rank() int {
	switch s {
	case SeverityCritical:
		return 0
	case SeverityHigh:
		return 1
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 3
	default:
		return 4
	}
}

// Status is the outcome of evaluating a check against a resource.
type Status string

const (
	// StatusPass — the resource meets the checked control expectation.
	StatusPass Status = "PASS"
	// StatusFail — the resource does not meet the expectation.
	StatusFail Status = "FAIL"
	// StatusWarn — a condition worth attention that is not a clear failure
	// (e.g. a setting that is defensible but risky).
	StatusWarn Status = "WARN"
	// StatusError — the check could not complete (e.g. AccessDenied). This is
	// never treated as a pass; missing read permissions must be visible.
	StatusError Status = "ERROR"
	// StatusInfo — informational, no pass/fail judgement.
	StatusInfo Status = "INFO"
)

// Finding is a single evaluated result. Fields map 1:1 onto the report schema
// required by the project brief.
type Finding struct {
	// CheckID is the stable identifier of the check that produced this
	// finding, e.g. "iam-root-mfa".
	CheckID string `json:"check_id"`
	// Title is a short human-readable name for the check.
	Title string `json:"title"`
	// Category groups related checks, e.g. "Identity & Access Management".
	Category string `json:"category"`
	// Severity is the risk weight if this finding is a failure.
	Severity Severity `json:"severity"`
	// Status is the outcome.
	Status Status `json:"status"`
	// Resource is the affected AWS resource ARN or identifier. May be an
	// account-level pseudo-resource such as "account:123456789012".
	Resource string `json:"resource"`
	// Region is the AWS region the resource lives in, or "global".
	Region string `json:"region"`
	// Evidence is the observed fact that drove the status — never a
	// recommendation, only what was seen.
	Evidence string `json:"evidence"`
	// Remediation is concrete guidance to reach a passing state.
	Remediation string `json:"remediation"`
	// Controls are the mapped NZISM/PSR controls for this check.
	Controls []controls.Control `json:"controls"`
	// Limitation states, in plain language, what this automated check cannot
	// verify. Required on every finding.
	Limitation string `json:"limitation"`
	// FalsePositive notes conditions under which this finding may be a false
	// positive, so operators can triage confidently. Optional.
	FalsePositive string `json:"false_positive,omitempty"`
}

// New builds a Finding, attaching the resolved control mappings for the given
// control IDs from the active catalog. Unknown IDs are skipped by the catalog
// (and surfaced by `tiaki controls --validate`), never silently invented.
func New(checkID, title, category string, sev Severity) Finding {
	return Finding{
		CheckID:  checkID,
		Title:    title,
		Category: category,
		Severity: sev,
		Region:   "global",
	}
}

// SortFindings orders findings for stable, human-friendly reporting: failures
// before passes, then by severity, then by check ID and resource.
func SortFindings(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if sa, sb := statusRank(a.Status), statusRank(b.Status); sa != sb {
			return sa < sb
		}
		if a.Severity.rank() != b.Severity.rank() {
			return a.Severity.rank() < b.Severity.rank()
		}
		if a.CheckID != b.CheckID {
			return a.CheckID < b.CheckID
		}
		return a.Resource < b.Resource
	})
}

func statusRank(s Status) int {
	switch s {
	case StatusFail:
		return 0
	case StatusError:
		return 1
	case StatusWarn:
		return 2
	case StatusInfo:
		return 3
	case StatusPass:
		return 4
	default:
		return 5
	}
}
