package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/Raditfiransah/orderflow/auth-service/internal/model"
	"github.com/Raditfiransah/orderflow/auth-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
)

var ErrUnauthorized = errors.New("invalid credentials")

type UserProfile struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type UserClient interface {
	Register(context.Context, model.RegisterRequest) (UserProfile, error)
	Credentials(context.Context, string) (model.UserCredentials, error)
	CredentialsByID(context.Context, string) (model.UserCredentials, error)
}
type AuthService struct {
	repo                  *repository.AuthRepository
	users                 UserClient
	secret                []byte
	accessTTL, refreshTTL time.Duration
}
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(repo *repository.AuthRepository, users UserClient, secret string) *AuthService {
	return &AuthService{repo: repo, users: users, secret: []byte(secret), accessTTL: 15 * time.Minute, refreshTTL: 7 * 24 * time.Hour}
}

func (s *AuthService) ValidateToken(raw string) (Claims, error) {
	claims := Claims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	}, jwt.WithIssuer("orderflow-auth"))
	if err != nil || !token.Valid {
		return Claims{}, ErrUnauthorized
	}
	return claims, nil
}

func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (UserProfile, error) {
	return s.users.Register(ctx, req)
}
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (model.TokenResponse, error) {
	credentials, err := s.users.Credentials(ctx, strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(req.Password)) != nil {
		return model.TokenResponse{}, ErrUnauthorized
	}
	return s.issue(ctx, credentials.ID, credentials.Email, credentials.Role)
}
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (model.TokenResponse, error) {
	if refreshToken == "" {
		return model.TokenResponse{}, ErrUnauthorized
	}
	userID, err := s.repo.ConsumeRefreshToken(ctx, hash(refreshToken))
	if err != nil {
		return model.TokenResponse{}, ErrUnauthorized
	}
	credentials, err := s.users.CredentialsByID(ctx, userID)
	if err != nil {
		return model.TokenResponse{}, ErrUnauthorized
	}
	return s.issue(ctx, credentials.ID, credentials.Email, credentials.Role)
}
func (s *AuthService) issue(ctx context.Context, userID, email, role string) (model.TokenResponse, error) {
	now := time.Now()
	claims := Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: userID, Issuer: "orderflow-auth", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL))}}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return model.TokenResponse{}, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return model.TokenResponse{}, err
	}
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	if err := s.repo.SaveRefreshToken(ctx, userID, hash(refresh), now.Add(s.refreshTTL)); err != nil {
		return model.TokenResponse{}, err
	}
	return model.TokenResponse{AccessToken: access, RefreshToken: refresh, TokenType: "Bearer", ExpiresIn: int(s.accessTTL.Seconds())}, nil
}
func hash(value string) string { sum := sha256.Sum256([]byte(value)); return fmt.Sprintf("%x", sum[:]) }
