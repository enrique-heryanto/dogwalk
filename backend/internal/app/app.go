package app

import (
	"github.com/jmoiron/sqlx"

	"dogwalk/internal/auth"
	"dogwalk/internal/config"
	"dogwalk/internal/server"
)

func Wire(cfg config.Config, db *sqlx.DB, srv *server.Server) {
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, cfg.JWTSecret, cfg.JWTTTL)
	authHandler := auth.NewHandler(authService, cfg.JWTTTL)
	authHandler.RegisterRoutes(srv.V1)
}
