package adminapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MS-024r 1.1 (RTSK.024.2301.01): the admin CRUD only comes up in dev/test;
// anywhere else the process refuses to start (fail closed), never silently off.
func TestEnabled_FailsClosedOutsideDevAndTest(t *testing.T) {
	t.Parallel()
	const on = "true"
	cases := []struct {
		name    string
		env     string
		flag    string
		want    bool
		wantErr bool
	}{
		{"flag off in production", "production", "", false, false},
		{"flag off in staging", "staging", "false", false, false},
		{"flag on in dev", "dev", on, true, false},
		{"flag on in development", "development", on, true, false},
		{"flag on in test", "test", on, true, false},
		{"flag on in production", "production", on, false, true},
		{"flag on in staging", "staging", on, false, true},
		{"flag on in develop context", "develop", on, false, true},
		{"flag on with empty env", "", on, false, true},
		{"flag on with mixed case env", "Dev", on, false, true},
		{"flag with other truthy text", "dev", "TRUE", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Enabled(tc.env, tc.flag)
			if tc.wantErr {
				require.Error(t, err)
				assert.False(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
