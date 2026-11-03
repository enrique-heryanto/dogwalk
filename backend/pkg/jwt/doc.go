// Package jwt signs and verifies access tokens.
//
// Claims: standard "sub" (user id), exp/iat. No role claim. HS256 with
// JWT_SECRET; TTL from JWT_TTL. Sign is used by internal/auth to issue a
// token; Verify is used by internal/middleware (and, later, internal/realtime)
// to check one. Imports nothing from internal/.
package jwt
