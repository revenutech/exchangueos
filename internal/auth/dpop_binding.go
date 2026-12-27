package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/revenutech/exchangeos/internal/auth/dpop"
)

// Env of the DPoP binding (MS-024r 1.8). The proof's htu is the PUBLIC URI the
// client called at the edge, not the one the module sees: the module derives
// it as HTU base + the request path minus the strip prefix. Without the base
// no bound token is accepted.
const (
	DPoPHTUBaseEnv     = "EXCHANGEOS_DPOP_HTU_BASE"
	DPoPStripPrefixEnv = "EXCHANGEOS_DPOP_STRIP_PREFIX"
)

// ErrDPoP is the refusal of a bound token whose proof is absent or invalid.
var ErrDPoP = errors.New("auth: DPoP proof missing or invalid")

// DPoPChallenge is the WWW-Authenticate value of a 401 for a DPoP failure:
// the one accepted algorithm (MS-024r 1.12, Allenty 8018) and nothing about why.
var DPoPChallenge = `DPoP algs="` + dpop.Alg + `"`

// DPoPBinding checks that the caller of a DPoP-bound token holds its key.
type DPoPBinding struct {
	verifier    *dpop.Verifier
	htuBase     string
	stripPrefix string
}

// NewDPoPBinding builds the binding. htuBase must be an absolute https URL
// without query or fragment; stripPrefix, when set, must start with "/".
func NewDPoPBinding(v *dpop.Verifier, htuBase, stripPrefix string) (*DPoPBinding, error) {
	if v == nil {
		return nil, errors.New("auth: DPoP verifier required")
	}
	u, err := url.Parse(htuBase)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return nil, fmt.Errorf("%s: an absolute https URL without query, fragment or user is required", DPoPHTUBaseEnv)
	}
	if stripPrefix != "" && !strings.HasPrefix(stripPrefix, "/") {
		return nil, fmt.Errorf("%s: must start with /", DPoPStripPrefixEnv)
	}
	return &DPoPBinding{verifier: v, htuBase: strings.TrimSuffix(htuBase, "/"), stripPrefix: strings.TrimSuffix(stripPrefix, "/")}, nil
}

// htu is the public URI of a request path, and false for a path outside the prefix.
func (b *DPoPBinding) htu(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, b.stripPrefix)
	if !ok || (rest != "" && !strings.HasPrefix(rest, "/")) {
		return "", false
	}
	return b.htuBase + rest, true
}

// Check verifies the request's single DPoP header against p's cnf.jkt.
func (b *DPoPBinding) Check(ctx context.Context, r *http.Request, p Principal, token string) error {
	proofs := r.Header.Values("DPoP")
	if len(proofs) != 1 { // RFC 9449 §4.3: exactly one
		return ErrDPoP
	}
	// The escaped path, as the client sent it: RFC 9449 §4.3 compares the htu
	// with the request URI, and a decoded %2F would not be the URI signed.
	htu, ok := b.htu(r.URL.EscapedPath())
	if !ok {
		return ErrDPoP
	}
	proof, err := b.verifier.VerifyForToken(dpop.WithTenant(ctx, p.TenantID), proofs[0], r.Method, htu, token)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDPoP, err)
	}
	if subtle.ConstantTimeCompare([]byte(proof.JKT), []byte(p.JKT)) != 1 {
		return ErrDPoP
	}
	return nil
}
