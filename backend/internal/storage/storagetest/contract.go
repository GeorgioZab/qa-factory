// Package storagetest — общий контракт для всех реализаций хранилища (LSP).
// Каждая реализация вызывает Run из своих тестов; поведение обязано совпадать.
package storagetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
)

// Store — то, что проверяется контрактом.
type Store interface {
	review.Transactor
	review.FindingLister
}

// Run прогоняет контракт. newStore возвращает хранилище с данными из devdata.
func Run(t *testing.T, newStore func(t *testing.T) Store) {
	ctx := context.Background()

	t.Run("прогон и находка читаются, чужие — нет", func(t *testing.T) {
		s := newStore(t)
		err := s.InTx(ctx, func(tx review.Tx) error {
			run, err := tx.GetRun(ctx, devdata.AwaitingRunID)
			if err != nil || run.State != domain.RunAwaitingHuman || run.TicketKey != "SB-1234" {
				t.Fatalf("GetRun: %+v, %v", run, err)
			}
			if _, err := tx.GetRun(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("GetRun(999): ожидали ErrNotFound, получили %v", err)
			}
			if _, err := tx.LockFinding(ctx, devdata.AwaitingRunID, 20); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("находка чужого прогона: ожидали ErrNotFound, получили %v", err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("решение уменьшает число черновиков", func(t *testing.T) {
		s := newStore(t)
		err := s.InTx(ctx, func(tx review.Tx) error {
			if n, _ := tx.CountPending(ctx, devdata.AwaitingRunID); n != 2 {
				t.Fatalf("до решения: %d черновиков, ожидали 2", n)
			}
			f, err := tx.LockFinding(ctx, devdata.AwaitingRunID, 10)
			if err != nil {
				return err
			}
			_ = f.Confirm("")
			return tx.SaveDecision(ctx, f, domain.ReviewDecision{FindingID: 10, ReviewerID: 1, Kind: domain.DecisionConfirm, DecidedAt: time.Now()})
		})
		if err != nil {
			t.Fatal(err)
		}
		list, _ := s.ListFindings(ctx, devdata.AwaitingRunID)
		if len(list) != 2 || list[0].ID != 10 || list[0].Status != domain.FindingConfirmed {
			t.Fatalf("после решения: %+v", list)
		}
	})

	t.Run("ошибка внутри транзакции откатывает всё", func(t *testing.T) {
		s := newStore(t)
		boom := errors.New("boom")
		err := s.InTx(ctx, func(tx review.Tx) error {
			f, _ := tx.LockFinding(ctx, devdata.AwaitingRunID, 11)
			_ = f.Reject("причина")
			if err := tx.SaveDecision(ctx, f, domain.ReviewDecision{FindingID: 11, ReviewerID: 1, Kind: domain.DecisionReject, Reason: "причина", DecidedAt: time.Now()}); err != nil {
				return err
			}
			if err := tx.Enqueue(ctx, "q", "t", map[string]int{"x": 1}); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("ожидали boom, получили %v", err)
		}
		list, _ := s.ListFindings(ctx, devdata.AwaitingRunID)
		if list[1].Status != domain.FindingDraft {
			t.Fatalf("решение не откатилось: %+v", list[1])
		}
	})
}
