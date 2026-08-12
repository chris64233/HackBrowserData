package chromium

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/moond4rk/hackbrowserdata/types"
)

func TestUserDataTypePathsSkipsDefProfile(t *testing.T) {
	tempDir, err := os.MkdirTemp(os.TempDir(), "hbd-profile-scan-")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(tempDir)
	})

	userDataDir := filepath.Join(tempDir, "User Data")
	touchFile(t, filepath.Join(userDataDir, types.ChromiumKey.Filename()))
	defaultCookiePath := filepath.Join(userDataDir, "Default", "Network", types.ChromiumCookie.Filename())
	touchFile(t, defaultCookiePath)
	touchFile(t, filepath.Join(userDataDir, "def", "Network", types.ChromiumCookie.Filename()))

	chrome := &Chromium{}
	paths, err := chrome.userDataTypePaths(filepath.Join(userDataDir, "Default"), []types.DataType{
		types.ChromiumKey,
		types.ChromiumCookie,
	})
	if err != nil {
		t.Fatalf("scan chromium profile paths: %v", err)
	}

	if _, ok := paths["def"]; ok {
		t.Fatalf("def directory should not be treated as a chromium profile: %#v", paths["def"])
	}
	defaultPaths, ok := paths["Default"]
	if !ok {
		t.Fatalf("Default profile was not discovered: %#v", paths)
	}
	if got := defaultPaths[types.ChromiumCookie]; got != defaultCookiePath {
		t.Fatalf("cookie path = %q, want %q", got, defaultCookiePath)
	}
	if got := defaultPaths[types.ChromiumKey]; got == "" {
		t.Fatal("chromium key path was not copied into the Default profile")
	}
}

func touchFile(t *testing.T, name string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatalf("create parent dir for %s: %v", name, err)
	}
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatalf("create file %s: %v", name, err)
	}
}
