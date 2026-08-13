package utils

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimeStampFormatClampsYearOutsideJSONRange(t *testing.T) {
	// One second after the largest timestamp JSON can encode as year 9999.
	got := TimeStampFormat(253402300800)

	if got.Year() > 9999 {
		t.Fatalf("TimeStampFormat() returned year %d, want a JSON-serializable year", got.Year())
	}
	if _, err := json.Marshal(got); err != nil {
		t.Fatalf("TimeStampFormat() returned a time that cannot be marshaled to JSON: %v", err)
	}
	if got.Before(time.Date(9999, 1, 1, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("TimeStampFormat() returned %v, want a high-end fallback near year 9999", got)
	}
}
