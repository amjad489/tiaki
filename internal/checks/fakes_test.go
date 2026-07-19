package checks

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	cloudtrailtypes "github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// apiErr builds an error carrying an AWS API error code, so checks that branch
// on specific codes (e.g. NoSuchEntity) can be exercised deterministically.
func apiErr(code string) error {
	return &smithy.GenericAPIError{Code: code, Message: code}
}

// ---- IAM fake -------------------------------------------------------------

type fakeIAM struct {
	summary        map[string]int32
	summaryErr     error
	users          []iamtypes.User
	keys           map[string][]iamtypes.AccessKeyMetadata
	passwordPolicy *iamtypes.PasswordPolicy
	passwordErr    error
}

func (f fakeIAM) GetAccountSummary(context.Context, *iam.GetAccountSummaryInput, ...func(*iam.Options)) (*iam.GetAccountSummaryOutput, error) {
	if f.summaryErr != nil {
		return nil, f.summaryErr
	}
	return &iam.GetAccountSummaryOutput{SummaryMap: f.summary}, nil
}

func (f fakeIAM) ListUsers(context.Context, *iam.ListUsersInput, ...func(*iam.Options)) (*iam.ListUsersOutput, error) {
	return &iam.ListUsersOutput{Users: f.users}, nil
}

func (f fakeIAM) ListAccessKeys(_ context.Context, in *iam.ListAccessKeysInput, _ ...func(*iam.Options)) (*iam.ListAccessKeysOutput, error) {
	var name string
	if in.UserName != nil {
		name = *in.UserName
	}
	return &iam.ListAccessKeysOutput{AccessKeyMetadata: f.keys[name]}, nil
}

func (f fakeIAM) GetAccountPasswordPolicy(context.Context, *iam.GetAccountPasswordPolicyInput, ...func(*iam.Options)) (*iam.GetAccountPasswordPolicyOutput, error) {
	if f.passwordErr != nil {
		return nil, f.passwordErr
	}
	return &iam.GetAccountPasswordPolicyOutput{PasswordPolicy: f.passwordPolicy}, nil
}

// ---- S3 fake --------------------------------------------------------------

type fakeS3 struct {
	buckets   []s3types.Bucket
	pabByName map[string]*s3types.PublicAccessBlockConfiguration
	pabErr    map[string]error
	encErr    map[string]error // presence of an entry means GetBucketEncryption errors
}

func (f fakeS3) ListBuckets(context.Context, *s3.ListBucketsInput, ...func(*s3.Options)) (*s3.ListBucketsOutput, error) {
	return &s3.ListBucketsOutput{Buckets: f.buckets}, nil
}

func (f fakeS3) GetPublicAccessBlock(_ context.Context, in *s3.GetPublicAccessBlockInput, _ ...func(*s3.Options)) (*s3.GetPublicAccessBlockOutput, error) {
	name := *in.Bucket
	if err := f.pabErr[name]; err != nil {
		return nil, err
	}
	return &s3.GetPublicAccessBlockOutput{PublicAccessBlockConfiguration: f.pabByName[name]}, nil
}

func (f fakeS3) GetBucketEncryption(_ context.Context, in *s3.GetBucketEncryptionInput, _ ...func(*s3.Options)) (*s3.GetBucketEncryptionOutput, error) {
	if err := f.encErr[*in.Bucket]; err != nil {
		return nil, err
	}
	return &s3.GetBucketEncryptionOutput{}, nil
}

// ---- CloudTrail fake ------------------------------------------------------

type fakeCloudTrail struct {
	trails      []cloudtrailtypes.Trail
	logging     map[string]bool // keyed by trail ARN
	describeErr error
}

func (f fakeCloudTrail) DescribeTrails(context.Context, *cloudtrail.DescribeTrailsInput, ...func(*cloudtrail.Options)) (*cloudtrail.DescribeTrailsOutput, error) {
	if f.describeErr != nil {
		return nil, f.describeErr
	}
	return &cloudtrail.DescribeTrailsOutput{TrailList: f.trails}, nil
}

func (f fakeCloudTrail) GetTrailStatus(_ context.Context, in *cloudtrail.GetTrailStatusInput, _ ...func(*cloudtrail.Options)) (*cloudtrail.GetTrailStatusOutput, error) {
	logging := f.logging[*in.Name]
	return &cloudtrail.GetTrailStatusOutput{IsLogging: &logging}, nil
}

// ---- GuardDuty fake -------------------------------------------------------

type fakeGuardDuty struct {
	detectors []string
	err       error
}

func (f fakeGuardDuty) ListDetectors(context.Context, *guardduty.ListDetectorsInput, ...func(*guardduty.Options)) (*guardduty.ListDetectorsOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &guardduty.ListDetectorsOutput{DetectorIds: f.detectors}, nil
}

// ---- EC2 fake -------------------------------------------------------------

type fakeEC2 struct {
	groups       []ec2types.SecurityGroup
	groupsErr    error
	ebsByDefault bool
	ebsErr       error
}

func (f fakeEC2) DescribeSecurityGroups(context.Context, *ec2.DescribeSecurityGroupsInput, ...func(*ec2.Options)) (*ec2.DescribeSecurityGroupsOutput, error) {
	if f.groupsErr != nil {
		return nil, f.groupsErr
	}
	return &ec2.DescribeSecurityGroupsOutput{SecurityGroups: f.groups}, nil
}

func (f fakeEC2) GetEbsEncryptionByDefault(context.Context, *ec2.GetEbsEncryptionByDefaultInput, ...func(*ec2.Options)) (*ec2.GetEbsEncryptionByDefaultOutput, error) {
	if f.ebsErr != nil {
		return nil, f.ebsErr
	}
	return &ec2.GetEbsEncryptionByDefaultOutput{EbsEncryptionByDefault: &f.ebsByDefault}, nil
}
