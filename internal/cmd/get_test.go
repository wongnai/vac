package cmd

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mvisonneau/vac/pkg/client"
	"github.com/mvisonneau/vac/pkg/state"
)

func credsExpiringIn(d time.Duration) *client.AWSCredentials {
	creds := &client.AWSCredentials{AccessKeyID: "AKIA-cached"}
	creds.Metadata.ExpireAt = time.Now().Add(d)
	return creds
}

// writeCachedState writes a state file whose current engine and role are
// aws/dev, with creds cached for them.
func writeCachedState(t *testing.T, statePath string, creds *client.AWSCredentials) {
	t.Helper()

	s := &state.State{}
	s.SetCurrentEngine("aws")
	s.SetCurrentRole("dev")
	s.SetCurrentAWSCredentials(creds)
	require.NoError(t, state.Write(s, statePath))
}

func TestShouldRegenerateCreds(t *testing.T) {
	for name, tc := range map[string]struct {
		creds         *client.AWSCredentials
		minTTL        time.Duration
		forceGenerate bool
		want          bool
	}{
		"no cached credentials":           {creds: nil, want: true},
		"expired credentials":             {creds: credsExpiringIn(-time.Minute), want: true},
		"expiring before the minimum TTL": {creds: credsExpiringIn(time.Minute), minTTL: time.Hour, want: true},
		"valid but forced":                {creds: credsExpiringIn(time.Hour), forceGenerate: true, want: true},
		"valid":                           {creds: credsExpiringIn(time.Hour), want: false},
		"valid beyond the minimum TTL":    {creds: credsExpiringIn(time.Hour), minTTL: time.Minute, want: false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, shouldRegenerateCreds(tc.creds, tc.minTTL, tc.forceGenerate))
		})
	}
}

func TestGetRejectsMinTTLLongerThanTTL(t *testing.T) {
	ctx, fs, _ := NewTestContext()
	fs.Duration("ttl", time.Minute, "")
	fs.Duration("min-ttl", time.Hour, "")

	code, err := Get(ctx)
	assert.Equal(t, 1, code)
	assert.EqualError(t, err, "'min-ttl' cannot be longer than 'ttl'")
}

func TestGetGeneratesCredentialsWhenNoneAreCached(t *testing.T) {
	vault := newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")
	fs.String("engine", "aws", "")
	fs.String("role", "dev", "")

	code, err := Get(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)
	assert.Equal(t, int32(1), vault.stsRequests.Load())

	s, err := state.Read(statePath)
	require.NoError(t, err)
	creds := s.GetAWSCredentials("aws", "dev")
	require.NotNil(t, creds)
	assert.Equal(t, "AKIA-dev", creds.AccessKeyID)
	assert.Equal(t, "secret-dev", creds.SecretAccessKey)
	assert.Equal(t, "token-dev", creds.SecurityToken)
	assert.WithinDuration(t, time.Now().Add(time.Hour), creds.Metadata.ExpireAt, time.Minute)
}

func TestGetUsesValidCachedCredentials(t *testing.T) {
	vault := newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")
	writeCachedState(t, statePath, credsExpiringIn(time.Hour))

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")

	code, err := Get(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)
	assert.Zero(t, vault.stsRequests.Load(), "valid cached credentials must not be regenerated")

	s, err := state.Read(statePath)
	require.NoError(t, err)
	assert.Equal(t, "AKIA-cached", s.GetCurrentAWSCredentials().AccessKeyID)
}

func TestGetRegeneratesExpiredCredentials(t *testing.T) {
	vault := newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")
	writeCachedState(t, statePath, credsExpiringIn(-time.Minute))

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")

	code, err := Get(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)
	assert.Equal(t, int32(1), vault.stsRequests.Load())

	s, err := state.Read(statePath)
	require.NoError(t, err)
	assert.Equal(t, "AKIA-dev", s.GetCurrentAWSCredentials().AccessKeyID)
}

func TestGetForceGenerateReplacesValidCredentials(t *testing.T) {
	vault := newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")
	writeCachedState(t, statePath, credsExpiringIn(time.Hour))

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")
	fs.Bool("force-generate", true, "")

	code, err := Get(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)
	assert.Equal(t, int32(1), vault.stsRequests.Load())

	s, err := state.Read(statePath)
	require.NoError(t, err)
	assert.Equal(t, "AKIA-dev", s.GetCurrentAWSCredentials().AccessKeyID)
}
