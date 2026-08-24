package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type AuthRepository struct{ DB *sql.DB }

func (r AuthRepository) FindUserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var u domain.User
	var hash string
	var disabled int
	var created string
	err := r.DB.QueryRowContext(ctx, "SELECT id,email,name,role,password_hash,disabled,created_at FROM users WHERE email=?", email).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &hash, &disabled, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return u, "", domain.ErrNotFound
	}
	if err != nil {
		return u, "", fmt.Errorf("find user: %w", err)
	}
	u.Disabled = disabled != 0
	u.CreatedAt = parseTime(created)
	return u, hash, nil
}
func (r AuthRepository) CreateSession(ctx context.Context, s domain.Session) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO sessions(id,user_id,token_hash,expires_at,created_at) VALUES(?,?,?,?,?)", s.ID, s.UserID, s.TokenHash, strTimePtr(s.ExpiresAt), strTime(s.CreatedAt))
	return err
}
func (r AuthRepository) FindSession(ctx context.Context, tokenHash string, now time.Time) (domain.Session, domain.User, error) {
	var s domain.Session
	var u domain.User
	var exp, created string
	var revoked sql.NullString
	var userCreated string
	var disabled int
	err := r.DB.QueryRowContext(ctx, "SELECT s.id,s.user_id,s.token_hash,s.expires_at,s.revoked_at,s.created_at,u.email,u.name,u.role,u.disabled,u.created_at FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=?", tokenHash).Scan(&s.ID, &s.UserID, &s.TokenHash, &exp, &revoked, &created, &u.Email, &u.Name, &u.Role, &disabled, &userCreated)
	if errors.Is(err, sql.ErrNoRows) {
		return s, u, domain.ErrUnauthorized
	}
	if err != nil {
		return s, u, err
	}
	expires := parseTime(exp)
	s.ExpiresAt = &expires
	s.RevokedAt = nullableTime(revoked)
	u.ID = s.UserID
	u.Disabled = disabled != 0
	u.CreatedAt = parseTime(userCreated)
	if s.RevokedAt != nil || s.ExpiresAt == nil || !s.ExpiresAt.After(now) || u.Disabled {
		return s, u, domain.ErrUnauthorized
	}
	return s, u, nil
}
func (r AuthRepository) RevokeSession(ctx context.Context, tokenHash string, now time.Time) <-chan error {
	completed := make(chan error, 1)
	go func() {
		_, err := r.DB.ExecContext(context.WithoutCancel(ctx), "UPDATE sessions SET revoked_at=? WHERE token_hash=? AND revoked_at IS NULL", strTime(now), tokenHash)
		completed <- err
		close(completed)
	}()
	return completed
}
