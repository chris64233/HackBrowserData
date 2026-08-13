package fileutil

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestFilesInFolderMatchesSuffixOnly(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"manifest.json", "manifest.json.bak", "not-manifest.json.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	files, err := FilesInFolder(dir, "manifest.json")
	if err != nil {
		t.Fatalf("FilesInFolder() error = %v", err)
	}
	sort.Strings(files)

	if len(files) != 1 || filepath.Base(files[0]) != "manifest.json" {
		t.Fatalf("FilesInFolder() matched %v, want only manifest.json", baseNames(files))
	}
}

func TestCopyDirSkipsSuffixOnly(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "profile")
	files := map[string]string{
		"unlock_hint": "keep this file even though its name contains lock",
		"LOCK":        "skip lock files case-insensitively",
		"Preferences": "keep unrelated file",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(src, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	if err := CopyDir(src, dst, "lock"); err != nil {
		t.Fatalf("CopyDir() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(dst, "unlock_hint")); err != nil {
		t.Fatalf("CopyDir() should keep unlock_hint: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "Preferences")); err != nil {
		t.Fatalf("CopyDir() should keep Preferences: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "LOCK")); err == nil {
		t.Fatalf("CopyDir() copied LOCK, want it skipped")
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat LOCK: %v", err)
	}
}

func baseNames(paths []string) []string {
	names := make([]string, 0, len(paths))
	for _, p := range paths {
		names = append(names, filepath.Base(p))
	}
	return names
}
