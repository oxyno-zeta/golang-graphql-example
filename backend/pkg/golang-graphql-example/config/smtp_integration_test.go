//go:build integration

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
)

func TestLoadSMTPConfig(t *testing.T) {
	t.Setenv("TEST_SMTP_PASSWORD", "test-password")
	dir := t.TempDir()
	yaml := `database:
  connectionUrl:
    value: ":memory:"
smtp:
  host: localhost
  port: 1025
  username:
    value: test-user
  password:
    env: TEST_SMTP_PASSWORD
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(yaml), 0o600))

	manager := NewManager(log.NewLogger())
	require.NoError(t, manager.InitializeOnce())
	require.NoError(t, manager.Load(dir))

	cfg := manager.GetConfig().SMTP
	require.NotNil(t, cfg)
	require.Equal(t, "localhost", cfg.Host)
	require.Equal(t, 1025, cfg.Port)
	require.Equal(t, "test-user", cfg.Username.Value)
	require.Equal(t, "test-password", cfg.Password.Value)
}
