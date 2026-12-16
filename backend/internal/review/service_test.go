package review_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/memory"
)

var ctx = context.Background()

func newService(opts ...review.Option) (*review.Service, *memory.Store) {
	store := memory.New(devdata.Runs, devdata.Findings)
	return review.NewService(store, opts...), store
}

func TestLastDecisionEnqueuesResume(t *testing.T) {
	svc, store := newService()
	res, err := svc.Decide(ctx, 1, 10, domain.DecisionCommand{Kind: domain.DecisionConfirm}, devdata.QA)
	if err != nil || res.PipelineResumed || res.PendingFindings != 1 {
		t.Fatalf("первое решение: %+v, %v", res, err)
	}
	if len(store.Outbox()) != 0 {
		t.Fatal("команда ушла раньше времени")
	}
	res, err = svc.Decide(ctx, 1, 11, domain.DecisionCommand{Kind: domain.DecisionReject, Reason: "так задумано"}, devdata.QA)
	if err != nil || !res.PipelineResumed || res.Status != domain.FindingRejected {
		t.Fatalf("последнее решение: %+v, %v", res, err)
	}
	msgs := store.Outbox()
	var cmd domain.ResumePipeline
	if len(msgs) != 1 || json.Unmarshal(msgs[0].Payload, &cmd) != nil || cmd.RunID != 1 || msgs[0].Queue != domain.PipelineCommandsQueue {
		t.Fatalf("outbox: %+v", msgs)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name             string
		runID, findingID int64
		cmd              domain.DecisionCommand
		want             error
	}{
		{"нет прогона", 999, 10, domain.DecisionCommand{Kind: domain.DecisionConfirm}, domain.ErrNotFound},
		{"прогон ещё идёт", 2, 20, domain.DecisionCommand{Kind: domain.DecisionConfirm}, domain.ErrInvalidState},
		{"находка чужого прогона", 1, 20, domain.DecisionCommand{Kind: domain.DecisionConfirm}, domain.ErrNotFound},
		{"отклонение без причины", 1, 11, domain.DecisionCommand{Kind: domain.DecisionReject}, domain.ErrInvalidDecision},
		{"неизвестный вид решения", 1, 11, domain.DecisionCommand{Kind: "maybe"}, domain.ErrInvalidDecision},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newService()
			if _, err := svc.Decide(ctx, tt.runID, tt.findingID, tt.cmd, devdata.QA); !errors.Is(err, tt.want) {
				t.Fatalf("ожидали %v, получили %v", tt.want, err)
			}
		})
	}
}

func TestSecondDecisionIsRejected(t *testing.T) {
	svc, _ := newService()
	if _, err := svc.Decide(ctx, 1, 10, domain.DecisionCommand{Kind: domain.DecisionConfirm}, devdata.QA); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Decide(ctx, 1, 10, domain.DecisionCommand{Kind: domain.DecisionReject, Reason: "передумал"}, devdata.QA)
	if !errors.Is(err, domain.ErrAlreadyDecided) {
		t.Fatalf("ожидали ErrAlreadyDecided, получили %v", err)
	}
}

// signedConfirm — пример расширения (OCP): своя политика подставляется без правки Service.
type signedConfirm struct{}

func (signedConfirm) Kind() domain.DecisionKind { return domain.DecisionConfirm }
func (signedConfirm) Apply(f *domain.Finding, _ domain.DecisionCommand, by domain.Reviewer, now time.Time) (domain.ReviewDecision, error) {
	if err := f.Confirm("[" + by.Email + "] " + f.Title); err != nil {
		return domain.ReviewDecision{}, err
	}
	return domain.ReviewDecision{FindingID: f.ID, ReviewerID: by.ID, Kind: domain.DecisionConfirm, DecidedAt: now}, nil
}

func TestCustomPolicyWithoutChangingService(t *testing.T) {
	fixed := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	svc, store := newService(
		review.WithPolicies(domain.NewPolicies(signedConfirm{}, domain.RejectPolicy{})),
		review.WithClock(func() time.Time { return fixed }),
	)
	if _, err := svc.Decide(ctx, 1, 10, domain.DecisionCommand{Kind: domain.DecisionConfirm}, devdata.QA); err != nil {
		t.Fatal(err)
	}
	list, _ := store.ListFindings(ctx, 1)
	if list[0].Title != "[qa@example.com] Кнопка «Опубликовать» не активна после сохранения" {
		t.Fatalf("заголовок %q", list[0].Title)
	}
}
