package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/revenutech/revenu-common/authn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/revenutech/exchangeos/internal/auth/dpop"
)

const (
	htuBase   = "https://edge.example/mobile/v1/exchangeos"
	boundTok  = "bound"
	plainTok  = "plain"
	boundPath = "/v1/trades/x"
)

type dpopKey struct {
	k   *ecdsa.PrivateKey
	jwk map[string]any
	jkt string
}

func newDPoPKey(t *testing.T) dpopKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	x := base64.RawURLEncoding.EncodeToString(k.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(k.Y.FillBytes(make([]byte, 32)))
	sum := sha256.Sum256([]byte(`{"crv":"P-256","kty":"EC","x":"` + x + `","y":"` + y + `"}`))
	return dpopKey{k: k, jwk: map[string]any{"kty": "EC", "crv": "P-256", "x": x, "y": y}, jkt: base64.RawURLEncoding.EncodeToString(sum[:])}
}

func (d dpopKey) proof(t *testing.T, jti, method, htu, token string) string {
	t.Helper()
	tk := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"jti": jti, "htm": method, "htu": htu, "iat": time.Now().Unix(), "ath": dpop.AccessTokenHash(token),
	})
	tk.Header["typ"] = dpop.TypDPoP
	tk.Header["jwk"] = d.jwk
	s, err := tk.SignedString(d.k)
	require.NoError(t, err)
	return s
}

// boundVerifier: boundTok is bound to jkt, plainTok is a plain bearer.
type boundVerifier struct{ jkt string }

func (b boundVerifier) Verify(_ context.Context, tok string) (Principal, error) {
	switch tok {
	case boundTok:
		return Principal{TenantID: tenantA, Subject: "s", JKT: b.jkt}, nil
	case plainTok:
		return Principal{TenantID: tenantA, Subject: "s"}, nil
	}
	return Principal{}, ErrNoToken
}

func newBinding(t *testing.T, strip string) *DPoPBinding {
	t.Helper()
	v, err := dpop.NewVerifier(dpop.NewMemoryStore(), 0)
	require.NoError(t, err)
	b, err := NewDPoPBinding(v, htuBase, strip)
	require.NoError(t, err)
	return b
}

func dpopCall(t *testing.T, v Verifier, dp *DPoPBinding, method, authz string, proofs ...string) int {
	t.Helper()
	return dpopResp(t, v, dp, method, authz, proofs...).Code
}

func dpopResp(t *testing.T, v Verifier, dp *DPoPBinding, method, authz string, proofs ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.Use(Gin(v, PublicHTTPPaths, dp))
	r.Handle(method, boundPath, func(c *gin.Context) { c.Status(http.StatusOK) })
	req := httptest.NewRequestWithContext(t.Context(), method, boundPath+"?q=1", nil)
	req.Header.Set("Authorization", authz)
	for _, p := range proofs {
		req.Header.Add("DPoP", p)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// MS-024r 1.12: a 401 for a DPoP failure says DPoP algs="ES256" and nothing
// else; a 401 that is not about DPoP carries no DPoP challenge.
func TestGin_DPoPChallenge(t *testing.T) {
	t.Parallel()
	key := newDPoPKey(t)
	v := boundVerifier{jkt: key.jkt}
	dp := newBinding(t, "/v1")
	for name, w := range map[string]*httptest.ResponseRecorder{
		"no proof":       dpopResp(t, v, dp, http.MethodGet, "Bearer "+boundTok),
		"no binding":     dpopResp(t, v, nil, http.MethodGet, "Bearer "+boundTok),
		"unbound scheme": dpopResp(t, v, dp, http.MethodGet, "DPoP "+plainTok),
	} {
		assert.Equal(t, http.StatusUnauthorized, w.Code, name)
		assert.Equal(t, []string{`DPoP algs="ES256"`}, w.Header().Values("WWW-Authenticate"), name)
		assert.JSONEq(t, `{"error":"unauthenticated"}`, w.Body.String(), name)
	}
	w := dpopResp(t, v, dp, http.MethodGet, "Basic "+plainTok)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Empty(t, w.Header().Values("WWW-Authenticate"), "not a DPoP failure")
}

// MS-024r 1.8: a DPoP-bound token passes only with a proof of its key for this
// request's public URI; a plain bearer is unaffected.
func TestGin_DPoPBoundToken(t *testing.T) {
	t.Parallel()
	key, other := newDPoPKey(t), newDPoPKey(t)
	v := boundVerifier{jkt: key.jkt}
	dp := newBinding(t, "/v1")
	htu := htuBase + "/trades/x"

	assert.Equal(t, http.StatusOK, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok, key.proof(t, "a", "GET", htu, boundTok)))
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok, key.proof(t, "a", "GET", htu, boundTok)), "replayed proof")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok), "no proof")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok, other.proof(t, "b", "GET", htu, boundTok)), "proof of another key")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok,
		key.proof(t, "c", "GET", htu, boundTok), key.proof(t, "d", "GET", htu, boundTok)), "two DPoP headers")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok, key.proof(t, "e", "GET", "https://edge.example/v1/trades/x", boundTok)), "module URI, not the public one")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Bearer "+boundTok, key.proof(t, "f", "GET", htu, plainTok)), "proof for another token")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, nil, http.MethodGet, "Bearer "+boundTok, key.proof(t, "g", "GET", htu, boundTok)), "no binding configured: bound tokens refused")

	assert.Equal(t, http.StatusOK, dpopCall(t, v, nil, http.MethodGet, "Bearer "+plainTok), "plain bearer needs no proof")
}

func TestDPoPBinding_HTU(t *testing.T) {
	t.Parallel()
	b := newBinding(t, "/v1")
	got, ok := b.htu("/v1/trades/x")
	assert.True(t, ok)
	assert.Equal(t, htuBase+"/trades/x", got)
	_, ok = b.htu("/v10/trades")
	assert.False(t, ok, "prefix ends at a segment")
	_, ok = b.htu("/admin/x")
	assert.False(t, ok, "outside the prefix")

	got, ok = newBinding(t, "").htu("/v1/trades/x")
	assert.True(t, ok)
	assert.Equal(t, htuBase+"/v1/trades/x", got)

	v, err := dpop.NewVerifier(dpop.NewMemoryStore(), 0)
	require.NoError(t, err)
	for _, base := range []string{"", "http://edge.example", "https:///x", "https://edge.example/x?q=1", "https://u@edge.example", "https://edge.example/x#f"} {
		_, err := NewDPoPBinding(v, base, "")
		assert.Error(t, err, base)
	}
	_, err = NewDPoPBinding(v, htuBase, "v1")
	require.Error(t, err)
	_, err = NewDPoPBinding(nil, htuBase, "")
	require.Error(t, err)
}

// MS-024r 1.8: DPoP has no meaning on gRPC; a bound token is refused there.
func TestGRPC_RefusesBoundToken(t *testing.T) {
	t.Parallel()
	ic := UnaryInterceptor(boundVerifier{jkt: "j"}, nil)
	call := func(tok string) error {
		ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer "+tok))
		_, err := ic(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/x/Y"}, func(context.Context, any) (any, error) { return nil, nil })
		return err
	}
	assert.Equal(t, codes.Unauthenticated, status.Code(call(boundTok)))
	require.NoError(t, call(plainTok))
}

type claimsOf struct{ c authn.AuthClaims }

func (c claimsOf) Validate(context.Context, string) (*authn.AuthClaims, error) {
	cc := c.c
	return &cc, nil
}

func TestJWKSVerifier_Binding(t *testing.T) {
	t.Parallel()
	base := authn.AuthClaims{Subject: "s", TenantID: testTenant, Issuer: testIss}
	verify := func(c authn.AuthClaims, require map[string]bool) (Principal, error) {
		return (&JWKSVerifier{v: claimsOf{c}, requireDPoP: require}).Verify(t.Context(), "t")
	}
	p, err := verify(base, nil)
	require.NoError(t, err)
	assert.Empty(t, p.JKT)

	c := base
	c.HasConfirmation, c.ConfirmationJKT = true, "jkt"
	p, err = verify(c, nil)
	require.NoError(t, err)
	assert.Equal(t, "jkt", p.JKT)

	c = base
	c.HasConfirmation = true // cnf without jkt: mTLS binding, not verified here
	_, err = verify(c, nil)
	require.ErrorIs(t, err, ErrTokenBinding)

	_, err = verify(base, map[string]bool{testIss: true})
	require.ErrorIs(t, err, ErrTokenBinding, "required issuer without cnf.jkt")
	_, err = verify(base, map[string]bool{"https://other": true})
	require.NoError(t, err, "requirement is per issuer")
}

func TestNewJWKSVerifierFromEnv_DPoPIssuers(t *testing.T) {
	t.Parallel()
	idp := newFakeIdP(t)
	v, err := NewJWKSVerifierFromEnv(idp.issuersJSON(testAZP), " "+testIss+" ,", authn.MultiIssuerOptions{}, nil)
	require.NoError(t, err)
	assert.True(t, v.requireDPoP[testIss])
	_, err = NewJWKSVerifierFromEnv(idp.issuersJSON(testAZP), "https://unknown", authn.MultiIssuerOptions{}, nil)
	require.Error(t, err, "required issuer must be trusted")
}

// IdentityOS T3 review of 2ec6fa3: the RFC 9449 "DPoP" scheme is accepted, but
// only for a bound token; it never carries a plain bearer.
func TestGin_DPoPScheme(t *testing.T) {
	t.Parallel()
	key := newDPoPKey(t)
	v := boundVerifier{jkt: key.jkt}
	dp := newBinding(t, "/v1")
	htu := htuBase + "/trades/x"
	assert.Equal(t, http.StatusOK, dpopCall(t, v, dp, http.MethodGet, "DPoP "+boundTok, key.proof(t, "s1", "GET", htu, boundTok)))
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "DPoP "+plainTok), "DPoP scheme with an unbound token")
	assert.Equal(t, http.StatusUnauthorized, dpopCall(t, v, dp, http.MethodGet, "Basic "+plainTok), "other schemes")

	ic := UnaryInterceptor(v, nil)
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "DPoP "+plainTok))
	_, err := ic(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/x/Y"}, func(context.Context, any) (any, error) { return nil, nil })
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// The htu is built from the escaped path the client sent (RFC 9449 §4.3).
func TestGin_DPoPEscapedPath(t *testing.T) {
	t.Parallel()
	key := newDPoPKey(t)
	dp := newBinding(t, "/v1")
	r := gin.New()
	r.UseRawPath = true
	r.Use(Gin(boundVerifier{jkt: key.jkt}, PublicHTTPPaths, dp))
	r.GET("/v1/trades/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	call := func(htu, jti string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/trades/a%2Fb", nil)
		req.Header.Set("Authorization", "Bearer "+boundTok)
		req.Header.Set("DPoP", key.proof(t, jti, "GET", htu, boundTok))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	assert.Equal(t, http.StatusOK, call(htuBase+"/trades/a%2Fb", "e1"), "signed as sent")
	assert.Equal(t, http.StatusUnauthorized, call(htuBase+"/trades/a/b", "e2"), "decoded path is another URI")
}
