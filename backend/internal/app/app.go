package app

import (
	"github.com/jmoiron/sqlx"

	"dogwalk/internal/auth"
	"dogwalk/internal/config"
	"dogwalk/internal/dog"
	"dogwalk/internal/middleware"
	"dogwalk/internal/platform/storage"
	"dogwalk/internal/server"
	"dogwalk/internal/user"
)

func Wire(cfg config.Config, db *sqlx.DB, srv *server.Server) {
	// Uploaded files are served straight off disk for now; swapping in a CDN
	// later only changes the URL prefix the owning domain builds.
	srv.Engine.Static("/uploads", cfg.UploadDir)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, cfg.JWTSecret, cfg.JWTTTL)
	authHandler := auth.NewHandler(authService, cfg.JWTTTL)
	authHandler.RegisterRoutes(srv.V1)

	authed := srv.V1.Group("", middleware.Auth(cfg.JWTSecret))

	avatarStore := storage.NewLocalStore(cfg.UploadDir)
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo, avatarStore)
	userHandler := user.NewHandler(userService)
	userHandler.RegisterRoutes(authed)

	dogRepo := dog.NewRepository(db)
	dogService := dog.NewService(dogRepo, avatarStore)
	dogHandler := dog.NewHandler(dogService)
	dogHandler.RegisterRoutes(authed)
}
