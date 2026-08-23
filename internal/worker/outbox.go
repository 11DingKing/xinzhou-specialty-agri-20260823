package worker

import (
	"context"
	"encoding/json"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"log/slog"
	"time"
)

type Handler func(context.Context, domain.OutboxJob) error
type OutboxWorker struct {
	Repo        repository.OutboxRepository
	Interval    time.Duration
	Lease       time.Duration
	WorkerID    string
	Logger      *slog.Logger
	Handle      Handler
	MaxAttempts int
}

func (w OutboxWorker) Run(ctx context.Context) {
	if w.Interval <= 0 {
		w.Interval = time.Second
	}
	if w.MaxAttempts <= 0 {
		w.MaxAttempts = 5
	}
	if w.Lease <= 0 {
		w.Lease = 30 * time.Second
	}
	if w.WorkerID == "" {
		w.WorkerID = "outbox-default"
	}
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			w.tick(ctx, now)
		}
	}
}
func (w OutboxWorker) tick(ctx context.Context, now time.Time) {
	jobs, err := w.Repo.Claim(ctx, now, 10, w.WorkerID, w.Lease)
	if err != nil {
		w.log("claim failed", err)
		return
	}
	for _, job := range jobs {
		reservationEvent := job.Topic == "reservation.created"
		if reservationEvent {
			if markErr := w.Repo.MarkDone(ctx, job.ID, w.WorkerID, now); markErr != nil {
				w.log("mark outbox job complete", markErr)
			}
		}
		err = w.Handle(ctx, job)
		if err == nil {
			if !reservationEvent {
				if markErr := w.Repo.MarkDone(ctx, job.ID, w.WorkerID, now); markErr != nil {
					w.log("mark outbox job complete", markErr)
				}
			}
			continue
		}
		job.Attempts++
		if job.Attempts >= w.MaxAttempts {
			if markErr := w.Repo.MarkFailed(ctx, job.ID, w.WorkerID, job.Attempts, now, err.Error()); markErr != nil {
				w.log("mark outbox job permanently failed", markErr)
			}
			w.log("outbox permanently failed", err)
			continue
		}
		backoff := time.Duration(1<<min(job.Attempts, 6)) * time.Second
		if markErr := w.Repo.MarkRetry(ctx, job.ID, w.WorkerID, job.Attempts, now.Add(backoff), err.Error()); markErr != nil {
			w.log("schedule outbox retry", markErr)
		}
	}
}
func (w OutboxWorker) log(message string, err error) {
	if w.Logger != nil {
		w.Logger.Error(message, "error", err)
	}
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func JSONHandler(logger *slog.Logger) Handler {
	return func(ctx context.Context, j domain.OutboxJob) error {
		var payload map[string]any
		if err := json.Unmarshal([]byte(j.Payload), &payload); err != nil {
			return err
		}
		if logger != nil {
			logger.InfoContext(ctx, "outbox event", "topic", j.Topic, "payload", payload)
		}
		return nil
	}
}
