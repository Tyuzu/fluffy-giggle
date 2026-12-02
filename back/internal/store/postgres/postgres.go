package postgres

import (
	"context"
	"database/sql"
	"errors"

	baseStore "base-backend/internal/store"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type UserStore struct {
	db *sql.DB
}

func Open(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func NewUserStore(db *sql.DB) *UserStore { return &UserStore{db: db} }

func (s *UserStore) Create(ctx context.Context, user baseStore.User) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, email, username, password_hash) VALUES ($1, $2, $3, $4)`,
		user.ID, user.Email, user.Username, user.PasswordHash,
	)
	return err
}

func (s *UserStore) FindByID(ctx context.Context, id string) (baseStore.User, error) {
	return s.findOne(ctx, `SELECT id, email, username, password_hash FROM users WHERE id = $1`, id)
}

func (s *UserStore) FindByIdentifier(ctx context.Context, identifier string) (baseStore.User, error) {
	return s.findOne(ctx,
		`SELECT id, email, username, password_hash FROM users WHERE username = $1 OR email = $1 LIMIT 1`,
		identifier,
	)
}

func (s *UserStore) findOne(ctx context.Context, query, arg string) (baseStore.User, error) {
	var user baseStore.User
	err := s.db.QueryRowContext(ctx, query, arg).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return baseStore.User{}, baseStore.ErrNotFound
	}
	return user, err
}
