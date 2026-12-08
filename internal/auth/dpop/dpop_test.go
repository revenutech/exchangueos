package dpop

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	tok = "access-token"
	htu = "https://api.example/mobile/v1/exchangeos/trades/1"
)

var now = time.Unix(1_800_000_000, 0)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func ecJWK(k *ecdsa.PrivateKey) map[string]any {
	size := (k.Curve.Params().BitSize + 7) / 8
	return map[string]any{"kty": "EC", "crv": k.Curve.Params().Name, "x": b64(k.X.FillBytes(make([]byte, size))), "y": b64(k.Y.FillBytes(make([]byte, size)))}
}

type proofOpts struct {
	typ, jti, htm, htu, ath string
	iat                     time.Time
	jwk                     map[string]any
	noJWK                   bool
}

func defaults() proofOpts {
	return proofOpts{typ: TypDPoP, jti: "j1", htm: "GET", htu: htu, ath: AccessTokenHash(tok), iat: now}
}

func sign(t *testing.T, method jwt.SigningMethod, key any, jwk map[string]any, o proofOpts) string {
	t.Helper()
	c := jwt.MapClaims{"iat": o.iat.Unix()}
	for k, v := range map[string]string{"jti": o.jti, "htm": o.htm, "htu": o.htu, "ath": o.ath} {
		if v != "" {
			c[k] = v
		}
	}
	tk := jwt.NewWithClaims(method, c)
	tk.Header["typ"] = o.typ
	if o.jwk != nil {
		jwk = o.jwk
	}
	if !o.noJWK {
		tk.Header["jwk"] = jwk
	}
	s, err := tk.SignedString(key)
	require.NoError(t, err)
	return s
}

func newV(t *testing.T) (*Verifier, *MemoryStore) {
	t.Helper()
	st := NewMemoryStore()
	st.now = func() time.Time { return now }
	v, err := NewVerifier(st, 0)
	require.NoError(t, err)
	v.now = func() time.Time { return now }
	return v, st
}

// RFC 7638 §3.1 example key and thumbprint.
func TestThumbprint_RFC7638Example(t *testing.T) {
	t.Parallel()
	n := "0vx7agoebGcQSuuPiLJXZptN9nndrQmbXEps2aiAFbWhM78LhWx4cbbfAAtVT86zwu1RK7aPFFxuhDR1L6tSoc_BJECPebWKRXjBZCiFV4n3oknjhMstn64tZ_2W-5JsGY4Hc5n9yBXArwl93lqt7_RN5w6Cf0h4QyQ5v-65YGjQR0_FDW2QvzqY368QQMicAtaSqzs8KJZgnYb9c7d0zgdAZHzu6qMQvRL5hajrn1n91CbOpbISD08qNLyrdkt-bFTWhAI4vMQFh6WeZu0fM4lFd2NcRwr3XPksINHaQ-G_xBniIqbw0Ls1jF44-csFCur-kEgU8awapJzKnqDKgw"
	_, tp, err := jwkHeader{Kty: "RSA", N: n, E: "AQAB"}.publicKeyAndThumbprint()
	require.NoError(t, err)
	assert.Equal(t, "NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs", tp)
}

func TestVerifyForToken(t *testing.T) {
	t.Parallel()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	jwk := ecJWK(k)
	ctx := t.Context()

	v, _ := newV(t)
	p, err := v.VerifyForToken(ctx, sign(t, jwt.SigningMethodES256, k, jwk, defaults()), "GET", htu+"?q=1", tok)
	require.NoError(t, err)
	_, want, _ := jwkHeader{Kty: "EC", Crv: "P-256", X: jwk["x"].(string), Y: jwk["y"].(string)}.publicKeyAndThumbprint()
	assert.Equal(t, want, p.JKT)
	assert.Equal(t, htu, p.HTU)

	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodES256, k, jwk, defaults()), "GET", htu, tok)
	require.ErrorIs(t, err, ErrReplay, "same jti twice")

	cases := map[string]struct {
		mut  func(*proofOpts)
		want error
		meth string
		uri  string
		at   string
	}{
		"typ":         {mut: func(o *proofOpts) { o.typ = "JWT" }, want: ErrMalformed},
		"no jwk":      {mut: func(o *proofOpts) { o.noJWK = true }, want: ErrMalformed},
		"no jti":      {mut: func(o *proofOpts) { o.jti = "" }, want: ErrMalformed},
		"no htm":      {mut: func(o *proofOpts) { o.htm = "" }, want: ErrMalformed},
		"no htu":      {mut: func(o *proofOpts) { o.htu = "" }, want: ErrMalformed},
		"old":         {mut: func(o *proofOpts) { o.iat = now.Add(-61 * time.Second) }, want: ErrStale},
		"future":      {mut: func(o *proofOpts) { o.iat = now.Add(6 * time.Second) }, want: ErrStale},
		"htm":         {mut: func(o *proofOpts) { o.htm = "POST" }, want: ErrHTMMismatch},
		"htu":         {mut: func(o *proofOpts) { o.htu = htu + "/x" }, want: ErrHTUMismatch},
		"htu host":    {mut: func(*proofOpts) {}, uri: "https://evil.example/mobile/v1/exchangeos/trades/1", want: ErrHTUMismatch},
		"no ath":      {mut: func(o *proofOpts) { o.ath = "" }, want: ErrATHMismatch},
		"other token": {mut: func(*proofOpts) {}, at: "another-token", want: ErrATHMismatch},
		"foreign key": {mut: func(o *proofOpts) { o2, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader); o.jwk = ecJWK(o2) }, want: ErrMalformed},
		"unknown kty": {mut: func(o *proofOpts) { o.jwk = map[string]any{"kty": "oct"} }, want: ErrUnsupported},
		"private d": {mut: func(o *proofOpts) {
			o.jwk = map[string]any{"kty": "EC", "crv": "P-256", "x": jwk["x"], "y": jwk["y"], "d": "AA"}
		}, want: ErrMalformed},
		"padded coord": {mut: func(o *proofOpts) {
			o.jwk = map[string]any{"kty": "EC", "crv": "P-256", "x": jwk["x"].(string) + "=", "y": jwk["y"]}
		}, want: ErrMalformed},
	}
	for name, c := range cases {
		o := defaults()
		o.jti = "case-" + name
		c.mut(&o)
		meth, uri, at := "GET", htu, tok
		if c.meth != "" {
			meth = c.meth
		}
		if c.uri != "" {
			uri = c.uri
		}
		if c.at != "" {
			at = c.at
		}
		v, st := newV(t)
		_, err := v.VerifyForToken(ctx, sign(t, jwt.SigningMethodES256, k, jwk, o), meth, uri, at)
		require.ErrorIs(t, err, c.want, name)
		assert.Empty(t, st.seen, "%s: a refused proof does not burn its jti", name)
	}

	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodHS256, []byte("secret-secret-secret-secret-1234"), jwk, defaults()), "GET", htu, tok)
	require.ErrorIs(t, err, ErrMalformed, "HS256 is not a proof algorithm")
	_, err = v.VerifyForToken(ctx, "", "GET", htu, tok)
	require.ErrorIs(t, err, ErrMalformed)
	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodES256, k, jwk, defaults()), "GET", htu, "")
	require.ErrorIs(t, err, ErrMalformed, "a proof needs its token")
}

func TestVerifyForToken_KeyTypes(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	v, _ := newV(t)
	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodEdDSA, priv, map[string]any{"kty": "OKP", "crv": "Ed25519", "x": b64(pub)}, defaults()), "GET", htu, tok)
	require.NoError(t, err)

	rk, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	rjwk := map[string]any{"kty": "RSA", "n": b64(rk.N.Bytes()), "e": b64(big.NewInt(int64(rk.E)).Bytes())}
	v, _ = newV(t)
	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodRS256, rk, rjwk, defaults()), "GET", htu, tok)
	require.NoError(t, err)

	v, _ = newV(t)
	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodRS512, rk, rjwk, defaults()), "GET", htu, tok)
	require.ErrorIs(t, err, ErrMalformed, "RS512 is outside the closed algorithm list")

	small, err := rsa.GenerateKey(rand.Reader, 1024)
	require.NoError(t, err)
	v, _ = newV(t)
	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodRS256, small, map[string]any{"kty": "RSA", "n": b64(small.N.Bytes()), "e": "AQAB"}, defaults()), "GET", htu, tok)
	require.ErrorIs(t, err, ErrMalformed, "RSA below 2048 bits")

	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	v, _ = newV(t)
	_, err = v.VerifyForToken(ctx, sign(t, jwt.SigningMethodES384, p384, ecJWK(p384), defaults()), "GET", htu, tok)
	require.NoError(t, err)
}

type failStore struct{}

func (failStore) Consume(context.Context, string, time.Duration) (bool, error) {
	return false, errors.New("db down")
}

func TestVerifyForToken_StoreDownFailsClosed(t *testing.T) {
	t.Parallel()
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	v, err := NewVerifier(failStore{}, 0)
	require.NoError(t, err)
	v.now = func() time.Time { return now }
	_, err = v.VerifyForToken(t.Context(), sign(t, jwt.SigningMethodES256, k, ecJWK(k), defaults()), "GET", htu, tok)
	require.ErrorIs(t, err, ErrReplayStore)
	_, err = NewVerifier(nil, 0)
	require.Error(t, err)
}

func TestMemoryStore_Expires(t *testing.T) {
	t.Parallel()
	st := NewMemoryStore()
	at := now
	st.now = func() time.Time { return at }
	ok, _ := st.Consume(t.Context(), "k", time.Minute)
	assert.True(t, ok)
	ok, _ = st.Consume(t.Context(), "k", time.Minute)
	assert.False(t, ok)
	at = now.Add(time.Minute)
	ok, _ = st.Consume(t.Context(), "k", time.Minute)
	assert.True(t, ok, "expired key is free again")
}

type fakeExec struct {
	sql  string
	args []any
	tag  string
	err  error
}

func (f *fakeExec) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	f.sql, f.args = sql, args
	return pgconn.NewCommandTag(f.tag), f.err
}

func TestCRDBStore(t *testing.T) {
	t.Parallel()
	f := &fakeExec{tag: "INSERT 0 1"}
	s := NewCRDBStore(f)
	s.now = func() time.Time { return now }
	ctx := WithTenant(t.Context(), "11111111-1111-4111-8111-111111111111")

	ok, err := s.Consume(ctx, "jkt|jti", time.Minute)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Contains(t, f.sql, "ON CONFLICT (tenant_id, key_hash) DO NOTHING")
	require.Len(t, f.args, 3)
	assert.Equal(t, "11111111-1111-4111-8111-111111111111", f.args[0])
	assert.Len(t, f.args[1], 32, "only the SHA-256 of the key is stored")
	assert.NotContains(t, string(f.args[1].([]byte)), "jti")
	assert.Equal(t, now.Add(time.Minute).UTC(), f.args[2])

	f.tag = "INSERT 0 0"
	ok, err = s.Consume(ctx, "jkt|jti", time.Minute)
	require.NoError(t, err)
	assert.False(t, ok, "conflict: already consumed")

	f.err = errors.New("db down")
	_, err = s.Consume(ctx, "k", time.Minute)
	require.Error(t, err)

	f.err, f.tag, f.sql = nil, "INSERT 0 1", ""
	_, err = s.Consume(t.Context(), "k", time.Minute)
	require.Error(t, err, "no tenant: refused")
	assert.Empty(t, f.sql, "and nothing is written")
}

// MS-024r 1.10: a JWK member has one spelling. Line breaks (which the Go
// decoder skips even in strict mode), padding, a short EC coordinate and a
// leading zero in an RSA integer all name the same key with another
// thumbprint, so each is refused.
func TestPublicKeyAndThumbprint_CanonicalMembers(t *testing.T) {
	t.Parallel()
	// An EC key whose X has a leading zero byte: its canonical x is 32 bytes
	// with that zero kept; the 31-byte spelling is the same integer.
	var k *ecdsa.PrivateKey
	for k == nil || k.X.BitLen() > 248 {
		var err error
		k, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		require.NoError(t, err)
	}
	jwk := ecJWK(k)
	x, y := jwk["x"].(string), jwk["y"].(string)
	ok := jwkHeader{Kty: "EC", Crv: "P-256", X: x, Y: y}
	_, _, err := ok.publicKeyAndThumbprint()
	require.NoError(t, err, "the full-length coordinate is accepted")

	rk, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	n := b64(rk.N.Bytes())
	_, _, err = jwkHeader{Kty: "RSA", N: n, E: "AQAB"}.publicKeyAndThumbprint()
	require.NoError(t, err)

	// The same 64 bytes cut in another place: x takes the first byte of Y.
	// Concatenated they still form the valid point, so without the length
	// check this spelling would pass with another thumbprint.
	xb, yb := k.X.FillBytes(make([]byte, 32)), k.Y.FillBytes(make([]byte, 32))
	shifted := jwkHeader{Kty: "EC", Crv: "P-256", X: b64(append(append([]byte{}, xb...), yb[0])), Y: b64(yb[1:])}

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	okp := b64(pub)

	cases := map[string]jwkHeader{
		"EC x with CRLF":          {Kty: "EC", Crv: "P-256", X: x[:10] + "\r\n" + x[10:], Y: y},
		"EC y with LF":            {Kty: "EC", Crv: "P-256", X: x, Y: y[:10] + "\n" + y[10:]},
		"EC x padded":             {Kty: "EC", Crv: "P-256", X: x + "=", Y: y},
		"EC x short":              {Kty: "EC", Crv: "P-256", X: b64(k.X.Bytes()), Y: y},
		"EC x long":               {Kty: "EC", Crv: "P-256", X: b64(append([]byte{0}, k.X.FillBytes(make([]byte, 32))...)), Y: y},
		"RSA n with LF":           {Kty: "RSA", N: n[:20] + "\n" + n[20:], E: "AQAB"},
		"RSA n leading zero":      {Kty: "RSA", N: b64(append([]byte{0}, rk.N.Bytes()...)), E: "AQAB"},
		"RSA e leading zero":      {Kty: "RSA", N: n, E: b64([]byte{0, 1, 0, 1})},
		"RSA e with CR":           {Kty: "RSA", N: n, E: "AQ\rAB"},
		"OKP x with LF":           {Kty: "OKP", Crv: "Ed25519", X: okp[:5] + "\n" + okp[5:]},
		"OKP x padded":            {Kty: "OKP", Crv: "Ed25519", X: okp + "="},
		"EC split shifted":        shifted,
		"EC x spare bits nonzero": {Kty: "EC", Crv: "P-256", X: x[:len(x)-1] + flipSpare(x[len(x)-1]), Y: y},
	}
	for name, h := range cases {
		_, _, err := h.publicKeyAndThumbprint()
		require.ErrorIs(t, err, ErrMalformed, name)
	}
}

// flipSpare returns the base64url digit after c with the same top 4 bits:
// for a 32-byte value the last digit carries 2 spare bits, so this changes
// a spare bit and leaves the decoded bytes alone.
func flipSpare(c byte) string {
	const alpha = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	for i := range len(alpha) {
		if alpha[i] == c {
			return string(alpha[i^1])
		}
	}
	return string(c)
}

func TestB64uCanonical(t *testing.T) {
	t.Parallel()
	b, err := b64uCanonical("AQAB")
	require.NoError(t, err)
	assert.Equal(t, []byte{1, 0, 1}, b)
	_, err = b64uCanonical("AQ\nAB")
	require.ErrorIs(t, err, errNonCanonical)
	_, err = b64uCanonical("")
	require.Error(t, err)
	_, err = b64uCanonical("AQAB=")
	require.Error(t, err)
}

// IdentityOS T3 of a131bcc, C1: an Ed25519 key that is a small-order point
// or a non-canonical encoding verifies a forged signature (R = identity,
// S = 0) and would give a thumbprint per spelling. All are refused; a real
// key passes.
func TestPublicKeyAndThumbprint_Ed25519Points(t *testing.T) {
	t.Parallel()
	le := func(hexBE string) string { // little-endian bytes of a big-endian hex integer
		v, _ := new(big.Int).SetString(hexBE, 16)
		b := v.FillBytes(make([]byte, 32))
		for i, j := 0, 31; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		return b64(b)
	}
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))
	pPlus1 := new(big.Int).Add(p, big.NewInt(1)).Text(16)
	signed := func(s string) string { // the same y with the sign bit set
		b, _ := base64.RawURLEncoding.DecodeString(s)
		b[31] |= 0x80
		return b64(b)
	}
	identity := le("1")
	bad := map[string]string{
		"identity":              identity,
		"identity y=p+1":        le(pPlus1),
		"identity x=0 sign set": signed(identity),
		"order 2 (y=p-1)":       le(new(big.Int).Sub(p, big.NewInt(1)).Text(16)),
		"order 2 x=0 sign set":  signed(le(new(big.Int).Sub(p, big.NewInt(1)).Text(16))),
		"order 4 (y=0)":         b64(make([]byte, 32)),
		"order 8":               "JuiVj8KyJ7BFw_SJ8u-Y8NXfrAXTxjM5sTgCiG1T_AU",
		"y=p (non-canonical 0)": le(p.Text(16)),
	}
	for name, x := range bad {
		_, _, err := jwkHeader{Kty: "OKP", Crv: "Ed25519", X: x}.publicKeyAndThumbprint()
		require.ErrorIs(t, err, ErrMalformed, name)
	}

	// A complete proof under the identity key, signed with R = identity and
	// S = 0, signed by nobody. crypto/ed25519 Verify accepts it; the verifier must not.
	hdr, _ := json.Marshal(map[string]any{"alg": "EdDSA", "typ": TypDPoP, "jwk": map[string]any{"kty": "OKP", "crv": "Ed25519", "x": identity}})
	pl, _ := json.Marshal(map[string]any{"jti": "forged", "htm": "GET", "htu": htu, "ath": AccessTokenHash(tok), "iat": now.Unix()})
	sig := append([]byte{1}, make([]byte, 63)...)
	forged := b64(hdr) + "." + b64(pl) + "." + b64(sig)
	v, _ := newV(t)
	_, err := v.VerifyForToken(t.Context(), forged, "GET", htu, tok)
	require.ErrorIs(t, err, ErrMalformed)
	assert.Contains(t, err.Error(), "Ed25519 key", "refused for the key, not for another reason")
}

// IdentityOS T3 of a131bcc, C3: thumbprints checked against values computed
// outside this code, and a P-521 key accepted end to end.
func TestThumbprint_ExternalVectors(t *testing.T) {
	t.Parallel()
	// RFC 8037 appendix A.3.
	_, tp, err := jwkHeader{Kty: "OKP", Crv: "Ed25519", X: "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"}.publicKeyAndThumbprint()
	require.NoError(t, err)
	assert.Equal(t, "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k", tp)
	// RFC 7515 A.3 EC key; thumbprint computed with Python hashlib over the
	// RFC 7638 member order (crv, kty, x, y).
	_, tp, err = jwkHeader{Kty: "EC", Crv: "P-256", X: "f83OJ3D2xF1Bg8vub9tLe1gHMzV76e8Tus9uPHvRVEU", Y: "x_FEzRu9m36HLN_tue659LNpXW6pCyStikYjKIWI5a0"}.publicKeyAndThumbprint()
	require.NoError(t, err)
	assert.Equal(t, "oKIywvGUpTVTyxMQ3bwIIeQUudfr_CkLMjCE19ECD-U", tp)

	k, err := ecdsa.GenerateKey(elliptic.P521(), rand.Reader)
	require.NoError(t, err)
	v, _ := newV(t)
	_, err = v.VerifyForToken(t.Context(), sign(t, jwt.SigningMethodES512, k, ecJWK(k), defaults()), "GET", htu, tok)
	require.NoError(t, err, "P-521 with 66-byte coordinates")
}
