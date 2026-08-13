package chromium

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moond4rk/hackbrowserdata/types"
)

func TestChromiumWalkFuncSkipsPermissionErrorsWithoutPanic(t *testing.T) {
	walkFn := chromiumWalkFunc(
		[]types.DataType{types.ChromiumHistory},
		make(map[string]map[types.DataType]string),
	)

	require.NotPanics(t, func() {
		err := walkFn("/blocked/profile/History", nil, os.ErrPermission)
		require.NoError(t, err)
	})
}

func TestChromiumWalkFuncReturnsNonPermissionErrors(t *testing.T) {
	walkFn := chromiumWalkFunc(
		[]types.DataType{types.ChromiumHistory},
		make(map[string]map[types.DataType]string),
	)

	errDisk := errors.New("disk read failed")
	require.Equal(t, errDisk, walkFn("/broken/profile/History", nil, errDisk))
}
