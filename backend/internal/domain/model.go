// Package domain — правила предметной области QA Factory. Без HTTP, SQL и брокеров.
package domain

import (
	"fmt"
	"strings"
	"time"
)

// RunState — состояние машины состояний конвейера (ЛР №1, ЛР №2).
type RunState string

const (
	RunNew                  RunState = "new"
	RunRequirementsAnalyzed RunState = "requirements_analyzed"
	RunEnvReady             RunState = "env_ready"
	RunTestCasesReady       RunState = "test_cases_ready"
	RunAutotestsReady       RunState = "autotests_ready"
	RunExecuted             RunState = "executed"
	RunResultsAnalyzed      RunState = "results_analyzed"
	RunAwaitingHuman        RunState = "awaiting_human"
	RunReported             RunState = "reported"
	RunBlocked              RunState = "blocked"
	RunFailed               RunState = "failed"
)

type FindingStatus string

const (
	FindingDraft     FindingStatus = "draft"
	FindingConfirmed FindingStatus = "confirmed"
	FindingRejected  FindingStatus = "rejected"
)

type DecisionKind string

const (
	DecisionConfirm DecisionKind = "confirm"
	DecisionReject  DecisionKind = "reject"
)

type Role string

const (
	RoleQA    Role = "qa"
	RoleLead  Role = "lead"
	RoleAdmin Role = "admin"
)

// Reviewer — кто принимает решение (из токена SSO).
type Reviewer struct {
	ID    int64
	Email string
	Role  Role
}

type PipelineRun struct {
	ID        int64
	TicketKey string
	State     RunState
}

// EnsureAwaitingReview: решения по баг-репортам принимаются, только когда конвейер ждёт человека.
func (r PipelineRun) EnsureAwaitingReview() error {
	if r.State != RunAwaitingHuman {
		return fmt.Errorf("%w: прогон %d в состоянии %q, а решения принимаются только в %q",
			ErrInvalidState, r.ID, r.State, RunAwaitingHuman)
	}
	return nil
}

// Finding — черновик баг-репорта, подготовленный агентом-аналитиком дефектов (FR-13).
type Finding struct {
	ID       int64
	RunID    int64
	Title    string
	Steps    string
	Expected string
	Actual   string
	Status   FindingStatus
}

func (f *Finding) Confirm(editedTitle string) error {
	if err := f.ensureDraft(); err != nil {
		return err
	}
	if t := strings.TrimSpace(editedTitle); t != "" {
		f.Title = t
	}
	f.Status = FindingConfirmed
	return nil
}

func (f *Finding) Reject(reason string) error {
	if err := f.ensureDraft(); err != nil {
		return err
	}
	if strings.TrimSpace(reason) == "" {
		// Причина обязательна: из неё считается точность баг-репортов (NFR-05).
		return fmt.Errorf("%w: при отклонении баг-репорта нужно указать причину", ErrInvalidDecision)
	}
	f.Status = FindingRejected
	return nil
}

func (f *Finding) ensureDraft() error {
	if f.Status != FindingDraft {
		return fmt.Errorf("%w: по находке %d уже принято решение %q", ErrAlreadyDecided, f.ID, f.Status)
	}
	return nil
}

// DecisionCommand — что прислал QA-инженер.
type DecisionCommand struct {
	Kind        DecisionKind
	Reason      string
	EditedTitle string
}

// ReviewDecision — факт принятого решения (таблица review_decision).
type ReviewDecision struct {
	FindingID  int64
	ReviewerID int64
	Kind       DecisionKind
	Reason     string
	DecidedAt  time.Time
}

// ResumePipeline — команда оркестратору продолжить конвейер (создать баги в Jira, итоговый комментарий).
type ResumePipeline struct {
	RunID  int64  `json:"run_id"`
	Reason string `json:"reason"`
}

const PipelineCommandsQueue = "pipeline.commands"
