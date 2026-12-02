//go:build grpcgen

package api

import (
	"context"

	"github.com/revenutech/exchangeos/internal/grpcerr"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/revenutech/exchangeos/modules/quote/application"
	"github.com/revenutech/exchangeos/modules/quote/domain"
	pb "github.com/revenutech/exchangeos/proto/gen/exchangeos/v1"
)

// GRPCServer adapts pb.QuoteServiceServer to the application service.
type GRPCServer struct {
	svc *application.Service
}

func NewGRPCServer(svc *application.Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

// GetQuote — pb.QuoteServiceServer
func (s *GRPCServer) GetQuote(ctx context.Context, req *pb.GetQuoteRequest) (*pb.GetQuoteResponse, error) {
	tid, err := parseTenant(req.GetTenant())
	if err != nil {
		return nil, err
	}
	if req.GetNotional() == nil {
		return nil, status.Error(codes.InvalidArgument, "notional required")
	}
	notional, err := decimal.NewFromString(req.GetNotional().GetAmount())
	if err != nil {
		return nil, grpcerr.Invalid("notional.amount")
	}

	// Counterparties, side and venue are required — the domain rejects a quote
	// without them, because a quote that does not say who is dealing, in which
	// direction and where cannot be turned into a trade.
	side, err := domain.ParseSide(req.GetSide())
	if err != nil {
		return nil, mapErr(err)
	}

	q, err := s.svc.GetQuote(ctx, application.GetQuoteRequest{
		TenantID:     tid,
		RequesterBIC: req.GetRequesterBic(),
		ProviderBIC:  req.GetProviderBic(),
		Side:         side,
		BaseCCY:      req.GetBaseCcy(),
		QuoteCCY:     req.GetQuoteCcy(),
		Notional:     notional,
		NotionalCCY:  req.GetNotional().GetCurrency(),
		Venue:        req.GetVenue(),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetQuoteResponse{Quote: toPBQuote(q)}, nil
}

// AcceptQuote — pb.QuoteServiceServer
//
// Trade creation is driven downstream by the quote.accepted.v1 handler, which
// books from the aggregate's own counterparties, side and venue.
func (s *GRPCServer) AcceptQuote(ctx context.Context, req *pb.AcceptQuoteRequest) (*pb.AcceptQuoteResponse, error) {
	tid, err := parseTenant(req.GetTenant())
	if err != nil {
		return nil, err
	}
	qid, err := uuid.Parse(req.GetQuoteId())
	if err != nil {
		return nil, grpcerr.Invalid("quote_id")
	}
	q, err := s.svc.AcceptQuote(ctx, application.AcceptQuoteRequest{
		QuoteID:  qid,
		TenantID: tid,
		Actor:    req.GetTenant().GetActorId(),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	// trade_id is left empty: accepting a quote does not book a trade.
	//
	// This used to return q.ID() — the QUOTE id — in the trade_id field, so every
	// caller received an identifier that looks like a trade reference and
	// resolves to nothing. Auto-booking is disabled upstream because the Quote
	// aggregate carries no counterparties (see internal/container), and until it
	// does, the honest answer is "no trade".
	_ = q
	return &pb.AcceptQuoteResponse{}, nil
}

// StreamQuotes — pb.QuoteServiceServer streaming RPC (TODO).
func (s *GRPCServer) StreamQuotes(_ *pb.StreamQuotesRequest, _ pb.QuoteService_StreamQuotesServer) error {
	return status.Error(codes.Unimplemented, "streaming quotes not yet implemented")
}

func parseTenant(t *pb.TenantContext) (uuid.UUID, error) {
	if t == nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "tenant context required")
	}
	tid, err := uuid.Parse(t.GetTenantId())
	if err != nil {
		return uuid.Nil, grpcerr.Invalid("tenant_id")
	}
	return tid, nil
}

func toPBQuote(q *domain.Quote) *pb.Quote {
	return &pb.Quote{
		QuoteId:   q.ID().String(),
		TenantId:  q.TenantID().String(),
		BaseCcy:   q.BaseCCY(),
		QuoteCcy:  q.QuoteCCY(),
		Notional:  &pb.Money{Amount: q.Notional().String(), Currency: q.NotionalCCY()},
		Bid:       &pb.FxRate{Rate: q.Bid().String(), BaseCcy: q.BaseCCY(), QuoteCcy: q.QuoteCCY()},
		Ask:       &pb.FxRate{Rate: q.Ask().String(), BaseCcy: q.BaseCCY(), QuoteCcy: q.QuoteCCY()},
		ValidFrom: timestamppb.New(q.ValidFrom()),
		ValidTo:   timestamppb.New(q.ValidTo()),
	}
}

// errRules map the application and domain sentinels to gRPC codes; the response
// carries the sentinel's fixed text, never the wrapped error (MS-024r 1.9).
var errRules = []grpcerr.Rule{
	{Err: application.ErrNotFound, Code: codes.NotFound},
	{Err: application.ErrInvalidInput, Code: codes.InvalidArgument},
	{Err: domain.ErrQuoteExpired, Code: codes.FailedPrecondition},
	{Err: domain.ErrInvalidTransition, Code: codes.FailedPrecondition},
}

func mapErr(err error) error { return grpcerr.Map(err, errRules...) }
