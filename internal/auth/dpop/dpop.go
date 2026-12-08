// Package dpop verifies DPoP proofs (RFC 9449) for tokens bound to a key by
// `cnf.jkt` (RFC 7800), and computes the RFC 7638 key thumbprint the binding
// is checked against (MS-024r 1.8, RTSK.024.2310.01).
//
// Adapted from identityos-revenu pkg/dpop (origin/develop 5f30aa3), the
// platform's reference verifier, with two changes: the replay store takes a
// context and returns an error, so a store that cannot answer refuses the
// proof (fail closed) instead of letting it through; and the replay key is
// the key thumbprint plus the jti, so one client cannot burn another's jti.
// A common verifier in revenu-common is to be proposed; until then this copy
// must follow the reference.
//
// The proof is a compact JWT whose public key travels in the `jwk` header. The
// JWK is parsed by hand (EC P-256/384/521, RSA, OKP Ed25519) and the signature
// is checked with the standard library through golang-jwt/v5.
package dpop

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TypDPoP is the mandatory `typ` of the proof header (RFC 9449 §4.2).
const TypDPoP = "dpop+jwt"

// Errors of a refused proof. The HTTP layer answers all of them the same way
// (401, no detail), so they exist for logs and tests.
var (
	ErrMalformed   = errors.New("dpop: malformed proof")
	ErrReplay      = errors.New("dpop: jti already used")
	ErrStale       = errors.New("dpop: proof outside the time window")
	ErrHTMMismatch = errors.New("dpop: htm does not match the request method")
	ErrHTUMismatch = errors.New("dpop: htu does not match the request URI")
	ErrATHMismatch = errors.New("dpop: ath does not match the access token")
	ErrUnsupported = errors.New("dpop: unsupported key type")
	ErrReplayStore = errors.New("dpop: replay store unavailable")
)

// ReplayStore records consumed proofs. Consume stores key until ttl elapses
// and reports whether it was NOT there before (true = first use). It must be
// atomic across every instance of the service.
type ReplayStore interface {
	Consume(ctx context.Context, key string, ttl time.Duration) (bool, error)
}

// Proof is a verified DPoP proof.
type Proof struct {
	JKT string    // RFC 7638 thumbprint of the proof's public key
	JTI string    // unique id of the proof
	HTM string    // proven HTTP method
	HTU string    // proven URI, without query and fragment
	IAT time.Time // issue time of the proof
}

// ValidAlgs is the closed list of proof algorithms: no `none`, no HS*.
var ValidAlgs = []string{"ES256", "ES384", "ES512", "RS256", "PS256", "EdDSA"}

// Verifier checks DPoP proofs. Build once and share.
type Verifier struct {
	// MaxAge is the oldest proof accepted; Leeway tolerates a client clock ahead.
	MaxAge time.Duration
	Leeway time.Duration
	store  ReplayStore
	now    func() time.Time
}

// NewVerifier builds a verifier over store. maxAge <= 0 means 60s.
func NewVerifier(store ReplayStore, maxAge time.Duration) (*Verifier, error) {
	if store == nil {
		return nil, errors.New("dpop: replay store required")
	}
	if maxAge <= 0 {
		maxAge = 60 * time.Second
	}
	return &Verifier{MaxAge: maxAge, Leeway: 5 * time.Second, store: store, now: time.Now}, nil
}

// privateJWKMembers are the private-key members of RFC 7518 §6.2.2, §6.3.2
// and §6.4 and RFC 8037 §2. RFC 9449 §4.3 (check 7): the jwk header MUST NOT
// carry a private key. Compared case-insensitively, as encoding/json matches
// member names.
var privateJWKMembers = map[string]bool{"d": true, "p": true, "q": true, "dp": true, "dq": true, "qi": true, "oth": true, "k": true}

type jwkHeader struct {
	Kty string `json:"kty"`
	Crv string `json:"crv,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
}

// VerifyForToken checks a proof that accompanies accessToken on (method,
// rawURL): signature by the key in its header, typ, iat window, htm, htu, ath
// = base64url(sha256(accessToken)) (RFC 9449 §4.3), and finally the replay
// store. The jti is consumed last, so a proof refused for another reason does
// not burn it.
func (v *Verifier) VerifyForToken(ctx context.Context, proofJWT, method, rawURL, accessToken string) (*Proof, error) {
	if strings.TrimSpace(proofJWT) == "" || accessToken == "" {
		return nil, fmt.Errorf("%w: empty proof or token", ErrMalformed)
	}
	var jkt string
	claims := jwt.MapClaims{}
	tok, err := jwt.ParseWithClaims(proofJWT, claims, func(t *jwt.Token) (any, error) {
		if typ, _ := t.Header["typ"].(string); typ != TypDPoP {
			return nil, fmt.Errorf("%w: typ %q", ErrMalformed, typ)
		}
		raw, ok := t.Header["jwk"]
		if !ok {
			return nil, fmt.Errorf("%w: no jwk header", ErrMalformed)
		}
		m, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: jwk is not an object", ErrMalformed)
		}
		for k := range m {
			if privateJWKMembers[strings.ToLower(k)] {
				return nil, fmt.Errorf("%w: jwk carries private member %q", ErrMalformed, k)
			}
		}
		b, _ := json.Marshal(m)
		var h jwkHeader
		if err := json.Unmarshal(b, &h); err != nil {
			return nil, fmt.Errorf("%w: jwk: %v", ErrMalformed, err)
		}
		pub, tp, err := h.publicKeyAndThumbprint()
		if err != nil {
			return nil, err
		}
		jkt = tp
		return pub, nil
	}, jwt.WithValidMethods(ValidAlgs))
	if err != nil {
		if errors.Is(err, ErrMalformed) || errors.Is(err, ErrUnsupported) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: signature or parse: %v", ErrMalformed, err)
	}
	if !tok.Valid {
		return nil, fmt.Errorf("%w: invalid", ErrMalformed)
	}

	jti, _ := claims["jti"].(string)
	htm, _ := claims["htm"].(string)
	htu, _ := claims["htu"].(string)
	if jti == "" || htm == "" || htu == "" {
		return nil, fmt.Errorf("%w: jti, htm and htu are required", ErrMalformed)
	}
	iatF, ok := claims["iat"].(float64)
	if !ok {
		return nil, fmt.Errorf("%w: no iat", ErrMalformed)
	}
	iat := time.Unix(int64(iatF), 0)
	now := v.now()
	if iat.After(now.Add(v.Leeway)) || iat.Before(now.Add(-v.MaxAge)) {
		return nil, ErrStale
	}
	if !strings.EqualFold(htm, method) {
		return nil, ErrHTMMismatch
	}
	if stripURI(htu) != stripURI(rawURL) {
		return nil, ErrHTUMismatch
	}
	if ath, _ := claims["ath"].(string); ath == "" || ath != AccessTokenHash(accessToken) {
		return nil, ErrATHMismatch
	}

	fresh, err := v.store.Consume(ctx, jkt+"|"+jti, v.MaxAge+v.Leeway)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrReplayStore, err)
	}
	if !fresh {
		return nil, ErrReplay
	}
	return &Proof{JKT: jkt, JTI: jti, HTM: htm, HTU: stripURI(htu), IAT: iat}, nil
}

// publicKeyAndThumbprint builds the public key and its RFC 7638 thumbprint.
func (j jwkHeader) publicKeyAndThumbprint() (crypto.PublicKey, string, error) {
	switch j.Kty {
	case "EC":
		if j.Crv != "P-256" && j.Crv != "P-384" && j.Crv != "P-521" {
			return nil, "", fmt.Errorf("%w: EC curve %q", ErrUnsupported, j.Crv)
		}
		curve := ecCurve(j.Crv)
		size := (curve.Params().BitSize + 7) / 8
		x, err1 := b64uCanonical(j.X)
		y, err2 := b64uCanonical(j.Y)
		// RFC 7518 §6.2.1.2/3: each coordinate is the full-length octet string of the curve, leading zeros kept.
		if err1 != nil || err2 != nil || len(x) != size || len(y) != size {
			return nil, "", fmt.Errorf("%w: EC coordinates", ErrMalformed)
		}
		raw := make([]byte, 0, 1+2*size)
		raw = append(append(append(raw, 4), x...), y...)
		pub, err := ecdsa.ParseUncompressedPublicKey(curve, raw) // refuses a point off the curve
		if err != nil {
			return nil, "", fmt.Errorf("%w: EC point off the curve", ErrMalformed)
		}
		// RFC 7638: required members in lexical order: crv, kty, x, y.
		return pub, thumbprint(fmt.Sprintf(`{"crv":%q,"kty":"EC","x":%q,"y":%q}`, j.Crv, b64u(x), b64u(y))), nil
	case "RSA":
		nb, err1 := b64uCanonical(j.N)
		eb, err2 := b64uCanonical(j.E)
		// RFC 7518 §2 Base64urlUInt and §6.3.1: the minimal octets, so no leading zero byte.
		if err1 != nil || err2 != nil || nb[0] == 0 || eb[0] == 0 {
			return nil, "", fmt.Errorf("%w: RSA parameters", ErrMalformed)
		}
		n, e := new(big.Int).SetBytes(nb), new(big.Int).SetBytes(eb)
		if !e.IsInt64() || e.Int64() < 3 || e.Int64() > 1<<31-1 || n.BitLen() < 2048 {
			return nil, "", fmt.Errorf("%w: RSA parameters", ErrMalformed)
		}
		// RFC 7638: e, kty, n.
		return &rsa.PublicKey{N: n, E: int(e.Int64())}, thumbprint(fmt.Sprintf(`{"e":%q,"kty":"RSA","n":%q}`, b64u(eb), b64u(nb))), nil
	case "OKP":
		if j.Crv != "Ed25519" {
			return nil, "", fmt.Errorf("%w: OKP curve %q", ErrUnsupported, j.Crv)
		}
		x, err := b64uCanonical(j.X)
		if err != nil || len(x) != ed25519.PublicKeySize || !ed25519PointOK(x) {
			return nil, "", fmt.Errorf("%w: Ed25519 key", ErrMalformed)
		}
		// RFC 7638 + RFC 8037 §2: crv, kty, x.
		return ed25519.PublicKey(x), thumbprint(fmt.Sprintf(`{"crv":"Ed25519","kty":"OKP","x":%q}`, b64u(x))), nil
	default:
		return nil, "", fmt.Errorf("%w: kty %q", ErrUnsupported, j.Kty)
	}
}

// ed25519P is the field prime 2^255 - 19.
var ed25519P = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

// ed25519SmallOrder are the canonical encodings of the eight points of small
// order (the identity, order 2, two of order 4, four of order 8). With one of
// them as public key, R = identity and S = 0 verify for any message, so a
// proof needs no private key and cnf.jkt binds nothing (IdentityOS T3 of
// a131bcc).
var ed25519SmallOrder = map[string]bool{
	"0100000000000000000000000000000000000000000000000000000000000000": true,
	"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f": true,
	"0000000000000000000000000000000000000000000000000000000000000000": true,
	"0000000000000000000000000000000000000000000000000000000000000080": true,
	"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05": true,
	"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc85": true,
	"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a": true,
	"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac03fa": true,
}

// ed25519PointOK refuses an Ed25519 public key that is not the one canonical
// encoding of a point of large order (RFC 8032 §5.1.3): y (bit 255 cleared)
// must be below p; x = 0 (y = 1 or y = p-1) must not carry the sign bit; and
// none of the small-order points. ed25519.Verify alone accepts all of them.
func ed25519PointOK(x []byte) bool {
	if ed25519SmallOrder[hex.EncodeToString(x)] {
		return false
	}
	le := make([]byte, len(x))
	for i, c := range x {
		le[len(x)-1-i] = c
	}
	sign := le[0]&0x80 != 0
	le[0] &= 0x7f
	y := new(big.Int).SetBytes(le)
	if y.Cmp(ed25519P) >= 0 {
		return false
	}
	pm1 := new(big.Int).Sub(ed25519P, big.NewInt(1))
	if sign && (y.Cmp(big.NewInt(1)) == 0 || y.Cmp(pm1) == 0) {
		return false
	}
	return true
}

func ecCurve(crv string) elliptic.Curve {
	switch crv {
	case "P-384":
		return elliptic.P384()
	case "P-521":
		return elliptic.P521()
	default:
		return elliptic.P256()
	}
}

// b64u is the canonical spelling of b: the thumbprint is built from it, not
// from the member as received (equal after b64uCanonical; kept as defense).
func b64u(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func thumbprint(canonicalJSON string) string {
	sum := sha256.Sum256([]byte(canonicalJSON))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// AccessTokenHash is the RFC 9449 §4.3 `ath`: base64url(sha256(access token)).
func AccessTokenHash(accessToken string) string {
	sum := sha256.Sum256([]byte(accessToken))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// errNonCanonical marks a JWK member that decodes but is not the one
// canonical spelling of its bytes.
var errNonCanonical = errors.New("non-canonical base64url")

// b64uCanonical decodes an unpadded base64url JWK member (RFC 7515 §2, RFC
// 4648 §5; for RSA integers also RFC 7518 §2 Base64urlUInt) and
// refuses every other spelling of the same bytes (MS-024r 1.10). The
// thumbprint is computed over the member as received, so two spellings of
// one key would give two thumbprints. The decoder alone is not enough (it
// skips \r and \n even in strict mode), so the rule is the re-encoding: the
// member must equal the encoding of its own bytes, which also refuses
// padding and non-zero spare bits.
func b64uCanonical(s string) ([]byte, error) {
	if s == "" {
		return nil, errors.New("empty")
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	if base64.RawURLEncoding.EncodeToString(b) != s {
		return nil, errNonCanonical
	}
	return b, nil
}

// stripURI drops query and fragment and lower-cases scheme and host (RFC 9449
// §4.3: htu is scheme, authority and path).
func stripURI(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "\x00invalid:" + raw // never equal to a parsed URI
	}
	u.RawQuery, u.Fragment, u.RawFragment = "", "", ""
	u.ForceQuery = false
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	return u.String()
}
