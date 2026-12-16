package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/GeorgioZab/qa-factory/backend/internal/domain"
)

var errUnauthorized = errors.New("unauthorized")

// TokenVerifier проверяет токен из заголовка Authorization (Auth Guard на диаграмме C4).
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (domain.Reviewer, error)
}

// StaticTokens — токены из конфигурации для локального запуска и тестов.
// YAGNI: проверка JWT через корпоративный SSO (OIDC/JWKS) появится, когда систему подключат к SSO,
// — новой реализацией TokenVerifier, без правки обработчиков.
type StaticTokens map[string]domain.Reviewer

func (s StaticTokens) Verify(_ context.Context, token string) (domain.Reviewer, error) {
	r, ok := s[token]
	if !ok {
		return domain.Reviewer{}, errUnauthorized
	}
	return r, nil
}

// ParseStaticTokens разбирает строку вида "qa-token=1:qa@example.com:qa,admin-token=2:admin@example.com:admin".
func ParseStaticTokens(spec string) (StaticTokens, error) {
	tokens := StaticTokens{}
	for _, item := range strings.Split(spec, ",") {
		if strings.TrimSpace(item) == "" {
			continue
		}
		token, user, ok := strings.Cut(strings.TrimSpace(item), "=")
		parts := strings.Split(user, ":")
		if !ok || len(parts) != 3 {
			return nil, fmt.Errorf("токен %q: ожидается token=id:email:role", item)
		}
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("токен %q: %w", item, err)
		}
		tokens[token] = domain.Reviewer{ID: id, Email: parts[1], Role: domain.Role(parts[2])}
	}
	return tokens, nil
}

type ctxKey struct{}

func reviewerFrom(ctx context.Context) domain.Reviewer {
	r, _ := ctx.Value(ctxKey{}).(domain.Reviewer)
	return r
}

// requireRole пропускает запрос дальше, только если токен верный и роль из списка.
func requireRole(v TokenVerifier, roles []domain.Role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeProblem(w, http.StatusUnauthorized, "Unauthorized", "нужен токен")
			return
		}
		reviewer, err := v.Verify(r.Context(), token)
		if err != nil {
			writeProblem(w, http.StatusUnauthorized, "Unauthorized", "неверный токен")
			return
		}
		if !slices.Contains(roles, reviewer.Role) {
			writeProblem(w, http.StatusForbidden, "Forbidden", "недостаточно прав")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, reviewer)))
	}
}
