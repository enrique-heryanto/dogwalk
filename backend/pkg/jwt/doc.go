// Package jwt signs and parses access tokens.
//
// Claims: standard "sub" (user id) plus a custom "role", exp/iat. HS256 with
// JWT_SECRET; TTL from JWT_TTL. Used by internal/auth to issue and
// internal/middleware and internal/realtime to verify. Imports nothing from
// internal/.
package jwt
