// Package main is the background process: scheduled jobs and queued tasks.
//
// Startup order: config.Load -> postgres.Connect -> redis.Connect ->
// app.WireServices -> asynq server (app.TaskHandlers) -> worker.Run.
// It builds the same domain services as cmd/api (without HTTP handlers or the
// realtime stream), consumes the asynq push notification tasks both processes
// enqueue, and runs the jobs registered in internal/worker on their cadences.
// Exactly one instance should run per environment (the jobs would double-fire;
// the task consumer alone could scale out).
package main
