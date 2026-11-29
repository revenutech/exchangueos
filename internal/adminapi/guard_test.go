package adminapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MS-024r 1.1: the admin API keeps refusing outside dev/test through devsurface.
func TestEnabled_FailsClosedOutsideDevAndTest(t *testing.T) {
	t.Parallel()
	got, err := Enabled("production", "true")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "EXCHANGEOS_ENABLE_ADMIN_API")
	assert.False(t, got)

	got, err = Enabled("dev", "true")
	require.NoError(t, err)
	assert.True(t, got)

	got, err = Enabled("production", "")
	require.NoError(t, err)
	assert.False(t, got)
}
