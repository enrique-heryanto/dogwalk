package server

import "github.com/gin-gonic/gin"

type Server struct {
	Engine *gin.Engine
	V1     *gin.RouterGroup
}

func New() *Server {
	engine := gin.Default()
	v1 := engine.Group("/api/v1")
	return &Server{Engine: engine, V1: v1}
}

func (s *Server) Run(addr string) error {
	return s.Engine.Run(addr)
}
