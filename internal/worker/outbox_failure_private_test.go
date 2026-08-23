package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
)

func TestOutboxHandlerFailureKeepsJobPending(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Date(2026, 8, 23, 8, 0, 0, 0, time.UTC)
	jobs := []domain.OutboxJob{
		{ID: "retry-job", Topic: "reservation.created", Payload: "retry", AvailableAt: now, CreatedAt: now},
		{ID: "terminal-job", Topic: "reservation.created", Payload: "terminal", Attempts: 2, AvailableAt: now, CreatedAt: now},
		{ID: "success-job", Topic: "reservation.created", Payload: "success", AvailableAt: now, CreatedAt: now},
	}
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, job := range jobs {
		if err := repo.Enqueue(ctx, tx, job); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	w := OutboxWorker{
		Repo:        repo,
		WorkerID:    "private-worker",
		Lease:       time.Minute,
		MaxAttempts: 3,
		Handle: func(_ context.Context, job domain.OutboxJob) error {
			if job.ID == "success-job" {
				return nil
			}
			return errors.New("downstream unavailable")
		},
	}
	w.tick(ctx, now)

	var processed, terminal, leaseOwner, lastError string
	var attempts int
	var availableAt string
	if err := database.SQL.QueryRow("SELECT COALESCE(processed_at,''), COALESCE(terminal_at,''), attempts, available_at, lease_owner, COALESCE(last_error,'') FROM outbox_jobs WHERE id='retry-job'").Scan(&processed, &terminal, &attempts, &availableAt, &leaseOwner, &lastError); err != nil {
		t.Fatal(err)
	}
	if processed != "" || terminal != "" || attempts != 1 || availableAt == now.Format(time.RFC3339Nano) || leaseOwner != "" || lastError != "downstream unavailable" {
		t.Fatalf("retry job lost failure state: processed=%q terminal=%q attempts=%d available_at=%q lease_owner=%q last_error=%q", processed, terminal, attempts, availableAt, leaseOwner, lastError)
	}

	processed, terminal, leaseOwner, lastError = "", "", "", ""
	if err := database.SQL.QueryRow("SELECT COALESCE(processed_at,''), COALESCE(terminal_at,''), attempts, lease_owner, COALESCE(last_error,'') FROM outbox_jobs WHERE id='terminal-job'").Scan(&processed, &terminal, &attempts, &leaseOwner, &lastError); err != nil {
		t.Fatal(err)
	}
	if processed != "" || terminal == "" || attempts != 3 || leaseOwner != "" || lastError != "downstream unavailable" {
		t.Fatalf("terminal failure was not durable: processed=%q terminal=%q attempts=%d lease_owner=%q last_error=%q", processed, terminal, attempts, leaseOwner, lastError)
	}
	if err := database.SQL.QueryRow("SELECT COALESCE(processed_at,''), attempts, lease_owner FROM outbox_jobs WHERE id='success-job'").Scan(&processed, &attempts, &leaseOwner); err != nil {
		t.Fatal(err)
	}
	if processed == "" || attempts != 0 || leaseOwner != "" {
		t.Fatalf("successful job was not confirmed once: processed=%q attempts=%d lease_owner=%q", processed, attempts, leaseOwner)
	}
}
