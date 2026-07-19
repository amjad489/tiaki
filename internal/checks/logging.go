package checks

import (
	"context"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/check"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
)

const categoryLogging = "Logging & Threat Detection"

func init() {
	check.Register(cloudTrailMultiRegionCheck{})
	check.Register(guardDutyEnabledCheck{})
}

// ---- CloudTrail multi-region ----------------------------------------------

type cloudTrailMultiRegionCheck struct{}

func (cloudTrailMultiRegionCheck) ID() string       { return "cloudtrail-multi-region" }
func (cloudTrailMultiRegionCheck) Title() string    { return "A multi-region CloudTrail trail is logging" }
func (cloudTrailMultiRegionCheck) Category() string { return categoryLogging }
func (cloudTrailMultiRegionCheck) ControlIDs() []string {
	return []string{"NZISM-23.1", "PSR-INFOSEC-2"}
}

func (c cloudTrailMultiRegionCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	f := result(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs())
	f.Resource = "account:" + p.AccountID
	f.Limitation = "Confirms a multi-region trail exists and is logging. It does not verify log file integrity validation, delivery to a protected/central account, or that management + data events are both captured."
	f.FalsePositive = "An organisation trail managed in a separate delegated account may not be visible here even though logging is in place."

	out, err := p.CloudTrail.DescribeTrails(ctx, &cloudtrail.DescribeTrailsInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs(), f.Resource, err)}
	}

	for _, t := range out.TrailList {
		if !aws.ToBool(t.IsMultiRegionTrail) {
			continue
		}
		status, err := p.CloudTrail.GetTrailStatus(ctx, &cloudtrail.GetTrailStatusInput{Name: t.TrailARN})
		if err != nil {
			continue
		}
		if aws.ToBool(status.IsLogging) {
			f.Status = finding.StatusPass
			f.Resource = aws.ToString(t.TrailARN)
			f.Evidence = "A multi-region trail is present and actively logging."
			f.Remediation = "No action required. Enable log file integrity validation if not already on."
			return []finding.Finding{f}
		}
	}

	f.Status = finding.StatusFail
	f.Evidence = "No multi-region CloudTrail trail was found in a logging state."
	f.Remediation = "Create a multi-region trail delivering to a dedicated, access-restricted S3 bucket, and ensure it is logging."
	return []finding.Finding{f}
}

// ---- GuardDuty ------------------------------------------------------------

type guardDutyEnabledCheck struct{}

func (guardDutyEnabledCheck) ID() string           { return "guardduty-enabled" }
func (guardDutyEnabledCheck) Title() string        { return "GuardDuty threat detection is enabled" }
func (guardDutyEnabledCheck) Category() string     { return categoryLogging }
func (guardDutyEnabledCheck) ControlIDs() []string { return []string{"NZISM-23.1", "PSR-GOV-5"} }

func (c guardDutyEnabledCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	f := result(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs())
	f.Resource = "account:" + p.AccountID + " (" + p.Region + ")"
	f.Region = p.Region
	f.Limitation = "Checks only the configured primary region. GuardDuty is regional; other regions are assessed only when Tiaki is run against them. It does not verify findings are triaged or routed to a SIEM."
	f.FalsePositive = "In a delegated-administrator setup, member-account detectors may be managed centrally and still provide coverage."

	out, err := p.GuardDuty.ListDetectors(ctx, &guardduty.ListDetectorsInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), f.Resource, err)}
	}
	if len(out.DetectorIds) > 0 {
		f.Status = finding.StatusPass
		f.Evidence = "At least one GuardDuty detector is present in the target region."
		f.Remediation = "No action required. Confirm findings are exported to your monitoring pipeline."
	} else {
		f.Status = finding.StatusFail
		f.Evidence = "No GuardDuty detector exists in the target region."
		f.Remediation = "Enable GuardDuty in all in-use regions, ideally via an organisation delegated administrator."
	}
	return []finding.Finding{f}
}
