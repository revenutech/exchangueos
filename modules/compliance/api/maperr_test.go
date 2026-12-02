//go:build grpcgen

package api

import (
	"errors"
	"fmt"
	"testing"

	"github.com/revenutech/exchangeos/modules/compliance/application"
	"github.com/revenutech/exchangeos/modules/compliance/domain"
	"github.com/revenutech/exchangeos/pkg/bacen"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MS-024r 1.9: every mapped sentinel answers its own fixed text, even wrapped
// with SQL and a value; anything else answers "internal error".
func TestMapErr_NoEcho(t *testing.T) {
	t.Parallel()
	const leaky = "SELECT doc FROM t WHERE cpf = '12345678909'"
	// The contract of the mapper before MS-024r 1.9, pinned here: the table
	// itself is not the oracle.
	want := []struct {
		err  error
		code codes.Code
	}{
		{domain.ErrSelfApproval, codes.InvalidArgument},
		{domain.ErrDuplicateApprover, codes.InvalidArgument},
		{application.ErrNotFound, codes.NotFound},
		{application.ErrInvalidInput, codes.InvalidArgument},
		{domain.ErrInvalidInput, codes.InvalidArgument},
		{bacen.ErrUnknown, codes.InvalidArgument},
		{domain.ErrInvalidTransition, codes.FailedPrecondition},
	}
	assert.Len(t, errRules, len(want))
	for _, w := range want {
		st, _ := status.FromError(mapErr(fmt.Errorf("%w: %s", w.err, leaky)))
		assert.Equal(t, w.code, st.Code(), w.err.Error())
		assert.Equal(t, w.err.Error(), st.Message())
	}
	for _, r := range errRules {
		st, _ := status.FromError(mapErr(fmt.Errorf("%w: %s", r.Err, leaky)))
		assert.Equal(t, r.Code, st.Code(), r.Err.Error())
		assert.Equal(t, r.Err.Error(), st.Message())
	}
	st, _ := status.FromError(mapErr(errors.New(leaky)))
	assert.Equal(t, codes.Internal, st.Code())
	assert.Equal(t, "internal error", st.Message())
	assert.NoError(t, mapErr(nil))
}

// IdentityOS T3 of 8bf3d78: a composite sentinel keeps its own reason; its
// rule must come before the generic ErrInvalidInput it wraps.
func TestMapErr_CompositeBeforeGeneric(t *testing.T) {
	t.Parallel()
	st, _ := status.FromError(mapErr(domain.ErrSelfApproval))
	assert.Equal(t, "compliance: invalid input: creator cannot approve own COS case", st.Message())
	st, _ = status.FromError(mapErr(fmt.Errorf("svc: %w", domain.ErrDuplicateApprover)))
	assert.Equal(t, "compliance: invalid input: approver already recorded", st.Message())
}
