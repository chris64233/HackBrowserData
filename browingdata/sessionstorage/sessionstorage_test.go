package sessionstorage

import (
	"os"
	"testing"

	"github.com/moond4rk/HackBrowserData/item"
	"github.com/syndtr/goleveldb/leveldb"
)

func TestChromiumSessionStorageParsesMapAndNamespaceKeys(t *testing.T) {
	t.Parallel()

	if err := os.RemoveAll(item.TempChromiumSessionStorage); err != nil {
		t.Fatal(err)
	}

	db, err := leveldb.OpenFile(item.TempChromiumSessionStorage, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Put([]byte("map-namespace-cart"), []byte("cart-value"), nil); err != nil {
		t.Fatal(err)
	}
	if err := db.Put([]byte("namespace-session-https://example.com"), []byte("session-value"), nil); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(item.TempChromiumSessionStorage)

	var got ChromiumSessionStorage
	if err := got.Parse(nil); err != nil {
		t.Fatal(err)
	}

	entries := make(map[string]session)
	for _, entry := range got {
		entries[entry.Key] = entry
	}

	if entries["cart"].Value != "cart-value" {
		t.Fatalf("map entry = %#v, want key cart with value cart-value", entries["cart"])
	}
	if entries["session"].URL != "https://example.com" {
		t.Fatalf("namespace URL = %q, want https://example.com", entries["session"].URL)
	}
	if entries["session"].Value != "session-value" {
		t.Fatalf("namespace value = %q, want session-value", entries["session"].Value)
	}
}
