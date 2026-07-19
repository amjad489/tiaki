package checks

import (
	"context"
	"fmt"
	"time"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/check"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
)

const categoryIAM = "Identity & Access Management"

// accessKeyMaxAgeDays is the threshold beyond which an active IAM access key is
// flagged for rotation. NZISM expects credentials to be rotated regularly; 90
// days is a widely used, defensible default and is configurable in the roadmap.
const accessKeyMaxAgeDays = 90

func init() {
	check.Register(rootMFACheck{})
	check.Register(rootAccessKeyCheck{})
	check.Register(accessKeyAgeCheck{})
	check.Register(passwordPolicyCheck{})
}

// ---- Root account MFA -----------------------------------------------------

type rootMFACheck struct{}

func (rootMFACheck) ID() string           { return "iam-root-mfa" }
func (rootMFACheck) Title() string        { return "Root account has MFA enabled" }
func (rootMFACheck) Category() string     { return categoryIAM }
func (rootMFACheck) ControlIDs() []string { return []string{"NZISM-16.6", "PSR-INFOSEC-4"} }

func (c rootMFACheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	f := result(c.ID(), c.Title(), c.Category(), finding.SeverityCritical, c.ControlIDs())
	f.Resource = "account:" + p.AccountID
	f.Limitation = "Detects only whether an MFA device is registered on the root user. It cannot verify the device is hardware-based, held securely, or that root login is genuinely avoided in day-to-day operations."
	f.FalsePositive = "None expected; the account summary is authoritative for MFA registration."

	out, err := p.IAM.GetAccountSummary(ctx, &iam.GetAccountSummaryInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityCritical, c.ControlIDs(), f.Resource, err)}
	}
	if out.SummaryMap["AccountMFAEnabled"] == 1 {
		f.Status = finding.StatusPass
		f.Evidence = "IAM account summary reports AccountMFAEnabled=1."
		f.Remediation = "No action required. Continue to keep root MFA enabled and root usage minimal."
	} else {
		f.Status = finding.StatusFail
		f.Evidence = "IAM account summary reports AccountMFAEnabled=0 — no MFA device is registered on the root user."
		f.Remediation = "Sign in as root and register a hardware or virtual MFA device (IAM console → Security credentials → Multi-factor authentication)."
	}
	return []finding.Finding{f}
}

// ---- Root access keys -----------------------------------------------------

type rootAccessKeyCheck struct{}

func (rootAccessKeyCheck) ID() string           { return "iam-root-access-keys" }
func (rootAccessKeyCheck) Title() string        { return "Root account has no active access keys" }
func (rootAccessKeyCheck) Category() string     { return categoryIAM }
func (rootAccessKeyCheck) ControlIDs() []string { return []string{"NZISM-16.3", "PSR-INFOSEC-4"} }

func (c rootAccessKeyCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	f := result(c.ID(), c.Title(), c.Category(), finding.SeverityCritical, c.ControlIDs())
	f.Resource = "account:" + p.AccountID
	f.Limitation = "Reports presence of root access keys only. It cannot tell whether an existing key has been used, leaked, or stored securely."
	f.FalsePositive = "None expected; the account summary is authoritative for root key presence."

	out, err := p.IAM.GetAccountSummary(ctx, &iam.GetAccountSummaryInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityCritical, c.ControlIDs(), f.Resource, err)}
	}
	if out.SummaryMap["AccountAccessKeysPresent"] == 0 {
		f.Status = finding.StatusPass
		f.Evidence = "IAM account summary reports AccountAccessKeysPresent=0."
		f.Remediation = "No action required."
	} else {
		f.Status = finding.StatusFail
		f.Evidence = "IAM account summary reports AccountAccessKeysPresent=1 — the root user has one or more access keys."
		f.Remediation = "Delete root access keys (IAM console → Security credentials). Use IAM roles/users for programmatic access instead."
	}
	return []finding.Finding{f}
}

// ---- Access key age -------------------------------------------------------

type accessKeyAgeCheck struct{}

func (accessKeyAgeCheck) ID() string           { return "iam-access-key-age" }
func (accessKeyAgeCheck) Title() string        { return "IAM access keys are rotated within policy" }
func (accessKeyAgeCheck) Category() string     { return categoryIAM }
func (accessKeyAgeCheck) ControlIDs() []string { return []string{"NZISM-16.1", "PSR-INFOSEC-4"} }

func (c accessKeyAgeCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	users, err := p.IAM.ListUsers(ctx, &iam.ListUsersInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), "account:"+p.AccountID, err)}
	}

	var findings []finding.Finding
	now := time.Now()
	for _, u := range users.Users {
		userName := aws.ToString(u.UserName)
		keys, err := p.IAM.ListAccessKeys(ctx, &iam.ListAccessKeysInput{UserName: u.UserName})
		if err != nil {
			findings = append(findings, errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), "iam-user:"+userName, err))
			continue
		}
		for _, k := range keys.AccessKeyMetadata {
			if string(k.Status) != "Active" {
				continue
			}
			f := result(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs())
			f.Region = "global"
			f.Resource = fmt.Sprintf("iam-access-key:%s (user %s)", aws.ToString(k.AccessKeyId), userName)
			f.Limitation = fmt.Sprintf("Flags active keys older than %d days by creation date only. It does not evaluate last-used time or whether the key is actually required.", accessKeyMaxAgeDays)
			f.FalsePositive = "A long-lived key that is genuinely required and tightly scoped may be acceptable under a documented exception."
			ageDays := int(now.Sub(aws.ToTime(k.CreateDate)).Hours() / 24)
			if ageDays > accessKeyMaxAgeDays {
				f.Status = finding.StatusFail
				f.Evidence = fmt.Sprintf("Active access key is %d days old (threshold %d).", ageDays, accessKeyMaxAgeDays)
				f.Remediation = "Rotate the key: create a new key, update consumers, then deactivate and delete the old key."
			} else {
				f.Status = finding.StatusPass
				f.Evidence = fmt.Sprintf("Active access key is %d days old, within the %d-day threshold.", ageDays, accessKeyMaxAgeDays)
				f.Remediation = "No action required."
			}
			findings = append(findings, f)
		}
	}
	if len(findings) == 0 {
		f := result(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs())
		f.Status = finding.StatusInfo
		f.Resource = "account:" + p.AccountID
		f.Evidence = "No active IAM user access keys were found."
		f.Remediation = "No action required."
		f.Limitation = "Absence of user access keys does not imply absence of all long-lived credentials; roles and service credentials are out of scope for this check."
		findings = append(findings, f)
	}
	return findings
}

// ---- Password policy ------------------------------------------------------

type passwordPolicyCheck struct{}

func (passwordPolicyCheck) ID() string           { return "iam-password-policy" }
func (passwordPolicyCheck) Title() string        { return "Account password policy meets baseline strength" }
func (passwordPolicyCheck) Category() string     { return categoryIAM }
func (passwordPolicyCheck) ControlIDs() []string { return []string{"NZISM-16.1", "PSR-INFOSEC-4"} }

func (c passwordPolicyCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	f := result(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs())
	f.Resource = "account:" + p.AccountID
	f.Limitation = "Evaluates the account-wide IAM password policy only. Federated / SSO identities are governed by the external IdP and are out of scope."
	f.FalsePositive = "Accounts that use IAM Identity Center or an external IdP exclusively may legitimately have no IAM password policy."

	out, err := p.IAM.GetAccountPasswordPolicy(ctx, &iam.GetAccountPasswordPolicyInput{})
	if err != nil {
		if apiErrorCode(err) == "NoSuchEntity" {
			f.Status = finding.StatusFail
			f.Evidence = "No IAM account password policy is configured."
			f.Remediation = "Set a password policy requiring at least 14 characters plus complexity (IAM console → Account settings)."
			return []finding.Finding{f}
		}
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), f.Resource, err)}
	}

	minLen := aws.ToInt32(out.PasswordPolicy.MinimumPasswordLength)
	if minLen >= 14 {
		f.Status = finding.StatusPass
		f.Evidence = fmt.Sprintf("Password policy requires a minimum length of %d characters.", minLen)
		f.Remediation = "No action required."
	} else {
		f.Status = finding.StatusFail
		f.Evidence = fmt.Sprintf("Password policy minimum length is %d characters (baseline: 14).", minLen)
		f.Remediation = "Increase the minimum password length to at least 14 characters and require complexity."
	}
	return []finding.Finding{f}
}
