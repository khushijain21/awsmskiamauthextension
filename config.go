package awsmskiamauth

import (
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
)

type Config struct {
	Region     string     `mapstructure:"region"`
	AssumeRole AssumeRole `mapstructure:"assume_role"`
}

// AssumeRole configures an IAM role that is assumed, using the credentials
// from the default credential chain, to authenticate with MSK.
type AssumeRole struct {
	ARN         string `mapstructure:"arn"`
	SessionName string `mapstructure:"session_name"`
	ExternalID  string `mapstructure:"external_id"`
	// STSRegion defaults to Region when empty.
	STSRegion string `mapstructure:"sts_region"`
}

func (c *Config) Validate() error {
	if c.Region == "" {
		return errors.New("region is required")
	}
	return nil
}

func (r *AssumeRole) Validate() error {
	if r.ARN == "" {
		if r.SessionName != "" || r.ExternalID != "" || r.STSRegion != "" {
			return errors.New("arn is required when other assume_role fields are set")
		}
		return nil
	}
	if _, err := arn.Parse(r.ARN); err != nil {
		return fmt.Errorf("invalid arn %q: %w", r.ARN, err)
	}
	return nil
}
