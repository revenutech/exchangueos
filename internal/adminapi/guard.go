package adminapi

import "fmt"

// allowedEnvs are the only EXCHANGEOS_ENV values where the admin CRUD may run.
// Exact match on purpose: anything else (staging, production, the develop
// context of DV 4427, an empty or mistyped value) is refused.
var allowedEnvs = map[string]bool{"dev": true, "development": true, "test": true}

// Enabled reports whether the admin API should be registered, given the
// process environment and the EXCHANGEOS_ENABLE_ADMIN_API flag.
//
// Fail closed (MS-024r 1.1, RTSK.024.2301.01; CIS-APP-01): when the flag asks
// for the admin API outside dev/test, it returns an error so the process
// refuses to start, instead of exposing an unauthenticated CRUD over the whole
// schema or silently dropping it. Any flag value other than "", "false" or
// "true" is also an error, so a typo never decides the outcome.
func Enabled(env, flag string) (bool, error) {
	switch flag {
	case "", "false":
		return false, nil
	case "true":
	default:
		return false, fmt.Errorf("adminapi: EXCHANGEOS_ENABLE_ADMIN_API=%q is not \"true\" or \"false\"", flag)
	}
	if !allowedEnvs[env] {
		return false, fmt.Errorf("adminapi: refusing to start the admin API with EXCHANGEOS_ENV=%q (only dev, development or test)", env)
	}
	return true, nil
}
