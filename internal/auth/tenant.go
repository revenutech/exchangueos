package auth

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Field names the tenant binding rewrites anywhere in a request message.
const (
	tenantField = "tenant_id"
	actorField  = "actor_id"
)

// BindTenant makes every tenant_id in req the caller's (MS-024r 1.2, IdentityOS
// T3 review of d0a3e29, point 1). It walks the whole message, so the
// TenantContext of every service and nested copies such as
// PayInInstruction.tenant_id are covered. A non-empty tenant_id naming another
// tenant is refused with PermissionDenied; an empty one is filled. actor_id is
// always overwritten with the token subject (Annex X CV 2.4: no actor from the
// body). Comparison is by UUID value, so case does not matter.
func BindTenant(req any, p Principal) error {
	m, ok := req.(proto.Message)
	if !ok || m == nil {
		return nil
	}
	want, err := uuid.Parse(p.TenantID)
	if err != nil {
		return status.Error(codes.Unauthenticated, "unauthenticated")
	}
	return bind(m.ProtoReflect(), want, p.Subject)
}

func bind(m protoreflect.Message, want uuid.UUID, subject string) error {
	if !m.IsValid() {
		return nil
	}
	fields := m.Descriptor().Fields()
	for i := range fields.Len() {
		if err := bindField(m, fields.Get(i), want, subject); err != nil {
			return err
		}
	}
	return nil
}

func isScalarString(fd protoreflect.FieldDescriptor, name protoreflect.Name) bool {
	return fd.Kind() == protoreflect.StringKind && fd.Cardinality() != protoreflect.Repeated && fd.Name() == name
}

func bindField(m protoreflect.Message, fd protoreflect.FieldDescriptor, want uuid.UUID, subject string) error {
	switch {
	case isScalarString(fd, tenantField):
		if err := sameTenant(m.Get(fd).String(), want); err != nil {
			return err
		}
		m.Set(fd, protoreflect.ValueOfString(want.String()))
	case isScalarString(fd, actorField):
		m.Set(fd, protoreflect.ValueOfString(subject))
	case fd.Message() != nil && fd.IsList():
		l := m.Get(fd).List()
		for j := range l.Len() {
			if err := bind(l.Get(j).Message(), want, subject); err != nil {
				return err
			}
		}
	case fd.Message() != nil && !fd.IsMap() && m.Has(fd):
		return bind(m.Mutable(fd).Message(), want, subject)
	}
	return nil
}

// sameTenant accepts an empty value (filled by the caller) or one naming want.
func sameTenant(got string, want uuid.UUID) error {
	if got == "" {
		return nil
	}
	id, err := uuid.Parse(got)
	if err != nil {
		return status.Error(codes.InvalidArgument, "tenant_id: not a UUID")
	}
	if id != want {
		return status.Error(codes.PermissionDenied, "tenant mismatch")
	}
	return nil
}

// TenantUnaryInterceptor runs after UnaryInterceptor: every authenticated
// request is bound to the caller's tenant before the handler sees it.
func TenantUnaryInterceptor(public map[string]bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		if public[info.FullMethod] {
			return h(ctx, req)
		}
		p, ok := FromContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "unauthenticated")
		}
		if err := BindTenant(req, p); err != nil {
			return nil, err
		}
		return h(ctx, req)
	}
}

// TenantStreamInterceptor binds every message the client sends on a stream.
func TenantStreamInterceptor(public map[string]bool) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		if public[info.FullMethod] {
			return h(srv, ss)
		}
		p, ok := FromContext(ss.Context())
		if !ok {
			return status.Error(codes.Unauthenticated, "unauthenticated")
		}
		return h(srv, &bindingStream{ServerStream: ss, p: p})
	}
}

type bindingStream struct {
	grpc.ServerStream
	p Principal
}

func (s *bindingStream) RecvMsg(m any) error {
	if err := s.ServerStream.RecvMsg(m); err != nil {
		return err
	}
	return BindTenant(m, s.p)
}
