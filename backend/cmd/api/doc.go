// Package main is the HTTP process.
//
// Startup order: config.Load -> postgres.Connect -> redis.Connect -> app.Wire
// -> server.Run. It serves /api/v1/** (REST, including the SSE stream
// /api/v1/events) and /healthz, and shuts
// down gracefully on SIGINT/SIGTERM. It never runs scheduled jobs; that is
// cmd/worker's job, so scaling this process out cannot double-fire them.
package main
