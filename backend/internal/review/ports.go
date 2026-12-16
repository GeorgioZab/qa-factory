// Package review — прикладной слой варианта использования UC-14 [FR-14] «Подтверждение баг-репорта».
package review

import (
	"context"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

// Узкие порты (ISP). Реализации — в storage/postgres (работа) и storage/memory (тесты).

type RunReader interface {
	// GetRun возвращает domain.ErrNotFound, если прогона нет.
	GetRun(ctx context.Context, runID int64) (domain.PipelineRun, error)
}

type FindingLocker interface {
	// LockFinding читает находку прогона и блокирует её до конца транзакции,
	// чтобы два QA-инженера не приняли решение одновременно. domain.ErrNotFound, если находки нет.
	LockFinding(ctx context.Context, runID, findingID int64) (domain.Finding, error)
}

type DecisionWriter interface {
	SaveDecision(ctx context.Context, f domain.Finding, d domain.ReviewDecision) error
	CountPending(ctx context.Context, runID int64) (int, error)
}

type Outbox interface {
	// Enqueue кладёт сообщение в таблицу outbox в той же транзакции;
	// в RabbitMQ его отправит outbox.Relay после фиксации.
	Enqueue(ctx context.Context, queue, msgType string, payload any) error
}

// Tx — всё, что вариант использования может делать внутри одной транзакции.
type Tx interface {
	RunReader
	FindingLocker
	DecisionWriter
	Outbox
}

// Transactor выполняет fn в транзакции: nil — фиксирует, ошибка — откатывает всё.
type Transactor interface {
	InTx(ctx context.Context, fn func(tx Tx) error) error
}

// FindingLister — только чтение, для экрана со списком черновиков.
type FindingLister interface {
	ListFindings(ctx context.Context, runID int64) ([]domain.Finding, error)
}
