package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const userCols = `id, phone, name, is_admin, password_hash, created_at`

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Phone, &u.Name, &u.IsAdmin, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) CreateUser(ctx context.Context, phone, name, passwordHash string, admin bool) (*User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx,
		`INSERT INTO users (phone, name, password_hash, is_admin) VALUES ($1,$2,$3,$4)
		 RETURNING `+userCols, phone, name, passwordHash, admin))
	if isUniqueViolation(err) {
		return nil, ErrConflict
	}
	return u, err
}

func (s *Store) UserByPhone(ctx context.Context, phone string) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE phone=$1`, phone))
}

// PromoteOrCreateAdmin makes phone an admin, creating the account if needed.
func (s *Store) PromoteOrCreateAdmin(ctx context.Context, phone, name, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO users (phone, name, password_hash, is_admin) VALUES ($1,$2,$3,TRUE)
		ON CONFLICT (phone) DO UPDATE SET is_admin = TRUE, password_hash = EXCLUDED.password_hash,
		    name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE users.name END`,
		phone, name, passwordHash)
	return err
}

func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID int64, ttl time.Duration) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1,$2,$3)`,
		tokenHash, userID, time.Now().Add(ttl))
	return err
}

func (s *Store) UserBySession(ctx context.Context, tokenHash []byte) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `
		SELECT u.id, u.phone, u.name, u.is_admin, u.password_hash, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash))
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash=$1`, tokenHash)
	return err
}

func (s *Store) PurgeExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < now()`)
	return err
}
