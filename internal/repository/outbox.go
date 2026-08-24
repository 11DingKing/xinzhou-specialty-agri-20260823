package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"time"
)

type OutboxRepository struct{ DB *sql.DB }

func (r OutboxRepository) Enqueue(ctx context.Context, tx *sql.Tx, j domain.OutboxJob) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO outbox_jobs(id,topic,payload,attempts,available_at,created_at) VALUES(?,?,?,?,?,?)", j.ID, j.Topic, j.Payload, j.Attempts, strTime(j.AvailableAt), strTime(j.CreatedAt))
	return err
}

func (r OutboxRepository) Claim(ctx context.Context, now time.Time, limit int, owner string, lease time.Duration) ([]domain.OutboxJob, error) {
	if owner == "" {
		return nil, domain.ErrInvalid
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	if lease <= 0 {
		lease = 30 * time.Second
	}
	rows, err := r.DB.QueryContext(ctx, `
		UPDATE outbox_jobs
		SET lease_owner = ?, lease_until = ?
		WHERE id IN (
			SELECT id FROM outbox_jobs
			WHERE processed_at IS NULL
			  AND terminal_at IS NULL
			  AND available_at <= ?
			  AND (lease_until IS NULL OR lease_until <= ?)
			ORDER BY available_at, id
			LIMIT ?
		)
		RETURNING id, topic, payload, attempts, available_at, COALESCE(last_error,''), created_at`,
		owner, strTime(now.Add(lease)), strTime(now), strTime(now), limit)
	if err != nil {
		return nil, fmt.Errorf("claim outbox jobs: %w", err)
	}
	defer rows.Close()
	out := make([]domain.OutboxJob, 0, limit)
	for rows.Next() {
		var job domain.OutboxJob
		var available, created string
		if err := rows.Scan(&job.ID, &job.Topic, &job.Payload, &job.Attempts, &available, &job.LastError, &created); err != nil {
			return nil, fmt.Errorf("scan claimed outbox job: %w", err)
		}
		job.AvailableAt = parseTime(available)
		job.CreatedAt = parseTime(created)
		out = append(out, job)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate claimed outbox jobs: %w", err)
	}
	return out, nil
}

func (r OutboxRepository) MarkDone(ctx context.Context, id, owner string, at time.Time) error {
	result, err := r.DB.ExecContext(ctx, `UPDATE outbox_jobs
		SET processed_at=?, lease_owner='', lease_until=NULL
		WHERE id=? AND lease_owner=? AND processed_at IS NULL AND terminal_at IS NULL`, strTime(at), id, owner)
	return outboxMutationResult(result, err)
}

func (r OutboxRepository) MarkRetry(ctx context.Context, id, owner string, attempts int, next time.Time, lastErr string) error {
	result, err := r.DB.ExecContext(ctx, `UPDATE outbox_jobs
		SET attempts=?, available_at=?, last_error=?, lease_owner='', lease_until=NULL
		WHERE id=? AND lease_owner=? AND processed_at IS NULL AND terminal_at IS NULL`, attempts, strTime(next), lastErr, id, owner)
	return outboxMutationResult(result, err)
}

func (r OutboxRepository) MarkFailed(ctx context.Context, id, owner string, attempts int, at time.Time, lastErr string) error {
	result, err := r.DB.ExecContext(ctx, `UPDATE outbox_jobs
		SET attempts=?, last_error=?, terminal_at=?, lease_owner='', lease_until=NULL
		WHERE id=? AND lease_owner=? AND processed_at IS NULL AND terminal_at IS NULL`, attempts, lastErr, strTime(at), id, owner)
	return outboxMutationResult(result, err)
}

func outboxMutationResult(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return errors.Join(domain.ErrConflict, errors.New("outbox lease is not owned by this worker"))
	}
	return nil
}
