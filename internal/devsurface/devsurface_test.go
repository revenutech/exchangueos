package devsurface

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MS-024r 1.1/1.2 (RTSK.024.2301.01, RTSK.024.2302.01): a dev surface only
// comes up in dev/test; anywhere else the process refuses to start.
func TestAllowed_FailsClosedOutsideDevAndTest(t *testing.T) {
	t.Parallel()
	const on, name = "true", "EXCHANGEOS_X"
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
		{"flag on in development (baremetal develop name)", "development", on, false, true},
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
			got, err := Allowed(tc.env, name, tc.flag)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), name)
				assert.False(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
