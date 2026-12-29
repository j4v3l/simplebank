package util

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "app.env"), []byte(
		"ENVIRONMENT=development\nTOKEN_SYMMETRIC_KEY=\nDB_SOURCE=local\n",
	), 0600))

	t.Setenv("ENVIRONMENT", "development")
	t.Setenv("TOKEN_SYMMETRIC_KEY", "")
	t.Setenv("DB_SOURCE", "override")
	first, err := LoadConfig(dir)
	require.NoError(t, err)
	require.Len(t, first.TokenSymmetricKey, 32)
	require.Equal(t, "override", first.DBSource)
	second, err := LoadConfig(dir)
	require.NoError(t, err)
	require.NotEqual(t, first.TokenSymmetricKey, second.TokenSymmetricKey)

	t.Setenv("ENVIRONMENT", "production")
	_, err = LoadConfig(dir)
	require.ErrorContains(t, err, "TOKEN_SYMMETRIC_KEY")
	key := strings.Repeat("a", 32)
	t.Setenv("TOKEN_SYMMETRIC_KEY", key)
	prod, err := LoadConfig(dir)
	require.NoError(t, err)
	require.Equal(t, key, prod.TokenSymmetricKey)
}
