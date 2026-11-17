// Package middleware holds Gin middleware shared across routes.
//
//   - Auth: reads the JWT from the access_token cookie via pkg/jwt and stores
//     user ID in the gin.Context; rejects with 401 otherwise.
//     SetAuthCookie/ClearAuthCookie set/expire that cookie. There are no
//     roles to guard on: any account can be owner and walker, and each
//     domain checks the caller's side of the resource itself.
//   - MaxBodySize(limit): caps the request body; the handler that reads it
//     maps the resulting *http.MaxBytesError to its own error code.
//   - DetachedDeadline(d): the request context ignores a client disconnect
//     and ends after d; for routes that refund.
//   - CORS: global, installed by server.New; allows only the exact
//     CORS_ORIGINS. CSP lives on the frontend's nginx, which serves the HTML.
//   - RequestID, Recovery, Logger: request-id header, panic -> 500 via
//     pkg/apperr, structured access log.
//
// Middleware never touches services or repositories.
package middleware
