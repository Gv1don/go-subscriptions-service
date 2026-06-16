# Subscriptions Service

REST-сервис для агрегации данных об онлайн подписках пользователей.

## Стек

- **Go 1.26** — язык разработки
- **chi** — HTTP роутер
- **pgx** — драйвер PostgreSQL
- **golang-migrate** — миграции БД
- **slog** — структурированное логирование (JSON)
- **cleanenv** — конфигурация из .env
- **swaggo** — Swagger документация
- **testcontainers** — интеграционные тесты
- **Docker / Docker Compose** — контейнеризация

## Запуск

```bash
docker-compose up -d
```

Сервис будет доступен на `http://localhost:8080`.

### Локальный запуск (без Docker)

```bash
# 1. Запустите PostgreSQL и создайте БД:
#    CREATE DATABASE subscriptions;
#    CREATE USER subscriptions WITH PASSWORD 'subscriptions';
#    GRANT ALL ON DATABASE subscriptions TO subscriptions;

# 2. Скопируйте .env.example в .env и при необходимости поправьте настройки
cp .env.example .env

# 3. Запустите сервис
go run ./cmd/server
```

## API

### Подписки

| Метод | Путь | Описание |
|-------|------|----------|
| `POST`   | `/api/v1/subscriptions` | Создать подписку |
| `GET`    | `/api/v1/subscriptions` | Список подписок |
| `GET`    | `/api/v1/subscriptions/{id}` | Получить подписку по ID |
| `PATCH`  | `/api/v1/subscriptions/{id}` | Обновить подписку |
| `DELETE` | `/api/v1/subscriptions/{id}` | Удалить подписку |
| `GET`    | `/api/v1/subscriptions/total-cost` | Суммарная стоимость за период |

### Примеры запросов

**Создание подписки:**
```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

**Список с фильтрацией:**
```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&limit=10&offset=0"
```

**Суммарная стоимость за период:**
```bash
curl "http://localhost:8080/api/v1/subscriptions/total-cost?start_date=01-2025&end_date=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

### Swagger

После запуска доступен по адресу: `http://localhost:8080/swagger/`

## Конфигурация

Переменные окружения (файл `.env`):

| Переменная | Значение по умолчанию | Описание |
|------------|----------------------|----------|
| `DATABASE_URL` | — | URL подключения к PostgreSQL |
| `SERVER_PORT` | `8080` | Порт сервера |
| `LOG_LEVEL` | `info` | Уровень логирования (debug, info, warn, error) |

## Миграции

```bash
migrations/
├── 000001_init.up.sql     # Создание таблицы subscriptions
├── 000001_init.down.sql   # Удаление таблицы
└── seed.sql               # Тестовые данные
```

Миграции применяются автоматически при старте сервиса.

### Заполнение тестовыми данными

```bash
# через Go (должен быть запущен PostgreSQL)
go run ./cmd/seed

# или напрямую в psql
psql -U subscriptions -d subscriptions -f migrations/seed.sql
```

## Тестирование

```bash
# Unit-тесты
go test ./internal/handler/... -v -count=1

# Интеграционные тесты
go test ./internal/repository/... -v -count=1 -timeout 120s

# Все тесты
go test ./... -v -count=1 -timeout 180s
```

## Структура проекта

```
├── cmd/
│   ├── server/main.go       # Точка входа
│   └── seed/main.go         # Сидер тестовых данных
├── internal/
│   ├── config/config.go     # Конфигурация
│   ├── model/               # Модели данных
│   ├── repository/          # Слой работы с БД
│   ├── handler/             # HTTP хендлеры
│   ├── middleware/          # Middleware (логирование)
│   └── server/server.go     # Сборка и запуск сервера
├── migrations/              # SQL миграции
├── docs/                    # Swagger документация
├── Dockerfile
└── docker-compose.yml
```
