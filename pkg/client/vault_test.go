package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	vault "github.com/hashicorp/vault/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetVaultClient(t *testing.T) {
	// With sufficient configuration
	os.Setenv("VAULT_ADDR", "http://localhost:8200")
	os.Setenv("VAULT_TOKEN", "s.xxxxxx")
	c, err := getVaultClient()
	assert.Nil(t, err)
	assert.IsType(t, &vault.Client{}, c)
	assert.NotNil(t, c)

	// Without VAULT_ADDR defined
	os.Unsetenv("VAULT_ADDR")
	c, err = getVaultClient()
	assert.Error(t, err, "initializing vault client: VAULT_ADDR env is not defined")
	assert.IsType(t, &vault.Client{}, c)
	assert.Nil(t, c)
}

// newTestClient returns a client for a fake Vault API served by handler.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("VAULT_ADDR", server.URL)
	t.Setenv("VAULT_TOKEN", "test-token")

	c, err := New()
	require.NoError(t, err)
	return c
}

func TestGenerateAWSCredentials(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/aws/sts/dev", r.URL.Path)

		var payload map[string]interface{}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		assert.Equal(t, float64(900), payload["ttl"])

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"lease_duration": 900, "data": {"access_key": "AKIA", "secret_key": "secret", "security_token": "token"}}`))
	})

	creds, err := c.GenerateAWSCredentials("aws", "dev", 15*time.Minute)
	require.NoError(t, err)
	assert.Equal(t, "AKIA", creds.AccessKeyID)
	assert.Equal(t, "secret", creds.SecretAccessKey)
	assert.Equal(t, "token", creds.SecurityToken)
	assert.Equal(t, 15*time.Minute, creds.Metadata.ExpireAt.Sub(creds.Metadata.CreatedAt))
}

func TestGenerateAWSCredentialsWithEmptyResponse(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	var creds *AWSCredentials
	var err error
	assert.NotPanics(t, func() {
		creds, err = c.GenerateAWSCredentials("aws", "dev", 0)
	})
	assert.EqualError(t, err, "vault returned no credentials for 'aws/sts/dev'")
	assert.Nil(t, creds)
}
