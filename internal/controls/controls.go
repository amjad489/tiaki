// Package controls holds Tiaki's versioned mappings from automated AWS checks
// to New Zealand Information Security Manual (NZISM) and Protective Security
// Requirements (PSR) controls.
//
// These mappings are INDICATIVE, not authoritative. They express which control
// a technical check is *relevant to*, to help an operator assemble evidence.
// They are not a legal interpretation and do not constitute certification.
// Every mapping is versioned (see CatalogVersion) so that reports are
// reproducible and reviewers can see exactly which revision produced them.
package controls

import "sort"

// CatalogVersion identifies the revision of the mapping set embedded in this
// build. Bump it (and CHANGELOG.md) whenever a mapping changes so that historic
// reports remain interpretable.
const CatalogVersion = "nzism-psr-map-0.1.0"

// Framework names the source standard for a control.
type Framework string

const (
	FrameworkNZISM Framework = "NZISM"
	FrameworkPSR   Framework = "PSR"
)

// Control is a single mapped control reference.
type Control struct {
	Framework Framework `json:"framework"`
	// ID is the reference within the framework, e.g. "NZISM-16.3" or
	// "PSR-INFOSEC-2". These are section/requirement references, not verbatim
	// NZISM CIDs, and are intended to point a reader to the relevant guidance.
	ID string `json:"id"`
	// Title summarises the control's intent.
	Title string `json:"title"`
	// Section is the chapter/section within the framework document.
	Section string `json:"section"`
	// URL links to the authoritative published guidance.
	URL string `json:"url"`
}

// catalog is the single source of truth, keyed by control ID.
var catalog = map[string]Control{
	"NZISM-16.1": {
		Framework: FrameworkNZISM, ID: "NZISM-16.1",
		Title:   "Identification, Authentication and Passwords",
		Section: "Chapter 16 — Access Control and Passwords",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-16.3": {
		Framework: FrameworkNZISM, ID: "NZISM-16.3",
		Title:   "Privileged Access Management",
		Section: "Chapter 16 — Access Control and Passwords",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-16.6": {
		Framework: FrameworkNZISM, ID: "NZISM-16.6",
		Title:   "Multi-factor Authentication",
		Section: "Chapter 16 — Access Control and Passwords",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-17.1": {
		Framework: FrameworkNZISM, ID: "NZISM-17.1",
		Title:   "Cryptographic Fundamentals",
		Section: "Chapter 17 — Cryptography",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-17.9": {
		Framework: FrameworkNZISM, ID: "NZISM-17.9",
		Title:   "Cryptographic Key Management",
		Section: "Chapter 17 — Cryptography",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-18.1": {
		Framework: FrameworkNZISM, ID: "NZISM-18.1",
		Title:   "Network Security and Segmentation",
		Section: "Chapter 18 — Network Security",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-18.4": {
		Framework: FrameworkNZISM, ID: "NZISM-18.4",
		Title:   "Network Perimeter and Gateway Controls",
		Section: "Chapter 18 — Network Security",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-23.1": {
		Framework: FrameworkNZISM, ID: "NZISM-23.1",
		Title:   "Event Logging and Auditing",
		Section: "Chapter 23 — Monitoring and Audit",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-23.5": {
		Framework: FrameworkNZISM, ID: "NZISM-23.5",
		Title:   "Log Retention and Protection",
		Section: "Chapter 23 — Monitoring and Audit",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"NZISM-6.4": {
		Framework: FrameworkNZISM, ID: "NZISM-6.4",
		Title:   "Business Continuity and Backups",
		Section: "Chapter 6 — Information Security Monitoring",
		URL:     "https://nzism.gcsb.govt.nz/ism-document/",
	},
	"PSR-INFOSEC-1": {
		Framework: FrameworkPSR, ID: "PSR-INFOSEC-1",
		Title:   "Understand what you need to protect",
		Section: "INFOSEC — Information security",
		URL:     "https://www.protectivesecurity.govt.nz/policy/information-security",
	},
	"PSR-INFOSEC-2": {
		Framework: FrameworkPSR, ID: "PSR-INFOSEC-2",
		Title:   "Design your information security",
		Section: "INFOSEC — Information security",
		URL:     "https://www.protectivesecurity.govt.nz/policy/information-security",
	},
	"PSR-INFOSEC-4": {
		Framework: FrameworkPSR, ID: "PSR-INFOSEC-4",
		Title:   "Manage access to information and systems",
		Section: "INFOSEC — Information security",
		URL:     "https://www.protectivesecurity.govt.nz/policy/information-security",
	},
	"PSR-GOV-5": {
		Framework: FrameworkPSR, ID: "PSR-GOV-5",
		Title:   "Assurance and continuous improvement",
		Section: "GOVSEC — Security governance",
		URL:     "https://www.protectivesecurity.govt.nz/about/framework",
	},
}

// Resolve returns the Control records for the given IDs, in the order given.
// Unknown IDs are skipped; use Validate to detect them at build/test time so a
// typo can never silently drop a mapping from a report.
func Resolve(ids ...string) []Control {
	out := make([]Control, 0, len(ids))
	for _, id := range ids {
		if c, ok := catalog[id]; ok {
			out = append(out, c)
		}
	}
	return out
}

// Validate reports any IDs that are not present in the catalog.
func Validate(ids ...string) []string {
	var missing []string
	for _, id := range ids {
		if _, ok := catalog[id]; !ok {
			missing = append(missing, id)
		}
	}
	return missing
}

// All returns every control in the catalog, sorted by ID, for `tiaki controls`.
func All() []Control {
	out := make([]Control, 0, len(catalog))
	for _, c := range catalog {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
