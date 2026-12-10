package cmd

import (
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	cli "github.com/urfave/cli/v2"
)

func NewTestContext() (ctx *cli.Context, flags, globalFlags *flag.FlagSet) {
	app := cli.NewApp()
	app.Name = "vac"

	app.Metadata = map[string]interface{}{
		"startTime": time.Now(),
	}

	globalFlags = flag.NewFlagSet("test", flag.ContinueOnError)
	globalCtx := cli.NewContext(app, globalFlags, nil)

	flags = flag.NewFlagSet("test", flag.ContinueOnError)
	ctx = cli.NewContext(app, flags, globalCtx)

	globalFlags.String("log-level", "fatal", "")
	globalFlags.String("log-format", "text", "")

	return
}

// testVault is a fake Vault API for the commands' tests.
type testVault struct {
	*httptest.Server
	stsRequests atomic.Int32
}

// newTestVault starts a fake Vault server and points the Vault client at it
// with a test token. It answers health checks and issues credentials for any
// role of the "aws" secret engine.
func newTestVault(t *testing.T) *testVault {
	t.Helper()

	v := &testVault{}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/sys/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, `{"initialized": true, "sealed": false, "standby": false, "version": "1.18.0", "cluster_name": "test-cluster", "cluster_id": "test-id"}`)
	})
	mux.HandleFunc("/v1/aws/sts/", func(w http.ResponseWriter, r *http.Request) {
		v.stsRequests.Add(1)
		role := strings.TrimPrefix(r.URL.Path, "/v1/aws/sts/")
		writeJSON(w, fmt.Sprintf(`{"lease_duration": 3600, "data": {"access_key": "AKIA-%s", "secret_key": "secret-%s", "security_token": "token-%s"}}`, role, role, role))
	})
	v.Server = httptest.NewServer(mux)
	t.Cleanup(v.Close)

	t.Setenv("VAULT_ADDR", v.URL)
	t.Setenv("VAULT_TOKEN", "test-token")
	return v
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func TestExit(t *testing.T) {
	err := exit(20, fmt.Errorf("test"))
	assert.Equal(t, "", err.Error())
	assert.Equal(t, 20, err.ExitCode())
}

const charSet = "abcdefghijklmnopqrstuvwxyz"

func randString(strlen int) string {
	result := make([]byte, strlen)
	for i := 0; i < strlen; i++ {
		result[i] = charSet[rand.Intn(len(charSet))] //nolint:gosec
	}
	return string(result)
}

func TestFileLock(t *testing.T) {
	fp := filepath.Join(os.TempDir(), randString(8))
	ok, unlock, err := fileLock(fp)
	assert.Nil(t, err)
	assert.True(t, ok)
	assert.FileExists(t, fp)
	defer os.Remove(fp)
	defer unlock()
}
