// Package auth handles registration, login and logout (ST16).
//
// Table: users (email, password_hash). Profile fields belong to
// internal/user; this package only reads/writes credentials through the
// user repository interface it declares.
//
// Routes: POST /api/v1/auth/register, POST /api/v1/auth/login,
// POST /api/v1/auth/logout (public, 204; expires the cookie).
// There are no account roles: every account can book walks as a pet owner,
// and becomes a walker by creating a walker profile (internal/user).
// Passwords are hashed with bcrypt; tokens are issued via pkg/jwt with the
// user id as the standard "sub" claim.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package auth
