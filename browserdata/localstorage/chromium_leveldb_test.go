package localstorage

import (
	"encoding/binary"
	"os"
	"testing"
	"unicode/utf16"

	"github.com/moond4rk/hackbrowserdata/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/syndtr/goleveldb/leveldb"
)

func TestChromiumLocalStorageExtractsEncodedLevelDBEntries(t *testing.T) {
	path := types.ChromiumLocalStorage.TempFilename()
	require.NoError(t, os.RemoveAll(path))
	t.Cleanup(func() {
		_ = os.RemoveAll(path)
	})

	db, err := leveldb.OpenFile(path, nil)
	require.NoError(t, err)

	entries := map[string][]byte{
		"VERSION":                  []byte("1"),
		"META:https://example.com": []byte{0x08, 0x96, 0x01},
		string(append([]byte("_https://example.com\x00"), encodeTestChromiumLatin1("token")...)): encodeTestChromiumLatin1("abc123"),
		string(append([]byte("_https://example.com\x00"), encodeTestChromiumUTF16("theme")...)):  encodeTestChromiumUTF16("dark"),
	}
	for key, value := range entries {
		require.NoError(t, db.Put([]byte(key), value, nil))
	}
	require.NoError(t, db.Close())

	var got ChromiumLocalStorage
	require.NoError(t, got.Extract(nil))

	require.Len(t, got, 3, "VERSION metadata should not be exported as a localStorage item")

	values := make(map[string]string)
	metaCount := 0
	for _, entry := range got {
		if entry.IsMeta {
			metaCount++
			assert.Equal(t, "https://example.com", entry.URL)
			assert.Contains(t, entry.Value, "meta data")
			continue
		}
		assert.Equal(t, "https://example.com", entry.URL)
		values[entry.Key] = entry.Value
	}

	assert.Equal(t, 1, metaCount)
	assert.Equal(t, "abc123", values["token"])
	assert.Equal(t, "dark", values["theme"])
}

func encodeTestChromiumLatin1(s string) []byte {
	return append([]byte{1}, []byte(s)...)
}

func encodeTestChromiumUTF16(s string) []byte {
	encoded := utf16.Encode([]rune(s))
	result := []byte{0}
	for _, r := range encoded {
		var raw [2]byte
		binary.LittleEndian.PutUint16(raw[:], r)
		result = append(result, raw[:]...)
	}
	return result
}
