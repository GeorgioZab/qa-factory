package postgres_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/outbox"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/postgres"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/storagetest"
)

// freshDB пересоздаёт схему в тестовой базе, применяет миграции и демо-данные.
// Тест пропускается, если TEST_DATABASE_URL не задан.
func freshDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан — интеграционный тест пропущен")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := devdata.SeedPostgres(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestContract(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) storagetest.Store { return postgres.New(freshDB(t)) })
}

func TestOutboxPublishesOnlyAfterCommit(t *testing.T) {
	ctx := context.Background()
	store := postgres.New(freshDB(t))
	err := store.InTx(ctx, func(tx review.Tx) error {
		return tx.Enqueue(ctx, "pipeline.commands", "pipeline.resume", map[string]int64{"run_id": 1})
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []outbox.Message
	n, err := store.PublishPending(ctx, 10, func(m outbox.Message) error { got = append(got, m); return nil })
	if err != nil || n != 1 || got[0].Type != "pipeline.resume" {
		t.Fatalf("PublishPending: n=%d err=%v msgs=%+v", n, err, got)
	}
	n, _ = store.PublishPending(ctx, 10, func(outbox.Message) error { t.Fatal("сообщение ушло повторно"); return nil })
	if n != 0 {
		t.Fatalf("повторная отправка: %d", n)
	}
}
