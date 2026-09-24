package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/jwt"
)

const roleOwner = "pet-owner"

type Repository interface {
	GetByEmail(ctx context.Context, email string) (User, error)
	Create(ctx context.Context, u NewUser) (User, error)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

type LoginParams struct {
	Email    string
	Password string
}

type RegisterParams struct {
	Email    string
	Password string
	Name     string
	Phone    string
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

func (s *Service) Login(ctx context.Context, params LoginParams) (string, User, error) {
	email := normalizeEmail(params.Email)

	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(params.Password))
			return "", User{}, errInvalidCredentials()
		}
		return "", User{}, apperr.Internal("login_failed", "could not log in", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(params.Password)); err != nil {
		return "", User{}, errInvalidCredentials()
	}

	token, err := jwt.Sign(s.jwtSecret, s.jwtTTL, u.ID, u.Role)
	if err != nil {
		return "", User{}, apperr.Internal("token_sign_failed", "could not log in", err)
	}

	return token, u, nil
}

func (s *Service) Register(ctx context.Context, params RegisterParams) (string, User, error) {
	email := normalizeEmail(params.Email)

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(params.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", User{}, apperr.Internal("password_hash_failed", "could not create account", err)
	}

	u, err := s.repo.Create(ctx, NewUser{
		Role:         roleOwner,
		Email:        email,
		PasswordHash: string(passwordHash),
		Name:         params.Name,
		Phone:        params.Phone,
	})
	if err != nil {
		if errors.Is(err, ErrEmailTaken) {
			return "", User{}, errEmailTaken()
		}
		return "", User{}, apperr.Internal("register_failed", "could not create account", err)
	}

	token, err := jwt.Sign(s.jwtSecret, s.jwtTTL, u.ID, u.Role)
	if err != nil {
		return "", User{}, apperr.Internal("token_sign_failed", "could not create account", err)
	}

	return token, u, nil
}
