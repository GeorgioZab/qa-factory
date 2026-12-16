# Лабораторная работа №3. Принципы проектирования на уровне методов и классов

## Титульный блок

| Поле | Значение |
|---|---|
| **Учащийся** | Якутов Георгий Алексеевич |
| **Группа** | РИС-23-2 |
| **Вариант** | Индивидуальный: QA Factory — система LLM-агентов для автоматизации тестирования (тема ВКР) |
| **Ссылка на работу №1** | [Lab Work №1/docs/LAB_1_REPORT.md](<../../Lab Work №1/docs/LAB_1_REPORT.md>) |
| **Ссылка на работу №2** | [Lab Work №2/docs/LAB_2_REPORT.md](<../../Lab Work №2/docs/LAB_2_REPORT.md>) |
| **Хранилище** | https://github.com/GeorgioZab/qa-factory |
| **Выбранный вариант использования** | UC-14 [FR-14] Подтверждение баг-репорта |

**Тема:** Использование принципов проектирования на уровне методов и классов.

**Цель:** Получить опыт проектирования и реализации модулей с использованием принципов KISS, YAGNI, DRY, SOLID и других.

---

## Краткое описание выбранного варианта использования

QA-инженер в Web UI подтверждает или отклоняет черновик баг-репорта, который подготовил агент-аналитик дефектов. Когда решены все черновики прогона, конвейер возобновляется, и оркестратор заводит баги в Jira. Вариант выбран потому, что в нём больше всего правил предметной области:

- решение допустимо только в состоянии прогона `awaiting_human`;
- решение принимается только по черновику и только один раз;
- отклонение требует причины — из неё считается точность баг-репортов (NFR-05);
- последнее решение запускает продолжение конвейера.

Участвуют компоненты контейнера API Service: Review Controller, Auth Guard, Review Service, Pipeline Domain Model, Repositories и Command Publisher, — а также контейнеры Web UI, Operational DB (PostgreSQL) и Message Broker (RabbitMQ).

**Код.** Срез написан сразу как часть рабочего проекта, а не как учебный макет, и лежит в корне репозитория:

- [`backend/`](../../backend/) — API Service на Go 1.24 (net/http, pgx, goose, amqp091-go);
- [`web/`](../../web/) — экран ревью в Web UI на TypeScript + React;
- [`deploy/docker-compose.yml`](../../deploy/docker-compose.yml) — стенд со всеми контейнерами.

Почему Go и TypeScript, объяснено в работе №2 (абзац «Почему такой стек»). Запуск и тесты — в [п. 5.9](#59-сборка-и-запуск).

---

## Оглавление

1. [Диаграмма контейнеров](#1-диаграмма-контейнеров)
2. [Диаграмма компонентов](#2-диаграмма-компонентов)
3. [Диаграмма последовательности](#3-диаграмма-последовательности)
4. [Модель базы данных](#4-модель-базы-данных)
5. [Применение основных принципов разработки](#5-применение-основных-принципов-разработки)
6. [Дополнительные принципы разработки](#6-дополнительные-принципы-разработки)
7. [Чек-лист самопроверки](#7-чек-лист-самопроверки)

---

## 1. Диаграмма контейнеров

Диаграмма контейнеров из работы №2 без изменений по составу. Оранжевым выделен контейнер **API Service**, код которого показан ниже. Остальные контейнеры (Orchestrator Worker, Test Runner и др.) в этом срезе не меняются: с API Service их связывает только брокер сообщений.

![Диаграмма контейнеров](./c4/02-containers.png)

Исходник: [`c4/02-containers.puml`](./c4/02-containers.puml).

**Детализируемый контейнер:** API Service [Go 1.24 / net/http + pgx]. Это синхронный сервис «запрос–ответ», через который QA-инженер принимает решения по баг-репортам (FR-08, FR-14).

---

## 2. Диаграмма компонентов

Диаграмма компонентов API Service из работы №2. Оранжевым выделены компоненты и связи среза UC-14. Остальные компоненты контейнера (webhook, ручной запуск, настройки, ссылки на артефакты) в срез не входят.

![Диаграмма компонентов](./c4/03-components.png)

Исходник: [`c4/03-components.puml`](./c4/03-components.puml).

| № | Компонент | Роль | Функциональное требование | Файл с кодом |
|---|---|---|---|---|
| [1] | Review Controller | Контроллер (API Layer) | FR-14 | [`httpapi/review_handlers.go`](../../backend/internal/httpapi/review_handlers.go), маршруты — [`httpapi/server.go`](../../backend/internal/httpapi/server.go) |
| [2] | Auth Guard | Проверка токена и роли (API Layer) | NFR-01 | [`httpapi/auth.go`](../../backend/internal/httpapi/auth.go) |
| [3] | Review Service | Прикладная служба | FR-14, запуск FR-15 | [`review/service.go`](../../backend/internal/review/service.go), порты — [`review/ports.go`](../../backend/internal/review/ports.go) |
| [4] | Pipeline Domain Model | Предметная область | FR-14 | [`domain/model.go`](../../backend/internal/domain/model.go), [`domain/decision.go`](../../backend/internal/domain/decision.go), [`domain/errors.go`](../../backend/internal/domain/errors.go) |
| [5] | Repositories | Хранилище | — | [`storage/postgres/store.go`](../../backend/internal/storage/postgres/store.go), схема — [`migrations/00001_init.sql`](../../backend/migrations/00001_init.sql) |
| [6] | Command Publisher | Публикация событий | FR-15 | порт `Outbox` — [`review/ports.go`](../../backend/internal/review/ports.go); запись в outbox — `txStore.Enqueue` в [`store.go`](../../backend/internal/storage/postgres/store.go); отправка — [`outbox/relay.go`](../../backend/internal/outbox/relay.go), [`rabbitmq/publisher.go`](../../backend/internal/rabbitmq/publisher.go) |
| — | Web UI (экран ревью) | Клиент | FR-14 | [`web/src/review/ReviewPage.tsx`](../../web/src/review/ReviewPage.tsx), [`FindingCard.tsx`](../../web/src/review/FindingCard.tsx), [`web/src/api/client.ts`](../../web/src/api/client.ts) |
| — | Точка сборки | Выбор реализаций портов | — | [`cmd/api/main.go`](../../backend/cmd/api/main.go) |

**Command Publisher и Transactional Outbox.** Публиковать в RabbitMQ прямо из транзакции нельзя. Если сообщение ушло, а транзакция откатилась, конвейер продолжится без сохранённого решения. Если транзакция зафиксировалась, а брокер был недоступен, прогон навсегда останется в `awaiting_human`. Поэтому команда `pipeline.resume` пишется в таблицу `outbox` в той же транзакции, что и решение. Фоновый `outbox.Relay` раз в секунду забирает неотправленные строки и публикует их с подтверждением брокера (publisher confirms). Доставка — «хотя бы один раз» (NFR-03), поэтому оркестратор должен обрабатывать команду идемпотентно.

Корпоративный SSO пока заменён статическими токенами (`StaticTokens`, см. [п. 5.2](#52-yagni--не-понадобится--не-делай)). PostgreSQL и RabbitMQ — настоящие, и в Docker, и в тестах.

---

## 3. Диаграмма последовательности

Вариант использования UC-14 [FR-14]: QA-инженер отклоняет последний черновик баг-репорта.

- **Участники** — компоненты модели C4 из п. 2 (в скобках — тип или функция в коде) и контейнеры Web UI, Operational DB и Message Broker.
- **Показан полный путь:** клиент → контроллер → служба → предметная область → хранилище → база данных → ответ, а после ответа — асинхронная доставка команды в брокер.

![Диаграмма последовательности](./sequence.png)

Исходник: [`sequence.puml`](./sequence.puml).

**Пояснения к сценарию:**

1. **Запрос и права.** Web UI отправляет `POST /api/runs/{runID}/findings/{findingID}/decision` с токеном. Первым запрос получает Auth Guard — middleware `requireRole(qa, lead)`. Он проверяет токен и роль и кладёт `Reviewer` в контекст запроса. Если что-то не так, запрос прерывается ответом 401/403 (фрагмент `break`).
2. **Разбор запроса.** Review Controller (`server.decide`) разбирает идентификаторы из пути и JSON-тело (не больше 16 КиБ, неизвестные поля запрещены). Затем он вызывает `review.Service.Decide`.
3. **Чтение прогона в транзакции.** Служба открывает транзакцию `InTx` и читает прогон (`GetRun`, `SELECT … JOIN ticket`). Доменная модель проверяет `run.EnsureAwaitingReview()`. Если прогона нет — 404, если он не в `awaiting_human` — 409 (фрагменты `break`, транзакция откатывается).
4. **Блокировка находки.** Служба читает находку через `LockFinding`: `SELECT … FOR UPDATE` блокирует строку до конца транзакции. Если два QA-инженера нажмут кнопки одновременно, второй дождётся первого и получит `ErrAlreadyDecided`, а не перезапишет решение.
5. **Точка ветвления `alt`.** Политика `RejectPolicy.Apply` вызывает `finding.Reject(reason)`:
   - пустая причина → `ErrInvalidDecision` → 422;
   - решение уже принято → `ErrAlreadyDecided` → 409;
   - в обоих случаях — `ROLLBACK`.
6. **Основная ветвь.** Служба сохраняет решение (`SaveDecision`: `UPDATE finding`, `INSERT review_decision`) и считает оставшиеся черновики (`CountPending`, один `SELECT count(*)`). Во фрагменте `opt`, если черновиков не осталось, она кладёт `ResumePipeline` в outbox. После этого транзакция фиксируется (`COMMIT`).
7. **Ответ.** Клиенту возвращается `200 OK` с `{finding_id, status, pending_findings, pipeline_resumed}`. UI показывает «Все решения приняты — конвейер продолжает работу».
8. **Асинхронная доставка.** После ответа `outbox.Relay` выбирает неотправленные строки (`FOR UPDATE SKIP LOCKED` — несколько экземпляров API не отправят одно сообщение дважды одновременно). Он публикует их в очередь `pipeline.commands`, дожидается подтверждения брокера и отмечает строки `published_at`.

---

## 4. Модель базы данных

![Модель базы данных](./db-classes.png)

Исходник (Mermaid, нотация Crow's Foot): [`db/erd.mmd`](./db/erd.mmd). Тот же код ниже — GitHub отрисует его прямо в отчёте.

```mermaid
erDiagram
  APP_USER {
    bigint id PK "NOT NULL"
    varchar(128) sso_subject UK "NOT NULL — идентификатор в SSO"
    varchar(255) email UK "NOT NULL"
    varchar(16) role "NOT NULL — qa | lead | admin"
  }
  TICKET {
    bigint id PK "NOT NULL"
    varchar(32) jira_key UK "NOT NULL — например SB-1234"
    varchar(255) title "NOT NULL"
    varchar(512) url "NULL"
  }
  PIPELINE_RUN {
    bigint id PK "NOT NULL"
    bigint ticket_id FK "NOT NULL"
    bigint started_by FK "NULL — пусто при автозапуске"
    varchar(32) state "NOT NULL — NEW … REPORTED, BLOCKED, FAILED"
    numeric budget_usd "NOT NULL — (8,2), лимит $5"
    timestamptz started_at "NOT NULL"
    timestamptz finished_at "NULL"
  }
  STAGE_EXECUTION {
    bigint id PK "NOT NULL"
    bigint run_id FK "NOT NULL"
    varchar(32) stage "NOT NULL — ingest, analyze, ..."
    varchar(16) status "NOT NULL — running | done | failed"
    smallint attempt "NOT NULL — номер попытки"
    timestamptz started_at "NOT NULL"
    timestamptz finished_at "NULL"
    text error "NULL"
  }
  LLM_CALL {
    bigint id PK "NOT NULL"
    bigint stage_execution_id FK "NOT NULL"
    varchar(64) model "NOT NULL"
    integer input_tokens "NOT NULL"
    integer output_tokens "NOT NULL"
    numeric cost_usd "NOT NULL — (10,6)"
    integer duration_ms "NOT NULL"
    timestamptz created_at "NOT NULL"
  }
  TEST_CASE {
    bigint id PK "NOT NULL"
    bigint run_id FK "NOT NULL"
    varchar(255) title "NOT NULL"
    text steps "NOT NULL"
    text expected "NOT NULL"
    varchar(8) priority "NOT NULL — P1..P3"
    varchar(32) acceptance_criterion "NOT NULL — ссылка на AC"
    varchar(16) status "NOT NULL — draft | accepted | rejected"
  }
  FINDING {
    bigint id PK "NOT NULL"
    bigint run_id FK "NOT NULL"
    bigint test_case_id FK "NULL — пусто для исследовательской проверки"
    varchar(16) kind "NOT NULL — product_bug | flaky_test | env_issue"
    varchar(255) title "NOT NULL"
    text steps "NOT NULL"
    text expected "NOT NULL"
    text actual "NOT NULL"
    varchar(16) status "NOT NULL — draft | confirmed | rejected"
    varchar(32) jira_bug_key UK "NULL — после создания бага"
  }
  REVIEW_DECISION {
    bigint id PK "NOT NULL"
    bigint finding_id FK "NOT NULL, UNIQUE"
    bigint reviewer_id FK "NOT NULL"
    varchar(16) decision "NOT NULL — confirm | reject"
    text reason "NULL, обязателен при reject"
    timestamptz decided_at "NOT NULL"
  }
  ARTIFACT {
    bigint id PK "NOT NULL"
    bigint run_id FK "NOT NULL"
    varchar(16) kind "NOT NULL — screenshot | video | trace | log"
    varchar(512) s3_key UK "NOT NULL — путь в MinIO"
    bigint size_bytes "NOT NULL"
    timestamptz created_at "NOT NULL"
  }
  OUTBOX {
    bigint id PK "NOT NULL"
    varchar(64) queue "NOT NULL"
    varchar(64) type "NOT NULL"
    jsonb payload "NOT NULL"
    timestamptz created_at "NOT NULL"
    timestamptz published_at "NULL — пусто, пока не отправлено"
  }
  FINDING_ARTIFACT {
    bigint finding_id PK, FK "NOT NULL"
    bigint artifact_id PK, FK "NOT NULL"
  }

  TICKET ||--|{ PIPELINE_RUN : "1..* прогонов"
  APP_USER |o--o{ PIPELINE_RUN : "0..1 запустил вручную"
  PIPELINE_RUN ||--|{ STAGE_EXECUTION : "1..* этапов"
  STAGE_EXECUTION ||--o{ LLM_CALL : "0..* вызовов LLM"
  PIPELINE_RUN ||--o{ TEST_CASE : "0..* тест-кейсов"
  PIPELINE_RUN ||--o{ FINDING : "0..* находок"
  TEST_CASE |o--o{ FINDING : "0..1 тест-кейс"
  FINDING ||--o| REVIEW_DECISION : "0..1 решение"
  APP_USER ||--o{ REVIEW_DECISION : "принимает"
  PIPELINE_RUN ||--o{ ARTIFACT : "0..* артефактов"
  FINDING ||--o{ FINDING_ARTIFACT : "∗..∗ с ARTIFACT"
  ARTIFACT ||--o{ FINDING_ARTIFACT : "∗..∗ с FINDING"
```

**Обозначения:**

- `PK` — первичный ключ, `FK` — внешний ключ, `UK` — уникальное поле;
- `NOT NULL` / `NULL` в комментарии — обязательность;
- концы связей в нотации Crow's Foot: `||` ровно один, `|o` ноль или один, `|{` один или много, `o{` ноль или много.

**Пояснения:**

- **11 сущностей.** Центр модели — `PIPELINE_RUN`: прогон одного тикета через конвейер. К нему относятся этапы (`STAGE_EXECUTION`) с журналом вызовов LLM (`LLM_CALL`, FR-17, NFR-04), тест-кейсы, находки и артефакты.
- **Таблица `OUTBOX`** — техническая, она не часть предметной области. В ней лежат команды для RabbitMQ, записанные в одной транзакции с данными (п. 2). Внешних ключей у неё нет намеренно: это очередь сообщений, строки ссылаются на прогон только внутри `payload`.
- **Кратности.**
  - Тикет без прогона в базу не попадает — он создаётся вместе с первым прогоном, поэтому `TICKET ||--|{ PIPELINE_RUN` (1..*).
  - По той же причине у прогона всегда есть хотя бы этап приёма тикета (1..*).
  - Находка ссылается на тест-кейс необязательно (0..1): находки исследовательской проверки (FR-12) к тест-кейсу не привязаны.
  - У находки не больше одного решения (0..1, `finding_id UNIQUE` в `REVIEW_DECISION`). Так правило FR-14 «решить можно только один раз» закреплено и в базе, а не только в коде.
  - Прогон запускает человек (0..1) или webhook — тогда `started_by = NULL`.
- **Связь ∗..∗** между `FINDING` и `ARTIFACT` реализована таблицей `FINDING_ARTIFACT` с составным первичным ключом. У находки несколько артефактов (скриншот, видео, трейс), а одно видео прогона может подтверждать несколько находок.
- **Правила в самой базе.** Допустимые значения состояний и статусов закреплены ограничениями `CHECK`. Правило «отклонение требует причины» тоже продублировано ограничением `reject_needs_reason`, так что его не обойдёт даже ошибка в коде или ручной `INSERT`. Индекс `finding (run_id, status)` нужен для `CountPending`.
- **Почему реляционная БД.**
  - Требований к хранилищу задание не задаёт, поэтому модель спроектирована самостоятельно.
  - Данные сильно связаны (тикет → прогон → находка → решение), а метрики ВКР считаются запросами с агрегатами по этим связям. Это задача для реляционной СУБД.
  - Нужны транзакции: решение, статус находки и команда в outbox сохраняются атомарно.
  - PostgreSQL уже выбран в работе №2. Большие файлы (видео, трейсы) в базе не хранятся: в `ARTIFACT` лежит только ключ объекта в MinIO.
- **В коде** миграция [`00001_init.sql`](../../backend/migrations/00001_init.sql) (goose, встроена в бинарник и применяется при старте API) создаёт таблицы, которые читает или пишет UC-14: `app_user`, `ticket`, `pipeline_run`, `test_case`, `finding`, `review_decision`, `outbox`. Остальные таблицы появятся отдельными миграциями вместе с вариантами использования, которым они нужны (YAGNI).

---

## 5. Применение основных принципов разработки

Сводная таблица; ниже по каждому принципу — фрагмент кода и пояснение. Пути даны от папки `backend/internal/`, если не указано иное.

| Принцип | Где применён | Фрагмент / файл | Что даёт |
|---|---|---|---|
| KISS | Подсчёт оставшихся черновиков; HTTP без фреймворка | `txStore.CountPending` — [`storage/postgres/store.go`](../../backend/internal/storage/postgres/store.go); маршруты на стандартном `net/http` — [`httpapi/server.go`](../../backend/internal/httpapi/server.go) | Один `SELECT count(*)` вместо загрузки находок; ни одной лишней библиотеки в HTTP-слое |
| YAGNI | Авторизация, схема БД, ORM | `StaticTokens` — [`httpapi/auth.go`](../../backend/internal/httpapi/auth.go); только нужные таблицы — [`00001_init.sql`](../../backend/migrations/00001_init.sql) | Не пишем OIDC, ORM, Test Runner и лишние таблицы раньше, чем они понадобятся |
| DRY | Доменные ошибки → HTTP; демо-данные | `statusByError` + `writeError` — [`httpapi/errors.go`](../../backend/internal/httpapi/errors.go); [`devdata/devdata.go`](../../backend/internal/devdata/devdata.go) | Одна таблица соответствия на весь API; одни данные для seed и всех тестов |
| SRP | Разделение слоёв UC-14 | `server.decide`, `Service.Decide`, `Finding.Reject`, `txStore`, `outbox.Relay` | У каждого типа одна причина для изменений: HTTP, сценарий, правило, SQL, доставка |
| OCP | Политики решений | `DecisionPolicy`, `Policies` — [`domain/decision.go`](../../backend/internal/domain/decision.go) | Новый вид решения — новый тип, `Service` не меняется |
| LSP | Две реализации хранилища | `memory.Store` и `postgres.Store`, общий контракт — [`storage/storagetest/contract.go`](../../backend/internal/storage/storagetest/contract.go) | Сервис работает с любой реализацией; это проверяется одним набором тестов |
| ISP | Узкие порты | `RunReader`, `FindingLocker`, `DecisionWriter`, `Outbox`, `FindingLister` — [`review/ports.go`](../../backend/internal/review/ports.go); `Decider` — [`httpapi/server.go`](../../backend/internal/httpapi/server.go) | Эндпоинт списка видит только чтение; HTTP-слой знает о сервисе один метод |
| DIP | Сервис и UI зависят от абстракций | `review.NewService(tx Transactor)`; сборка — [`cmd/api/main.go`](../../backend/cmd/api/main.go); `ReviewPage({ api })` — [`web/src/review/ReviewPage.tsx`](../../web/src/review/ReviewPage.tsx) | PostgreSQL ↔ память, RabbitMQ ↔ тест, API ↔ заглушка без правки бизнес-логики |

### 5.1 KISS — «делай проще»

**Где:** [`storage/postgres/store.go`](../../backend/internal/storage/postgres/store.go), метод `CountPending`.

```go
func (t txStore) CountPending(ctx context.Context, runID int64) (int, error) {
	// KISS: один COUNT в базе вместо загрузки всех находок.
	var n int
	err := t.tx.QueryRow(ctx, `SELECT count(*) FROM finding WHERE run_id = $1 AND status = 'draft'`, runID).Scan(&n)
	return n, err
}
```

**Что даёт:** чтобы решить, возобновлять ли конвейер, сервису нужно одно число — сколько черновиков осталось. Вместо загрузки всех находок, перебора в цикле и отдельного флага «все решены» — один агрегирующий запрос (по индексу `finding_run_status_idx`) и сравнение `pending == 0` в сервисе. Меньше кода, меньше данных по сети, нечему ломаться.

Другие примеры KISS:

- **HTTP-слой** написан на стандартном `net/http` с маршрутами Go 1.22 (`mux.HandleFunc("POST /api/runs/{runID}/findings/{findingID}/decision", …)`), без веб-фреймворка.
- **SQL** написан явно через `pgx`, без ORM: запросов около десяти, и каждый виден целиком — вместе с `FOR UPDATE`.
- **Состояния** прогона и находки — обычные строковые константы и один метод `EnsureAwaitingReview`, а не библиотека конечных автоматов.

### 5.2 YAGNI — «не понадобится — не делай»

**Где:** [`httpapi/auth.go`](../../backend/internal/httpapi/auth.go) и то, что сознательно не реализовано.

```go
// TokenVerifier проверяет токен из заголовка Authorization (Auth Guard на диаграмме C4).
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (domain.Reviewer, error)
}

// StaticTokens — токены из конфигурации для локального запуска и тестов.
// YAGNI: проверка JWT через корпоративный SSO (OIDC/JWKS) появится, когда систему подключат к SSO,
// — новой реализацией TokenVerifier, без правки обработчиков.
type StaticTokens map[string]domain.Reviewer
```

Сознательно **не** реализовано в срезе:

- проверка JWT через SSO — пока нет доступа к корпоративному SSO. Вместо неё стоят `StaticTokens` за интерфейсом `TokenVerifier`;
- таблицы `stage_execution`, `llm_call`, `artifact`, `finding_artifact` — их не читает и не пишет UC-14;
- Orchestrator Worker и Test Runner — UC-14 только кладёт команду в очередь. Кто её читает, этому срезу неважно;
- ORM и генератор SQL — запросов мало, ORM добавил бы зависимость и скрыл бы `FOR UPDATE`;
- массовое решение по нескольким находкам, отмена решения, виды решений «дубликат» и «отложить» — их нет в требованиях ЛР №1.

**Что даёт:** срез небольшой — около 1 400 строк Go и SQL без тестов и около 300 строк TypeScript — и при этом поднимается одной командой `docker compose up` на настоящих PostgreSQL и RabbitMQ. Каждая отложенная возможность добавится в своё время новым типом за готовым интерфейсом (см. OCP, DIP), а не правкой существующего кода.

### 5.3 DRY — «не повторяйся»

**Где:** [`httpapi/errors.go`](../../backend/internal/httpapi/errors.go).

```go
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
```

**Что даёт:** соответствие «доменная ошибка → HTTP-код» записано один раз. Без этого каждый обработчик содержал бы одинаковый `switch` на четыре ветки, и новый код ошибки пришлось бы искать и добавлять везде.

Тот же приём в других местах:

- строка таблицы превращается в `domain.Finding` только в `scanFinding`, а `pgx.ErrNoRows` превращается в `domain.ErrNotFound` только в `notFound` ([`store.go`](../../backend/internal/storage/postgres/store.go));
- демо-данные описаны один раз в [`devdata/devdata.go`](../../backend/internal/devdata/devdata.go) и используются командой `cmd/devseed`, тестами на памяти, на PostgreSQL и сквозным тестом с RabbitMQ;
- на фронтенде коды ошибок API описаны одним типом `ApiErrorCode` ([`web/src/api/types.ts`](../../web/src/api/types.ts)), а их тексты — одной таблицей `messages` в `ReviewPage`.

### 5.4 SRP — принцип единственной ответственности

**Где:** пять типов одного сценария — `server.decide` ([`review_handlers.go`](../../backend/internal/httpapi/review_handlers.go)), `Service.Decide` ([`service.go`](../../backend/internal/review/service.go)), `Finding.Reject` ([`model.go`](../../backend/internal/domain/model.go)), `txStore` ([`store.go`](../../backend/internal/storage/postgres/store.go)) и `outbox.Relay` ([`relay.go`](../../backend/internal/outbox/relay.go)).

```go
// httpapi/review_handlers.go — только HTTP: разобрать запрос, вызвать сервис, вернуть ответ
func (s *server) decide(w http.ResponseWriter, r *http.Request) {
	// ... pathID(r, "runID"), pathID(r, "findingID"), json.Decoder с DisallowUnknownFields
	cmd := domain.DecisionCommand{Kind: req.Decision, Reason: req.Reason, EditedTitle: req.EditedTitle}
	res, err := s.reviews.Decide(r.Context(), runID, findingID, cmd, reviewerFrom(r.Context()))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// domain/model.go — только правило предметной области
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
```

**Что даёт:** у каждого типа одна причина для изменения:

| Что меняется | Что правится |
|---|---|
| формат JSON | только обработчик |
| правило отклонения | только `Finding` |
| схема таблиц | только `txStore` |
| брокер | только `Relay` / `Publisher` |

Правила проверяются табличными тестами без HTTP и базы ([`domain/model_test.go`](../../backend/internal/domain/model_test.go)). На фронтенде то же разделение: `client.ts` — только HTTP, `ReviewPage` — состояние экрана, `FindingCard` — одна карточка и её форма.

### 5.5 OCP — принцип открытости/закрытости

**Где:** [`domain/decision.go`](../../backend/internal/domain/decision.go).

```go
// Policies — реестр политик по виду решения.
// Новый вид решения добавляется новой политикой; код ReviewService при этом не меняется (OCP).
type Policies struct {
	byKind map[DecisionKind]DecisionPolicy
}

func NewPolicies(policies ...DecisionPolicy) Policies { /* map по p.Kind() */ }

func DefaultPolicies() Policies { return NewPolicies(ConfirmPolicy{}, RejectPolicy{}) }

func (p Policies) For(kind DecisionKind) (DecisionPolicy, error) {
	policy, ok := p.byKind[kind]
	if !ok {
		return nil, fmt.Errorf("%w: неизвестный вид решения %q", ErrInvalidDecision, kind)
	}
	return policy, nil
}
```

В `review.Service` нет ни одного `if cmd.Kind == …`:

```go
policy, err := s.policies.For(cmd.Kind)
// ...
decision, err := policy.Apply(&finding, cmd, by, s.now().UTC())
```

**Что даёт:** сервис закрыт для изменений и открыт для расширения. Новый вид решения (например, «дубликат» со ссылкой на существующий баг) — это новое значение `DecisionKind`, новый тип политики и один аргумент в `DefaultPolicies`. Код `Service` и обработчика не трогается. Тест `TestCustomPolicyWithoutChangingService` ([`review/service_test.go`](../../backend/internal/review/service_test.go)) подставляет свою политику через опцию `WithPolicies` и проверяет, что сервис работает с ней без изменений.

### 5.6 LSP — принцип подстановки Барбары Лисков

**Где:** [`storage/memory/store.go`](../../backend/internal/storage/memory/store.go), [`storage/postgres/store.go`](../../backend/internal/storage/postgres/store.go) и общий контракт [`storage/storagetest/contract.go`](../../backend/internal/storage/storagetest/contract.go).

```go
// storagetest/contract.go — один набор проверок для любой реализации
func Run(t *testing.T, newStore func(t *testing.T) Store) {
	t.Run("прогон и находка читаются, чужие — нет", ...)
	t.Run("решение уменьшает число черновиков", ...)
	t.Run("ошибка внутри транзакции откатывает всё", ...)
}

// memory/store_test.go
func TestContract(t *testing.T) {
	storagetest.Run(t, func(*testing.T) storagetest.Store { return memory.New(devdata.Runs, devdata.Findings) })
}

// postgres/store_test.go — на настоящей базе (TEST_DATABASE_URL)
func TestContract(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) storagetest.Store { return postgres.New(freshDB(t)) })
}
```

**Что даёт:** `memory.Store` и `postgres.Store` взаимозаменяемы — один и тот же контракт проходит на обеих. Самое тонкое место контракта — откат. In-memory-реализация работает на копии данных и применяет её только при успехе `fn`, ровно как `COMMIT`/`ROLLBACK` в PostgreSQL. Поэтому сервисные тесты, которые быстро идут на памяти, гарантированно описывают и поведение на PostgreSQL.

Для политик решений контракт записан в комментарии к интерфейсу `DecisionPolicy`: `Apply` переводит черновик в итоговый статус и возвращает только доменные ошибки. Любая новая политика обязана его соблюдать.

### 5.7 ISP — принцип разделения интерфейсов

**Где:** [`review/ports.go`](../../backend/internal/review/ports.go) и [`httpapi/server.go`](../../backend/internal/httpapi/server.go).

```go
type RunReader interface {
	GetRun(ctx context.Context, runID int64) (domain.PipelineRun, error)
}
type FindingLocker interface {
	LockFinding(ctx context.Context, runID, findingID int64) (domain.Finding, error)
}
type DecisionWriter interface {
	SaveDecision(ctx context.Context, f domain.Finding, d domain.ReviewDecision) error
	CountPending(ctx context.Context, runID int64) (int, error)
}
type Outbox interface {
	Enqueue(ctx context.Context, queue, msgType string, payload any) error
}
// FindingLister — только чтение, для экрана со списком черновиков.
type FindingLister interface {
	ListFindings(ctx context.Context, runID int64) ([]domain.Finding, error)
}

// httpapi/server.go — HTTP-слою от сервиса нужен один метод
type Decider interface {
	Decide(ctx context.Context, runID, findingID int64, cmd domain.DecisionCommand, by domain.Reviewer) (review.Result, error)
}
type Deps struct {
	Reviews  Decider
	Findings review.FindingLister
	Auth     TokenVerifier
	Log      *slog.Logger
}
```

**Что даёт:** вместо одного «толстого» интерфейса репозитория — несколько узких.

- `GET /findings` не может случайно что-то записать: он видит только `FindingLister`.
- Внутри транзакции сервис получает `Tx` — композицию четырёх узких портов. Порт для чтения списка в неё не входит.
- В Go интерфейсы реализуются неявно: `postgres.Store` удовлетворяет всем портам, но не знает о них. Тестовую заглушку для любого порта можно написать в несколько строк.
- На фронтенде то же самое: `ReviewPage` получает `ApiClient` из двух методов, и в тестах это объект с двумя `vi.fn`.

### 5.8 DIP — принцип инверсии зависимостей

**Где:** [`review/service.go`](../../backend/internal/review/service.go) и точка сборки [`cmd/api/main.go`](../../backend/cmd/api/main.go).

```go
// review/service.go — сервис (верхний уровень) зависит только от абстракций
type Service struct {
	tx       Transactor
	policies domain.Policies
	now      func() time.Time
}

func NewService(tx Transactor, opts ...Option) *Service { ... }

// cmd/api/main.go — точка сборки: здесь выбираются конкретные реализации портов
store := postgres.New(pool)
publisher := rabbitmq.NewPublisher(mustEnv("AMQP_URL"))
go outbox.NewRelay(store, publisher, time.Second, log).Run(ctx)

handler := httpapi.NewHandler(httpapi.Deps{
	Reviews:  review.NewService(store),
	Findings: store,
	Auth:     tokens,
	Log:      log,
})
```

```tsx
// web/src/main.tsx — UI тоже получает клиент API снаружи
const api = createClient(readToken);
<ReviewPage api={api} runId={runId} />
```

**Что даёт:** пакет `review` не импортирует ни `pgx`, ни `net/http`, ни клиент RabbitMQ. Наоборот, инфраструктура реализует интерфейсы, объявленные прикладным слоем.

- В тестах сервиса вместо PostgreSQL подставляется `memory.Store`.
- В тестах HTTP-слоя — настоящий сервис на памяти.
- В `outbox.Relay` брокер скрыт за интерфейсом `Publisher`.
- Когда появится проверка JWT, она подключится одной строкой в `main.go`.
- Даже время передаётся как зависимость (`WithClock`), поэтому тесты задают его явно.

### 5.9 Сборка и запуск

Весь стенд (PostgreSQL, RabbitMQ, миграции и демо-данные, API, Web UI за nginx):

```bash
docker compose -f deploy/docker-compose.yml up --build
# UI:  http://localhost:3000/?run=1
# API: http://localhost:8080/healthz
API=http://localhost:8080 backend/scripts/demo.sh   # все ветви сценария через curl
```

Тесты:

```bash
cd backend
go vet ./... && go test ./...          # без БД интеграционные тесты пропускаются
TEST_DATABASE_URL=postgres://... TEST_AMQP_URL=amqp://... go test -p 1 ./...
cd ../web && npm ci && npm test && npm run build
```

| Где | Что проверяется | Тестов |
|---|---|---|
| `domain` | Правила находки и прогона, политики | 5 функций, табличные подтесты |
| `review` | Сценарий на памяти: ошибки, повторное решение, outbox только после последнего решения, своя политика (OCP) | 4 |
| `storage/memory`, `storage/postgres` | Общий контракт хранилища (LSP); outbox отправляется ровно один раз | 3 |
| `httpapi` | 401 / 403 / 400 / 404 / 409 / 422 / 200 через `httptest` | 3 функции, 8 подтестов ошибок |
| `rabbitmq` | Сквозной: два решения → outbox → relay → сообщение в очереди `pipeline.commands` | 1 |
| `web` | Клиент API, экран: правка заголовка, отклонение без причины недоступно, итог, ошибка 409 | 6 |

Итого 16 тестовых функций Go (39 проверок вместе с подтестами) и 6 тестов Vitest. Те же команды запускает CI ([`.github/workflows/ci.yml`](../../.github/workflows/ci.yml)) на каждый pull request, с PostgreSQL и RabbitMQ в сервис-контейнерах.

Снимок запуска тестов, сервера и демо-сценария:

![Запуск тестов и демо](./run.png)

Экран ревью в Web UI на том же API — отклонение с причиной и итог после последнего решения:

| Отклонение | Все решения приняты |
|---|---|
| ![Отклонение с причиной](./ui-reject.png) | ![Конвейер продолжается](./ui-done.png) |

---

## 6. Дополнительные принципы разработки

### 6.1 BDUF — масштабное проектирование прежде всего

**Что это:** вся система детально проектируется до начала разработки — от требований до классов и схемы БД, — а потом реализуется по готовому плану.

**Применимость в проекте:**

- Главный источник неопределённости в QA Factory — поведение LLM-агентов. Насколько хорошо модель пишет тест-кейсы и автотесты для нашего продукта, сколько стоит прогон и какие этапы придётся переделать, станет ясно только на реальных тикетах.
- Кроме того, это ВКР с экспериментом. Его результаты почти наверняка поменяют часть требований (например, лимиты попыток или порог точности).
- Детальный проект всех агентов заранее устареет быстрее, чем будет реализован.

**Заключение:** **отклоняем** BDUF в чистом виде.

- «Достаточное проектирование заранее» применяем только к устойчивым частям: требования и NFR (ЛР №1), архитектура и контейнеры (ЛР №2), схема БД и контракты этапов (ЛР №3).
- Устройство отдельных агентов и промпты проектируются по ходу, этап за этапом.
- Схема БД при этом тоже растёт по шагам — отдельными миграциями goose.

### 6.2 SoC — разделение ответственности

**Что это:** система делится на части, каждая из которых отвечает за одну область задачи и мало знает о других.

**Применимость в проекте:** принцип проходит через все уровни.

- **Контейнеры:** API отвечает за запросы людей, Orchestrator — за конвейер, Test Runner — за браузер и исполнение чужого кода. Последнее ещё и требование безопасности NFR-01.
- **Оркестратор:** каждый этап — отдельный агент с JSON-контрактом входа и выхода.
- **Код среза:** пакеты `httpapi` (HTTP), `review` (сценарий), `domain` (правила), `storage` (SQL), `outbox` и `rabbitmq` (доставка сообщений). Импорты идут только внутрь, к `domain`.
- **Web UI:** клиент API отделён от компонентов экрана.

**Заключение:** **применяем.** Без SoC невозможно ни изолировать сгенерированный LLM код, ни перезапустить отдельный этап, ни измерить вклад каждого агента в эксперименте ВКР.

### 6.3 MVP — минимально жизнеспособный продукт

**Что это:** первая версия с минимальным набором функций, которая уже приносит пользу реальным пользователям и позволяет получить обратную связь.

**Применимость в проекте:**

- MVP QA Factory — «тикет Jira → анализ требований → тест-кейсы комментарием в тикет» (FR-01, FR-03, FR-04, FR-07).
- Он работает без стенда и автотестов, но уже экономит тестировщику время на тест-дизайн, и его можно показать QA-лиду.
- Дальше функции добавляются в порядке приоритетов MoSCoW из ЛР №1: Must → Should → Could.
- Подтверждение баг-репорта (этот срез) — часть Must. Оно нужно, как только появятся автотесты и анализ падений.

**Заключение:** **применяем.** Раннее внедрение MVP в команду ещё и начинает сбор данных для эксперимента ВКР, а базовую линию «до» нужно выгрузить из Jira уже сейчас. Поэтому срез сразу написан на целевом стеке и с Docker-стендом: его можно не переписывать, а продолжать.

### 6.4 PoC — доказательство концепции

**Что это:** небольшой одноразовый прототип, который проверяет, осуществима ли рискованная идея, до вложений в полноценную разработку.

**Применимость в проекте:**

- Самые рискованные гипотезы проекта: «LLM-агент пишет работающие Playwright-тесты, переиспользуя Page Objects команды» и «агент через Playwright MCP находит реальные дефекты вёрстки».
- Если они не подтвердятся, этапы автоматизации и исследовательской проверки придётся переосмыслить.
- Поэтому до разработки этих этапов делается PoC: скрипт на 5–10 реальных тикетах конструктора сайтов, который считает долю сгенерированных тестов, проходящих с первого раза, и стоимость.
- Для обычных частей вроде UC-14 PoC не нужен: там нет технического риска.

**Заключение:** **применяем** для рискованных этапов (генерация автотестов, исследовательская проверка) и **не применяем** для предсказуемых частей (API, хранилище, подтверждение баг-репортов). Код PoC не переносится в продукт — переносятся выводы: промпты, лимиты попыток, выбор модели.

---

## 7. Чек-лист самопроверки

- [x] Диаграммы модели C4 из работы №2 присутствуют, детализируемый контейнер обозначен (API Service, выделен оранжевым)
- [x] Диаграмма последовательности: действительные контейнеры и компоненты модели C4, ветвь `alt` (а также `break` и `opt`), у каждого вызова — метод и параметры
- [x] Модель базы данных: 11 сущностей, атрибуты с типами и обязательностью, связи с кратностями в нотации Crow's Foot (1..*, 0..1, ∗..∗), первичные и внешние ключи, обоснование выбора СУБД
- [x] Код: сквозной срез UC-14 через все слои (UI → контроллер → служба → предметная область → хранилище → БД → брокер)
- [x] Таблица «принцип → где → фрагмент → что даёт» заполнена для восьми принципов
- [x] По каждому дополнительному принципу — заключение с привязкой к проекту
- [x] Исходные тексты диаграмм зафиксированы в репозитории (`c4/*.puml`, `sequence.puml`, `db/erd.mmd`)
- [x] Код собирается и запускается: 16 тестовых функций Go и 6 тестов Vitest проходят, стенд поднимается через Docker Compose, снимок запуска — `run.png`
