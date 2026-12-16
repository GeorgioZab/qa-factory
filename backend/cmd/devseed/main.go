// Команда devseed применяет миграции и заливает демо-данные: DATABASE_URL=... go run ./cmd/devseed
package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/postgres"
)

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		log.Fatal(err)
	}
	if err := devdata.SeedPostgres(ctx, pool); err != nil {
		log.Fatal(err)
	}
	log.Println("демо-данные загружены: прогон 1 ждёт решения QA, прогон 2 ещё идёт")
}
