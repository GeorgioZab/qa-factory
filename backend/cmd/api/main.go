// Команда api — API Service QA Factory (контейнер C4 из ЛР №2).
//
// Переменные окружения:
//
//	DATABASE_URL    postgres://... (обязательно)
//	AMQP_URL        amqp://...     (обязательно)
//	HTTP_ADDR       адрес HTTP-сервера, по умолчанию :8080
//	DEV_TOKENS      токены для локального запуска: token=id:email:role,...
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GeorgioZab/qa-factory/backend/internal/httpapi"
	"github.com/GeorgioZab/qa-factory/backend/internal/outbox"
	"github.com/GeorgioZab/qa-factory/backend/internal/rabbitmq"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/postgres"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("api остановлен с ошибкой", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, mustEnv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		return err
	}

	tokens, err := httpapi.ParseStaticTokens(os.Getenv("DEV_TOKENS"))
	if err != nil {
		return err
	}

	// Точка сборки (composition root): здесь выбираются конкретные реализации портов.
	store := postgres.New(pool)
	publisher := rabbitmq.NewPublisher(mustEnv("AMQP_URL"))
	defer publisher.Close()
	go outbox.NewRelay(store, publisher, time.Second, log).Run(ctx)

	handler := httpapi.NewHandler(httpapi.Deps{
		Reviews:  review.NewService(store),
		Findings: store,
		Auth:     tokens,
		Log:      log,
	})
	srv := &http.Server{Addr: envOr("HTTP_ADDR", ":8080"), Handler: handler, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	log.Info("api запущен", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		slog.Error("не задана переменная окружения", "key", key)
		os.Exit(1)
	}
	return v
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
