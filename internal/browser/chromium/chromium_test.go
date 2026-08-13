package chromium

import (
	"os"
	"path/filepath"
	"testing"

	"hack-browser-data/internal/item"
)

func TestNewKeepsNetworkCookiesWithProfile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	defaultProfile := filepath.Join(root, "Default")
	networkDir := filepath.Join(defaultProfile, "Network")

	for _, dir := range []string{defaultProfile, networkDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, item.ChromiumKey.FileName()), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	cookiePath := filepath.Join(networkDir, item.ChromiumCookie.FileName())
	if err := os.WriteFile(cookiePath, []byte("cookies"), 0o600); err != nil {
		t.Fatal(err)
	}

	browsers, err := New("Chrome", "", defaultProfile, []item.Item{item.ChromiumKey, item.ChromiumCookie})
	if err != nil {
		t.Fatal(err)
	}
	if len(browsers) != 1 {
		t.Fatalf("browser count = %d, want 1", len(browsers))
	}

	got := browsers[0]
	if got.name != "chrome_default" {
		t.Fatalf("browser name = %q, want chrome_default", got.name)
	}
	if got.itemPaths[item.ChromiumCookie] != cookiePath {
		t.Fatalf("cookie path = %q, want %q", got.itemPaths[item.ChromiumCookie], cookiePath)
	}
}
