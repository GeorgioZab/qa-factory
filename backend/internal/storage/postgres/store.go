// Package postgres — реализация портов на PostgreSQL 16 (pgx/v5).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
	"github.com/GeorgioZab/qa-factory/backend/internal/outbox"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
	"github.com/GeorgioZab/qa-factory/backend/migrations"
)

// Migrate применяет встроенные миграции.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	goose.SetBaseFS(migrations.FS)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.UpContext(ctx, db, ".")
}

// Store реализует review.Transactor, review.FindingLister и outbox.Store.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) InTx(ctx context.Context, fn func(review.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(txStore{tx: tx}) })
}

const selectFinding = `SELECT id, run_id, title, steps, expected, actual, status FROM finding`

// scanFinding — единственное место, где строка таблицы превращается в доменный объект (DRY).
func scanFinding(row pgx.Row) (domain.Finding, error) {
	var f domain.Finding
	err := row.Scan(&f.ID, &f.RunID, &f.Title, &f.Steps, &f.Expected, &f.Actual, &f.Status)
	return f, err
}

func (s *Store) ListFindings(ctx context.Context, runID int64) ([]domain.Finding, error) {
	rows, err := s.pool.Query(ctx, selectFinding+` WHERE run_id = $1 ORDER BY id`, runID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Finding, error) { return scanFinding(row) })
}

func (s *Store) PublishPending(ctx context.Context, limit int, publish func(outbox.Message) error) (int, error) {
	sent := 0
	var publishErr error
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// SKIP LOCKED: несколько экземпляров API не отправят одно сообщение одновременно.
		rows, err := tx.Query(ctx, `SELECT id, queue, type, payload FROM outbox
			WHERE published_at IS NULL ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED`, limit)
		if err != nil {
			return err
		}
		msgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (outbox.Message, error) {
			var m outbox.Message
			return m, row.Scan(&m.ID, &m.Queue, &m.Type, &m.Payload)
		})
		if err != nil {
			return err
		}
		var ids []int64
		for _, m := range msgs {
			if publishErr = publish(m); publishErr != nil {
				break
			}
			ids = append(ids, m.ID)
		}
		if len(ids) == 0 {
			return nil
		}
		sent = len(ids)
		_, err = tx.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = ANY($1)`, ids)
		return err
	})
	if err != nil {
		return 0, err
	}
	return sent, publishErr
}

// txStore реализует review.Tx внутри одной транзакции.
type txStore struct {
	tx pgx.Tx
}

func notFound(err error, what string, id int64) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %s %d", domain.ErrNotFound, what, id)
	}
	return err
}

func (t txStore) GetRun(ctx context.Context, runID int64) (domain.PipelineRun, error) {
	var r domain.PipelineRun
	err := t.tx.QueryRow(ctx, `SELECT r.id, t.jira_key, r.state
		FROM pipeline_run r JOIN ticket t ON t.id = r.ticket_id WHERE r.id = $1`, runID).
		Scan(&r.ID, &r.TicketKey, &r.State)
	return r, notFound(err, "прогон", runID)
}

func (t txStore) LockFinding(ctx context.Context, runID, findingID int64) (domain.Finding, error) {
	f, err := scanFinding(t.tx.QueryRow(ctx, selectFinding+` WHERE id = $1 AND run_id = $2 FOR UPDATE`, findingID, runID))
	return f, notFound(err, "находка", findingID)
}

func (t txStore) SaveDecision(ctx context.Context, f domain.Finding, d domain.ReviewDecision) error {
	if _, err := t.tx.Exec(ctx, `UPDATE finding SET status = $2, title = $3 WHERE id = $1`, f.ID, f.Status, f.Title); err != nil {
		return err
	}
	_, err := t.tx.Exec(ctx, `INSERT INTO review_decision (finding_id, reviewer_id, decision, reason, decided_at)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5)`, d.FindingID, d.ReviewerID, d.Kind, d.Reason, d.DecidedAt)
	return err
}

func (t txStore) CountPending(ctx context.Context, runID int64) (int, error) {
	// KISS: один COUNT в базе вместо загрузки всех находок.
	var n int
	err := t.tx.QueryRow(ctx, `SELECT count(*) FROM finding WHERE run_id = $1 AND status = 'draft'`, runID).Scan(&n)
	return n, err
}

func (t txStore) Enqueue(ctx context.Context, queue, msgType string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = t.tx.Exec(ctx, `INSERT INTO outbox (queue, type, payload) VALUES ($1, $2, $3)`, queue, msgType, body)
	return err
}
