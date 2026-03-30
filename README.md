# calendar-service

Сервис предоставляет HTTP API для управления событиями небольшого календаря: создание, обновление, удаление и выборка событий по дню/неделе/месяцу для конкретного `user_id`. 

---

## Структура проекта

```text
.
├── config
│   └── config.yaml     # Конфигурация: порт HTTP-сервера и уровень логирования
└── cmd
│   └── calendar        # Точка входа приложения
│       └── main.go
└── internal
│   ├── app             # Сборка зависимостей
│   │   └── app.go
│   ├── api             # HTTP слой
│   │   ├── dto
│   │   ├── handler
│   │   ├── middleware
│   │   ├── response
│   │   ├── router
│   │   └── server
│   ├── config          # Загрузка конфигурации
│   │   └── config.go
│   ├── domain          # Доменные сущности
│   │   └── event.go
│   ├── repository      # In-memory хранилище событий и архив
│   │   └── event
│   │       ├── repo.go
│   │       └── repo_test.go
│   ├── service         # Бизнес-логика событий
│   │   └── event
│   │       ├── interfaces.go
│   │       ├── mocks.go
│   │       ├── service.go
│   │       └── service_test.go
│   ├── validator       # Форматирование ошибок валидации
│   │   └── validator.go
│   └── worker          # Фоновые задачи: архивация и обработка напоминаний
│       ├── reminder.go
│       └── archiver.go
├── Dockerfile      
├── Makefile         
├── docker-compose.yml
├── go.mod
└── go.sum
```

---

## Возможности

- `POST /create_event` — создание события
- `POST /update_event` — обновление события
- `POST /delete_event` — удаление события
- `GET /events_for_day` — события на день
- `GET /events_for_week` — события на неделю
- `GET /events_for_month` — события на месяц
- JSON (`application/json`) и `application/x-www-form-urlencoded` для `POST`
- Логирование каждого запроса (метод, путь, статус, длительность)
- Защита от зависания запросов по таймауту
- Архив событий и поддержка query `include_archived`
- Напоминания (`reminder`) и фоновая обработка просроченных напоминаний

---

## Установка и запуск

### Клонирование репозитория

```bash
git clone https://github.com/akhmed9505/calendar-service
cd calendar-service
```

### Конфигурация

Конфигурация читается из `config/config.yaml`.

```yaml
http_server:
  port: "8080"      # Порт HTTP-сервера

logger:
  level: "debug"    # Уровень логирования
```


### Запуск через Docker

```bash
make docker-up
```

Остановить и удалить контейнеры и volume:

```bash
make docker-down
```

### Запуск тестов

Unit-тесты запускаются командой:

```bash
make test
```

### Запуск линтера и форматирование

```bash
make lint
make format
```

---

## Примеры запросов

### `POST /create_event`

```bash
curl -sS -X POST 'http://localhost:8080/create_event' \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "user-123",
    "date": "2026-03-29T10:00:00Z",
    "title": "Team Meeting",
    "reminder": "2026-03-29T09:45:00Z"
  }'
```

```json
{"result":{"id":"event-456","message":"event created"}}
```

### `POST /update_event`

```bash
curl -sS -X POST 'http://localhost:8080/update_event' \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "user-123",
    "event_id": "event-456",
    "title": "Updated Title",
    "date": "2026-04-05T15:00:00Z"
  }'
```

```json
{"result":{"event_id":"event-456","message":"event updated"}}
```

### `POST /delete_event`

```bash
curl -sS -X POST 'http://localhost:8080/delete_event' \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "user-123",
    "event_id": "event-456"
  }'
```

```json
{"result":{"event_id":"event-456","message":"event deleted"}}%
```

### `GET /events_for_day`

```bash
curl -sS -X GET 'http://localhost:8080/events_for_day?user_id=user-123&date=2026-03-29&include_archived=false'
```

```json
{
  "result": [
    {
      "id": "b7b7f4b3-e437-4e63-b18a-b9816cda86aa",
      "user_id": "user-123",
      "date": "2026-03-30T16:47:00Z",
      "title": "Team Meeting",
      "reminder": "2026-03-30T16:46:00Z",
      "created_at": "2026-03-30T14:10:32.206339933Z",
      "updated_at": "2026-03-30T14:10:32.206340043Z"
    }
  ]
}
```

### `GET /events_for_week`

```bash
curl -sS -X GET 'http://localhost:8080/events_for_week?user_id=user-123&date=2026-03-29&include_archived=false'
```

```json
{ "result": [] }
```

### `GET /events_for_month`

```bash
curl -sS -X GET 'http://localhost:8080/events_for_month?user_id=user-123&date=2026-03-01&include_archived=false'
```

```json
{
  "result": [
    {
      "id": "b7b7f4b3-e437-4e63-b18a-b9816cda86aa",
      "user_id": "user-123",
      "date": "2026-03-30T16:47:00Z",
      "title": "Team Meeting",
      "reminder": "2026-03-30T16:46:00Z",
      "created_at": "2026-03-30T14:10:32.206339933Z",
      "updated_at": "2026-03-30T14:10:32.206340043Z"
    }
  ]
}
```

### Reminder

```bash
curl -sS -X POST 'http://localhost:8080/create_event' \
-H 'Content-Type: application/json' \
-d '{
  "user_id": "user-123",
  "date": "2026-03-30T15:00:00Z",
  "title": "Reminder Test",
  "reminder": "2026-03-30T14:40:00Z"
}'
```

```json
{"result":{"id":"event-456","message":"event created"}}
```

Напоминание в логах:

```text
calendar_server  | 2026-03-30T14:40:55.607Z	INFO	worker/reminder.go:85	reminder triggered	{"event_id": "49eb8b2c-2990-445e-ba24-ff872c8f5a79", "user_id": "user-123",             "title": "Reminder Test", "reminder_time": "2026-03-30T14:40:00.000Z"}
```

---

## Стек технологий

- Go `1.26.1`
- Gin (`v1.12.0`) — HTTP роутинг
- go-playground/validator (`v10.30.1`) — валидация входных данных
- Zap (`v1.27.1`) — структурированное логирование
- YAML (`v3.0.1`) — чтение конфигурации
- Docker / Docker Compose — контейнеризация и запуск
- Testify (`v1.11.1`), GoMock (`v1.6.0`) — тестирование и моки

