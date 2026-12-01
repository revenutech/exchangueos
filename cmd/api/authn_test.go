package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/revenutech/exchangeos/internal/auth"
	"github.com/revenutech/exchangeos/internal/auth/dpop"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// MS-024r 1.2 / Annex X CT 2.4: reflection is off unless asked, and asking for
// it (or for the auth bypass) outside dev/test stops the process. The env is
// read raw: a missing EXCHANGEOS_ENV is not "dev".
func TestDevSurfacesFromEnv(t *testing.T) {
	t.Parallel()
	const on = "true"
	d, err := devSurfacesFromEnv(envOf(nil))
	require.NoError(t, err)
	assert.False(t, d.reflection, "reflection off by default")
	assert.False(t, d.authBypass)
	v, err := verifierFor(d, envOf(nil), nil)
	require.NoError(t, err)
	assert.Nil(t, v, "no verifier → every call refused")

	for _, flag := range []string{"EXCHANGEOS_GRPC_REFLECTION", "EXCHANGEOS_AUTH_DEV_BYPASS"} {
		for _, env := range []string{"", "staging", "production"} {
			_, err := devSurfacesFromEnv(envOf(map[string]string{"EXCHANGEOS_ENV": env, flag: on}))
			require.Error(t, err, "%s with env %q", flag, env)
		}
	}

	d, err = devSurfacesFromEnv(envOf(map[string]string{"EXCHANGEOS_ENV": "dev", "EXCHANGEOS_GRPC_REFLECTION": on, "EXCHANGEOS_AUTH_DEV_BYPASS": on}))
	require.NoError(t, err)
	assert.True(t, d.reflection)
	v, err = verifierFor(d, envOf(nil), nil)
	require.NoError(t, err)
	assert.IsType(t, auth.DevVerifier{}, v)
}

const issuersJSON = `[{"name":"ledgeros","issuer":"https://kc.example/realms/ledgeros",` +
	`"jwks_url":"http://keycloak-service.keycloakos-staging.svc.cluster.local:8080/realms/ledgeros/protocol/openid-connect/certs",` +
	`"audiences":["exchangeos"],"azp_allowlist":["revenu-mobile-ios"]}]`

// MS-024r 1.2: the trusted issuers yield the JWKS verifier; a bad list stops
// the process; the dev bypass never shadows a configured list.
func TestVerifierFor_TrustedIssuers(t *testing.T) {
	t.Parallel()
	v, err := verifierFor(devSurfaces{}, envOf(map[string]string{auth.TrustedIssuersEnv: issuersJSON}), nil)
	require.NoError(t, err)
	assert.IsType(t, &auth.JWKSVerifier{}, v)

	_, err = verifierFor(devSurfaces{}, envOf(map[string]string{auth.TrustedIssuersEnv: `[{"issuer":"x"}]`}), nil)
	require.Error(t, err, "malformed list stops the process")

	_, err = verifierFor(devSurfaces{}, envOf(map[string]string{auth.TrustedIssuersEnv: issuersJSON, auth.JWKSCAFileEnv: "/nonexistent/ca.pem"}), nil)
	require.Error(t, err, "unreadable CA file stops the process")

	bad := filepath.Join(t.TempDir(), "ca.pem")
	require.NoError(t, os.WriteFile(bad, []byte("not a pem"), 0o600))
	_, err = verifierFor(devSurfaces{}, envOf(map[string]string{auth.TrustedIssuersEnv: issuersJSON, auth.JWKSCAFileEnv: bad}), nil)
	require.Error(t, err, "CA file without a certificate stops the process")

	_, err = verifierFor(devSurfaces{authBypass: true}, envOf(map[string]string{auth.TrustedIssuersEnv: issuersJSON}), nil)
	require.Error(t, err, "bypass and issuers together")
}

func TestGRPCPublic_ReflectionOnlyWhenOn(t *testing.T) {
	t.Parallel()
	off := grpcPublic(false)
	on := grpcPublic(true)
	for _, m := range auth.ReflectionMethods {
		assert.False(t, off[m])
		assert.True(t, on[m])
	}
	assert.True(t, off["/grpc.health.v1.Health/Check"])
	assert.False(t, auth.PublicGRPCMethods[auth.ReflectionMethods[0]], "grpcPublic must not mutate the shared set")
}

func TestOwnedBy(t *testing.T) {
	t.Parallel()
	a := uuid.MustParse("aaaaaaaa-1111-4111-8111-111111111111")
	b := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	ctx := auth.WithPrincipal(t.Context(), auth.Principal{TenantID: "AAAAAAAA-1111-4111-8111-111111111111"})
	assert.True(t, ownedBy(ctx, a), "UUID compared by value, not by case")
	assert.False(t, ownedBy(ctx, b), "another tenant's trade is not found")
	assert.False(t, ownedBy(t.Context(), a), "no principal")
}

// MS-024r 1.8: the DPoP binding exists only with the public base; outside the
// memory backend it needs the shared replay store.
func TestDPoPBindingFor(t *testing.T) {
	t.Parallel()
	b, err := dpopBindingFor(envOf(nil), nil, "postgres")
	require.NoError(t, err)
	assert.Nil(t, b, "no base: bound tokens refused")

	env := envOf(map[string]string{auth.DPoPHTUBaseEnv: "https://edge.example/mobile/v1/exchangeos", auth.DPoPStripPrefixEnv: "/v1"})
	_, err = dpopBindingFor(env, nil, "postgres")
	require.Error(t, err, "no process-local replay store outside the memory backend")

	b, err = dpopBindingFor(env, nil, "memory")
	require.NoError(t, err)
	assert.NotNil(t, b)

	b, err = dpopBindingFor(env, dpop.NewMemoryStore(), "postgres")
	require.NoError(t, err)
	assert.NotNil(t, b)

	_, err = dpopBindingFor(envOf(map[string]string{auth.DPoPHTUBaseEnv: "http://edge.example"}), nil, "memory")
	require.Error(t, err)
}
