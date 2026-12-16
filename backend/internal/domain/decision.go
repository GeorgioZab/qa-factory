package domain

import (
	"fmt"
	"strings"
	"time"
)

// DecisionPolicy — контракт для всех видов решения (LSP).
//
// Apply переводит черновик в итоговый статус и возвращает факт решения для той же находки.
// Возвращает только доменные ошибки: ErrAlreadyDecided (не черновик) или ErrInvalidDecision (неверная команда).
type DecisionPolicy interface {
	Kind() DecisionKind
	Apply(f *Finding, cmd DecisionCommand, by Reviewer, now time.Time) (ReviewDecision, error)
}

type ConfirmPolicy struct{}

func (ConfirmPolicy) Kind() DecisionKind { return DecisionConfirm }

func (p ConfirmPolicy) Apply(f *Finding, cmd DecisionCommand, by Reviewer, now time.Time) (ReviewDecision, error) {
	if err := f.Confirm(cmd.EditedTitle); err != nil {
		return ReviewDecision{}, err
	}
	return ReviewDecision{FindingID: f.ID, ReviewerID: by.ID, Kind: p.Kind(), DecidedAt: now}, nil
}

type RejectPolicy struct{}

func (RejectPolicy) Kind() DecisionKind { return DecisionReject }

func (p RejectPolicy) Apply(f *Finding, cmd DecisionCommand, by Reviewer, now time.Time) (ReviewDecision, error) {
	if err := f.Reject(cmd.Reason); err != nil {
		return ReviewDecision{}, err
	}
	reason := strings.TrimSpace(cmd.Reason)
	return ReviewDecision{FindingID: f.ID, ReviewerID: by.ID, Kind: p.Kind(), Reason: reason, DecidedAt: now}, nil
}

// Policies — реестр политик по виду решения.
// Новый вид решения добавляется новой политикой; код ReviewService при этом не меняется (OCP).
type Policies struct {
	byKind map[DecisionKind]DecisionPolicy
}

func NewPolicies(policies ...DecisionPolicy) Policies {
	byKind := make(map[DecisionKind]DecisionPolicy, len(policies))
	for _, p := range policies {
		byKind[p.Kind()] = p
	}
	return Policies{byKind: byKind}
}

func DefaultPolicies() Policies { return NewPolicies(ConfirmPolicy{}, RejectPolicy{}) }

func (p Policies) For(kind DecisionKind) (DecisionPolicy, error) {
	policy, ok := p.byKind[kind]
	if !ok {
		return nil, fmt.Errorf("%w: неизвестный вид решения %q", ErrInvalidDecision, kind)
	}
	return policy, nil
}
