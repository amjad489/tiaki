// Package awsx wraps the AWS SDK for Go v2 behind narrow, per-service
// interfaces. Each interface declares only the methods Tiaki actually calls.
//
// Two properties fall out of this design:
//   - The concrete *iam.Client, *s3.Client, … satisfy these interfaces for
//     free (matching method signatures), so production code is a thin factory.
//   - Unit tests supply hand-written fakes that return canned SDK responses,
//     giving deterministic "mocked AWS" tests with no network and no external
//     mock-library dependency.
package awsx

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// IAMAPI is the subset of the IAM client Tiaki uses.
type IAMAPI interface {
	GetAccountSummary(ctx context.Context, in *iam.GetAccountSummaryInput, opts ...func(*iam.Options)) (*iam.GetAccountSummaryOutput, error)
	ListUsers(ctx context.Context, in *iam.ListUsersInput, opts ...func(*iam.Options)) (*iam.ListUsersOutput, error)
	ListAccessKeys(ctx context.Context, in *iam.ListAccessKeysInput, opts ...func(*iam.Options)) (*iam.ListAccessKeysOutput, error)
	GetAccountPasswordPolicy(ctx context.Context, in *iam.GetAccountPasswordPolicyInput, opts ...func(*iam.Options)) (*iam.GetAccountPasswordPolicyOutput, error)
}

// S3API is the subset of the S3 client Tiaki uses.
type S3API interface {
	ListBuckets(ctx context.Context, in *s3.ListBucketsInput, opts ...func(*s3.Options)) (*s3.ListBucketsOutput, error)
	GetPublicAccessBlock(ctx context.Context, in *s3.GetPublicAccessBlockInput, opts ...func(*s3.Options)) (*s3.GetPublicAccessBlockOutput, error)
	GetBucketEncryption(ctx context.Context, in *s3.GetBucketEncryptionInput, opts ...func(*s3.Options)) (*s3.GetBucketEncryptionOutput, error)
}

// CloudTrailAPI is the subset of the CloudTrail client Tiaki uses.
type CloudTrailAPI interface {
	DescribeTrails(ctx context.Context, in *cloudtrail.DescribeTrailsInput, opts ...func(*cloudtrail.Options)) (*cloudtrail.DescribeTrailsOutput, error)
	GetTrailStatus(ctx context.Context, in *cloudtrail.GetTrailStatusInput, opts ...func(*cloudtrail.Options)) (*cloudtrail.GetTrailStatusOutput, error)
}

// GuardDutyAPI is the subset of the GuardDuty client Tiaki uses.
type GuardDutyAPI interface {
	ListDetectors(ctx context.Context, in *guardduty.ListDetectorsInput, opts ...func(*guardduty.Options)) (*guardduty.ListDetectorsOutput, error)
}

// EC2API is the subset of the EC2 client Tiaki uses.
type EC2API interface {
	DescribeSecurityGroups(ctx context.Context, in *ec2.DescribeSecurityGroupsInput, opts ...func(*ec2.Options)) (*ec2.DescribeSecurityGroupsOutput, error)
	GetEbsEncryptionByDefault(ctx context.Context, in *ec2.GetEbsEncryptionByDefaultInput, opts ...func(*ec2.Options)) (*ec2.GetEbsEncryptionByDefaultOutput, error)
}

// Provider bundles the service clients and account context a check needs. In
// production it is built by NewProvider; in tests it is constructed directly
// with fake implementations of the interfaces above.
type Provider struct {
	// AccountID is the 12-digit AWS account under assessment.
	AccountID string
	// Region is the primary region the provider was configured for.
	Region string

	IAM        IAMAPI
	S3         S3API
	CloudTrail CloudTrailAPI
	GuardDuty  GuardDutyAPI
	EC2        EC2API
}
