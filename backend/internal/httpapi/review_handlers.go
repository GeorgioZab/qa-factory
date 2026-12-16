package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

// Review Controller: HTTP-слой UC-14. Разбирает запрос, вызывает сервис, отдаёт ответ — правил здесь нет.

type findingDTO struct {
	ID       int64                `json:"id"`
	Title    string               `json:"title"`
	Steps    string               `json:"steps"`
	Expected string               `json:"expected"`
	Actual   string               `json:"actual"`
	Status   domain.FindingStatus `json:"status"`
}

type decisionRequest struct {
	Decision    domain.DecisionKind `json:"decision"`
	Reason      string              `json:"reason"`
	EditedTitle string              `json:"edited_title"`
}

func (s *server) listFindings(w http.ResponseWriter, r *http.Request) {
	runID, err := pathID(r, "runID")
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	findings, err := s.findings.ListFindings(r.Context(), runID)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	out := make([]findingDTO, 0, len(findings))
	for _, f := range findings {
		out = append(out, findingDTO{f.ID, f.Title, f.Steps, f.Expected, f.Actual, f.Status})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) decide(w http.ResponseWriter, r *http.Request) {
	runID, err := pathID(r, "runID")
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	findingID, err := pathID(r, "findingID")
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	var req decisionRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "BadRequest", "некорректный JSON: "+err.Error())
		return
	}
	cmd := domain.DecisionCommand{Kind: req.Decision, Reason: req.Reason, EditedTitle: req.EditedTitle}
	res, err := s.reviews.Decide(r.Context(), runID, findingID, cmd, reviewerFrom(r.Context()))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: некорректный %s %q", domain.ErrNotFound, name, r.PathValue(name))
	}
	return id, nil
}
