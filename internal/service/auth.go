package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
)

type AuthService struct {
	Repo       repository.AuthRepository
	SessionTTL time.Duration
	Clock      domain.Clock
}

func (s AuthService) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return domain.User{}, "", domain.ErrInvalid
	}
	u, hash, err := s.Repo.FindUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, "", domain.ErrUnauthorized
	}
	if u.Disabled || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return domain.User{}, "", domain.ErrUnauthorized
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return domain.User{}, "", fmt.Errorf("generate session: %w", err)
	}
	token := hex.EncodeToString(raw)
	now := s.Clock.Now()
	expires := now.Add(s.SessionTTL)
	if err := s.Repo.CreateSession(ctx, domain.Session{ID: uuid.NewString(), UserID: u.ID, TokenHash: hashToken(token), ExpiresAt: &expires, CreatedAt: now}); err != nil {
		return domain.User{}, "", err
	}
	return u, token, nil
}
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func (s AuthService) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.ErrUnauthorized
	}
	_, u, err := s.Repo.FindSession(ctx, hashToken(token), s.Clock.Now())
	return u, err
}
func (s AuthService) Logout(ctx context.Context, token string) error {
	completed := s.Repo.RevokeSession(ctx, hashToken(token), s.Clock.Now())
	select {
	case err := <-completed:
		return err
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}
