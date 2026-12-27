// Package devsurface decides whether a development-only surface (the admin
// CRUD, gRPC reflection, the auth bypass) may be switched on.
//
// Fail closed (MS-024r, RTSK.024.2301.01 and RTSK.024.2302.01; CIS-APP-01):
// a flag that asks for a dev surface outside dev/test is an error, so the
// process refuses to start instead of exposing the surface or silently
// dropping it. The env must be the RAW process value, never a config default.
package devsurface

import "fmt"

// allowedEnvs are the only EXCHANGEOS_ENV values where a dev surface may run.
// Exact match on purpose: anything else (staging, production, the develop
// context of Allenty 4427, an empty or mistyped value) is refused. "development"
// is refused too: the baremetal develop environment uses that name
// (ENVIRONMENT=development, Allenty 5134), and a deployed environment must never
// enable the auth bypass (IdentityOS T3 review of d0a3e29, point 2).
var allowedEnvs = map[string]bool{"dev": true, "test": true}

// Allowed reports whether the surface guarded by flagName is on. Only "",
// "false" and "true" are valid flag values; anything else is an error, so a
// typo never decides the outcome.
func Allowed(env, flagName, flag string) (bool, error) {
	switch flag {
	case "", "false":
		return false, nil
	case "true":
	default:
		return false, fmt.Errorf("%s=%q is not \"true\" or \"false\"", flagName, flag)
	}
	if !allowedEnvs[env] {
		return false, fmt.Errorf("refusing %s=true with EXCHANGEOS_ENV=%q (only dev or test)", flagName, env)
	}
	return true, nil
}
