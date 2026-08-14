package chromium

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTimeEpoch_ZeroReturnsZeroTime(t *testing.T) {
	assert.True(t, timeEpoch(0).IsZero())
}

func TestTimeEpoch_OutOfRangeReturnsZeroTime(t *testing.T) {
	assert.True(t, timeEpoch(1<<62).IsZero())
}
