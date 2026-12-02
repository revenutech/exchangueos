package api

import (
	"errors"
	"fmt"
	"testing"

	clsapp "github.com/revenutech/exchangeos/modules/cls_settlement/application"
	clsdomain "github.com/revenutech/exchangeos/modules/cls_settlement/domain"
	netapp "github.com/revenutech/exchangeos/modules/netreport/application"
	payapp "github.com/revenutech/exchangeos/modules/payin/application"
	paydomain "github.com/revenutech/exchangeos/modules/payin/domain"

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
		{clsapp.ErrNotFound, codes.NotFound},
		{payapp.ErrNotFound, codes.NotFound},
		{netapp.ErrNotFound, codes.NotFound},
		{clsapp.ErrInvalidInput, codes.InvalidArgument},
		{payapp.ErrInvalidInput, codes.InvalidArgument},
		{netapp.ErrInvalidInput, codes.InvalidArgument},
		{clsapp.ErrConflict, codes.AlreadyExists},
		{clsdomain.ErrInvalidTransition, codes.FailedPrecondition},
		{paydomain.ErrDeadlineMissed, codes.FailedPrecondition},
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
