package cmd

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mvisonneau/vac/pkg/state"
)

func TestStatus(t *testing.T) {
	newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")

	// One role per expiration color: valid, expiring soon and expired.
	s := &state.State{}
	s.SetCurrentEngine("aws")
	s.SetCurrentRole("dev")
	s.SetAWSCredentials("aws", "dev", credsExpiringIn(time.Hour))
	s.SetAWSCredentials("aws", "staging", credsExpiringIn(time.Minute))
	s.SetAWSCredentials("aws", "prod", credsExpiringIn(-time.Minute))
	require.NoError(t, state.Write(s, statePath))

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")

	code, err := Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)
}

func TestStatusWithoutState(t *testing.T) {
	newTestVault(t)

	ctx, fs, _ := NewTestContext()
	fs.String("state", filepath.Join(t.TempDir(), "state"), "")

	code, err := Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)
}

func TestStatusFailsWhenVaultIsUnreachable(t *testing.T) {
	stopped := httptest.NewServer(nil)
	stopped.Close()
	t.Setenv("VAULT_ADDR", stopped.URL)
	t.Setenv("VAULT_TOKEN", "test-token")
	t.Setenv("VAULT_MAX_RETRIES", "0")

	ctx, fs, _ := NewTestContext()
	fs.String("state", filepath.Join(t.TempDir(), "state"), "")

	code, err := Status(ctx)
	assert.Error(t, err)
	assert.Equal(t, 1, code)
}
