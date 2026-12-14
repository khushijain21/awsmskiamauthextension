package awsmskiamauth

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/confmap"
)

func TestConfigValidate(t *testing.T) {
	const roleARN = "arn:aws:iam::123456789012:role/msk"
	for _, tt := range []struct {
		name    string
		cfg     Config
		wantErr string
	}{
		{name: "region only", cfg: Config{Region: "us-east-1"}},
		{name: "missing region", cfg: Config{}, wantErr: "region is required"},
		{
			name: "assume role",
			cfg: Config{Region: "us-east-1", AssumeRole: AssumeRole{
				ARN: roleARN, SessionName: "otel", ExternalID: "ext", STSRegion: "us-west-2",
			}},
		},
		{
			name:    "invalid arn",
			cfg:     Config{Region: "us-east-1", AssumeRole: AssumeRole{ARN: "not-an-arn"}},
			wantErr: `assume_role: invalid arn "not-an-arn"`,
		},
		{
			name:    "assume role fields without arn",
			cfg:     Config{Region: "us-east-1", AssumeRole: AssumeRole{SessionName: "otel"}},
			wantErr: "assume_role: arn is required",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := confmap.Validate(&tt.cfg)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
