package service

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"time"
)

type HealthService struct{ DB *db.DB }

func (s HealthService) Ready(ctx context.Context) error {
	probe, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.DB.Health(probe)
}
