package chromium

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moond4rk/hackbrowserdata/types"
)

func TestChromiumWalkFuncSkipsDefDir(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "def"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "Profile 1"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "def", types.ChromiumCookie.Filename()), []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "Profile 1", types.ChromiumCookie.Filename()), []byte("y"), 0o600))

	multi := make(map[string]map[types.DataType]string)
	require.NoError(t, filepath.Walk(root, chromiumWalkFunc([]types.DataType{types.ChromiumCookie}, multi)))

	require.NotContains(t, multi, "def")
	require.Contains(t, multi, "Profile 1")
	require.Equal(t, filepath.Join(root, "Profile 1", types.ChromiumCookie.Filename()), multi["Profile 1"][types.ChromiumCookie])
}
