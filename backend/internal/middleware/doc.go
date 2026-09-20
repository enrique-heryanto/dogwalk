// Package middleware holds Gin middleware shared across routes.
//
//   - Auth: parses the Bearer JWT via pkg/jwt and stores user ID and role in
//     the gin.Context; rejects with 401 otherwise.
//   - RequireRole(owner|walker): 403 unless the authenticated role matches.
//   - CORS: allows CORS_ORIGINS for the React client.
//   - RequestID, Recovery, Logger: request-id header, panic -> 500 via
//     pkg/apperr, structured access log.
//
// Middleware never touches services or repositories.
package middleware
