package service

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"time"
)

type RetentionService struct{ DB *db.DB }

func (s RetentionService) PruneSessions(ctx context.Context, now time.Time) (int64, error) {
	return repository.DeleteExpiredSessions(ctx, s.DB.SQL, now)
}
func (s RetentionService) ActiveSessions(ctx context.Context, now time.Time) (int, error) {
	return repository.CountActiveSessions(ctx, s.DB.SQL, now)
}
