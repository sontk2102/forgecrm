package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/activities"
	"forgecrm/internal/modules/identity"
	"forgecrm/internal/modules/insights"
	"forgecrm/internal/modules/support"
	"forgecrm/internal/modules/tenant"
	"forgecrm/internal/platform/config"
	"forgecrm/internal/platform/httpserver"
	"forgecrm/internal/platform/security"
)

// NewAPIHandler builds the full HTTP handler with middleware chain. When
// STATIC_DIR is set the built frontend is served from the same origin.
func NewAPIHandler(cfg config.Config, pool *pgxpool.Pool, modules *Modules, log *slog.Logger) (http.Handler, error) {
	mux := http.NewServeMux()
	tokens := security.NewTokenService(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL, modules.Clock)

	identity.Register(mux, pool, tokens, log)
	modules.Contacts.Register(mux, log, modules.Metrics)
	modules.Sales.Register(mux, log)
	activities.Register(mux, pool, log)
	support.Register(mux, pool, modules.Clock, log)
	modules.Automation.Register(mux, log)
	modules.Imports.Register(mux, log)
	insights.Register(mux, pool, log)
	tenant.Register(mux, pool, log)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteData(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			httpserver.WriteData(w, http.StatusServiceUnavailable,
				map[string]string{"status": "database_unavailable"})
			return
		}
		httpserver.WriteData(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	if cfg.StaticDir != "" {
		static, err := httpserver.NewStaticHandler(cfg.StaticDir)
		if err != nil {
			return nil, err
		}
		mux.Handle("GET /", static)
		log.Info("serving frontend", "static_dir", cfg.StaticDir)
	}

	publicPaths := map[string]bool{"/api/v1/auth/login": true}
	return httpserver.Chain(mux,
		httpserver.RequestIDMiddleware,
		httpserver.RecoverMiddleware(log),
		httpserver.CORSMiddleware,
		httpserver.LoggingMiddleware(log),
		httpserver.AuthMiddleware(tokens, log, publicPaths),
	), nil
}
