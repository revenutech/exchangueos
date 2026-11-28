package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MS-024r 1.1 (RTSK.024.2301.01), IdentityOS review of b3d4bb3: the guard must
// read EXCHANGEOS_ENV raw. config.Load defaults it to "dev", and a default can
// never authorise the admin CRUD; a missing env with the flag on must refuse.
func TestAdminAPIFromEnv_ReadsRawEnvNotConfigDefault(t *testing.T) {
	t.Parallel()
	const envKey, flagKey, on = "EXCHANGEOS_ENV", "EXCHANGEOS_ENABLE_ADMIN_API", "true"
	cases := []struct {
		name    string
		env     map[string]string
		want    bool
		wantErr bool
	}{
		{"env missing, flag on", map[string]string{flagKey: on}, false, true},
		{"env empty, flag on", map[string]string{envKey: "", flagKey: on}, false, true},
		{"env dev, flag on", map[string]string{envKey: "dev", flagKey: on}, true, false},
		{"env missing, flag off", map[string]string{}, false, false},
		{"env production, flag on", map[string]string{envKey: "production", flagKey: on}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := adminAPIFromEnv(func(k string) string { return tc.env[k] })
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
