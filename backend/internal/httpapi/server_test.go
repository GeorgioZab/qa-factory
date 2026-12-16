package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/httpapi"
	"github.com/GeorgioZab/qa-factory/backend/internal/review"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/memory"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	tokens, err := httpapi.ParseStaticTokens(devdata.Tokens)
	if err != nil {
		t.Fatal(err)
	}
	store := memory.New(devdata.Runs, devdata.Findings)
	srv := httptest.NewServer(httpapi.NewHandler(httpapi.Deps{
		Reviews:  review.NewService(store),
		Findings: store,
		Auth:     tokens,
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	}))
	t.Cleanup(srv.Close)
	return srv
}

func call(t *testing.T, srv *httptest.Server, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func TestDecisionHTTP(t *testing.T) {
	const url = "/api/runs/1/findings/11/decision"
	tests := []struct {
		name, path, token, body string
		status                  int
		errCode                 string
	}{
		{"без токена", url, "", `{"decision":"confirm"}`, 401, "Unauthorized"},
		{"чужая роль", url, "admin-token", `{"decision":"confirm"}`, 403, "Forbidden"},
		{"битый JSON", url, "qa-token", `{"decision":`, 400, "BadRequest"},
		{"лишнее поле", url, "qa-token", `{"decision":"confirm","x":1}`, 400, "BadRequest"},
		{"нет причины", url, "qa-token", `{"decision":"reject"}`, 422, "InvalidDecision"},
		{"прогон ещё идёт", "/api/runs/2/findings/20/decision", "qa-token", `{"decision":"confirm"}`, 409, "InvalidState"},
		{"нет прогона", "/api/runs/999/findings/1/decision", "qa-token", `{"decision":"confirm"}`, 404, "NotFound"},
		{"кривой id", "/api/runs/abc/findings/1/decision", "qa-token", `{"decision":"confirm"}`, 404, "NotFound"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := call(t, newServer(t), http.MethodPost, tt.path, tt.token, tt.body)
			if status != tt.status || body["error"] != tt.errCode {
				t.Fatalf("получили %d %v, ожидали %d %s", status, body, tt.status, tt.errCode)
			}
		})
	}
}

func TestHappyPathHTTP(t *testing.T) {
	srv := newServer(t)
	status, body := call(t, srv, http.MethodPost, "/api/runs/1/findings/10/decision", "qa-token", `{"decision":"confirm"}`)
	if status != 200 || body["status"] != "confirmed" || body["pipeline_resumed"] != false {
		t.Fatalf("первое решение: %d %v", status, body)
	}
	status, body = call(t, srv, http.MethodPost, "/api/runs/1/findings/10/decision", "qa-token", `{"decision":"reject","reason":"дубль"}`)
	if status != 409 || body["error"] != "AlreadyDecided" {
		t.Fatalf("повторное решение: %d %v", status, body)
	}
	status, body = call(t, srv, http.MethodPost, "/api/runs/1/findings/11/decision", "qa-token", `{"decision":"reject","reason":"так задумано"}`)
	if status != 200 || body["pipeline_resumed"] != true || body["pending_findings"] != float64(0) {
		t.Fatalf("последнее решение: %d %v", status, body)
	}
}

func TestListFindingsHTTP(t *testing.T) {
	srv := newServer(t)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/runs/1/findings", nil)
	req.Header.Set("Authorization", "Bearer qa-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var list []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil || len(list) != 2 || list[0]["status"] != "draft" {
		t.Fatalf("список: %v %v", list, err)
	}
}
