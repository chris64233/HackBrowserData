package browingdata

import (
	"os"
	"path/filepath"
	"testing"

	"hack-browser-data/internal/item"
	"hack-browser-data/internal/log"
)

func TestNewOutPutter(t *testing.T) {
	out := NewOutPutter("json")
	if out == nil {
		t.Error("New() returned nil")
	}
	f, err := out.CreateFile("results", "test.json")
	if err != nil {
		t.Error("CreateFile() returned an error", err)
	}
	defer os.RemoveAll("results")
	err = out.Write(nil, f)
	if err != nil {
		t.Error("Write() returned an error", err)
	}
}

func TestDataOutputSkipsEmptySources(t *testing.T) {
	dir := t.TempDir()
	data := New([]item.Item{item.ChromiumHistory})
	log.Init("")

	data.Output(dir, "Chrome", "json")

	output := filepath.Join(dir, "chrome_history.json")
	if _, err := os.Stat(output); err == nil {
		t.Fatalf("Output() created %s for an empty source", output)
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v", output, err)
	}
}
