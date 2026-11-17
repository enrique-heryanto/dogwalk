package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
)

type Server struct {
	Engine *gin.Engine
	V1     *gin.RouterGroup
}

// New builds the engine. corsOrigins are the cross-origin frontends allowed
// to call the API; same-origin setups (the gateway, the Vite proxy) need none.
func New(corsOrigins []string) *Server {
	engine := gin.Default()
	// Before any group or route: Gin copies the global chain when they're made.
	engine.Use(middleware.CORS(corsOrigins))
	// Gin's default is a plain-text "404 page not found"; answer with the
	// usual error envelope instead. HandleMethodNotAllowed is off, so a known
	// path with the wrong method lands here too.
	engine.NoRoute(func(c *gin.Context) {
		httpx.Error(c, errRouteNotFound())
	})

	v1 := engine.Group("/api/v1")
	return &Server{Engine: engine, V1: v1}
}

const (
	// readHeaderTimeout stops a client that sends headers slowly from holding
	// a connection forever (Slowloris).
	readHeaderTimeout = 10 * time.Second
	// shutdownTimeout is how long in-flight requests get to finish after ctx
	// is cancelled. Keep it under the orchestrator's kill grace period.
	shutdownTimeout = 15 * time.Second
)

// Run serves until ctx is cancelled, then stops accepting connections and
// waits up to shutdownTimeout for in-flight requests before closing the rest.
func (s *Server) Run(ctx context.Context, addr string) error {
	// No WriteTimeout: it would cut the long-lived SSE stream.
	srv := &http.Server{Addr: addr, Handler: s.Engine, ReadHeaderTimeout: readHeaderTimeout}

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Printf("listening on %s", addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	// shortcut: open SSE streams never go idle, so any connected client makes
	// shutdown wait the full timeout before Close drops them. Signal the
	// realtime handler on shutdown if deploys need to be faster.
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v; closing remaining connections", err)
		return srv.Close()
	}
	return nil
}

func errRouteNotFound() *apperr.Error {
	return apperr.NotFound("route_not_found", "route not found")
}
