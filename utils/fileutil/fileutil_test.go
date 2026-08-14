package fileutil

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompressDirCreatesArchiveInSourceDir(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "alpha.txt"), []byte("alpha"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "beta.txt"), []byte("beta"), 0o600))

	require.NoError(t, CompressDir(dir))

	archivePath := filepath.Join(dir, filepath.Base(dir)+".zip")
	require.FileExists(t, archivePath)

	zr, err := zip.OpenReader(archivePath)
	require.NoError(t, err)
	defer zr.Close()

	var names []string
	for _, file := range zr.File {
		names = append(names, file.Name)
	}
	require.ElementsMatch(t, []string{"alpha.txt", "beta.txt"}, names)
}
