// Package grpcerr turns application errors into gRPC statuses without
// echoing their text (MS-024r 1.9, RTSK.024.2311.01): the same defect MS-024r
// 1.3 removed from the HTTP admin API. A wrapped error can carry SQL, a table
// name or an input value; the caller gets only a fixed message, and the
// server log gets what an operator needs (never the error text either).
package grpcerr

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// InternalMessage is the only text an unexpected error ever shows.
const InternalMessage = "internal error"

var logger atomic.Pointer[zap.Logger]

func init() { logger.Store(zap.NewNop()) }

// SetLogger sets the logger of the internal errors (the module's, from main).
func SetLogger(l *zap.Logger) {
	if l != nil {
		logger.Store(l)
	}
}

// Rule maps a sentinel error to a code. The response text is the sentinel's
// own (a fixed string declared in code), never the wrapped error's.
type Rule struct {
	Err  error
	Code codes.Code
}

// Map returns the status of the first rule err matches (errors.Is), or
// Internal. A nil err stays nil.
func Map(err error, rules ...Rule) error {
	if err == nil {
		return nil
	}
	for _, r := range rules {
		if errors.Is(err, r.Err) {
			return status.Error(r.Code, r.Err.Error())
		}
	}
	return Internal(err)
}

// Internal logs err's innermost type (and, for a database error, its
// SQLSTATE, constraint and table) and returns codes.Internal with
// InternalMessage.
func Internal(err error) error { return internal(err, "") }

// rootType is the type of the innermost error: %T of a wrapped error is
// *fmt.wrapError, which tells the operator nothing (IdentityOS T3 of 8bf3d78).
func rootType(err error) string {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return fmt.Sprintf("%T", err)
		}
		err = next
	}
}

func internal(err error, method string) error {
	fields := []zap.Field{zap.String("error_type", rootType(err))}
	if method != "" {
		fields = append(fields, zap.String("method", method))
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		fields = append(fields,
			zap.String("sqlstate", pgErr.Code),
			zap.String("constraint", pgErr.ConstraintName),
			zap.String("table", pgErr.TableName))
	}
	logger.Load().Error("grpc request failed", fields...)
	return status.Error(codes.Internal, InternalMessage)
}

// guard turns an error that is not a gRPC status into Internal: grpc-go
// would otherwise send it as Unknown with err.Error() as the message, so a
// handler's bare `return nil, err` would leak the error text again.
func guard(err error, method string) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(interface{ GRPCStatus() *status.Status }); ok {
		return err // a status itself passes untouched
	}
	// A status wrapped by fmt.Errorf: status.FromError would accept it and the
	// server would send the whole err.Error(), prefix included. Keep the inner
	// status's code and message only (IdentityOS T3 of 0f5e063).
	var gs interface{ GRPCStatus() *status.Status }
	if errors.As(err, &gs) {
		inner := gs.GRPCStatus()
		return status.Error(inner.Code(), inner.Message())
	}
	return internal(err, method)
}

// UnaryServerInterceptor is the last link of the server chain: whatever a
// handler returns, the caller never gets a raw error's text (defense in
// depth, IdentityOS T3 review of 8bf3d78).
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		resp, err := h(ctx, req)
		return resp, guard(err, info.FullMethod)
	}
}

// StreamServerInterceptor is UnaryServerInterceptor for streams.
func StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		return guard(h(srv, ss), info.FullMethod)
	}
}

// Invalid is the InvalidArgument of a field that did not parse. It names the
// field only: the parser's error quotes the value it refused.
func Invalid(field string) error {
	return status.Error(codes.InvalidArgument, "invalid "+field)
}
