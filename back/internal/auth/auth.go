package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	baseStore "base-backend/internal/store"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrRefreshToken = errors.New("invalid refresh token")
var ErrInvalidProfile = errors.New("invalid profile fields")

type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
}

type Service struct {
	users      baseStore.UserStore
	refresh    baseStore.RefreshStore
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func New(secret []byte, accessTTL, refreshTTL time.Duration, users baseStore.UserStore, refresh baseStore.RefreshStore) *Service {
	return &Service{users: users, refresh: refresh, secret: secret, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (s *Service) Signup(ctx context.Context, email, username, password string) (*User, string, error) {
	if email == "" || username == "" || len(password) < 8 {
		return nil, "", errors.New("invalid signup fields")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	id, err := randomHex(16)
	if err != nil {
		return nil, "", err
	}
	stored := baseStore.User{ID: id, Email: email, Username: username, PasswordHash: string(hash)}
	if err := s.users.Create(ctx, stored); err != nil {
		return nil, "", err
	}
	user := &User{ID: stored.ID, Email: stored.Email, Username: stored.Username, PasswordHash: stored.PasswordHash}
	return user, s.issueAccessToken(user), nil
}

func (s *Service) Login(ctx context.Context, identifier, password string) (*User, string, error) {
	if identifier == "" || password == "" {
		return nil, "", ErrInvalidCredentials
	}
	stored, err := s.users.FindByIdentifier(ctx, identifier)
	if err != nil {
		return nil, "", ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) != nil {
		return nil, "", ErrInvalidCredentials
	}
	user := &User{ID: stored.ID, Email: stored.Email, Username: stored.Username, PasswordHash: stored.PasswordHash}
	return user, s.issueAccessToken(user), nil
}

func (s *Service) IssueRefreshToken(ctx context.Context, userID string) (string, error) {
	raw, err := randomHex(32)
	if err != nil {
		return "", err
	}
	key := refreshKey(raw)
	session := baseStore.RefreshSession{UserID: userID, ExpiresAt: time.Now().Add(s.refreshTTL)}
	if err := s.refresh.Create(ctx, key, session, s.refreshTTL); err != nil {
		return "", err
	}
	return raw, nil
}

func (s *Service) RotateRefreshToken(ctx context.Context, raw string) (*User, string, string, error) {
	key := refreshKey(raw)
	record, err := s.refresh.Get(ctx, key)
	if err != nil || time.Now().After(record.ExpiresAt) {
		return nil, "", "", ErrRefreshToken
	}
	stored, err := s.users.FindByID(ctx, record.UserID)
	if err != nil {
		return nil, "", "", ErrRefreshToken
	}
	user := &User{ID: stored.ID, Email: stored.Email, Username: stored.Username, PasswordHash: stored.PasswordHash}
	rawNext, err := randomHex(32)
	if err != nil {
		return nil, "", "", err
	}
	nextSession := baseStore.RefreshSession{UserID: user.ID, ExpiresAt: time.Now().Add(s.refreshTTL)}
	if err := s.refresh.Rotate(ctx, key, refreshKey(rawNext), nextSession, s.refreshTTL); err != nil {
		return nil, "", "", err
	}
	return user, s.issueAccessToken(user), rawNext, nil
}

func (s *Service) ValidateAccessToken(ctx context.Context, raw string) (*User, error) {
	token, err := jwt.ParseWithClaims(raw, &claims{}, func(_ *jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}
	parsed, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid access token")
	}
	stored, err := s.users.FindByID(ctx, parsed.UserID)
	if err != nil {
		return nil, errors.New("invalid access token")
	}
	return &User{ID: stored.ID, Email: stored.Email, Username: stored.Username, PasswordHash: stored.PasswordHash}, nil
}

func (s *Service) RevokeRefreshToken(ctx context.Context, raw string) error {
	return s.refresh.Delete(ctx, refreshKey(raw))
}

func (s *Service) issueAccessToken(user *User) string {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		UserID:           user.ID,
		Username:         user.Username,
		RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)), Subject: user.ID},
	})
	raw, _ := token.SignedString(s.secret)
	return raw
}

func (s *Service) GetProfile(ctx context.Context, identifier string) (*User, error) {
	stored, err := s.users.FindByIdentifier(ctx, identifier)
	if errors.Is(err, baseStore.ErrNotFound) {
		stored, err = s.users.FindByID(ctx, identifier)
	}
	if err != nil {
		return nil, err
	}
	return &User{ID: stored.ID, Email: stored.Email, Username: stored.Username}, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID, email, username, password string) (*User, error) {
	email = strings.TrimSpace(email)
	username = strings.TrimSpace(username)
	if email == "" || len(username) < 3 {
		return nil, ErrInvalidProfile
	}

	stored, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	passwordHash := stored.PasswordHash
	if password != "" {
		if len(password) < 8 {
			return nil, ErrInvalidProfile
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		passwordHash = string(hash)
	}

	updated, err := s.users.Update(ctx, userID, email, username, passwordHash)
	if err != nil {
		return nil, err
	}
	return &User{ID: updated.ID, Email: updated.Email, Username: updated.Username}, nil
}

func (s *Service) DeleteProfile(ctx context.Context, userID string) error {
	return s.users.Delete(ctx, userID)
}

func refreshKey(raw string) string {
	digest := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(digest[:])
}

func randomHex(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}
