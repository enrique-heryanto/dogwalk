// Package auth handles registration and login (ST16).
//
// Table: users (email, password_hash, role). Profile fields belong to
// internal/user; this package only reads/writes credentials through the
// user repository interface it declares.
//
// Routes: POST /api/v1/auth/register, POST /api/v1/auth/login.
// Registration always creates role "pet-owner" (not client-selectable);
// walker accounts are provisioned through a separate flow, not yet designed.
// Passwords are hashed with bcrypt; tokens are issued via pkg/jwt with the
// user id as the standard "sub" claim plus a custom "role" claim.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package auth
