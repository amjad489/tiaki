// Package checks contains Tiaki's individual read-only control checks. Each
// file registers one check via check.Register in its init function.
package checks

import (
	"errors"

	"github.com/amjad489/tiaki/internal/controls"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/aws/smithy-go"
)

// apiErrorCode extracts the AWS API error code from an error, if present.
// Checks use it to distinguish "the feature is simply not configured" (a
// legitimate FAIL) from a genuine call failure (STATUS Error).
func apiErrorCode(err error) string {
	var ae smithy.APIError
	if errors.As(err, &ae) {
		return ae.ErrorCode()
	}
	return ""
}

// isAccessDenied reports whether an error is an authorization failure, which
// Tiaki surfaces as StatusError (never a pass) so that missing read
// permissions are always visible in the report.
func isAccessDenied(err error) bool {
	switch apiErrorCode(err) {
	case "AccessDenied", "AccessDeniedException", "UnauthorizedOperation",
		"AuthorizationError", "NotAuthorized":
		return true
	}
	return false
}

// result is a small builder that fills the common fields of a Finding so each
// check reads as a sequence of intent-revealing assignments.
func result(checkID, title, category string, sev finding.Severity, controlIDs []string) finding.Finding {
	f := finding.New(checkID, title, category, sev)
	f.Controls = controls.Resolve(controlIDs...)
	return f
}

// errorFinding builds a StatusError finding for a failed AWS call.
func errorFinding(checkID, title, category string, sev finding.Severity, controlIDs []string, resource string, err error) finding.Finding {
	f := result(checkID, title, category, sev, controlIDs)
	f.Status = finding.StatusError
	f.Resource = resource
	if isAccessDenied(err) {
		f.Evidence = "Access denied calling the AWS API — the scanning role is missing a required read-only permission for this check."
		f.Remediation = "Grant the read-only permission listed in docs/iam-policy.json to the scanning role, then re-run."
	} else {
		f.Evidence = "The AWS API call failed: " + err.Error()
		f.Remediation = "Re-run the scan; if the error persists, verify service availability in the target region."
	}
	f.Limitation = "An errored check has NOT been assessed. It is neither a pass nor a fail; the underlying control state is unknown."
	return f
}
