package review

import (
	"context"
	"time"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

// Result — итог решения для ответа клиенту.
type Result struct {
	FindingID       int64                `json:"finding_id"`
	Status          domain.FindingStatus `json:"status"`
	PendingFindings int                  `json:"pending_findings"`
	PipelineResumed bool                 `json:"pipeline_resumed"`
}

// Service применяет решение QA к черновику баг-репорта и, когда решены все, возобновляет конвейер.
// Зависит только от портов (DIP): ни SQL, ни HTTP, ни RabbitMQ здесь нет.
type Service struct {
	tx       Transactor
	policies domain.Policies
	now      func() time.Time
}

type Option func(*Service)

func WithPolicies(p domain.Policies) Option { return func(s *Service) { s.policies = p } }
func WithClock(now func() time.Time) Option { return func(s *Service) { s.now = now } }

func NewService(tx Transactor, opts ...Option) *Service {
	s := &Service{tx: tx, policies: domain.DefaultPolicies(), now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Service) Decide(ctx context.Context, runID, findingID int64, cmd domain.DecisionCommand, by domain.Reviewer) (Result, error) {
	var res Result
	err := s.tx.InTx(ctx, func(tx Tx) error {
		run, err := tx.GetRun(ctx, runID)
		if err != nil {
			return err
		}
		if err := run.EnsureAwaitingReview(); err != nil {
			return err
		}

		finding, err := tx.LockFinding(ctx, runID, findingID)
		if err != nil {
			return err
		}
		policy, err := s.policies.For(cmd.Kind)
		if err != nil {
			return err
		}
		decision, err := policy.Apply(&finding, cmd, by, s.now().UTC())
		if err != nil {
			return err
		}
		if err := tx.SaveDecision(ctx, finding, decision); err != nil {
			return err
		}

		pending, err := tx.CountPending(ctx, runID)
		if err != nil {
			return err
		}
		resumed := pending == 0
		if resumed {
			// Команда попадает в outbox в той же транзакции, что и решение:
			// либо сохранится и то и другое, либо ничего (NFR-03).
			cmd := domain.ResumePipeline{RunID: runID, Reason: "review_completed"}
			if err := tx.Enqueue(ctx, domain.PipelineCommandsQueue, "pipeline.resume", cmd); err != nil {
				return err
			}
		}
		res = Result{FindingID: finding.ID, Status: finding.Status, PendingFindings: pending, PipelineResumed: resumed}
		return nil
	})
	return res, err
}
