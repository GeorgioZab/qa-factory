// Package memory — реализация портов в памяти для модульных тестов.
// Проходит те же контрактные тесты, что и storage/postgres (LSP), включая откат транзакции.
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
)

type Message struct {
	Queue   string
	Type    string
	Payload []byte
}

type Store struct {
	mu        sync.Mutex
	runs      map[int64]domain.PipelineRun
	findings  map[int64]domain.Finding
	decisions []domain.ReviewDecision
	outbox    []Message
}

func New(runs []domain.PipelineRun, findings []domain.Finding) *Store {
	s := &Store{runs: map[int64]domain.PipelineRun{}, findings: map[int64]domain.Finding{}}
	for _, r := range runs {
		s.runs[r.ID] = r
	}
	for _, f := range findings {
		s.findings[f.ID] = f
	}
	return s
}

// InTx работает на копии данных и подменяет оригинал, только если fn вернула nil.
func (s *Store) InTx(_ context.Context, fn func(review.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := &tx{
		runs:      s.runs,
		findings:  maps.Clone(s.findings),
		decisions: slices.Clone(s.decisions),
		outbox:    slices.Clone(s.outbox),
	}
	if err := fn(t); err != nil {
		return err
	}
	s.findings, s.decisions, s.outbox = t.findings, t.decisions, t.outbox
	return nil
}

func (s *Store) ListFindings(_ context.Context, runID int64) ([]domain.Finding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Finding
	for _, id := range slices.Sorted(maps.Keys(s.findings)) {
		if f := s.findings[id]; f.RunID == runID {
			out = append(out, f)
		}
	}
	return out, nil
}

// Outbox — отправленные в outbox сообщения (для проверок в тестах).
func (s *Store) Outbox() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.outbox)
}

type tx struct {
	runs      map[int64]domain.PipelineRun
	findings  map[int64]domain.Finding
	decisions []domain.ReviewDecision
	outbox    []Message
}

func (t *tx) GetRun(_ context.Context, runID int64) (domain.PipelineRun, error) {
	r, ok := t.runs[runID]
	if !ok {
		return r, fmt.Errorf("%w: прогон %d", domain.ErrNotFound, runID)
	}
	return r, nil
}

func (t *tx) LockFinding(_ context.Context, runID, findingID int64) (domain.Finding, error) {
	f, ok := t.findings[findingID]
	if !ok || f.RunID != runID {
		return domain.Finding{}, fmt.Errorf("%w: находка %d", domain.ErrNotFound, findingID)
	}
	return f, nil
}

func (t *tx) SaveDecision(_ context.Context, f domain.Finding, d domain.ReviewDecision) error {
	t.findings[f.ID] = f
	t.decisions = append(t.decisions, d)
	return nil
}

func (t *tx) CountPending(_ context.Context, runID int64) (int, error) {
	n := 0
	for _, f := range t.findings {
		if f.RunID == runID && f.Status == domain.FindingDraft {
			n++
		}
	}
	return n, nil
}

func (t *tx) Enqueue(_ context.Context, queue, msgType string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	t.outbox = append(t.outbox, Message{Queue: queue, Type: msgType, Payload: body})
	return nil
}
