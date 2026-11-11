package server

import (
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

func (s *Server) Run(addr string) error {
	return s.Engine.Run(addr)
}

func errRouteNotFound() *apperr.Error {
	return apperr.NotFound("route_not_found", "route not found")
}
