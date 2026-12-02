// Package grpcerr turns application errors into gRPC statuses without
// echoing their text (MS-024r 1.9, RTSK.024.2311.01): the same defect MS-024r
// 1.3 removed from the HTTP admin API. A wrapped error can carry SQL, a table
// name or an input value; the caller gets only a fixed message, and the
// server log gets what an operator needs (never the error text either).
package grpcerr

import (
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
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

// Internal logs err's type (and, for a database error, its SQLSTATE,
// constraint and table) and returns codes.Internal with InternalMessage.
func Internal(err error) error {
	fields := []zap.Field{zap.String("error_type", fmt.Sprintf("%T", err))}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		fields = append(fields,
			zap.String("sqlstate", pgErr.Code),
			zap.String("constraint", pgErr.ConstraintName),
			zap.String("table", pgErr.TableName))
	}
	logger.Load().Warn("grpc request failed", fields...)
	return status.Error(codes.Internal, InternalMessage)
}

// Invalid is the InvalidArgument of a field that did not parse. It names the
// field only: the parser's error quotes the value it refused.
func Invalid(field string) error {
	return status.Error(codes.InvalidArgument, "invalid "+field)
}
