package cmd

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mvisonneau/vac/pkg/state"
)

func TestSwitchToTheGivenEngineAndRole(t *testing.T) {
	newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")
	fs.String("engine", "aws", "")
	fs.String("role", "dev", "")

	code, err := Switch(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)

	s, err := state.Read(statePath)
	require.NoError(t, err)
	assert.Equal(t, "aws", s.Current.Engine)
	assert.Equal(t, "dev", s.Current.Role)
}

func TestSwitchKeepsCachedCredentials(t *testing.T) {
	newTestVault(t)
	statePath := filepath.Join(t.TempDir(), "state")
	writeCachedState(t, statePath, credsExpiringIn(time.Hour))

	ctx, fs, _ := NewTestContext()
	fs.String("state", statePath, "")
	fs.String("engine", "aws", "")
	fs.String("role", "prod", "")

	code, err := Switch(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, code)

	s, err := state.Read(statePath)
	require.NoError(t, err)
	assert.Equal(t, "prod", s.Current.Role)
	assert.Nil(t, s.GetCurrentAWSCredentials())

	cached := s.GetAWSCredentials("aws", "dev")
	require.NotNil(t, cached)
	assert.Equal(t, "AKIA-cached", cached.AccessKeyID)
}

func TestIndexOf(t *testing.T) {
	assert.Equal(t, 0, indexOf("a", []string{"a", "b"}))
	assert.Equal(t, 1, indexOf("b", []string{"a", "b"}))
	assert.Equal(t, -1, indexOf("c", []string{"a", "b"}))
	assert.Equal(t, -1, indexOf("a", nil))
}
