package main

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/config"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/db"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/httpapi"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/worker"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	database, err := db.Open(ctx, cfg.DatabasePath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	if err = db.Migrate(ctx, database.SQL); err != nil {
		logger.Error("migrate database", "error", err)
		os.Exit(1)
	}
	if err = db.SeedDemo(ctx, database.SQL); err != nil {
		logger.Error("seed database", "error", err)
		os.Exit(1)
	}
	clock := domain.RealClock{}
	authRepo := repository.AuthRepository{DB: database.SQL}
	services := httpapi.Services{Auth: service.AuthService{Repo: authRepo, SessionTTL: cfg.SessionTTL, Clock: clock}, Lots: service.LotService{Repo: repository.LotRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Clock: clock}, Reservations: service.ReservationService{DB: database, Repo: repository.ReservationRepository{DB: database.SQL}, Lots: repository.LotRepository{DB: database.SQL}, Silos: repository.SiloRepository{DB: database.SQL}, Coldpacks: repository.ColdpackRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Outbox: repository.OutboxRepository{DB: database.SQL}, Clock: clock}, Inspection: service.InspectionService{DB: database, Repo: repository.InspectionRepository{DB: database.SQL}, Lots: repository.LotRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Clock: clock}, Stock: service.StockService{DB: database, Repo: repository.StockRepository{DB: database.SQL}, Audit: repository.AuditRepository{DB: database.SQL}, Alerts: repository.AlertRepository{DB: database.SQL}, Clock: clock}, Alerts: service.AlertService{Repo: repository.AlertRepository{DB: database.SQL}, Clock: clock}, Health: database.Health}
	server := httpapi.New(cfg.HTTPAddr, services, logger)
	workerCtx, stopWorker := context.WithCancel(ctx)
	defer stopWorker()
	outbox := worker.OutboxWorker{Repo: repository.OutboxRepository{DB: database.SQL}, Interval: cfg.WorkerInterval, Lease: 30 * time.Second, WorkerID: uuid.NewString(), Logger: logger, Handle: worker.JSONHandler(logger)}
	go outbox.Run(workerCtx)
	go func() {
		logger.Info("server started", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server stopped", "error", err)
			cancel()
		}
	}()
	<-ctx.Done()
	shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	_ = server.Shutdown(shutdown)
	logger.Info("server stopped")
}
