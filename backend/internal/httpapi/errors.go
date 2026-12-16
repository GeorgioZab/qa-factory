package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

// Единственное место, где доменные ошибки превращаются в HTTP-коды (DRY).
var statusByError = []struct {
	err    error
	status int
	code   string
}{
	{domain.ErrNotFound, http.StatusNotFound, "NotFound"},
	{domain.ErrInvalidState, http.StatusConflict, "InvalidState"},
	{domain.ErrAlreadyDecided, http.StatusConflict, "AlreadyDecided"},
	{domain.ErrInvalidDecision, http.StatusUnprocessableEntity, "InvalidDecision"},
}

type problem struct {
	Error  string `json:"error"`
	Detail string `json:"detail"`
}

func writeError(w http.ResponseWriter, log *slog.Logger, err error) {
	for _, m := range statusByError {
		if errors.Is(err, m.err) {
			writeProblem(w, m.status, m.code, err.Error())
			return
		}
	}
	log.Error("внутренняя ошибка", "err", err)
	writeProblem(w, http.StatusInternalServerError, "Internal", "внутренняя ошибка сервера")
}

func writeProblem(w http.ResponseWriter, status int, code, detail string) {
	writeJSON(w, status, problem{Error: code, Detail: detail})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
