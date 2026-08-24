package worker_test

import (
	"context"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/worker"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryStopsOnSuccess(t *testing.T) {
	var attempts atomic.Int32
	err := worker.Retry(context.Background(), 4, time.Millisecond, func(context.Context) error {
		if attempts.Add(1) < 3 {
			return errors.New("try again")
		}
		return nil
	})
	if err != nil || attempts.Load() != 3 {
		t.Fatalf("err=%v attempts=%d", err, attempts.Load())
	}
}
func TestRetryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := worker.Retry(ctx, 3, time.Millisecond, func(context.Context) error { return errors.New("not called") }); err == nil {
		t.Fatal("canceled retry succeeded")
	}
}
func TestScheduler(t *testing.T) {
	scheduler := worker.NewScheduler()
	now := time.Now()
	if !scheduler.Schedule("a", now.Add(-time.Second)) {
		t.Fatal("first schedule rejected")
	}
	if scheduler.Schedule("a", now) {
		t.Fatal("duplicate schedule accepted")
	}
	due := scheduler.Due(now)
	if len(due) != 1 || due[0] != "a" {
		t.Fatalf("due=%v", due)
	}
	if len(scheduler.Due(now)) != 0 {
		t.Fatal("task not removed")
	}
}
func TestOutboxWorker(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Now().UTC()
	tx, _ := database.SQL.BeginTx(ctx, nil)
	if err := repo.Enqueue(ctx, tx, domain.OutboxJob{ID: "w1", Topic: "test", Payload: "{}", AvailableAt: now, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := worker.OutboxWorker{Repo: repo, Interval: time.Millisecond, Logger: logger, Handle: worker.JSONHandler(logger)}
	runCtx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	w.Run(runCtx)
	var processed int
	if err := database.SQL.QueryRow("SELECT COUNT(*) FROM outbox_jobs WHERE processed_at IS NOT NULL").Scan(&processed); err != nil {
		t.Fatal(err)
	}
	if processed != 1 {
		t.Fatalf("processed=%d", processed)
	}
}

func TestOutboxWorkerRecordsPermanentFailure(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Now().UTC()
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Enqueue(ctx, tx, domain.OutboxJob{ID: "terminal-job", Topic: "broken", Payload: "{}", AvailableAt: now, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	workerInstance := worker.OutboxWorker{
		Repo:        repo,
		Interval:    time.Millisecond,
		Lease:       time.Second,
		WorkerID:    "terminal-worker",
		Logger:      logger,
		MaxAttempts: 1,
		Handle: func(context.Context, domain.OutboxJob) error {
			return errors.New("unsupported event")
		},
	}
	runCtx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	workerInstance.Run(runCtx)
	var terminalAt *string
	var attempts int
	if err := database.SQL.QueryRow("SELECT terminal_at, attempts FROM outbox_jobs WHERE id='terminal-job'").Scan(&terminalAt, &attempts); err != nil {
		t.Fatal(err)
	}
	if terminalAt == nil || attempts != 1 {
		t.Fatalf("terminal_at=%v attempts=%d", terminalAt, attempts)
	}
}

func TestOutboxWorkerReservationFailureRetries(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Now().UTC()
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Enqueue(ctx, tx, domain.OutboxJob{ID: "resv-1", Topic: "reservation.created", Payload: "resv-1", AvailableAt: now, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	workerInstance := worker.OutboxWorker{
		Repo:        repo,
		Interval:    time.Millisecond,
		Lease:       time.Second,
		WorkerID:    "resv-worker",
		Logger:      logger,
		MaxAttempts: 1,
		Handle: func(context.Context, domain.OutboxJob) error {
			return errors.New("downstream action failed")
		},
	}
	runCtx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	workerInstance.Run(runCtx)
	var processedAt *string
	var terminalAt *string
	var attempts int
	if err := database.SQL.QueryRow("SELECT processed_at, terminal_at, attempts FROM outbox_jobs WHERE id='resv-1'").Scan(&processedAt, &terminalAt, &attempts); err != nil {
		t.Fatal(err)
	}
	if processedAt != nil {
		t.Fatalf("reservation job marked done on failure: processed_at=%v", processedAt)
	}
	if terminalAt == nil || attempts != 1 {
		t.Fatalf("expected terminal failure, got terminal_at=%v attempts=%d", terminalAt, attempts)
	}
}

func TestOutboxWorkerReservationSuccessMarkedDone(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Now().UTC()
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Enqueue(ctx, tx, domain.OutboxJob{ID: "resv-ok", Topic: "reservation.created", Payload: "{}", AvailableAt: now, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	workerInstance := worker.OutboxWorker{
		Repo:        repo,
		Interval:    time.Millisecond,
		Lease:       time.Second,
		WorkerID:    "resv-worker",
		Logger:      logger,
		MaxAttempts: 3,
		Handle:      worker.JSONHandler(logger),
	}
	runCtx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	workerInstance.Run(runCtx)
	var processedAt *string
	var terminalAt *string
	if err := database.SQL.QueryRow("SELECT processed_at, terminal_at FROM outbox_jobs WHERE id='resv-ok'").Scan(&processedAt, &terminalAt); err != nil {
		t.Fatal(err)
	}
	if processedAt == nil || terminalAt != nil {
		t.Fatalf("expected successful completion, processed_at=%v terminal_at=%v", processedAt, terminalAt)
	}
}
