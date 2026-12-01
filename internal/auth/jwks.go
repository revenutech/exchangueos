package auth

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/revenutech/revenu-common/authn"
)

// TrustedIssuersEnv holds the JSON list of trusted issuers (revenu-common
// authn.TrustedIssuer: issuer, jwks_url, audiences, azp_allowlist, ...).
const TrustedIssuersEnv = "EXCHANGEOS_TRUSTED_ISSUERS"

// keycloakDefaultClient is the audience and azp Keycloak stamps on tokens for
// its own account console. Accepting it would accept any user token of the
// realm (IdentityOS review of MS-024r 1.2), so the configuration refuses it.
const keycloakDefaultClient = "account"

// Errors of the JWKS verifier. Callers answer 401 to all of them; the reason
// never reaches the response body.
var (
	ErrTokenTenant  = errors.New("auth: token tenant_id missing or not a UUID")
	ErrTokenSubject = errors.New("auth: token without subject")
)

// JWKSVerifier verifies bearer tokens against the trusted issuers of
// revenu-common authn (signature, iss, aud, azp, exp, nbf) and maps the claims
// to a Principal. The tenant comes from the `tenant_id` claim only.
type JWKSVerifier struct {
	v authn.Validator
}

// NewJWKSVerifier wraps an authn validator.
func NewJWKSVerifier(v authn.Validator) *JWKSVerifier { return &JWKSVerifier{v: v} }

// Verify implements Verifier.
func (j *JWKSVerifier) Verify(ctx context.Context, token string) (Principal, error) {
	c, err := j.v.Validate(ctx, token)
	if err != nil {
		return Principal{}, err
	}
	if c == nil {
		return Principal{}, authn.ErrInvalidToken
	}
	tid, err := uuid.Parse(c.TenantID)
	if err != nil || tid == uuid.Nil {
		return Principal{}, ErrTokenTenant
	}
	if c.Subject == "" {
		return Principal{}, ErrTokenSubject
	}
	return Principal{TenantID: tid.String(), Subject: c.Subject, Scopes: slices.Clone(c.Scopes)}, nil
}

// ParseTrustedIssuers decodes and validates the env value. Besides the
// revenu-common rules (https or in-cluster JWKS, at least one audience,
// asymmetric algorithms only), it refuses Keycloak's default `account` client
// as audience or azp, and an issuer without azp_allowlist: in authn an empty
// list means "azp not checked", which would let any client of the realm that
// gets the audience mapper in (IdentityOS review, 2026-12-01).
func ParseTrustedIssuers(raw string) ([]authn.TrustedIssuer, error) {
	list, err := authn.ParseTrustedIssuersJSON(raw)
	if err != nil {
		return nil, err
	}
	for _, ti := range list {
		if len(ti.AuthorizedParties) == 0 {
			return nil, fmt.Errorf("%s: issuer %q has no azp_allowlist", TrustedIssuersEnv, ti.Issuer)
		}
		if slices.Contains(ti.Audiences, keycloakDefaultClient) || slices.Contains(ti.AuthorizedParties, keycloakDefaultClient) {
			return nil, fmt.Errorf("%s: issuer %q accepts the Keycloak %q client", TrustedIssuersEnv, ti.Issuer, keycloakDefaultClient)
		}
	}
	return list, nil
}

// NewJWKSVerifierFromEnv builds the verifier from the env value. Keys are
// fetched lazily, on the first token of each issuer.
func NewJWKSVerifierFromEnv(raw string, opts authn.MultiIssuerOptions, logger *slog.Logger) (*JWKSVerifier, error) {
	list, err := ParseTrustedIssuers(raw)
	if err != nil {
		return nil, err
	}
	v, err := authn.NewMultiIssuerValidator(list, opts, logger)
	if err != nil {
		return nil, err
	}
	return NewJWKSVerifier(v), nil
}

// JWKSCAFileEnv names a PEM bundle added to the system roots for the JWKS fetch: the IdentityOS STS serves its keys
// on the in-cluster port 8443 with a certificate of the platform's internal CA.
const JWKSCAFileEnv = "EXCHANGEOS_JWKS_CA_FILE"

// jwksFetchTimeout matches the authn default client.
const jwksFetchTimeout = 10 * time.Second

// JWKSHTTPClient returns the client of the JWKS fetch: TLS 1.3 minimum (platform rule) and the system roots plus
// the certificates in caPEM. A bundle without any certificate is an error, never a silent fallback to the system
// roots alone.
func JWKSHTTPClient(caPEM []byte) (*http.Client, error) {
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		roots = x509.NewCertPool()
	}
	if !roots.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("%s: no PEM certificate found", JWKSCAFileEnv)
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots}
	return &http.Client{Timeout: jwksFetchTimeout, Transport: tr}, nil
}
