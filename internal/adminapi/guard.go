package adminapi

import (
	"fmt"

	"github.com/revenutech/exchangeos/internal/devsurface"
)

// Enabled reports whether the admin API should be registered, given the
// process environment and the EXCHANGEOS_ENABLE_ADMIN_API flag.
//
// Fail closed (MS-024r 1.1, RTSK.024.2301.01; CIS-APP-01): when the flag asks
// for the admin API outside dev/test, it returns an error so the process
// refuses to start, instead of exposing an unauthenticated CRUD over the whole
// schema or silently dropping it. The rule lives in devsurface, shared with
// gRPC reflection and the auth bypass.
func Enabled(env, flag string) (bool, error) {
	on, err := devsurface.Allowed(env, "EXCHANGEOS_ENABLE_ADMIN_API", flag)
	if err != nil {
		return false, fmt.Errorf("adminapi: %w", err)
	}
	return on, nil
}
