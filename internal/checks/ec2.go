package checks

import (
	"context"
	"fmt"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/check"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

const categoryNetwork = "Network Security"

// sensitivePorts are ports that should almost never be open to the whole
// internet. Exposure of these is treated as a high-severity failure.
var sensitivePorts = map[int32]string{
	22:    "SSH",
	3389:  "RDP",
	3306:  "MySQL",
	5432:  "PostgreSQL",
	1433:  "MSSQL",
	27017: "MongoDB",
	6379:  "Redis",
	9200:  "Elasticsearch",
}

func init() {
	check.Register(securityGroupExposureCheck{})
	check.Register(ebsDefaultEncryptionCheck{})
}

// ---- Security group exposure ----------------------------------------------

type securityGroupExposureCheck struct{}

func (securityGroupExposureCheck) ID() string { return "ec2-sg-open-sensitive-ports" }
func (securityGroupExposureCheck) Title() string {
	return "Security groups do not expose sensitive ports to 0.0.0.0/0"
}
func (securityGroupExposureCheck) Category() string { return categoryNetwork }
func (securityGroupExposureCheck) ControlIDs() []string {
	return []string{"NZISM-18.4", "PSR-INFOSEC-2"}
}

func (c securityGroupExposureCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	out, err := p.EC2.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs(), "account:"+p.AccountID, err)}
	}

	var findings []finding.Finding
	for _, sg := range out.SecurityGroups {
		sgID := aws.ToString(sg.GroupId)
		var exposed []string
		for _, perm := range sg.IpPermissions {
			openToWorld := false
			for _, r := range perm.IpRanges {
				if aws.ToString(r.CidrIp) == "0.0.0.0/0" {
					openToWorld = true
				}
			}
			for _, r := range perm.Ipv6Ranges {
				if aws.ToString(r.CidrIpv6) == "::/0" {
					openToWorld = true
				}
			}
			if !openToWorld {
				continue
			}
			from, to := aws.ToInt32(perm.FromPort), aws.ToInt32(perm.ToPort)
			for port, name := range sensitivePorts {
				if port >= from && port <= to {
					exposed = append(exposed, fmt.Sprintf("%s/%d", name, port))
				}
			}
		}

		f := result(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs())
		f.Region = p.Region
		f.Resource = "security-group:" + sgID
		f.Limitation = "Inspects security-group rules only. It cannot determine whether an instance using the group is actually reachable (NACLs, route tables, public IP assignment, and WAF/proxy layers are not evaluated)."
		f.FalsePositive = "A bastion or load-balancer group may intentionally allow a port from anywhere; validate against intended architecture before acting."

		if len(exposed) > 0 {
			f.Status = finding.StatusFail
			f.Evidence = fmt.Sprintf("Security group %s exposes %v to 0.0.0.0/0 or ::/0.", sgID, exposed)
			f.Remediation = "Restrict the ingress rule to specific trusted CIDRs, or front the service with a bastion / VPN / load balancer."
		} else {
			f.Status = finding.StatusPass
			f.Evidence = fmt.Sprintf("Security group %s exposes no monitored sensitive ports to the internet.", sgID)
			f.Remediation = "No action required."
		}
		findings = append(findings, f)
	}
	return findings
}

// ---- EBS default encryption -----------------------------------------------

type ebsDefaultEncryptionCheck struct{}

func (ebsDefaultEncryptionCheck) ID() string       { return "ec2-ebs-default-encryption" }
func (ebsDefaultEncryptionCheck) Title() string    { return "EBS encryption-by-default is enabled" }
func (ebsDefaultEncryptionCheck) Category() string { return categoryS3 }
func (ebsDefaultEncryptionCheck) ControlIDs() []string {
	return []string{"NZISM-17.1", "PSR-INFOSEC-2"}
}

func (c ebsDefaultEncryptionCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
	f := result(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs())
	f.Region = p.Region
	f.Resource = "account:" + p.AccountID + " (" + p.Region + ")"
	f.Limitation = "EBS encryption-by-default is a per-region account setting; this check covers only the target region and does not re-encrypt pre-existing unencrypted volumes."
	f.FalsePositive = "None expected for the target region."

	out, err := p.EC2.GetEbsEncryptionByDefault(ctx, &ec2.GetEbsEncryptionByDefaultInput{})
	if err != nil {
		return []finding.Finding{errorFinding(c.ID(), c.Title(), c.Category(), finding.SeverityMedium, c.ControlIDs(), f.Resource, err)}
	}
	if aws.ToBool(out.EbsEncryptionByDefault) {
		f.Status = finding.StatusPass
		f.Evidence = "EBS encryption-by-default is enabled in the target region."
		f.Remediation = "No action required. Repeat for every region in use."
	} else {
		f.Status = finding.StatusFail
		f.Evidence = "EBS encryption-by-default is disabled in the target region."
		f.Remediation = "Enable EBS encryption-by-default (EC2 console → EBS encryption) in every in-use region."
	}
	return []finding.Finding{f}
}
