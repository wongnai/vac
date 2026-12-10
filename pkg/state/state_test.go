package state

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mvisonneau/vac/pkg/client"
)

var testExpiration = time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)

func newCreds(accessKeyID string) *client.AWSCredentials {
	creds := &client.AWSCredentials{AccessKeyID: accessKeyID}
	creds.Metadata.ExpireAt = testExpiration
	return creds
}

func TestReadMissingFileReturnsEmptyState(t *testing.T) {
	s, err := Read(filepath.Join(t.TempDir(), "missing"))
	require.NoError(t, err)
	assert.Equal(t, &State{}, s)
}

func TestReadInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	require.NoError(t, os.WriteFile(path, []byte("not json"), 0o600))

	s, err := Read(path)
	assert.Error(t, err)
	assert.Nil(t, s)
}

func TestWriteThenRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	s := &State{}
	s.SetCurrentEngine("aws")
	s.SetCurrentRole("dev")
	s.SetCurrentAWSCredentials(newCreds("AKIA1"))
	require.NoError(t, Write(s, path))

	read, err := Read(path)
	require.NoError(t, err)
	assert.Equal(t, "aws", read.Current.Engine)
	assert.Equal(t, "dev", read.Current.Role)

	creds := read.GetCurrentAWSCredentials()
	require.NotNil(t, creds)
	assert.Equal(t, "AKIA1", creds.AccessKeyID)
	assert.True(t, testExpiration.Equal(creds.Metadata.ExpireAt))
}

func TestWriteCreatesPrivateFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use Unix file permissions")
	}

	path := filepath.Join(t.TempDir(), "state")
	require.NoError(t, Write(&State{}, path))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestAWSCredentialsAreStoredPerEngineAndRole(t *testing.T) {
	s := &State{}
	assert.Nil(t, s.GetAWSCredentials("aws", "dev"))

	s.SetAWSCredentials("aws", "dev", newCreds("AKIA1"))
	s.SetAWSCredentials("aws", "prod", newCreds("AKIA2"))
	s.SetAWSCredentials("aws-eu", "dev", newCreds("AKIA3"))

	assert.Equal(t, "AKIA1", s.GetAWSCredentials("aws", "dev").AccessKeyID)
	assert.Equal(t, "AKIA2", s.GetAWSCredentials("aws", "prod").AccessKeyID)
	assert.Equal(t, "AKIA3", s.GetAWSCredentials("aws-eu", "dev").AccessKeyID)
	assert.Nil(t, s.GetAWSCredentials("aws", "unknown"))
	assert.Nil(t, s.GetAWSCredentials("unknown", "dev"))

	s.SetAWSCredentials("aws", "dev", newCreds("AKIA4"))
	assert.Equal(t, "AKIA4", s.GetAWSCredentials("aws", "dev").AccessKeyID)
}

func TestCurrentAWSCredentialsFollowTheCurrentEngineAndRole(t *testing.T) {
	s := &State{}
	s.SetCurrentEngine("aws")
	s.SetCurrentRole("dev")
	assert.Nil(t, s.GetCurrentAWSCredentials())

	s.SetCurrentAWSCredentials(newCreds("AKIA1"))
	assert.Equal(t, "AKIA1", s.GetCurrentAWSCredentials().AccessKeyID)
	assert.Equal(t, "AKIA1", s.GetAWSCredentials("aws", "dev").AccessKeyID)

	s.SetCurrentRole("prod")
	assert.Nil(t, s.GetCurrentAWSCredentials())
}

func TestCachedEnginesAndRolesAreSorted(t *testing.T) {
	s := &State{}
	assert.Empty(t, s.GetCachedEngines())
	assert.Empty(t, s.GetCachedEngineRoles("aws"))

	s.SetAWSCredentials("b-engine", "z-role", newCreds("AKIA1"))
	s.SetAWSCredentials("a-engine", "y-role", newCreds("AKIA2"))
	s.SetAWSCredentials("a-engine", "x-role", newCreds("AKIA3"))

	assert.Equal(t, []string{"a-engine", "b-engine"}, s.GetCachedEngines())
	assert.Equal(t, []string{"x-role", "y-role"}, s.GetCachedEngineRoles("a-engine"))
	assert.Equal(t, []string{"z-role"}, s.GetCachedEngineRoles("b-engine"))
	assert.Empty(t, s.GetCachedEngineRoles("unknown"))
}
