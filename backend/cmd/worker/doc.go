// Package main is the scheduler process.
//
// Startup order: config.Load -> postgres.Connect -> app.WireServices -> worker.Run.
// It builds the same domain services as cmd/api (without HTTP handlers or the
// realtime stream) and runs the jobs registered in internal/worker on their
// cadences. Exactly one instance should run per environment.
package main
