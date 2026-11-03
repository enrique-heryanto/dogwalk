// Package middleware holds Gin middleware shared across routes.
//
//   - Auth: reads the JWT from the access_token cookie via pkg/jwt and stores
//     user ID in the gin.Context; rejects with 401 otherwise.
//     SetAuthCookie/ClearAuthCookie set/expire that cookie. There are no
//     roles to guard on: any account can be owner and walker, and each
//     domain checks the caller's side of the resource itself.
//   - MaxBodySize(limit): caps the request body; the handler that reads it
//     maps the resulting *http.MaxBytesError to its own error code.
//   - CORS: allows CORS_ORIGINS for the React client.
//   - RequestID, Recovery, Logger: request-id header, panic -> 500 via
//     pkg/apperr, structured access log.
//
// Middleware never touches services or repositories.
package middleware
