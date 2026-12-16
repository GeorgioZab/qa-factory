#!/usr/bin/env bash
# Демонстрация UC-14 на запущенном API (go run ./cmd/api или docker compose up).
set -u
API=${API:-http://localhost:8080}
QA="Authorization: Bearer qa-token"

step() { printf '\n\033[1m%s\033[0m\n' "$1"; }
req() { # метод путь [тело] [заголовок]
  local hdr=${4:-$QA}
  curl -s -w '  → HTTP %{http_code}\n' -X "$1" "$API$2" -H "$hdr" -H 'Content-Type: application/json' ${3:+-d "$3"}
}

step "1. Черновики багов прогона 1 (SB-1234)"
req GET /api/runs/1/findings

step "2. Без токена → 401"
req POST /api/runs/1/findings/10/decision '{"decision":"confirm"}' 'X-None: 1'

step "3. Админ не QA → 403"
req POST /api/runs/1/findings/10/decision '{"decision":"confirm"}' 'Authorization: Bearer admin-token'

step "4. Прогон 2 ещё идёт → 409"
req POST /api/runs/2/findings/20/decision '{"decision":"confirm"}'

step "5. Отклонение без причины → 422"
req POST /api/runs/1/findings/11/decision '{"decision":"reject"}'

step "6. Подтверждаем находку 10 с правкой заголовка"
req POST /api/runs/1/findings/10/decision '{"decision":"confirm","edited_title":"Publish неактивна после Save"}'

step "7. Повторное решение по 10 → 409"
req POST /api/runs/1/findings/10/decision '{"decision":"reject","reason":"дубль"}'

step "8. Отклоняем 11 — последнее решение, конвейер продолжается"
req POST /api/runs/1/findings/11/decision '{"decision":"reject","reason":"так задумано по макету"}'
