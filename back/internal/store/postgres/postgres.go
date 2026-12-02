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
		`INSERT INTO users (userid, email, username, password_hash) VALUES ($1, $2, $3, $4)`,
		user.ID, user.Email, user.Username, user.PasswordHash,
	)
	return err
}

func (s *UserStore) FindByID(ctx context.Context, id string) (baseStore.User, error) {
	return s.findOne(ctx, `SELECT userid, email, username, password_hash FROM users WHERE userid = $1`, id)
}

func (s *UserStore) FindByIdentifier(ctx context.Context, identifier string) (baseStore.User, error) {
	return s.findOne(ctx,
		`SELECT userid, email, username, password_hash FROM users WHERE username = $1 OR email = $1 LIMIT 1`,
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

func (s *UserStore) Update(ctx context.Context, id, email, username, passwordHash string) (baseStore.User, error) {
	var user baseStore.User
	err := s.db.QueryRowContext(ctx,
		`UPDATE users SET email = $2, username = $3, password_hash = $4, updated_at = NOW() WHERE userid = $1
		 RETURNING userid, email, username, password_hash`,
		id, email, username, passwordHash,
	).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return baseStore.User{}, baseStore.ErrNotFound
	}
	return user, err
}

func (s *UserStore) Delete(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE userid = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return baseStore.ErrNotFound
	}
	return nil
}
