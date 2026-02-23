# Task Service

## Запуск

```bash
docker compose up -d --build
bash scripts/elk-init.sh
```

## Smoke

```bash
bash docs/curls.sh
```

Smoke-скрипт проходит все ручки:
- auth: register/login
- teams: create/list/invite
- tasks: create/list/update/history/comments
- reports: все 3 report ручки
- service: healthz/metrics

## Интеграционные тесты

```bash
go test ./...
go test -tags=integration ./internal/task/infrastructure/repository -v -count=1 -timeout 10m
```

`integration` тесты репозитория используют один MySQL-контейнерр на весь пакет.

## Нагрузочный прогон

```bash
MODE=tasks_db bash docs/load/latency_ramp.sh
```

Примечания:
- 429  — ожидаемое поведение при срабатывании rate limit.
- результаты пишутся в `docs/load_reports/`.
