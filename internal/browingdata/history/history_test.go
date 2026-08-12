package history

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"hack-browser-data/internal/item"

	_ "github.com/mattn/go-sqlite3"
)

func TestFirefoxHistoryKeepsRowsWithNullTitle(t *testing.T) {
	_ = os.Remove(item.TempFirefoxHistory)
	t.Cleanup(func() {
		_ = os.Remove(item.TempFirefoxHistory)
	})

	db, err := sql.Open("sqlite3", item.TempFirefoxHistory)
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE moz_places (
			id INTEGER PRIMARY KEY,
			url TEXT,
			last_visit_date INTEGER,
			title TEXT,
			visit_count INTEGER
		);
		INSERT INTO moz_places (id, url, last_visit_date, title, visit_count) VALUES
			(1, 'https://example.com/with-title', 1660000000000000, 'Example', 5),
			(2, 'https://example.com/no-title', NULL, NULL, 3);
	`)
	if err != nil {
		t.Fatalf("seed firefox history db: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close sqlite db: %v", err)
	}

	var histories FirefoxHistory
	if err := histories.Parse(nil); err != nil {
		t.Fatalf("parse firefox history: %v", err)
	}

	if histories.Length() != 2 {
		t.Fatalf("history length = %d, want 2 entries: %#v", histories.Length(), histories)
	}
	entriesByURL := make(map[string]history, histories.Length())
	for _, entry := range histories {
		entriesByURL[entry.URL] = entry
	}
	if _, ok := entriesByURL["https://example.com/with-title"]; !ok {
		t.Fatalf("entry with a title was not exported: %#v", histories)
	}
	noTitleEntry, ok := entriesByURL["https://example.com/no-title"]
	if !ok {
		t.Fatalf("entry with NULL title was not exported: %#v", histories)
	}
	if noTitleEntry.Title != "" {
		t.Fatalf("NULL title = %q, want empty string", noTitleEntry.Title)
	}
	wantTime := time.Unix(0, 0)
	if !noTitleEntry.LastVisitTime.Equal(wantTime) {
		t.Fatalf("NULL last_visit_date = %v, want %v", noTitleEntry.LastVisitTime, wantTime)
	}
}
