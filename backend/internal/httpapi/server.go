// Package httpapi — HTTP-слой API Service.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
)

// Decider — то, что обработчику нужно от прикладного слоя (реализует review.Service).
type Decider interface {
	Decide(ctx context.Context, runID, findingID int64, cmd domain.DecisionCommand, by domain.Reviewer) (review.Result, error)
}

type Deps struct {
	Reviews  Decider
	Findings review.FindingLister
	Auth     TokenVerifier
	Log      *slog.Logger
}

type server struct {
	reviews  Decider
	findings review.FindingLister
	log      *slog.Logger
}

func NewHandler(d Deps) http.Handler {
	s := &server{reviews: d.Reviews, findings: d.Findings, log: d.Log}
	reviewers := []domain.Role{domain.RoleQA, domain.RoleLead}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/runs/{runID}/findings", requireRole(d.Auth, reviewers, s.listFindings))
	mux.HandleFunc("POST /api/runs/{runID}/findings/{findingID}/decision", requireRole(d.Auth, reviewers, s.decide))
	return mux
}
