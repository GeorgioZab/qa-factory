package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

func draft() *domain.Finding {
	return &domain.Finding{ID: 1, RunID: 1, Title: "Кнопка не активна", Status: domain.FindingDraft}
}

func TestFindingRules(t *testing.T) {
	tests := []struct {
		name    string
		act     func(f *domain.Finding) error
		wantErr error
		want    domain.FindingStatus
	}{
		{"подтверждение черновика", func(f *domain.Finding) error { return f.Confirm("") }, nil, domain.FindingConfirmed},
		{"отклонение с причиной", func(f *domain.Finding) error { return f.Reject("так задумано") }, nil, domain.FindingRejected},
		{"отклонение без причины", func(f *domain.Finding) error { return f.Reject("   ") }, domain.ErrInvalidDecision, domain.FindingDraft},
		{"повторное решение", func(f *domain.Finding) error {
			_ = f.Confirm("")
			return f.Reject("передумал")
		}, domain.ErrAlreadyDecided, domain.FindingConfirmed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := draft()
			err := tt.act(f)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ошибка %v, ожидали %v", err, tt.wantErr)
			}
			if f.Status != tt.want {
				t.Fatalf("статус %q, ожидали %q", f.Status, tt.want)
			}
		})
	}
}

func TestConfirmWithEditedTitle(t *testing.T) {
	f := draft()
	if err := f.Confirm("  Кнопка «Опубликовать» неактивна "); err != nil {
		t.Fatal(err)
	}
	if f.Title != "Кнопка «Опубликовать» неактивна" {
		t.Fatalf("заголовок %q", f.Title)
	}
}

func TestRunMustAwaitReview(t *testing.T) {
	run := domain.PipelineRun{ID: 1, State: domain.RunExecuted}
	if err := run.EnsureAwaitingReview(); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("ожидали ErrInvalidState, получили %v", err)
	}
	run.State = domain.RunAwaitingHuman
	if err := run.EnsureAwaitingReview(); err != nil {
		t.Fatal(err)
	}
}

func TestPoliciesUnknownKind(t *testing.T) {
	_, err := domain.DefaultPolicies().For("maybe")
	if !errors.Is(err, domain.ErrInvalidDecision) {
		t.Fatalf("ожидали ErrInvalidDecision, получили %v", err)
	}
}

func TestRejectPolicyKeepsTrimmedReason(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	d, err := domain.RejectPolicy{}.Apply(draft(), domain.DecisionCommand{Kind: domain.DecisionReject, Reason: " дубль "},
		domain.Reviewer{ID: 7}, now)
	if err != nil {
		t.Fatal(err)
	}
	if d.Reason != "дубль" || d.ReviewerID != 7 || !d.DecidedAt.Equal(now) {
		t.Fatalf("неожиданное решение %+v", d)
	}
}
