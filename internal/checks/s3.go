package checks

import (
	"context"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/check"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const categoryS3 = "Storage & Encryption"

func init() {
	check.Register(s3PublicAccessCheck{})
	check.Register(s3EncryptionCheck{})
}

// ---- S3 public access block ----------------------------------------------

type s3PublicAccessCheck struct{}

func (s3PublicAccessCheck) ID() string           { return "s3-public-access-block" }
func (s3PublicAccessCheck) Title() string        { return "S3 buckets block public access" }
func (s3PublicAccessCheck) Category() string     { return categoryS3 }
func (s3PublicAccessCheck) ControlIDs() []string { return []string{"NZISM-18.1", "PSR-INFOSEC-1"} }

func (c s3PublicAccessCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	buckets, err := p.S3.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs(), "account:"+p.AccountID, err)}
	}
	var findings []finding.Finding
	for _, b := range buckets.Buckets {
		name := aws.ToString(b.Name)
		f := result(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs())
		f.Resource = "s3://" + name
		f.Limitation = "Evaluates the bucket-level Public Access Block only. It does not resolve effective public exposure through account-level settings, bucket policies, ACLs, or Access Points in combination."
		f.FalsePositive = "A bucket intentionally serving public content (e.g. a static website) will be flagged; treat as an accepted, documented exception."

		out, err := p.S3.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: b.Name})
		if err != nil {
			if apiErrorCode(err) == "NoSuchPublicAccessBlockConfiguration" {
				f.Status = finding.StatusFail
				f.Evidence = "No Public Access Block configuration is set on the bucket."
				f.Remediation = "Enable all four Block Public Access settings on the bucket, or at the account level for blanket protection."
				findings = append(findings, f)
				continue
			}
			findings = append(findings, errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs(), f.Resource, err))
			continue
		}
		cfg := out.PublicAccessBlockConfiguration
		allBlocked := cfg != nil &&
			aws.ToBool(cfg.BlockPublicAcls) &&
			aws.ToBool(cfg.IgnorePublicAcls) &&
			aws.ToBool(cfg.BlockPublicPolicy) &&
			aws.ToBool(cfg.RestrictPublicBuckets)
		if allBlocked {
			f.Status = finding.StatusPass
			f.Evidence = "All four Block Public Access settings are enabled on the bucket."
			f.Remediation = "No action required."
		} else {
			f.Status = finding.StatusFail
			f.Evidence = "One or more Block Public Access settings are disabled on the bucket."
			f.Remediation = "Enable all four Block Public Access settings unless the bucket is an accepted public-content exception."
		}
		findings = append(findings, f)
	}
	return findings
}

// ---- S3 default encryption ------------------------------------------------

type s3EncryptionCheck struct{}

func (s3EncryptionCheck) ID() string           { return "s3-default-encryption" }
func (s3EncryptionCheck) Title() string        { return "S3 buckets have default encryption enabled" }
func (s3EncryptionCheck) Category() string     { return categoryS3 }
func (s3EncryptionCheck) ControlIDs() []string { return []string{"NZISM-17.1", "PSR-INFOSEC-2"} }

func (c s3EncryptionCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	buckets, err := p.S3.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), "account:"+p.AccountID, err)}
	}
	var findings []finding.Finding
	for _, b := range buckets.Buckets {
		name := aws.ToString(b.Name)
		f := result(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs())
		f.Resource = "s3://" + name
		f.Limitation = "Confirms a default encryption rule exists. It does not assess key strength, whether a customer-managed KMS key is used, or per-object encryption overrides."
		f.FalsePositive = "Since Jan 2023 AWS applies SSE-S3 by default; a bucket may be encrypted even where organisational policy prefers SSE-KMS. This check treats any default rule as a pass."

		_, err := p.S3.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: b.Name})
		if err != nil {
			if apiErrorCode(err) == "ServerSideEncryptionConfigurationNotFoundError" {
				f.Status = finding.StatusFail
				f.Evidence = "No default server-side encryption rule is configured on the bucket."
				f.Remediation = "Enable default encryption (SSE-S3 or SSE-KMS) on the bucket."
				findings = append(findings, f)
				continue
			}
			findings = append(findings, errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), f.Resource, err))
			continue
		}
		f.Status = finding.StatusPass
		f.Evidence = "A default server-side encryption rule is configured on the bucket."
		f.Remediation = "No action required. Consider SSE-KMS with a customer-managed key for classified data."
		findings = append(findings, f)
	}
	return findings
}
