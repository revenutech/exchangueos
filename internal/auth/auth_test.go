package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func init() { gin.SetMode(gin.TestMode) }

const (
	tradePath = "/v1/trades/x"
	goodToken = "good"
	tenantA   = "11111111-1111-4111-8111-111111111111"
	tenantB   = "22222222-2222-4222-8222-222222222222"
)

// fakeVerifier accepts goodToken as tenantA; noTenant yields an empty tenant.
type fakeVerifier struct{}

func (fakeVerifier) Verify(_ context.Context, tok string) (Principal, error) {
	switch tok {
	case goodToken:
		return Principal{TenantID: tenantA, Subject: "s"}, nil
	case "noTenant":
		return Principal{Subject: "s"}, nil
	}
	return Principal{}, errors.New("bad token")
}

func httpCall(t *testing.T, v Verifier, path, authz string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	r := gin.New()
	r.Use(Gin(v, PublicHTTPPaths, nil))
	var seen string
	handler := func(c *gin.Context) {
		p, _ := FromContext(c.Request.Context())
		seen = p.TenantID
		c.Status(http.StatusOK)
	}
	r.GET("/healthz", handler)
	r.GET(tradePath, handler)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	req.Header.Set("X-Tenant-Id", tenantB)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w, seen
}

// MS-024r 1.2 (RTSK.024.2302.01): 401 without a valid token outside the probes;
// the tenant comes from the token and X-Tenant-Id is ignored.
func TestGin_FailsClosed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		v          Verifier
		path       string
		authz      string
		wantStatus int
		wantTenant string
	}{
		{"probe open without token", nil, "/healthz", "", http.StatusOK, ""},
		{"no verifier refuses", nil, tradePath, "Bearer " + goodToken, http.StatusUnauthorized, ""},
		{"no token", fakeVerifier{}, tradePath, "", http.StatusUnauthorized, ""},
		{"wrong scheme", fakeVerifier{}, tradePath, "Basic " + goodToken, http.StatusUnauthorized, ""},
		{"empty bearer", fakeVerifier{}, tradePath, "Bearer  ", http.StatusUnauthorized, ""},
		{"bad token", fakeVerifier{}, tradePath, "Bearer nope", http.StatusUnauthorized, ""},
		{"token without tenant", fakeVerifier{}, tradePath, "Bearer noTenant", http.StatusUnauthorized, ""},
		{"good token, header ignored", fakeVerifier{}, tradePath, "bearer " + goodToken, http.StatusOK, tenantA},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w, seen := httpCall(t, tc.v, tc.path, tc.authz)
			require.Equal(t, tc.wantStatus, w.Code)
			assert.Equal(t, tc.wantTenant, seen)
			if w.Code == http.StatusUnauthorized {
				assert.JSONEq(t, `{"error":"unauthenticated"}`, w.Body.String(), "no reason leaked")
			}
		})
	}
}

const healthCheck = "/grpc.health.v1.Health/Check"

func unary(t *testing.T, v Verifier, method, authz string) (string, error) {
	t.Helper()
	ctx := t.Context()
	if authz != "" {
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("authorization", authz, "x-tenant-id", tenantB))
	}
	var seen string
	_, err := UnaryInterceptor(v, PublicGRPCMethods)(ctx, nil, &grpc.UnaryServerInfo{FullMethod: method},
		func(ctx context.Context, _ any) (any, error) {
			p, _ := FromContext(ctx)
			seen = p.TenantID
			return nil, nil
		})
	return seen, err
}

// MS-024r 1.2: a gRPC call without a valid token is refused before the
// handler with Unauthenticated; the health check stays open.
func TestUnaryInterceptor_FailsClosed(t *testing.T) {
	t.Parallel()
	const method = "/exchangeos.v1.SettlementService/Get"

	_, err := unary(t, nil, healthCheck, "")
	require.NoError(t, err, "health stays open")

	for _, tc := range []struct {
		name  string
		v     Verifier
		authz string
	}{
		{"no verifier", nil, "Bearer " + goodToken},
		{"no token", fakeVerifier{}, ""},
		{"bad token", fakeVerifier{}, "Bearer nope"},
	} {
		seen, err := unary(t, tc.v, method, tc.authz)
		assert.Equal(t, codes.Unauthenticated, status.Code(err), tc.name)
		assert.Empty(t, seen, tc.name+": handler must not run")
	}

	seen, err := unary(t, fakeVerifier{}, method, "Bearer "+goodToken)
	require.NoError(t, err)
	assert.Equal(t, tenantA, seen, "tenant from the token, not x-tenant-id")
}

type fakeStream struct {
	grpc.ServerStream
	ctx context.Context //nolint:containedctx // test double
}

func (s fakeStream) Context() context.Context { return s.ctx }

func TestStreamInterceptor_FailsClosed(t *testing.T) {
	t.Parallel()
	ran := false
	h := func(any, grpc.ServerStream) error { ran = true; return nil }
	si := StreamInterceptor(fakeVerifier{}, PublicGRPCMethods)

	err := si(nil, fakeStream{ctx: t.Context()}, &grpc.StreamServerInfo{FullMethod: "/x.Y/Z"}, h)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
	assert.False(t, ran)

	err = si(nil, fakeStream{ctx: t.Context()}, &grpc.StreamServerInfo{FullMethod: "/grpc.health.v1.Health/Watch"}, h)
	require.NoError(t, err)
	assert.True(t, ran)

	var seen string
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer "+goodToken))
	err = si(nil, fakeStream{ctx: ctx}, &grpc.StreamServerInfo{FullMethod: "/x.Y/Z"}, func(_ any, ss grpc.ServerStream) error {
		p, _ := FromContext(ss.Context())
		seen = p.TenantID
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, tenantA, seen)
}

func TestReflectionNotPublicByDefault(t *testing.T) {
	t.Parallel()
	for _, m := range ReflectionMethods {
		assert.False(t, PublicGRPCMethods[m], m)
	}
}
