package store

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("record not found")

type User struct {
	ID           string
	Email        string
	Username     string
	PasswordHash string
}

type UserStore interface {
	Create(ctx context.Context, user User) error
	FindByID(ctx context.Context, id string) (User, error)
	FindByIdentifier(ctx context.Context, identifier string) (User, error)
	Update(ctx context.Context, id, email, username, passwordHash string) (User, error)
	Delete(ctx context.Context, id string) error
}

type RefreshSession struct {
	UserID    string
	ExpiresAt time.Time
}

type RefreshStore interface {
	Create(ctx context.Context, key string, session RefreshSession, ttl time.Duration) error
	Get(ctx context.Context, key string) (RefreshSession, error)
	Rotate(ctx context.Context, oldKey, newKey string, session RefreshSession, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
