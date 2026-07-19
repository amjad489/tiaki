package checks

import (
	"context"
	"testing"
	"time"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/aws/aws-sdk-go-v2/aws"
	cloudtrailtypes "github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// single runs a check that is expected to produce exactly one finding.
func single(t *testing.T, fs []finding.Finding) finding.Finding {
	t.Helper()
	if len(fs) != 1 {
		t.Fatalf("expected exactly 1 finding, got %d", len(fs))
	}
	return fs[0]
}

func TestRootMFACheck(t *testing.T) {
	tests := []struct {
		name    string
		summary map[string]int32
		err     error
		want    finding.Status
	}{
		{"enabled", map[string]int32{"AccountMFAEnabled": 1}, nil, finding.StatusPass},
		{"disabled", map[string]int32{"AccountMFAEnabled": 0}, nil, finding.StatusFail},
		{"access denied", nil, apiErr("AccessDenied"), finding.StatusError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := &awsx.Provider{AccountID: "123456789012", IAM: fakeIAM{summary: tc.summary, summaryErr: tc.err}}
			got := single(t, rootMFACheck{}.Run(context.Background(), p))
			if got.Status != tc.want {
				t.Errorf("status = %s, want %s", got.Status, tc.want)
			}
			if got.Limitation == "" {
				t.Error("every finding must carry a limitation note")
			}
			if len(got.Controls) == 0 {
				t.Error("finding must carry mapped controls")
			}
		})
	}
}

func TestRootAccessKeyCheck(t *testing.T) {
	pass := &awsx.Provider{AccountID: "1", IAM: fakeIAM{summary: map[string]int32{"AccountAccessKeysPresent": 0}}}
	if got := single(t, rootAccessKeyCheck{}.Run(context.Background(), pass)); got.Status != finding.StatusPass {
		t.Errorf("no root keys should pass, got %s", got.Status)
	}
	fail := &awsx.Provider{AccountID: "1", IAM: fakeIAM{summary: map[string]int32{"AccountAccessKeysPresent": 1}}}
	if got := single(t, rootAccessKeyCheck{}.Run(context.Background(), fail)); got.Status != finding.StatusFail {
		t.Errorf("root keys present should fail, got %s", got.Status)
	}
}

func TestAccessKeyAgeCheck(t *testing.T) {
	old := aws.Time(time.Now().Add(-120 * 24 * time.Hour))
	fresh := aws.Time(time.Now().Add(-10 * 24 * time.Hour))
	p := &awsx.Provider{AccountID: "1", IAM: fakeIAM{
		users: []iamtypes.User{{UserName: aws.String("alice")}, {UserName: aws.String("bob")}},
		keys: map[string][]iamtypes.AccessKeyMetadata{
			"alice": {{AccessKeyId: aws.String("AKIAOLD"), Status: iamtypes.StatusTypeActive, CreateDate: old}},
			"bob":   {{AccessKeyId: aws.String("AKIANEW"), Status: iamtypes.StatusTypeActive, CreateDate: fresh}},
		},
	}}
	fs := accessKeyAgeCheck{}.Run(context.Background(), p)
	if len(fs) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(fs))
	}
	var pass, fail int
	for _, f := range fs {
		switch f.Status {
		case finding.StatusPass:
			pass++
		case finding.StatusFail:
			fail++
		}
	}
	if pass != 1 || fail != 1 {
		t.Errorf("expected 1 pass + 1 fail, got %d pass %d fail", pass, fail)
	}
}

func TestAccessKeyAgeNoKeys(t *testing.T) {
	p := &awsx.Provider{AccountID: "1", IAM: fakeIAM{}}
	got := single(t, accessKeyAgeCheck{}.Run(context.Background(), p))
	if got.Status != finding.StatusInfo {
		t.Errorf("no keys should be INFO, got %s", got.Status)
	}
}

func TestPasswordPolicyCheck(t *testing.T) {
	strong := &awsx.Provider{AccountID: "1", IAM: fakeIAM{passwordPolicy: &iamtypes.PasswordPolicy{MinimumPasswordLength: aws.Int32(16)}}}
	if got := single(t, passwordPolicyCheck{}.Run(context.Background(), strong)); got.Status != finding.StatusPass {
		t.Errorf("16-char policy should pass, got %s", got.Status)
	}
	weak := &awsx.Provider{AccountID: "1", IAM: fakeIAM{passwordPolicy: &iamtypes.PasswordPolicy{MinimumPasswordLength: aws.Int32(8)}}}
	if got := single(t, passwordPolicyCheck{}.Run(context.Background(), weak)); got.Status != finding.StatusFail {
		t.Errorf("8-char policy should fail, got %s", got.Status)
	}
	none := &awsx.Provider{AccountID: "1", IAM: fakeIAM{passwordErr: apiErr("NoSuchEntity")}}
	if got := single(t, passwordPolicyCheck{}.Run(context.Background(), none)); got.Status != finding.StatusFail {
		t.Errorf("missing policy should fail, got %s", got.Status)
	}
}

func TestS3PublicAccessCheck(t *testing.T) {
	allTrue := &s3types.PublicAccessBlockConfiguration{
		BlockPublicAcls: aws.Bool(true), IgnorePublicAcls: aws.Bool(true),
		BlockPublicPolicy: aws.Bool(true), RestrictPublicBuckets: aws.Bool(true),
	}
	partial := &s3types.PublicAccessBlockConfiguration{
		BlockPublicAcls: aws.Bool(true), IgnorePublicAcls: aws.Bool(false),
		BlockPublicPolicy: aws.Bool(true), RestrictPublicBuckets: aws.Bool(true),
	}
	p := &awsx.Provider{AccountID: "1", S3: fakeS3{
		buckets: []s3types.Bucket{{Name: aws.String("locked")}, {Name: aws.String("partial")}, {Name: aws.String("none")}},
		pabByName: map[string]*s3types.PublicAccessBlockConfiguration{
			"locked":  allTrue,
			"partial": partial,
		},
		pabErr: map[string]error{"none": apiErr("NoSuchPublicAccessBlockConfiguration")},
	}}
	byResource := map[string]finding.Status{}
	for _, f := range (s3PublicAccessCheck{}).Run(context.Background(), p) {
		byResource[f.Resource] = f.Status
	}
	if byResource["s3://locked"] != finding.StatusPass {
		t.Errorf("fully-locked bucket should pass, got %s", byResource["s3://locked"])
	}
	if byResource["s3://partial"] != finding.StatusFail {
		t.Errorf("partially-blocked bucket should fail, got %s", byResource["s3://partial"])
	}
	if byResource["s3://none"] != finding.StatusFail {
		t.Errorf("bucket with no PAB should fail, got %s", byResource["s3://none"])
	}
}

func TestS3EncryptionCheck(t *testing.T) {
	p := &awsx.Provider{AccountID: "1", S3: fakeS3{
		buckets: []s3types.Bucket{{Name: aws.String("enc")}, {Name: aws.String("plain")}},
		encErr:  map[string]error{"plain": apiErr("ServerSideEncryptionConfigurationNotFoundError")},
	}}
	byResource := map[string]finding.Status{}
	for _, f := range (s3EncryptionCheck{}).Run(context.Background(), p) {
		byResource[f.Resource] = f.Status
	}
	if byResource["s3://enc"] != finding.StatusPass {
		t.Errorf("encrypted bucket should pass, got %s", byResource["s3://enc"])
	}
	if byResource["s3://plain"] != finding.StatusFail {
		t.Errorf("unencrypted bucket should fail, got %s", byResource["s3://plain"])
	}
}

func TestCloudTrailMultiRegionCheck(t *testing.T) {
	arn := "arn:aws:cloudtrail:us-east-1:1:trail/main"
	logging := &awsx.Provider{AccountID: "1", CloudTrail: fakeCloudTrail{
		trails:  []cloudtrailtypes.Trail{{TrailARN: aws.String(arn), IsMultiRegionTrail: aws.Bool(true)}},
		logging: map[string]bool{arn: true},
	}}
	if got := single(t, cloudTrailMultiRegionCheck{}.Run(context.Background(), logging)); got.Status != finding.StatusPass {
		t.Errorf("logging multi-region trail should pass, got %s", got.Status)
	}

	notLogging := &awsx.Provider{AccountID: "1", CloudTrail: fakeCloudTrail{
		trails:  []cloudtrailtypes.Trail{{TrailARN: aws.String(arn), IsMultiRegionTrail: aws.Bool(true)}},
		logging: map[string]bool{arn: false},
	}}
	if got := single(t, cloudTrailMultiRegionCheck{}.Run(context.Background(), notLogging)); got.Status != finding.StatusFail {
		t.Errorf("non-logging trail should fail, got %s", got.Status)
	}

	none := &awsx.Provider{AccountID: "1", CloudTrail: fakeCloudTrail{}}
	if got := single(t, cloudTrailMultiRegionCheck{}.Run(context.Background(), none)); got.Status != finding.StatusFail {
		t.Errorf("no trail should fail, got %s", got.Status)
	}
}

func TestGuardDutyCheck(t *testing.T) {
	on := &awsx.Provider{AccountID: "1", Region: "ap-southeast-2", GuardDuty: fakeGuardDuty{detectors: []string{"d-1"}}}
	if got := single(t, guardDutyEnabledCheck{}.Run(context.Background(), on)); got.Status != finding.StatusPass {
		t.Errorf("detector present should pass, got %s", got.Status)
	}
	off := &awsx.Provider{AccountID: "1", Region: "ap-southeast-2", GuardDuty: fakeGuardDuty{}}
	if got := single(t, guardDutyEnabledCheck{}.Run(context.Background(), off)); got.Status != finding.StatusFail {
		t.Errorf("no detector should fail, got %s", got.Status)
	}
}

func TestSecurityGroupExposureCheck(t *testing.T) {
	openSSH := ec2types.SecurityGroup{
		GroupId: aws.String("sg-open"),
		IpPermissions: []ec2types.IpPermission{{
			FromPort: aws.Int32(22), ToPort: aws.Int32(22), IpProtocol: aws.String("tcp"),
			IpRanges: []ec2types.IpRange{{CidrIp: aws.String("0.0.0.0/0")}},
		}},
	}
	closed := ec2types.SecurityGroup{
		GroupId: aws.String("sg-closed"),
		IpPermissions: []ec2types.IpPermission{{
			FromPort: aws.Int32(443), ToPort: aws.Int32(443), IpProtocol: aws.String("tcp"),
			IpRanges: []ec2types.IpRange{{CidrIp: aws.String("0.0.0.0/0")}},
		}},
	}
	p := &awsx.Provider{AccountID: "1", Region: "ap-southeast-2", EC2: fakeEC2{groups: []ec2types.SecurityGroup{openSSH, closed}}}
	byResource := map[string]finding.Status{}
	for _, f := range (securityGroupExposureCheck{}).Run(context.Background(), p) {
		byResource[f.Resource] = f.Status
	}
	if byResource["security-group:sg-open"] != finding.StatusFail {
		t.Errorf("open SSH should fail, got %s", byResource["security-group:sg-open"])
	}
	if byResource["security-group:sg-closed"] != finding.StatusPass {
		t.Errorf("only 443 open should pass, got %s", byResource["security-group:sg-closed"])
	}
}

func TestEBSDefaultEncryptionCheck(t *testing.T) {
	on := &awsx.Provider{AccountID: "1", Region: "ap-southeast-2", EC2: fakeEC2{ebsByDefault: true}}
	if got := single(t, ebsDefaultEncryptionCheck{}.Run(context.Background(), on)); got.Status != finding.StatusPass {
		t.Errorf("ebs default on should pass, got %s", got.Status)
	}
	off := &awsx.Provider{AccountID: "1", Region: "ap-southeast-2", EC2: fakeEC2{ebsByDefault: false}}
	if got := single(t, ebsDefaultEncryptionCheck{}.Run(context.Background(), off)); got.Status != finding.StatusFail {
		t.Errorf("ebs default off should fail, got %s", got.Status)
	}
}
