// Package jwt signs and parses access tokens.
//
// Claims: user_id, role, standard exp/iat. HS256 with JWT_SECRET; TTL from
// JWT_TTL. Used by internal/auth to issue and internal/middleware and
// internal/realtime to verify. Imports nothing from internal/.
package jwt
