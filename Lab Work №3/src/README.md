# Код ЛР №3

Код лабораторной — это код рабочего проекта, он лежит в корне репозитория, а не в этой папке. Так лабораторные не расходятся с проектом и не переписываются заново.

Срез **UC-14 [FR-14] «Подтверждение баг-репорта»** проходит через все слои:

| Слой | Компонент C4 | Файлы |
|---|---|---|
| UI | Web UI | [`web/src/review/ReviewPage.tsx`](<../../web/src/review/ReviewPage.tsx>), [`FindingCard.tsx`](<../../web/src/review/FindingCard.tsx>), [`web/src/api/client.ts`](<../../web/src/api/client.ts>) |
| Контроллер | Review Controller, Auth Guard | [`backend/internal/httpapi/`](<../../backend/internal/httpapi/>) |
| Прикладная служба | Review Service | [`backend/internal/review/service.go`](<../../backend/internal/review/service.go>), [`ports.go`](<../../backend/internal/review/ports.go>) |
| Предметная область | Pipeline Domain Model | [`backend/internal/domain/`](<../../backend/internal/domain/>) |
| Хранилище | Repositories | [`backend/internal/storage/postgres/store.go`](<../../backend/internal/storage/postgres/store.go>), [`backend/migrations/00001_init.sql`](<../../backend/migrations/00001_init.sql>) |
| События | Command Publisher | [`backend/internal/outbox/relay.go`](<../../backend/internal/outbox/relay.go>), [`backend/internal/rabbitmq/publisher.go`](<../../backend/internal/rabbitmq/publisher.go>) |
| Сборка | — | [`backend/cmd/api/main.go`](<../../backend/cmd/api/main.go>) |

Запуск и тесты — в [README в корне репозитория](<../../README.md#код-проекта>) и в [отчёте, п. 5.9](<../docs/LAB_3_REPORT.md#59-сборка-и-запуск>).
