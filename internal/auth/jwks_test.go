package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/revenutech/revenu-common/authn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testKID    = "k1"
	testIss    = "https://kc.example/realms/ledgeros"
	testAud    = "exchangeos"
	testAZP    = "revenu-mobile-ios"
	testTenant = "6f1c2e7a-3b4d-4e5f-8a9b-0c1d2e3f4a5b"
)

type fakeIdP struct {
	key *rsa.PrivateKey
	srv *httptest.Server
}

func newFakeIdP(t *testing.T) *fakeIdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	jwk := map[string]string{
		"kid": testKID, "kty": "RSA", "alg": "RS256", "use": "sig",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{jwk}})
	}))
	t.Cleanup(srv.Close)
	return &fakeIdP{key: key, srv: srv}
}

func (f *fakeIdP) issuersJSON(azp string) string {
	return fmt.Sprintf(`[{"name":"ledgeros","issuer":%q,"jwks_url":%q,"audiences":[%q],"azp_allowlist":[%q]}]`,
		testIss, f.srv.URL+"/certs", testAud, azp)
}

func (f *fakeIdP) verifier(t *testing.T) *JWKSVerifier {
	t.Helper()
	v, err := NewJWKSVerifierFromEnv(f.issuersJSON(testAZP), "", authn.MultiIssuerOptions{}, nil)
	require.NoError(t, err)
	return v
}

func validClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss": testIss, "aud": testAud, "azp": testAZP, "sub": "user-1",
		"tenant_id": testTenant, "scope": "openid exchangeos:admin",
		"iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(),
	}
}

func (f *fakeIdP) sign(t *testing.T, key *rsa.PrivateKey, c jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	tok.Header["kid"] = testKID
	s, err := tok.SignedString(key)
	require.NoError(t, err)
	return s
}

func TestJWKSVerifier_ValidTokenYieldsPrincipal(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	p, err := idp.verifier(t).Verify(context.Background(), idp.sign(t, idp.key, validClaims()))
	require.NoError(t, err)
	assert.Equal(t, testTenant, p.TenantID)
	assert.Equal(t, "user-1", p.Subject)
	assert.True(t, p.HasScope(ScopeAdmin))
}

func TestJWKSVerifier_TenantIsCanonicalized(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	c := validClaims()
	c["tenant_id"] = "6F1C2E7A-3B4D-4E5F-8A9B-0C1D2E3F4A5B"
	p, err := idp.verifier(t).Verify(context.Background(), idp.sign(t, idp.key, c))
	require.NoError(t, err)
	assert.Equal(t, testTenant, p.TenantID)
}

func TestJWKSVerifier_Refuses(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	cases := map[string]struct {
		mutate func(jwt.MapClaims)
		key    *rsa.PrivateKey
	}{
		"foreign signature":  {key: other},
		"expired":            {mutate: func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() }},
		"untrusted issuer":   {mutate: func(c jwt.MapClaims) { c["iss"] = "https://kc.example/realms/other" }},
		"wrong audience":     {mutate: func(c jwt.MapClaims) { c["aud"] = "ledgeros" }},
		"azp not allowed":    {mutate: func(c jwt.MapClaims) { c["azp"] = "some-other-client" }},
		"no tenant":          {mutate: func(c jwt.MapClaims) { delete(c, "tenant_id") }},
		"tenant not uuid":    {mutate: func(c jwt.MapClaims) { c["tenant_id"] = "acme" }},
		"nil tenant":         {mutate: func(c jwt.MapClaims) { c["tenant_id"] = "00000000-0000-0000-0000-000000000000" }},
		"no subject":         {mutate: func(c jwt.MapClaims) { delete(c, "sub") }},
		"tenant from header": {mutate: func(c jwt.MapClaims) { delete(c, "tenant_id"); c["x-tenant-id"] = testTenant }},
	}
	v := idp.verifier(t)
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := validClaims()
			if tc.mutate != nil {
				tc.mutate(c)
			}
			key := idp.key
			if tc.key != nil {
				key = tc.key
			}
			_, err := v.Verify(context.Background(), idp.sign(t, key, c))
			assert.Error(t, err)
		})
	}
}

func TestJWKSVerifier_RefusesUnsignedAndHMAC(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	v := idp.verifier(t)

	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, validClaims()).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)
	_, err = v.Verify(context.Background(), none)
	assert.Error(t, err, "alg none")

	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims())
	hs.Header["kid"] = testKID
	tok, err := hs.SignedString([]byte("public-jwks-is-not-a-secret"))
	require.NoError(t, err)
	_, err = v.Verify(context.Background(), tok)
	assert.Error(t, err, "HS256")
}

func TestParseTrustedIssuers(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)

	_, err := ParseTrustedIssuers(idp.issuersJSON(testAZP))
	require.NoError(t, err)

	bad := map[string]string{
		"empty list":         `[]`,
		"not json":           `nope`,
		"azp account":        idp.issuersJSON("account"),
		"audience account":   fmt.Sprintf(`[{"issuer":%q,"jwks_url":%q,"audiences":["account"]}]`, testIss, idp.srv.URL),
		"no audience":        fmt.Sprintf(`[{"issuer":%q,"jwks_url":%q,"audiences":[]}]`, testIss, idp.srv.URL),
		"jwks over http out": fmt.Sprintf(`[{"issuer":%q,"jwks_url":"http://kc.example/certs","audiences":[%q]}]`, testIss, testAud),
		"no azp allowlist":   fmt.Sprintf(`[{"issuer":%q,"jwks_url":%q,"audiences":[%q]}]`, testIss, idp.srv.URL, testAud),
		"typo field":         fmt.Sprintf(`[{"issuer":%q,"jwks_url":%q,"audience":[%q]}]`, testIss, idp.srv.URL, testAud),
	}
	for name, raw := range bad {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseTrustedIssuers(raw)
			assert.Error(t, err)
		})
	}
}

// The verifier plugs into the HTTP middleware: a valid token passes with the
// token's tenant (the X-Tenant-Id header httpCall sends is ignored), and a
// token of another issuer gets the same opaque 401.
func TestJWKSVerifier_ThroughGin(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	v := idp.verifier(t)

	w, seen := httpCall(t, v, tradePath, "Bearer "+idp.sign(t, idp.key, validClaims()))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, testTenant, seen)

	c := validClaims()
	c["iss"] = "https://kc.example/realms/other"
	w, _ = httpCall(t, v, tradePath, "Bearer "+idp.sign(t, idp.key, c))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.JSONEq(t, `{"error":"unauthenticated"}`, w.Body.String())
}

// GatewayOS, 2026-12-01: app tokens carry aud ["revenu-mobile", <service>];
// the configured audience must be present, not the only one.
func TestJWKSVerifier_AudienceAmongOthers(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	c := validClaims()
	c["aud"] = []string{"revenu-mobile", testAud}
	_, err := idp.verifier(t).Verify(t.Context(), idp.sign(t, idp.key, c))
	require.NoError(t, err)
	c["aud"] = []string{"revenu-mobile"}
	_, err = idp.verifier(t).Verify(t.Context(), idp.sign(t, idp.key, c))
	require.Error(t, err, "without the service audience")
}

// claimsAndError returns usable claims together with an error; the verifier
// must refuse on the error alone.
type claimsAndError struct{}

func (claimsAndError) Validate(context.Context, string) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "s", TenantID: testTenant}, authn.ErrInvalidToken
}

type nilClaims struct{}

func (nilClaims) Validate(context.Context, string) (*authn.AuthClaims, error) { return nil, nil }

func TestJWKSVerifier_ErrorOrNilClaimsRefuse(t *testing.T) {
	t.Parallel()
	_, err := NewJWKSVerifier(claimsAndError{}).Verify(context.Background(), "t")
	require.ErrorIs(t, err, authn.ErrInvalidToken)
	_, err = NewJWKSVerifier(nilClaims{}).Verify(context.Background(), "t")
	require.Error(t, err)
}

// The STS serves its JWKS over https with the internal CA: with the CA the token verifies, without it the fetch
// fails and the token is refused (EXCHANGEOS_JWKS_CA_FILE).
func TestJWKSHTTPClient_InternalCA(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	tlsSrv := httptest.NewTLSServer(idp.srv.Config.Handler)
	t.Cleanup(tlsSrv.Close)
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsSrv.Certificate().Raw})
	issuers := fmt.Sprintf(`[{"name":"sts","issuer":%q,"jwks_url":%q,"audiences":[%q],"azp_allowlist":[%q]}]`,
		testIss, tlsSrv.URL+"/certs", testAud, testAZP)
	tok := idp.sign(t, idp.key, validClaims())

	client, err := JWKSHTTPClient(caPEM)
	require.NoError(t, err)
	v, err := NewJWKSVerifierFromEnv(issuers, "", authn.MultiIssuerOptions{HTTPClient: client}, nil)
	require.NoError(t, err)
	_, err = v.Verify(context.Background(), tok)
	require.NoError(t, err, "internal CA trusted")

	v, err = NewJWKSVerifierFromEnv(issuers, "", authn.MultiIssuerOptions{}, nil)
	require.NoError(t, err)
	_, err = v.Verify(context.Background(), tok)
	require.Error(t, err, "without the CA the JWKS fetch fails")

	_, err = JWKSHTTPClient([]byte("not a pem"))
	require.Error(t, err)

	c, err := JWKSHTTPClient(caPEM)
	require.NoError(t, err)
	tr, ok := c.Transport.(*http.Transport)
	require.True(t, ok)
	assert.Equal(t, uint16(tls.VersionTLS13), tr.TLSClientConfig.MinVersion)
}
