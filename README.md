# FinancialApp — Ledger & Gateway

Учебный проект на Go из двух модулей в одном репозитории:

* **Gateway** — HTTP-сервер (REST API) на `:8080`. Принимает клиентские запросы и вызывает функции модуля `ledger`.
* **Ledger** — бизнес-логика: транзакции, бюджеты по категориям, валидация и сводные отчёты. Раньше данные хранились в памяти, теперь — в **PostgreSQL**, а отчёты кэшируются в **Redis**.

## Что изменилось

* Транзакции и бюджеты хранятся в PostgreSQL (таблицы `expenses` и `budgets`), а не в срезах и `map` в памяти. Данные переживают перезапуск Gateway.
* Сводный отчёт `GET /api/reports/summary` считается SQL-запросом и кэшируется в Redis на короткий TTL — **30 секунд**. Повторный запрос с теми же `from`/`to` не обращается к PostgreSQL.
* Gateway по-прежнему обращается к тем же HTTP-эндпойнтам (`/api/transactions`, `/api/budgets`), контракт API не менялся. Изменился только слой хранения внутри Ledger: вместо памяти — PostgreSQL. Дополнительно появился эндпойнт отчёта.
* Схема БД версионируется миграциями [Goose](https://github.com/pressly/goose).

## Структура проекта

```text
go_task2/
├── go.work                       # рабочее пространство с модулями gateway и ledger
├── docker-compose.yml            # PostgreSQL 16 и Redis для локального запуска
├── gateway/                      # HTTP-слой
│   ├── README.md                 # запуск Gateway, API и cURL-примеры
│   ├── go.mod
│   ├── main.go                   # подключение к PostgreSQL/Redis и запуск :8080
│   └── internal/api/
│       ├── dto.go                # DTO запросов/ответов
│       ├── handlers.go           # обработчики эндпойнтов
│       ├── handlers_test.go      # HTTP-тесты (httptest)
│       ├── middleware.go         # логирование запросов
│       └── router.go             # маршруты /api/... + /ping
├── ledger/                       # бизнес-логика (библиотека)
│   ├── README.md                 # БД, миграции Goose, PostgreSQL и Redis
│   ├── go.mod
│   ├── db.go                     # подключение к PostgreSQL (pgx)
│   ├── redis.go                  # подключение к Redis
│   ├── budget.go                 # Budget, SetBudget, ListBudgets, LoadBudgets
│   ├── transaction.go            # Transaction, AddTransaction, ListTransactions
│   ├── report.go                 # GetReportSummary + кэш в Redis
│   ├── validatable.go            # интерфейс Validatable, CheckValid
│   ├── ledger_test.go            # тесты валидации/бюджета
│   ├── cmd/ledger/main.go        # проверка подключений к PostgreSQL и Redis
│   └── migrations/
│       └── 20261113151541_init_tables.sql
├── .gitignore
└── README.md                     # этот файл
```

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

> Gateway не читает файл `.env` — переменные должны быть заданы в окружении. Ledger-проверка `go run ./cmd/ledger` умеет читать `ledger/.env`.

### 4. Проверить API

```bash
curl http://localhost:8080/api/transactions

curl "http://localhost:8080/api/reports/summary?from=2026-01-01&to=2026-12-31"
```

Полный набор примеров, включая два одинаковых запроса отчёта для демонстрации кэша, — в [gateway/README.md](gateway/README.md).

## Тесты

Без `TEST_DATABASE_URL` интеграционные тесты PostgreSQL пропускаются, а тесты валидации выполняются:

```bash
go test gateway/... ledger/...
```

Для полного прогона создайте **отдельную** тестовую базу (тесты очищают таблицы `budgets` и `expenses`):

```bash
docker exec postgres_cashapp psql -U postgres -c "CREATE DATABASE cashapp_test;"

export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp_test?sslmode=disable"
goose -dir ledger/migrations postgres "$TEST_DATABASE_URL" up
go test -p 1 gateway/... ledger/... -v
```

Флаг `-p 1` обязателен для интеграционного прогона: пакеты `gateway/internal/api` и `ledger` используют одну тестовую базу, а по умолчанию `go test` запускает пакеты параллельно, и они мешали бы друг другу.

## Документация по сервисам

* [gateway/README.md](gateway/README.md) — запуск, переменные окружения, таблица эндпойнтов, cURL-примеры и проверка кэша.
* [ledger/README.md](ledger/README.md) — создание БД, миграции Goose, настройка PostgreSQL/Redis, модель данных и TTL кэша.

## Требования

* **Go 1.27.1+** (модули объявлены с этой версией в `go.mod`).
* **Docker** и Docker Compose — для PostgreSQL и Redis (или локально установленные PostgreSQL и Redis).
* **Goose v3** — для миграций.
* **curl** — для проверки эндпойнтов. В Windows PowerShell используйте `curl.exe`, иначе `curl` — это псевдоним `Invoke-WebRequest`.
