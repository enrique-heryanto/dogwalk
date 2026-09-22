package auth

import (
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/jwt"
)

type Repository interface {
	GetByEmail(ctx context.Context, email string) (User, error)
}

// dummyHash is compared against on a "user not found" result so login takes
// roughly the same time whether or not the email is registered; skipping the
// bcrypt comparison entirely would let an attacker enumerate emails by timing.
var dummyHash = mustHash("not-a-real-password")

func mustHash(password string) []byte {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return h
}

type Service struct {
	repo      Repository
	jwtSecret string
	jwtTTL    time.Duration
}

func NewService(repo Repository, jwtSecret string, jwtTTL time.Duration) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, jwtTTL: jwtTTL}
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
			return "", errInvalidCredentials()
		}
		return "", apperr.Internal("login_failed", "could not log in", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errInvalidCredentials()
	}

	token, err := jwt.Sign(s.jwtSecret, s.jwtTTL, u.ID, u.Role)
	if err != nil {
		return "", apperr.Internal("token_sign_failed", "could not log in", err)
	}

	return token, nil
}
