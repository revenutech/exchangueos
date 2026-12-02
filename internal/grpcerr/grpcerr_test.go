package grpcerr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// leaky carries what must never reach the caller: SQL, a table and a value.
const leaky = `SELECT doc FROM counterparties WHERE cpf = '12345678909'`

var (
	errFound   = errors.New("x-app: not found")
	errInvalid = errors.New("x-app: invalid input")
)

// Not t.Parallel: SetLogger is process-wide.
func TestMap(t *testing.T) {
	core, logs := observer.New(zap.WarnLevel)
	SetLogger(zap.New(core))
	t.Cleanup(func() { SetLogger(zap.NewNop()) })
	rules := []Rule{{Err: errFound, Code: codes.NotFound}, {Err: errInvalid, Code: codes.InvalidArgument}}

	require.NoError(t, Map(nil, rules...))

	st, _ := status.FromError(Map(fmt.Errorf("%w: %s", errFound, leaky), rules...))
	assert.Equal(t, codes.NotFound, st.Code())
	assert.Equal(t, "x-app: not found", st.Message(), "the sentinel's text only")

	st, _ = status.FromError(Map(fmt.Errorf("wrap: %w", fmt.Errorf("%w: %s", errInvalid, leaky)), rules...))
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "x-app: invalid input", st.Message())
	assert.Zero(t, logs.Len(), "a mapped error is not an incident")

	pg := &pgconn.PgError{Code: "23505", ConstraintName: "pk_x", TableName: "x", Message: leaky, Detail: leaky}
	st, _ = status.FromError(Map(fmt.Errorf("repo: %w", pg), rules...))
	assert.Equal(t, codes.Internal, st.Code())
	assert.Equal(t, InternalMessage, st.Message())
	require.Equal(t, 1, logs.Len())
	ctx := logs.All()[0].ContextMap()
	assert.Equal(t, "23505", ctx["sqlstate"])
	assert.Equal(t, "pk_x", ctx["constraint"])
	assert.Equal(t, "x", ctx["table"])
	for k, v := range ctx {
		assert.NotContains(t, fmt.Sprint(v), "12345678909", "log field %s", k)
	}

	st, _ = status.FromError(Internal(errors.New(leaky)))
	assert.Equal(t, InternalMessage, st.Message())
	assert.Equal(t, "*errors.errorString", logs.All()[1].ContextMap()["error_type"])
	assert.NotContains(t, fmt.Sprint(logs.All()[1].ContextMap()), "SELECT")

	SetLogger(nil) // ignored: never a nil logger
	assert.NotPanics(t, func() { _ = Internal(errors.New("x")) })
}

func TestInvalid(t *testing.T) {
	t.Parallel()
	st, _ := status.FromError(Invalid("trade_id"))
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "invalid trade_id", st.Message())
}

// echo finds a status built from an error's text or a formatted value.
var echo = regexp.MustCompile(`status\.(Error|Errorf)\(codes\.\w+,[^\n]*(\.Error\(\)|%[vqsdw+#])`)

// MS-024r 1.9: no gRPC API of the module builds a status from an error's text
// or interpolates a value. Runs in N1 (no build tag), so it also guards the
// servers behind -tags grpcgen.
func TestNoEchoInGRPCAPIs(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("..", "..", "modules", "*", "api", "*.go"))
	require.NoError(t, err)
	var scanned int
	for _, f := range files {
		if regexp.MustCompile(`_test\.go$`).MatchString(f) {
			continue
		}
		body, err := os.ReadFile(f) //nolint:gosec // repository file
		require.NoError(t, err)
		for _, m := range echo.FindAll(body, -1) {
			t.Errorf("%s: %s", f, m)
		}
		scanned++
	}
	assert.GreaterOrEqual(t, scanned, 8, "the scan found the API files")
	assert.True(t, echo.MatchString(`status.Error(codes.Internal, err.Error())`))
	assert.True(t, echo.MatchString(`status.Errorf(codes.InvalidArgument, "x: %v", err)`))
	assert.False(t, echo.MatchString(`status.Error(codes.NotFound, "not found")`))
}

type rootErr struct{}

func (rootErr) Error() string { return leaky }

// Not t.Parallel: SetLogger is process-wide.
func TestGuardInterceptors(t *testing.T) {
	core, logs := observer.New(zap.WarnLevel)
	SetLogger(zap.New(core))
	t.Cleanup(func() { SetLogger(zap.NewNop()) })

	ui := UnaryServerInterceptor()
	call := func(err error) error {
		_, e := ui(t.Context(), nil, &grpc.UnaryServerInfo{FullMethod: "/x.S/M"}, func(context.Context, any) (any, error) { return nil, err })
		return e
	}
	require.NoError(t, call(nil))
	st, _ := status.FromError(call(fmt.Errorf("repo: %w", rootErr{})))
	assert.Equal(t, codes.Internal, st.Code(), "a bare handler error never goes out as Unknown with its text")
	assert.Equal(t, InternalMessage, st.Message())
	ctx := logs.All()[0].ContextMap()
	assert.Equal(t, "grpcerr.rootErr", ctx["error_type"], "the innermost type, not *fmt.wrapError")
	assert.Equal(t, "/x.S/M", ctx["method"])
	assert.Equal(t, zap.ErrorLevel, logs.All()[0].Level)

	nf := status.Error(codes.NotFound, "x-app: not found")
	assert.Equal(t, nf, call(nf), "a status passes untouched")
	st, _ = status.FromError(call(fmt.Errorf("%s: %w", leaky, nf)))
	assert.Equal(t, codes.NotFound, st.Code())
	assert.Equal(t, "x-app: not found", st.Message(), "a wrapped status loses the wrapper's text")

	si := StreamServerInterceptor()
	err := si(nil, nil, &grpc.StreamServerInfo{FullMethod: "/x.S/St"}, func(any, grpc.ServerStream) error { return errors.New(leaky) })
	st, _ = status.FromError(err)
	assert.Equal(t, InternalMessage, st.Message())
	assert.Equal(t, "/x.S/St", logs.All()[1].ContextMap()["method"])
	require.NoError(t, si(nil, nil, &grpc.StreamServerInfo{}, func(any, grpc.ServerStream) error { return nil }))
}
