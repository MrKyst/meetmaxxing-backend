package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"meetplanner/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users  domain.UserRepository
	secret []byte
	ttl    time.Duration
}

func NewAuthService(u domain.UserRepository, secret string, ttl time.Duration) *AuthService {
	return &AuthService{u, []byte(secret), ttl}
}
func (s *AuthService) Register(ctx context.Context, email, name, password string) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if !strings.Contains(email, "@") || len(password) < 10 || name == "" {
		return domain.User{}, "", domain.ErrInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}
	u, err := s.users.Create(ctx, email, name, string(hash))
	if err != nil {
		return u, "", err
	}
	token, err := s.token(u.ID)
	return u, token, err
}
func (s *AuthService) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	u, hash, err := s.users.ByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return u, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return u, "", errors.New("invalid credentials")
	}
	t, err := s.token(u.ID)
	return u, t, err
}
func (s *AuthService) User(ctx context.Context, id string) (domain.User, error) {
	return s.users.ByID(ctx, id)
}
func (s *AuthService) token(id string) (string, error) {
	claims := jwt.RegisteredClaims{Subject: id, ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)), IssuedAt: jwt.NewNumericDate(time.Now())}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}
