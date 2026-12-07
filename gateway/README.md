# Gateway

`gateway` — HTTP-слой приложения на `:8080`. Он принимает REST-запросы, валидирует DTO и вызывает функции модуля `ledger`.

## Что изменилось

Набор HTTP-эндпойнтов остался прежним:

* `POST /api/transactions`, `GET /api/transactions`;
* `POST /api/budgets`, `GET /api/budgets`.

Gateway по-прежнему не хранит данные сам и обращается к тем же функциям Ledger. Изменился слой хранения внутри Ledger: вместо памяти — **PostgreSQL**. Поэтому транзакции и бюджеты сохраняются после перезапуска Gateway. Дополнительно добавлен эндпойнт сводного отчёта `GET /api/reports/summary`, который кэшируется в **Redis** на 30 секунд.

## Подготовка инфраструктуры

Нужны PostgreSQL и Redis. Из корня репозитория:

```bash
docker compose up -d postgres redis
```

Docker Compose создаёт базу `cashapp` автоматически. Если вы используете локальный PostgreSQL, создайте базу по инструкции из [../ledger/README.md](../ledger/README.md).

Примените миграции Goose (подробнее — в [../ledger/README.md](../ledger/README.md)):

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
goose -dir ledger/migrations postgres "$DATABASE_URL" up
```

Gateway не читает `.env`, поэтому переменные окружения нужно экспортировать в оболочке, из которой запускается сервер:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
export REDIS_ADDR="localhost:6379"
export REDIS_DB=0
export REDIS_PASSWORD=""
```

| Переменная | Пример | Назначение |
|------------|--------|------------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable` | подключение к PostgreSQL |
| `REDIS_ADDR` | `localhost:6379` | адрес Redis |
| `REDIS_DB` | `0` | номер логической БД Redis |
| `REDIS_PASSWORD` | `` (пусто) | пароль Redis, если включён |

Если `DATABASE_URL` не задана, Ledger использует fallback-переменные `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME` (по умолчанию `localhost:5432`, `postgres/postgres`, база `cashapp`).

## Запуск

```bash
cd gateway
go run .
```

Ожидаемый вывод:

```text
Successfully connected to PostgreSQL
Successfully connected to Redis
2026/12/07 15:54:29 Gateway listening on :8080
```

Сервер слушает `http://localhost:8080`. Если порт занят, освободите его или измените адрес в `main.go`.

## API

Все ответы API — JSON с заголовком `Content-Type: application/json; charset=utf-8`, кроме `GET /ping`, который возвращает простой текст `pong`.

| Метод | Путь | Описание | Успешный ответ |
|-------|------|----------|----------------|
| `GET` | `/ping` | Проверка живости | `200 OK`, текст `pong` |
| `POST` | `/api/transactions` | Создать транзакцию | `201 Created` |
| `GET` | `/api/transactions` | Список транзакций | `200 OK` |
| `POST` | `/api/budgets` | Создать или обновить бюджет | `201 Created` |
| `GET` | `/api/budgets` | Список бюджетов | `200 OK` |
| `GET` | `/api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Сводка трат за период | `200 OK` |

`from` и `to` обязательны, даты включительно, формат `YYYY-MM-DD`.

### Формат ошибок

```json
{"error": "описание ошибки"}
```

| Статус | Когда возникает |
|--------|-----------------|
| `400 Bad Request` | некорректный JSON, неверный формат даты, не пройдена валидация, отсутствует `from`/`to` |
| `409 Conflict` | транзакция превышает бюджет категории (`{"error":"budget exceeded"}`) |
| `500 Internal Server Error` | ошибка PostgreSQL/Redis или другая внутренняя ошибка |

## Примеры cURL

Примеры ниже предполагают, что Gateway запущен на `localhost:8080`, а база пустая. Даты можно заменить на свои; главное, чтобы дата транзакции попадала в диапазон отчёта.

### 1. Создать бюджет

```bash
curl -sS -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"food","limit":5000}'
```

```json
{"category":"food","limit":5000}
```

Повторный запрос с той же категорией обновляет лимит (используется `INSERT ... ON CONFLICT ... DO UPDATE`).

### 2. Создать транзакцию

```bash
curl -sS -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"food","description":"lunch","date":"2026-12-07"}'
```

```json
{"id":1,"amount":450,"category":"food","description":"lunch","date":"2026-12-07"}
```

### 3. Получить список транзакций

```bash
curl -sS http://localhost:8080/api/transactions
```

```json
[{"id":1,"amount":450,"category":"food","description":"lunch","date":"2026-12-07"}]
```

Данные приходят из PostgreSQL, поэтому список не пропадёт после перезапуска Gateway.

### 4. Получить список бюджетов

```bash
curl -sS http://localhost:8080/api/budgets
```

```json
[{"category":"food","limit":5000}]
```

### 5. Проверить превышение бюджета

При лимите `5000` и уже потраченных `450` транзакция на `6000` превышает лимит:

```bash
curl -sS -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":6000,"category":"food","description":"too much","date":"2026-12-07"}'
```

```json
{"error":"budget exceeded"}
```

HTTP-статус — `409 Conflict`, транзакция в базу не записывается.

### 6. Сводный отчёт: два одинаковых запроса подряд

Первый запрос считает сумму в PostgreSQL и кладёт результат в Redis:

```bash
curl -sS "http://localhost:8080/api/reports/summary?from=2026-01-01&to=2026-12-31"
```

```json
{"from":"2026-01-01","to":"2026-12-31","total":450,"by_category":{"food":450}}
```

Сразу же повторите **точно такой же** запрос:

```bash
curl -sS "http://localhost:8080/api/reports/summary?from=2026-01-01&to=2026-12-31"
```

```json
{"from":"2026-01-01","to":"2026-12-31","total":450,"by_category":{"food":450}}
```

Ответ тот же, но второй запрос уже не обращается к PostgreSQL: он читает ключ `report:summary:2026-01-01:2026-12-31` из Redis.

Как убедиться, что это кэш:

```bash
# ключ появился после первого запроса
docker exec cashapp-redis redis-cli --scan --pattern 'report:summary:*'

# TTL сразу после первого запроса — около 30 секунд
docker exec cashapp-redis redis-cli TTL "report:summary:2026-01-01:2026-12-31"

sleep 2

# повторный запрос должен попасть в кэш
curl -sS "http://localhost:8080/api/reports/summary?from=2026-01-01&to=2026-12-31"

# TTL уменьшился (например, 28), а не сбросился на 30
docker exec cashapp-redis redis-cli TTL "report:summary:2026-01-01:2026-12-31"
```

Второй запрос TTL **не продлевает**: запись в Redis происходит только при промахе. Если запустить `redis-cli MONITOR` в отдельном терминале, первый запрос покажет `GET` (промах) и `SET` (запись), а второй — только `GET`:

```bash
docker exec -it cashapp-redis redis-cli MONITOR
```

TTL отчёта — 30 секунд. После создания новой транзакции кэш не сбрасывается автоматически: отчёт может отставать до 30 секунд. Чтобы форсировать пересчёт, удалите ключ:

```bash
docker exec cashapp-redis redis-cli DEL "report:summary:2026-01-01:2026-12-31"
```

### 7. Ошибки формата даты

```bash
curl -sS -i "http://localhost:8080/api/reports/summary?from=2026-01-01"
```

Вернётся `400 Bad Request` с сообщением парсера даты в поле `error`, потому что параметр `to` отсутствует.

## Проверка в Windows PowerShell

В PowerShell `curl` — псевдоним `Invoke-WebRequest`, поэтому используйте `curl.exe` или Git Bash/WSL. JSON с двойными кавычками в PowerShell удобнее передавать из файла:

```powershell
$body = '{"amount":450,"category":"food","description":"lunch","date":"2026-12-07"}'
[System.IO.File]::WriteAllText("$env:TEMP\tx.json", $body, (New-Object System.Text.UTF8Encoding($false)))
curl.exe -sS -X POST http://localhost:8080/api/transactions `
  -H "Content-Type: application/json" `
  --data-binary "@$env:TEMP\tx.json"
```

Переменные окружения в PowerShell:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
$env:REDIS_ADDR = "localhost:6379"
$env:REDIS_DB = "0"
$env:REDIS_PASSWORD = ""
```
