package rabbitmq_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
	"github.com/GeorgioZab/qa-factory/backend/internal/outbox"
	"github.com/GeorgioZab/qa-factory/backend/internal/rabbitmq"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/postgres"
)

// Сквозной сценарий UC-14 на настоящих PostgreSQL и RabbitMQ:
// два решения QA → команда в outbox → relay → сообщение в очереди pipeline.commands.
func TestReviewResumesPipelineThroughRabbit(t *testing.T) {
	dbURL, amqpURL := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_AMQP_URL")
	if dbURL == "" || amqpURL == "" {
		t.Skip("нужны TEST_DATABASE_URL и TEST_AMQP_URL")
	}
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := devdata.SeedPostgres(ctx, pool); err != nil {
		t.Fatal(err)
	}

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ch, _ := conn.Channel()
	if _, err := ch.QueueDeclare(domain.PipelineCommandsQueue, true, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	_, _ = ch.QueuePurge(domain.PipelineCommandsQueue, false)

	store := postgres.New(pool)
	svc := review.NewService(store)
	pub := rabbitmq.NewPublisher(amqpURL)
	defer pub.Close()
	relay := outbox.NewRelay(store, pub, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := svc.Decide(ctx, 1, 10, domain.DecisionCommand{Kind: domain.DecisionConfirm}, devdata.QA); err != nil {
		t.Fatal(err)
	}
	if n, _ := relay.Flush(ctx); n != 0 {
		t.Fatalf("после первого решения отправлено %d сообщений, ожидали 0", n)
	}
	res, err := svc.Decide(ctx, 1, 11, domain.DecisionCommand{Kind: domain.DecisionReject, Reason: "так задумано"}, devdata.QA)
	if err != nil || !res.PipelineResumed {
		t.Fatalf("последнее решение: %+v, %v", res, err)
	}
	if n, err := relay.Flush(ctx); n != 1 || err != nil {
		t.Fatalf("relay: n=%d err=%v", n, err)
	}

	msg, ok, err := ch.Get(domain.PipelineCommandsQueue, true)
	if err != nil || !ok {
		t.Fatalf("сообщения в очереди нет: ok=%v err=%v", ok, err)
	}
	var cmd domain.ResumePipeline
	if err := json.Unmarshal(msg.Body, &cmd); err != nil || cmd.RunID != 1 || msg.Type != "pipeline.resume" {
		t.Fatalf("сообщение: type=%q body=%s", msg.Type, msg.Body)
	}
	t.Logf("из очереди %s: type=%s body=%s", domain.PipelineCommandsQueue, msg.Type, msg.Body)
}
