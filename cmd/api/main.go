// Package main — exchangeos-api: dual HTTP (:8084) + gRPC (:9084) server.
//
// Bootstraps: config → telemetry → DB pool → gRPC server → HTTP server → graceful shutdown.
// Health endpoints: /healthz (liveness) + /readyz (readiness) + gRPC HealthService.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/revenutech/revenu-common/authn"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/revenutech/exchangeos/internal/adminapi"
	"github.com/revenutech/exchangeos/internal/auth"
	"github.com/revenutech/exchangeos/internal/auth/dpop"
	"github.com/revenutech/exchangeos/internal/config"
	"github.com/revenutech/exchangeos/internal/container"
	"github.com/revenutech/exchangeos/internal/devsurface"
	"github.com/revenutech/exchangeos/internal/grpcerr"
	"github.com/revenutech/exchangeos/internal/telemetry"
)

const (
	errKey         = "error"
	serviceName    = "exchangeos-api"
	serviceVersion = "0.1.0-dev"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	logger, err := telemetry.NewLogger(cfg.Env)
	if err != nil {
		return fmt.Errorf("logger: %w", err)
	}
	defer func() { _ = logger.Sync() }()
	grpcerr.SetLogger(logger) // internal gRPC errors: logged here, never sent (MS-024r 1.9)

	logger.Info("exchangeos-api starting",
		zap.String("env", cfg.Env),
		zap.String("version", serviceVersion),
		zap.Int("http_port", cfg.HTTP.Port),
		zap.Int("grpc_port", cfg.GRPC.Port),
	)

	rootCtx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	shutdownTelemetry, err := telemetry.Init(rootCtx, telemetry.Options{
		ServiceName:    serviceName,
		ServiceVersion: serviceVersion,
		OTLPEndpoint:   cfg.OTel.Endpoint,
		Env:            cfg.Env,
	})
	if err != nil {
		return fmt.Errorf("telemetry init: %w", err)
	}
	defer func() {
		shutdownCtx, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		_ = shutdownTelemetry(shutdownCtx)
	}()

	di, err := container.New(rootCtx, cfg)
	if err != nil {
		return fmt.Errorf("container: %w", err)
	}
	defer di.Close()
	logger.Info("application container initialised",
		zap.String("repo_backend", cfg.Repos.Backend),
		zap.String("pricing", "stub (CIP/cross-rate wiring pending — see internal/container)"),
	)

	// Fail closed before opening any listener (MS-024r 1.1, CIS-APP-01): the
	// admin CRUD has no authentication, so outside dev/test the process does
	// not start at all when the flag asks for it.
	adminAPI, err := adminAPIFromEnv(os.Getenv)
	if err != nil {
		return fmt.Errorf("admin api: %w", err)
	}
	surf, err := devSurfacesFromEnv(os.Getenv)
	if err != nil {
		return err
	}
	verifier, err := verifierFor(surf, os.Getenv, slog.New(zapslog.NewHandler(logger.Core())))
	if err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if verifier == nil {
		logger.Warn("no token verifier configured: every call outside the probes is refused (fail closed); set " + auth.TrustedIssuersEnv)
	}

	grpcServer, grpcLn, err := buildGRPC(cfg, logger, di, surf.reflection, verifier)
	if err != nil {
		return fmt.Errorf("grpc: %w", err)
	}
	var replay dpop.ReplayStore
	if di.Pool != nil {
		replay = dpop.NewCRDBStore(di.Pool)
	}
	dp, err := dpopBindingFor(os.Getenv, replay, cfg.Repos.Backend)
	if err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if dp == nil {
		logger.Info("DPoP binding not configured: DPoP-bound tokens are refused; set " + auth.DPoPHTUBaseEnv)
	}
	httpServer := buildHTTP(cfg, logger, di, adminAPI, verifier, dp)

	errCh := make(chan error, 2)
	go func() {
		logger.Info("grpc server listening", zap.String("addr", grpcLn.Addr().String()))
		if err := grpcServer.Serve(grpcLn); err != nil {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
	}()
	go func() {
		logger.Info("http server listening", zap.String("addr", httpServer.Addr))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http serve: %w", err)
		}
	}()

	select {
	case <-rootCtx.Done():
		logger.Info("shutdown signal received")
	case err := <-errCh:
		logger.Error("server error", zap.Error(err))
		cancel()
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelShutdown()

	logger.Info("shutting down http")
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Warn("http shutdown error", zap.Error(err))
	}

	logger.Info("shutting down grpc")
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-shutdownCtx.Done():
		grpcServer.Stop()
	}

	logger.Info("exchangeos-api stopped")
	return nil
}

// adminAPIFromEnv decides the admin API from the RAW process environment.
// Never from cfg.Env: config.Load defaults EXCHANGEOS_ENV to "dev", and a
// default must not authorise an unauthenticated CRUD (IdentityOS review of
// b3d4bb3; same defect as identityos SEG-05). A missing env with the flag on
// is refused by adminapi.Enabled.
func adminAPIFromEnv(getenv func(string) string) (bool, error) {
	return adminapi.Enabled(getenv("EXCHANGEOS_ENV"), getenv("EXCHANGEOS_ENABLE_ADMIN_API"))
}

// ownedBy reports whether the verified caller's tenant is tenant.
func ownedBy(ctx context.Context, tenant uuid.UUID) bool {
	p, ok := auth.FromContext(ctx)
	if !ok {
		return false
	}
	have, err := uuid.Parse(p.TenantID)
	return err == nil && have == tenant
}

// devSurfaces are the development-only surfaces, decided from the RAW env
// (never cfg.Env, whose default is "dev"). Outside dev/test a flag asking for
// any of them stops the process (devsurface; MS-024r 1.1 and 1.2).
type devSurfaces struct {
	reflection bool // EXCHANGEOS_GRPC_REFLECTION (Annex X CT 2.4: off unless asked)
	authBypass bool // EXCHANGEOS_AUTH_DEV_BYPASS: any bearer is the dev tenant
}

func devSurfacesFromEnv(getenv func(string) string) (devSurfaces, error) {
	env := getenv("EXCHANGEOS_ENV")
	var d devSurfaces
	var err error
	if d.reflection, err = devsurface.Allowed(env, "EXCHANGEOS_GRPC_REFLECTION", getenv("EXCHANGEOS_GRPC_REFLECTION")); err != nil {
		return devSurfaces{}, fmt.Errorf("grpc reflection: %w", err)
	}
	if d.authBypass, err = devsurface.Allowed(env, "EXCHANGEOS_AUTH_DEV_BYPASS", getenv("EXCHANGEOS_AUTH_DEV_BYPASS")); err != nil {
		return devSurfaces{}, fmt.Errorf("auth dev bypass: %w", err)
	}
	return d, nil
}

// verifierFor returns the token verifier: the dev bypass (dev/test only), or
// the JWKS verifier of the trusted issuers in EXCHANGEOS_TRUSTED_ISSUERS
// (revenu-common authn, MS-024r 1.2). Neither → nil, which refuses every call
// outside the probes. Both → error: the bypass must never shadow a configured
// issuer list. A malformed list stops the process. The validator logs (issuer
// name and reason only) go through the module's zap core.
func verifierFor(d devSurfaces, getenv func(string) string, logger *slog.Logger) (auth.Verifier, error) {
	raw := getenv(auth.TrustedIssuersEnv)
	switch {
	case d.authBypass && raw != "":
		return nil, fmt.Errorf("EXCHANGEOS_AUTH_DEV_BYPASS and %s are both set", auth.TrustedIssuersEnv)
	case d.authBypass:
		return auth.DevVerifier{}, nil
	case raw == "":
		return nil, nil
	}
	var opts authn.MultiIssuerOptions
	if caFile := getenv(auth.JWKSCAFileEnv); caFile != "" {
		pem, err := os.ReadFile(caFile) //nolint:gosec // path from the deployment's own env
		if err != nil {
			return nil, fmt.Errorf("%s: %w", auth.JWKSCAFileEnv, err)
		}
		if opts.HTTPClient, err = auth.JWKSHTTPClient(pem); err != nil {
			return nil, err
		}
	}
	v, err := auth.NewJWKSVerifierFromEnv(raw, getenv(auth.DPoPRequiredIssuersEnv), opts, logger)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// dpopBindingFor builds the DPoP binding of the HTTP surface (MS-024r 1.8).
// Without EXCHANGEOS_DPOP_HTU_BASE it returns nil and every DPoP-bound token
// is refused. The replay store is the shared CRDB table; only the memory
// backend (one process, dev/test) falls back to a process-local store.
func dpopBindingFor(getenv func(string) string, crdb dpop.ReplayStore, backend string) (*auth.DPoPBinding, error) {
	base := getenv(auth.DPoPHTUBaseEnv)
	if base == "" {
		return nil, nil
	}
	store := crdb
	if store == nil {
		if backend != "memory" {
			return nil, fmt.Errorf("%s set without a shared replay store", auth.DPoPHTUBaseEnv)
		}
		store = dpop.NewMemoryStore()
	}
	v, err := dpop.NewVerifier(store, 0)
	if err != nil {
		return nil, err
	}
	return auth.NewDPoPBinding(v, base, getenv(auth.DPoPStripPrefixEnv))
}

// grpcPublic is the set of methods reachable without a token.
func grpcPublic(reflectionOn bool) map[string]bool {
	pub := make(map[string]bool, len(auth.PublicGRPCMethods)+len(auth.ReflectionMethods))
	for m := range auth.PublicGRPCMethods {
		pub[m] = true
	}
	if reflectionOn {
		for _, m := range auth.ReflectionMethods {
			pub[m] = true
		}
	}
	return pub
}

// unaryChain authenticates first, then checks the method's scope, then binds
// every tenant_id/actor_id in the request to the token (no tenant from the message; IdentityOS T3, point 1).
func unaryChain(v auth.Verifier, pub map[string]bool) []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{auth.UnaryInterceptor(v, pub), auth.ScopeUnaryInterceptor(auth.GRPCScopeRules, pub), auth.TenantUnaryInterceptor(pub), grpcerr.UnaryServerInterceptor()}
}

// streamChain is unaryChain for streams.
func streamChain(v auth.Verifier, pub map[string]bool) []grpc.StreamServerInterceptor {
	return []grpc.StreamServerInterceptor{auth.StreamInterceptor(v, pub), auth.ScopeStreamInterceptor(auth.GRPCScopeRules, pub), auth.TenantStreamInterceptor(pub), grpcerr.StreamServerInterceptor()}
}

func buildGRPC(cfg *config.Config, logger *zap.Logger, di *container.Container, reflectionOn bool, v auth.Verifier) (*grpc.Server, net.Listener, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPC.Port))
	if err != nil {
		return nil, nil, err
	}
	pub := grpcPublic(reflectionOn)
	srv := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.GRPC.MaxRecvBytes),
		grpc.MaxSendMsgSize(cfg.GRPC.MaxSendBytes),
		grpc.ChainUnaryInterceptor(unaryChain(v, pub)...),
		grpc.ChainStreamInterceptor(streamChain(v, pub)...),
	)
	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	if reflectionOn {
		reflection.Register(srv)
	}

	// Bounded-context service registration. Mix of unconditional + build-gated:
	//   always                         → SettlementService (grpc_register_settlement.go)
	//   default build (no tag)         → no-op for the rest (grpc_register_default.go)
	//   build with -tags grpcgen       → registers the other 7 services (grpc_register_proto.go)
	// Requires `task proto:gen` to have produced proto/gen/exchangeos/v1/*.pb.go.
	registerSettlementService(srv, di)
	registerGeneratedServices(srv, di)

	logger.Info("grpc services registered",
		zap.Bool("reflection", reflectionOn),
		zap.String("note", "use -tags grpcgen after `task proto:gen` to bind bounded-context services"),
	)
	// Tracking:
	//   MS-023b — QuoteServiceServer, RefDataServiceServer (behind -tags grpcgen)
	//   MS-023c — TradeServiceServer (behind -tags grpcgen)
	//   MS-023d — SettlementServiceServer (unconditional since MS-079 7.5)
	//   MS-023e — RiskServiceServer, PositionServiceServer (behind -tags grpcgen)
	//   MS-023f — ComplianceServiceServer, AdminServiceServer (behind -tags grpcgen)
	return srv, ln, nil
}

// newRouter is the HTTP engine with the security chain every route goes
// through: authentication (with the DPoP proof of a bound token, MS-024r
// 1.8), then the route's scope (default deny, MS-024r 1.7).
func newRouter(v auth.Verifier, dp *auth.DPoPBinding) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(auth.Gin(v, auth.PublicHTTPPaths, dp))
	r.Use(auth.GinScope(auth.HTTPScopeRules, auth.PublicHTTPPaths))
	return r
}

func buildHTTP(cfg *config.Config, logger *zap.Logger, di *container.Container, adminAPI bool, v auth.Verifier, dp *auth.DPoPBinding) *http.Server {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := newRouter(v, dp)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": serviceName, "version": serviceVersion})
	})
	r.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
	r.GET("/version", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": serviceName, "version": serviceVersion, "env": cfg.Env})
	})

	// ── /v1/refdata/currencies — smoke endpoint proving container wiring ───
	// Replaced by the gRPC-gateway-generated handler once proto/gen lands.
	r.GET("/v1/refdata/currencies", func(c *gin.Context) {
		activeOnly := c.Query("active_only") == "true"
		list, err := di.RefData.ListCurrencies(c.Request.Context(), activeOnly)
		if err != nil {
			logger.Error("list currencies", zap.String("error_type", fmt.Sprintf("%T", err)))
			c.JSON(http.StatusInternalServerError, gin.H{errKey: "internal error"})
			return
		}
		out := make([]gin.H, 0, len(list))
		for _, cur := range list {
			out = append(out, gin.H{
				"code":           cur.Code(),
				"name":           cur.Name(),
				"minor_units":    cur.MinorUnits(),
				"cls_eligible":   cur.IsCLSEligible(),
				"cfets_eligible": cur.IsCFETSEligible(),
				"active":         cur.IsActive(),
			})
		}
		c.JSON(http.StatusOK, gin.H{"currencies": out, "count": len(out)})
	})

	// ── /v1/trades/:id — smoke endpoint for trade GET ──────────────────────
	r.GET("/v1/trades/:id", func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{errKey: "invalid trade id"})
			return
		}
		t, err := di.Trade.GetTrade(c.Request.Context(), id)
		// Same 404 for "absent" and "another tenant's" (no IDOR, no oracle,
		// no driver text in the body; MS-024r 1.2).
		if err != nil || !ownedBy(c.Request.Context(), t.TenantID()) {
			c.JSON(http.StatusNotFound, gin.H{errKey: "not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"trade_id":        t.ID(),
			"tenant_id":       t.TenantID(),
			"status":          t.Status(),
			"venue":           t.Venue(),
			"type":            t.Type(),
			"bought_currency": t.BoughtCurrency(),
			"bought_amount":   t.BoughtAmount().String(),
			"sold_currency":   t.SoldCurrency(),
			"sold_amount":     t.SoldAmount().String(),
			"deal_rate":       t.DealRate().String(),
			"trade_date":      t.TradeDate(),
			"value_date":      t.ValueDate(),
			"version":         t.Version(),
		})
	})

	// ── Admin API (gated) ─────────────────────────────────────────────────
	// EXCHANGEOS_ENABLE_ADMIN_API=true exposes /v1/admin/{table} CRUD over
	// the full schema, only in dev/test (adminapi.Enabled refuses to start
	// anywhere else; MS-024r 1.1).
	adminRoutes := []string{}
	if adminAPI {
		if di.Pool == nil {
			logger.Warn("admin api requested but no postgres pool — backend is memory; admin routes NOT registered")
		} else {
			h := adminapi.NewHandler(di.Pool, logger.Named("adminapi"))
			h.Register(r)
			adminRoutes = []string{
				"/v1/admin/_schemas",
				"/v1/admin/:table",
				"/v1/admin/:table/:id",
			}
			logger.Info("admin api enabled", zap.Int("tables", len(adminapi.AllSchemas())))
		}
	}

	logger.Info("http routes registered",
		zap.Strings("routes", append([]string{
			"/healthz", "/readyz", "/version",
			"/v1/refdata/currencies", "/v1/trades/:id",
		}, adminRoutes...)),
	)

	return &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}
