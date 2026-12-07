# Ledger

`ledger` — Go-модуль с бизнес-логикой приложения: транзакции, бюджеты по категориям, валидация и сводные отчёты.

Модуль не является самостоятельным HTTP-сервером: его импортирует **Gateway** и вызывает функции напрямую. Отдельная команда `cmd/ledger` нужна для проверки подключений к PostgreSQL и Redis.

## Что теперь хранится где

| Данные | Хранилище | Подробности |
|--------|-----------|-------------|
| Транзакции | PostgreSQL, таблица `expenses` | `amount`, `category`, `description`, `date` |
| Бюджеты | PostgreSQL, таблица `budgets` | уникальная `category`, лимит `limit_amount` |
| Сводный отчёт | Redis, ключ `report:summary:<from>:<to>` | JSON, TTL **30 секунд** |

Раньше транзакции и бюджеты хранились в памяти процесса (срез и `map`). Теперь источник истины — PostgreSQL, поэтому данные сохраняются между перезапусками. Отчёт не хранится в БД как отдельная сущность: он вычисляется SQL-запросом `SUM(amount) ... GROUP BY category` и кладётся в Redis, чтобы повторные одинаковые запросы не нагружали базу.

## Требования

* **Go 1.27.1+**.
* **PostgreSQL 16** (подойдёт и более новый).
* **Redis** (образ `redis:latest` из `docker-compose.yml`).
* **Goose v3** — миграции.
* `psql`/`createdb` — только если создаёте БД без Docker.

## 1. Создать базу данных

### Вариант A: Docker Compose (рекомендуется)

Из корня репозитория:

```bash
docker compose up -d postgres redis
```

Compose сам создаёт базу `cashapp` с параметрами:

```text
POSTGRES_DB=cashapp
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
```

Проверить, что контейнеры поднялись:

```bash
docker compose ps
docker exec postgres_cashapp pg_isready -U postgres -d cashapp
docker exec cashapp-redis redis-cli ping
```

### Вариант B: локальный PostgreSQL

Если PostgreSQL установлен на машине:

```bash
createdb -U postgres -h localhost cashapp
# или:
psql -U postgres -h localhost -c "CREATE DATABASE cashapp;"
```

Если база уже есть, повторно создавать её не нужно. При других логине/пароле/порте измените `DATABASE_URL` в примерах ниже.

## 2. Применить миграции Goose

Установка Goose (один раз):

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Убедитесь, что `$(go env GOPATH)/bin` есть в `PATH`.

Из корня репозитория:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"

# применить все миграции
goose -dir ledger/migrations postgres "$DATABASE_URL" up

# проверить статус
goose -dir ledger/migrations postgres "$DATABASE_URL" status
```

Ожидаемый статус:

```text
Applied At                  Migration
=======================================
Fri Nov 27 10:51:43 2026 -- 20261113151541_init_tables.sql
```

Полезные команды:

```bash
# откатить последнюю миграцию
goose -dir ledger/migrations postgres "$DATABASE_URL" down

# откатить всё
goose -dir ledger/migrations postgres "$DATABASE_URL" reset

# применить заново
goose -dir ledger/migrations postgres "$DATABASE_URL" up
```

Альтернативно можно задать параметры Goose переменными окружения:

```bash
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING="$DATABASE_URL"
export GOOSE_MIGRATION_DIR=ledger/migrations

goose up
goose status
```

Миграция `20261113151541_init_tables.sql` создаёт:

```sql
budgets(id, category UNIQUE, limit_amount NUMERIC(14,2) CHECK > 0)
expenses(id, amount NUMERIC(14,2) CHECK <> 0, category, description, date)
```

## 3. Настроить окружение

Ledger читает настройки из переменных окружения. `DATABASE_URL` имеет приоритет: если она задана, переменные `DB_*` не используются.

| Переменная | По умолчанию | Назначение |
|------------|--------------|------------|
| `DATABASE_URL` | — | полная строка подключения к PostgreSQL |
| `DB_HOST` | `localhost` | хост PostgreSQL, если `DATABASE_URL` не задана |
| `DB_PORT` | `5432` | порт PostgreSQL |
| `DB_USER` | `postgres` | пользователь PostgreSQL |
| `DB_PASS` | `postgres` | пароль PostgreSQL |
| `DB_NAME` | `cashapp` | имя базы |
| `REDIS_ADDR` | `localhost:6379` | адрес Redis (`host:port`) |
| `REDIS_DB` | `0` | номер логической БД Redis (целое число) |
| `REDIS_PASSWORD` | пустая строка | пароль Redis, если он включён |

Пример для bash:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
export REDIS_ADDR="localhost:6379"
export REDIS_DB=0
export REDIS_PASSWORD=""
```

Пример для Windows PowerShell:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
$env:REDIS_ADDR   = "localhost:6379"
$env:REDIS_DB     = "0"
$env:REDIS_PASSWORD = ""
```

Файл `ledger/.env` (он в `.gitignore`) можно использовать при запуске `go run ./cmd/ledger` — команда загружает его через `godotenv`:

```dotenv
DATABASE_URL=postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable
REDIS_ADDR=localhost:6379
REDIS_DB=0
REDIS_PASSWORD=
```

## 4. Запустить Ledger

Из каталога `ledger`:

```bash
cd ledger
go run ./cmd/ledger
```

Команда подключается к PostgreSQL, затем к Redis, печатает результат и завершается:

```text
Successfully connected to PostgreSQL
Successfully connected to Redis
```

Если вывод содержит ошибку:

* `DB does not response` — PostgreSQL не запущен, неверны `DATABASE_URL`/`DB_*` или не создана база;
* `Redis does not respond` — не запущен Redis или неверен `REDIS_ADDR`;
* `invalid REDIS_DB value` — `REDIS_DB` не является целым числом.

Для работы HTTP API запускайте Gateway — он импортирует `ledger` и использует те же подключения (см. [../gateway/README.md](../gateway/README.md)).

## 5. Кэш отчётов в Redis

`GetReportSummary(ctx, from, to)`:

1. Формирует ключ `report:summary:<from>:<to>`, например `report:summary:2026-01-01:2026-12-31`.
2. Пытается прочитать JSON из Redis. При попадании возвращает его без запроса к PostgreSQL.
3. При промахе выполняет запрос:

   ```sql
   SELECT category, COALESCE(SUM(amount), 0)
   FROM expenses
   WHERE date >= $1 AND date <= $2
   GROUP BY category
   ```

4. Складывает суммы в `total`, сохраняет JSON в Redis с TTL `30s`.

Важно:

* TTL **не продлевается** при чтении из кэша: `SET` выполняется только при промахе. Поэтому второй одинаковый запрос видит, что TTL уменьшился, а не сбросился на 30.
* Запись новых транзакций и бюджетов **не инвалидирует** кэш. Свежие данные появятся в отчёте после истечения TTL (не более 30 секунд) либо после ручного удаления ключа:

  ```bash
  docker exec cashapp-redis redis-cli DEL "report:summary:2026-01-01:2026-12-31"
  ```

* Redis обязателен для отчётов: при недоступном Redis `GetReportSummary` вернёт ошибку, и Gateway ответит `500`.

Посмотреть ключи и TTL:

```bash
docker exec cashapp-redis redis-cli --scan --pattern 'report:summary:*'
docker exec cashapp-redis redis-cli TTL "report:summary:2026-01-01:2026-12-31"
```

## Бизнес-логика

* `Transaction`: `ID`, `Amount`, `Category`, `Description`, `Date`. Валидация: `Amount > 0`, `Category` не пустая.
* `Budget`: `Category`, `Limit`. Валидация: `Limit > 0`, `Category` не пустая.
* `AddTransaction`:
  1. валидирует транзакцию;
  2. если для категории задан бюджет, суммирует все траты этой категории (за всё время) и добавляет новую сумму;
  3. при превышении лимита возвращает `ErrBudgetExceeded`, транзакция не сохраняется (Gateway отдаёт `409 Conflict`);
  4. иначе вставляет запись в `expenses`.
* `SetBudget` — `INSERT ... ON CONFLICT(category) DO UPDATE`, поэтому повторный запрос обновляет лимит.
* `ListTransactions` — сортировка `date DESC, id DESC`.
* `ListBudgets` — сортировка по `category`.
* `LoadBudgets(io.Reader)` — читает JSON-массив бюджетов и сохраняет каждый через `SetBudget` (формат — `budgets.json`).
