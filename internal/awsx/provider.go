package awsx

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Options configures how NewProvider resolves AWS credentials and region.
// Tiaki never accepts or stores raw credentials itself: it relies entirely on
// the standard AWS credential chain (environment, shared config/credentials
// files, SSO, IMDS, etc.). This keeps the tool read-only *and* secret-free.
type Options struct {
	// Profile is an optional shared-config profile name. Empty uses the
	// default chain.
	Profile string
	// Region is the primary region to target. Empty defers to the resolved
	// AWS config / environment.
	Region string
}

// NewProvider builds a Provider from the ambient AWS credential chain and
// verifies the caller identity via STS. It performs no mutating calls.
func NewProvider(ctx context.Context, opts Options) (*Provider, error) {
	loadOpts := []func(*awsconfig.LoadOptions) error{}
	if opts.Profile != "" {
		loadOpts = append(loadOpts, awsconfig.WithSharedConfigProfile(opts.Profile))
	}
	if opts.Region != "" {
		loadOpts = append(loadOpts, awsconfig.WithRegion(opts.Region))
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx, loadOpts...)
	if err != nil {
		return nil, fmt.Errorf("loading AWS config: %w", err)
	}

	ident, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, fmt.Errorf("verifying caller identity (check credentials): %w", err)
	}

	return &Provider{
		AccountID:  aws.ToString(ident.Account),
		Region:     cfg.Region,
		IAM:        iam.NewFromConfig(cfg),
		S3:         s3.NewFromConfig(cfg),
		CloudTrail: cloudtrail.NewFromConfig(cfg),
		GuardDuty:  guardduty.NewFromConfig(cfg),
		EC2:        ec2.NewFromConfig(cfg),
	}, nil
}
