// Command gen produces the committed sample reports (examples/sample-report.*)
// from synthetic, non-real data. Run it with `go run ./examples/gen` from the
// repo root after changing the report format so the samples stay current.
//
// The data here is entirely fictional — account 000000000000 does not exist —
// so the samples can be shared freely without exposing any real environment.
package main

import (
	"fmt"
	"os"

	"github.com/amjad489/tiaki/internal/controls"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/amjad489/tiaki/internal/report"
)

func f(id, title, cat string, sev finding.Severity, st finding.Status, res, ev, rem, lim string, ctrls ...string) finding.Finding {
	return finding.Finding{
		CheckID: id, Title: title, Category: cat, Severity: sev, Status: st,
		Resource: res, Region: "ap-southeast-2", Evidence: ev, Remediation: rem,
		Controls: controls.Resolve(ctrls...), Limitation: lim,
	}
}

func main() {
	findings := []finding.Finding{
		f("iam-root-mfa", "Root account has MFA enabled", "Identity & Access Management",
			finding.SeverityCritical, finding.StatusFail, "account:000000000000",
			"IAM account summary reports AccountMFAEnabled=0 — no MFA device is registered on the root user.",
			"Sign in as root and register a hardware or virtual MFA device.",
			"Detects only whether an MFA device is registered on the root user; it cannot verify the device is held securely.",
			"NZISM-16.6", "PSR-INFOSEC-4"),
		f("s3-public-access-block", "S3 buckets block public access", "Storage & Encryption",
			finding.SeverityHigh, finding.StatusFail, "s3://synthetic-public-assets",
			"No Public Access Block configuration is set on the bucket.",
			"Enable all four Block Public Access settings on the bucket or at the account level.",
			"Evaluates the bucket-level Public Access Block only; it does not resolve effective exposure via policies/ACLs together.",
			"NZISM-18.1", "PSR-INFOSEC-1"),
		f("ec2-sg-open-sensitive-ports", "Security groups do not expose sensitive ports", "Network Security",
			finding.SeverityHigh, finding.StatusFail, "security-group:sg-0abc123def",
			"Security group sg-0abc123def exposes [SSH/22] to 0.0.0.0/0 or ::/0.",
			"Restrict the ingress rule to specific trusted CIDRs, or front the service with a bastion / VPN.",
			"Inspects security-group rules only; it cannot determine whether an instance is actually reachable.",
			"NZISM-18.4", "PSR-INFOSEC-2"),
		f("cloudtrail-multi-region", "A multi-region CloudTrail trail is logging", "Logging & Threat Detection",
			finding.SeverityHigh, finding.StatusPass, "arn:aws:cloudtrail:ap-southeast-2:000000000000:trail/org-trail",
			"A multi-region trail is present and actively logging.",
			"No action required. Enable log file integrity validation if not already on.",
			"Confirms a multi-region trail exists and is logging; it does not verify central delivery or data-event coverage.",
			"NZISM-23.1", "PSR-INFOSEC-2"),
		f("iam-access-key-age", "IAM access keys are rotated within policy", "Identity & Access Management",
			finding.SeverityMedium, finding.StatusFail, "iam-access-key:AKIAEXAMPLE (user ci-deployer)",
			"Active access key is 214 days old (threshold 90).",
			"Rotate the key: create a new key, update consumers, then deactivate and delete the old key.",
			"Flags active keys older than 90 days by creation date only; it does not evaluate last-used time.",
			"NZISM-16.1", "PSR-INFOSEC-4"),
		f("guardduty-enabled", "GuardDuty threat detection is enabled", "Logging & Threat Detection",
			finding.SeverityMedium, finding.StatusError, "account:000000000000 (ap-southeast-2)",
			"Access denied calling the AWS API — the scanning role is missing a required read-only permission.",
			"Grant the read-only permission listed in docs/iam-policy.json to the scanning role, then re-run.",
			"An errored check has NOT been assessed. It is neither a pass nor a fail; the control state is unknown.",
			"NZISM-23.1", "PSR-GOV-5"),
		f("s3-default-encryption", "S3 buckets have default encryption enabled", "Storage & Encryption",
			finding.SeverityMedium, finding.StatusPass, "s3://synthetic-app-data",
			"A default server-side encryption rule is configured on the bucket.",
			"No action required. Consider SSE-KMS with a customer-managed key for classified data.",
			"Confirms a default encryption rule exists; it does not assess key strength or per-object overrides.",
			"NZISM-17.1", "PSR-INFOSEC-2"),
	}

	rep := report.Build("tiaki", "0.1.0", "000000000000", "ap-southeast-2", "2026-07-19T09:00:00Z", findings)

	writeFile("examples/sample-report.json", func(fp *os.File) error { return report.WriteJSON(fp, rep) })
	writeFile("examples/sample-report.html", func(fp *os.File) error { return report.WriteHTML(fp, rep) })
	fmt.Println("wrote examples/sample-report.json and examples/sample-report.html")
}

func writeFile(path string, write func(*os.File) error) {
	fp, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := write(fp); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := fp.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
