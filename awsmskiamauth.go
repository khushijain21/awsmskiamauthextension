package awsmskiamauth

import (
	"context"
	"time"

	"github.com/aws/aws-msk-iam-sasl-signer-go/signer"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/extension"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

var _ extension.Extension = (*AwsMskIamAuth)(nil)

type AwsMskIamAuth struct {
	cfg           *Config
	logger        *zap.Logger
	credsProvider aws.CredentialsProvider
}

func newAwsMskIamAuth(cfg *Config, logger *zap.Logger) *AwsMskIamAuth {
	return &AwsMskIamAuth{
		cfg:    cfg,
		logger: logger,
	}
}

func (a *AwsMskIamAuth) Start(ctx context.Context, host component.Host) error {
	credsProvider, err := a.loadAWSCredentialsProvider(ctx, a.cfg.Region)
	if err != nil {
		return err
	}
	a.credsProvider = credsProvider
	return nil
}

// It implements the oauth2clientauthextension.ContextTokenSource interface.
func (a *AwsMskIamAuth) Token(ctx context.Context) (*oauth2.Token, error) {
	token, expiry, err := signer.GenerateAuthTokenFromCredentialsProvider(ctx, a.cfg.Region, a.credsProvider)
	if err != nil {
		return nil, err
	}
	return &oauth2.Token{AccessToken: token, Expiry: time.UnixMilli(expiry)}, err
}

func (a *AwsMskIamAuth) loadAWSCredentialsProvider(ctx context.Context, region string) (aws.CredentialsProvider, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region),
		awsconfig.WithCredentialsCacheOptions(func(o *aws.CredentialsCacheOptions) {
			o.ExpiryWindow = time.Minute
		}))
	if err != nil {
		return nil, err
	}
	return awsCfg.Credentials, nil
}

func (a *AwsMskIamAuth) Shutdown(ctx context.Context) error {
	return nil
}
