# FinancialApp — Ledger & Gateway

Учебный проект на Go из двух модулей в одном репозитории:

* **Gateway** — HTTP-сервер (REST API) на `:8080`. Принимает клиентские запросы и вызывает методы сервиса Ledger.
* **Ledger** — доменная логика, сервисный слой, репозитории PostgreSQL/Redis и фабрика сборки. Данные хранятся в **PostgreSQL**, отчёты кэшируются в **Redis**.

## Слои Ledger

| Слой | Пакет | Ответственность |
|------|-------|-----------------|
| Домен | `ledger/domain` | Сущности `Budget` и `Transaction`, их валидация, ошибки и интерфейсы репозиториев/кэша |
| Сервис | `ledger/service` | Интерфейс `Service`, бизнес-правило бюджета, кэширование отчётов |
| Репозитории | `ledger/internal/repository/pg`, `ledger/internal/repository/rediscache` | SQL-запросы к PostgreSQL и работа с Redis |
| Сборка | `ledger/app` | Чтение env, подключение к PostgreSQL/Redis, создание репозиториев и сервиса |
| HTTP | `gateway/internal/api` | DTO, обработчики и маршруты; знает только интерфейс `service.Service` |

Направление зависимостей:

```text
Gateway ──> service.Service <── app (фабрика)
                │                  │
                v                  v
             domain <── repository/pg, repository/rediscache
```

* `domain` не зависит от репозиториев, Redis и HTTP.
* `repository/*` реализует доменные интерфейсы и не знает про Gateway.
* `service` зависит только от доменных интерфейсов, а не от PostgreSQL/Redis.
* `app` — единственное место, где выбираются конкретные реализации.
* Gateway импортирует только `ledger/app` (фабрику) и `ledger/service` (интерфейс и типы), но не `database/sql`, `pgx` или `repository/*`.

## Структура проекта

```text
go_task2/
├── go.work                       # рабочее пространство с модулями gateway и ledger
├── docker-compose.yml            # PostgreSQL 16 и Redis для локального запуска
├── gateway/
│   ├── README.md                 # запуск Gateway, API и cURL-примеры
│   ├── go.mod
│   ├── main.go                   # app.New(ctx) -> api.NewRouter(svc)
│   └── internal/api/
│       ├── dto.go                # DTO и преобразования в типы сервиса
│       ├── handlers.go           # Handler{svc service.Service}
│       ├── handlers_test.go      # HTTP-тесты с fake-сервисом
│       ├── middleware.go         # логирование запросов
│       └── router.go             # NewRouter(svc service.Service)
├── ledger/
│   ├── README.md                 # БД, миграции, архитектура и запуск
│   ├── go.mod
│   ├── ledger_test.go            # тесты валидации и правила бюджета
│   ├── domain/
│   │   ├── budget.go             # Budget и Validate
│   │   ├── transaction.go        # Transaction и Validate
│   │   ├── errors.go             # ErrBudgetExceeded, ErrNotFound
│   │   └── contracts.go          # BudgetRepository, ExpenseRepository, ReportCache
│   ├── service/
│   │   └── service.go            # Service, реализация, правило бюджета, кэш отчёта
│   ├── internal/repository/
│   │   ├── pg/
│   │   │   ├── budget.go         # upsert, GetByCategory, List
│   │   │   └── expense.go        # Add (RETURNING id), List, SumByCategory, SumByCategoryBetween
│   │   └── rediscache/
│   │       └── report_cache.go   # JSON-кэш отчёта с TTL
│   ├── app/
│   │   ├── app.go                # New(ctx) (service.Service, closeFn, error)
│   │   └── config.go             # DATABASE_URL/DB_* и REDIS_*
│   ├── cmd/ledger/main.go        # проверка подключений через фабрику
│   └── migrations/
│       └── 20261113151541_init_tables.sql
├── .gitignore
└── README.md                     # этот файл
```

## Инициализация в Gateway

Gateway не создаёт подключения к БД и не знает про репозитории. Он вызывает одну фабрику и получает готовый интерфейс сервиса:

```go
svc, closeFn, err := app.New(context.Background())
if err != nil {
	log.Fatalf("Failed to initialize Ledger: %v", err)
}
defer closeFn()

http.ListenAndServe(":8080", api.NewRouter(svc))
```

`app.New`:

1. читает `DATABASE_URL` (или fallback `DB_*`) и `REDIS_ADDR`/`REDIS_DB`/`REDIS_PASSWORD`;
2. открывает `sql.DB` и делает `PingContext` с переданным `context.Context`;
3. создаёт клиент Redis и проверяет соединение;
4. собирает `pg.BudgetRepository`, `pg.ExpenseRepository` и `rediscache.ReportCache`;
5. возвращает `service.Service`, функцию закрытия ресурсов и ошибку.

Миграции внутри фабрики **не выполняются** — их применяют отдельно через Goose.

## Быстрый старт

### 1. Поднять PostgreSQL и Redis

Из корня репозитория:

```bash
docker compose up -d postgres redis
```

Docker Compose создаёт базу `cashapp` (пользователь `postgres`, пароль `postgres`) и публикует порты `5432` и `6379`.

### 2. Применить миграции

Установите Goose, если его ещё нет:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Затем из корня репозитория:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
goose -dir ledger/migrations postgres "$DATABASE_URL" up
goose -dir ledger/migrations postgres "$DATABASE_URL" status
```

Миграция создаёт таблицы `budgets` и `expenses`. Подробнее — в [ledger/README.md](ledger/README.md).

### 3. Запустить Gateway

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
export REDIS_ADDR="localhost:6379"
export REDIS_DB=0
export REDIS_PASSWORD=""

cd gateway
go run .
```

Ожидаемый вывод:

```text
Successfully connected to PostgreSQL
Successfully connected to Redis
2026/12/07 15:54:29 Gateway listening on :8080
```

> Gateway не читает файл `.env` — переменные должны быть заданы в окружении. Проверка `go run ./cmd/ledger` из каталога `ledger` умеет читать `ledger/.env`.

### 4. Проверить API

```bash
curl http://localhost:8080/api/transactions

curl "http://localhost:8080/api/reports/summary?from=2026-01-01&to=2026-12-31"
```

Полный набор примеров, включая два одинаковых запроса отчёта для демонстрации кэша, — в [gateway/README.md](gateway/README.md).

## Тесты

Тесты домена, сервиса и HTTP-слоя используют fake-репозитории и fake-сервис, поэтому PostgreSQL и Redis для них не нужны:

```bash
go test gateway/... ledger/...
```

Проверяются валидация сущностей, правило превышения бюджета, коды ответов, `Content-Type` и формат ошибок.

## Документация по сервисам

* [gateway/README.md](gateway/README.md) — запуск, переменные окружения, таблица эндпойнтов, cURL-примеры и проверка кэша.
* [ledger/README.md](ledger/README.md) — создание БД, миграции Goose, слои, настройка PostgreSQL/Redis и TTL кэша.

## Требования

* **Go 1.27.1+** (модули объявлены с этой версией в `go.mod`).
* **Docker** и Docker Compose — для PostgreSQL и Redis (или локально установленные PostgreSQL и Redis).
* **Goose v3** — для миграций.
* **curl** — для проверки эндпойнтов. В Windows PowerShell используйте `curl.exe`, иначе `curl` — это псевдоним `Invoke-WebRequest`.
