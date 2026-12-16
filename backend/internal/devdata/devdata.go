// Package devdata — демонстрационные данные: один прогон ждёт решения QA, второй ещё идёт.
// Описаны один раз и используются в cmd/devseed, в тестах на памяти и на PostgreSQL (DRY).
package devdata

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

const (
	AwaitingRunID int64 = 1
	RunningRunID  int64 = 2
	// Tokens — значение DEV_TOKENS для локального запуска.
	Tokens = "qa-token=1:qa@example.com:qa,admin-token=2:admin@example.com:admin"
)

var (
	QA = domain.Reviewer{ID: 1, Email: "qa@example.com", Role: domain.RoleQA}

	Runs = []domain.PipelineRun{
		{ID: AwaitingRunID, TicketKey: "SB-1234", State: domain.RunAwaitingHuman},
		{ID: RunningRunID, TicketKey: "SB-1240", State: domain.RunExecuted},
	}

	Findings = []domain.Finding{
		{ID: 10, RunID: AwaitingRunID, Title: "Кнопка «Опубликовать» не активна после сохранения",
			Steps:    "1. Открыть редактор\n2. Изменить текст\n3. Нажать «Сохранить»",
			Expected: "Кнопка «Опубликовать» активна", Actual: "Кнопка серая, клик не работает", Status: domain.FindingDraft},
		{ID: 11, RunID: AwaitingRunID, Title: "Сдвиг вёрстки шапки на ширине 375px",
			Steps: "1. Открыть сайт на ширине 375px", Expected: "Шапка в одну строку", Actual: "Логотип переносится",
			Status: domain.FindingDraft},
		{ID: 20, RunID: RunningRunID, Title: "Галерея не листается свайпом",
			Steps: "1. Открыть галерею на телефоне", Expected: "Свайп листает", Actual: "Ничего не происходит",
			Status: domain.FindingDraft},
	}
)

// SeedPostgres заливает демо-данные; повторный запуск ничего не дублирует.
func SeedPostgres(ctx context.Context, pool *pgxpool.Pool) error {
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO app_user (id, sso_subject, email, role) VALUES
			(1, 'sso|qa', 'qa@example.com', 'qa'), (2, 'sso|admin', 'admin@example.com', 'admin')
			ON CONFLICT DO NOTHING`, nil},
		{`INSERT INTO ticket (id, jira_key, title) VALUES
			(1, 'SB-1234', 'Кнопка «Опубликовать» в редакторе сайта'), (2, 'SB-1240', 'Новый блок «Галерея»')
			ON CONFLICT DO NOTHING`, nil},
	}
	for _, r := range Runs {
		stmts = append(stmts, struct {
			sql  string
			args []any
		}{`INSERT INTO pipeline_run (id, ticket_id, state) VALUES ($1, $1, $2) ON CONFLICT DO NOTHING`, []any{r.ID, r.State}})
	}
	for _, f := range Findings {
		stmts = append(stmts, struct {
			sql  string
			args []any
		}{`INSERT INTO finding (id, run_id, kind, title, steps, expected, actual, status)
			VALUES ($1, $2, 'product_bug', $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`,
			[]any{f.ID, f.RunID, f.Title, f.Steps, f.Expected, f.Actual, f.Status}})
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, s := range stmts {
		if _, err := tx.Exec(ctx, s.sql, s.args...); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
