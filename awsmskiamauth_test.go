package awsmskiamauth

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// setupAWSEnv isolates the default credential chain to static base
// credentials and points STS at a local server that records AssumeRole calls.
func setupAWSEnv(t *testing.T) (calls *atomic.Int32, reqs chan *http.Request) {
	calls = &atomic.Int32{}
	reqs = make(chan *http.Request, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		call := calls.Add(1)
		reqs <- r
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprintf(w, `<AssumeRoleResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><AssumeRoleResult><Credentials><AccessKeyId>ROLEKEY%d</AccessKeyId><SecretAccessKey>SECRET</SecretAccessKey><SessionToken>TOKEN</SessionToken><Expiration>%s</Expiration></Credentials></AssumeRoleResult></AssumeRoleResponse>`,
			call, time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
	}))
	t.Cleanup(server.Close)

	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_ACCESS_KEY_ID", "BASEKEY")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "BASESECRET")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_ENDPOINT_URL_STS", server.URL)
	t.Setenv("AWS_IGNORE_CONFIGURED_ENDPOINT_URLS", "false")
	return calls, reqs
}

func TestLoadAWSCredentialsProvider_DefaultChain(t *testing.T) {
	calls, _ := setupAWSEnv(t)
	a := newAwsMskIamAuth(&Config{Region: "us-east-1"}, zap.NewNop())

	provider, err := a.loadAWSCredentialsProvider(t.Context())
	require.NoError(t, err)
	creds, err := provider.Retrieve(t.Context())
	require.NoError(t, err)

	require.Equal(t, "BASEKEY", creds.AccessKeyID)
	require.Zero(t, calls.Load())
}

func TestLoadAWSCredentialsProvider_AssumeRole(t *testing.T) {
	calls, reqs := setupAWSEnv(t)
	const roleARN = "arn:aws:iam::123456789012:role/msk"
	a := newAwsMskIamAuth(&Config{
		Region:     "us-east-1",
		AssumeRole: AssumeRole{ARN: roleARN, SessionName: "otel-collector", ExternalID: "ext-id"},
	}, zap.NewNop())

	provider, err := a.loadAWSCredentialsProvider(t.Context())
	require.NoError(t, err)
	for range 3 {
		creds, err := provider.Retrieve(t.Context())
		require.NoError(t, err)
		require.Equal(t, "ROLEKEY1", creds.AccessKeyID)
	}

	require.Equal(t, int32(1), calls.Load())
	req := <-reqs
	require.Equal(t, "AssumeRole", req.Form.Get("Action"))
	require.Equal(t, roleARN, req.Form.Get("RoleArn"))
	require.Equal(t, "otel-collector", req.Form.Get("RoleSessionName"))
	require.Equal(t, "ext-id", req.Form.Get("ExternalId"))
}

// This test verifies that the STS region is used when provided. Otherwise defaults to region.
func TestLoadAWSCredentialsProvider_STSRegion(t *testing.T) {
	for _, tt := range []struct {
		name      string
		stsRegion string
		wantScope string
	}{
		{name: "defaults to region", wantScope: "/us-east-1/sts/aws4_request"},
		{name: "explicit sts_region", stsRegion: "us-west-2", wantScope: "/us-west-2/sts/aws4_request"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, reqs := setupAWSEnv(t)
			a := newAwsMskIamAuth(&Config{
				Region:     "us-east-1",
				AssumeRole: AssumeRole{ARN: "arn:aws:iam::123456789012:role/msk", STSRegion: tt.stsRegion},
			}, zap.NewNop())

			provider, err := a.loadAWSCredentialsProvider(t.Context())
			require.NoError(t, err)
			_, err = provider.Retrieve(t.Context())
			require.NoError(t, err)

			req := <-reqs
			require.Contains(t, req.Header.Get("Authorization"), tt.wantScope)
		})
	}
}

func TestToken_AssumeRole(t *testing.T) {
	setupAWSEnv(t)
	a := newAwsMskIamAuth(&Config{
		Region:     "us-east-1",
		AssumeRole: AssumeRole{ARN: "arn:aws:iam::123456789012:role/msk"},
	}, zap.NewNop())
	require.NoError(t, a.Start(t.Context(), nil))

	tok, err := a.Token(t.Context())
	require.NoError(t, err)
	signedURL, err := base64.RawURLEncoding.DecodeString(tok.AccessToken)
	require.NoError(t, err)
	u, err := url.Parse(string(signedURL))
	require.NoError(t, err)
	require.Contains(t, u.Query().Get("X-Amz-Credential"), "ROLEKEY1/")
	require.WithinDuration(t, time.Now().Add(15*time.Minute), tok.Expiry, time.Minute)
}
