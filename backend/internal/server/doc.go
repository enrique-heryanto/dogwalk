// Package server owns the gin.Engine.
//
// It installs global middleware, creates the /api/v1 router group that each
// domain's RegisterRoutes attaches to, mounts GET /ws for the realtime hub and
// GET /healthz, and runs the http.Server with graceful shutdown on context
// cancellation. No business logic and no domain imports live here.
package server
