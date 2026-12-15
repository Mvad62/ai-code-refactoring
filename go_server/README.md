# demo-user-api (Go)

REST-сервер на Go — порт Python/Flask-приложения из корня проекта.

Модульная архитектура: модели, хранилище, HTTP-хендлеры, утилиты и минимальный `main.go` только для запуска.

## Структура проекта

```
go_server/
├── main.go                     # запуск сервера и сборка зависимостей
├── Dockerfile                  # multi-stage сборка образа
├── docker-compose.yml          # запуск в контейнере
├── test_endpoints.py           # smoke-тесты всех эндпоинтов
├── go.mod / go.sum             # модуль и зависимости
├── models/
│   ├── models.go               # модели данных и DTO ответов
│   └── models_test.go
├── store/
│   ├── store.go                # SQLite + пул активных пользователей
│   └── store_test.go
├── handlers/
│   ├── handlers.go             # роуты и HTTP-хендлеры
│   └── handlers_test.go
├── utils/
│   ├── utils.go                # чтение/запись JSON
│   └── utils_test.go
└── README.md
```

| Пакет | Назначение | Тесты |
|-------|------------|-------|
| `main` | `store.New` → `handlers.Register` → `http.ListenAndServe` | — |
| `models` | `User`, `AddUserRequest`, DTO ответов | JSON-сериализация |
| `store` | `CreateUser`, `GetUserBy`, потокобезопасный пул `active` | CRUD, cap, конкурентность |
| `handlers` | `/adduser`, `/user/{id}`, `/activate/{id}`, `/slow`, `/wrong` | все коды ответов |
| `utils` | `WriteJSON`, `DecodeJSON` | запись и парсинг JSON |

## Требования

- Go 1.22+

## Установка

```bash
cd go_server
go mod tidy
```

## Запуск

### Локально

```bash
go run .
```

Сервер: `http://localhost:8080`  
БД: `go_server/test.db` (создаётся автоматически).

### Бинарный файл

```bash
go build -o demo-user-api.exe .   # Windows
# go build -o demo-user-api .     # Linux/macOS

./demo-user-api.exe
```

## Docker

### Структура

| Файл | Назначение |
|------|------------|
| `Dockerfile` | Multi-stage: `test` (go test) → `build` → runtime |
| `docker-compose.yml` | Сервис `api`, порт 8080, том `./data` для БД; `test` — профиль для тестов |
| `.dockerignore` | Исключает бинарники и `.db` из контекста сборки |

### Переменные окружения

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `ADDR` | `:8080` | Адрес HTTP-сервера |
| `DB_PATH` | `test.db` | Путь к файлу SQLite |

### Запуск через docker compose

```bash
cd go_server
docker compose up --build
```

API: `http://localhost:8080`  
БД: `go_server/data/test.db` (том `./data:/app/data`).

Остановить:

```bash
docker compose down
```

### Запуск через docker build/run

```bash
docker build -t demo-user-api .
docker run --rm -p 8080:8080 demo-user-api
```

С сохранением БД на хосте:

```bash
docker run --rm -p 8080:8080 -v "%cd%\data:/app/data" demo-user-api
```

## Тесты

### Юнит-тесты

```bash
# все пакеты
go test ./...

# подробно
go test ./... -v

# один пакет
go test ./store -v
go test ./handlers -v

# с гонками
go test ./... -race
```

Покрытие:

| Пакет | Кейсы |
|-------|-------|
| `models` | marshal/unmarshal DTO, форма JSON-ответов |
| `store` | создание/чтение пользователя, `ErrNoRows`, лимит пула 50, 100 конкурентных горутин, snapshot — копия |
| `handlers` | 201 / 400 / 200 / 404 / 202 / 500, некорректный id, `SlowTask` |
| `utils` | `WriteJSON`, `DecodeJSON` (валидный и битый JSON) |

### Smoke-тесты эндпоинтов (`test_endpoints.py`)

Проверяет все маршруты живого API (локально или в контейнере):

```bash
# сервер должен быть запущен (go run . или docker compose up)
python test_endpoints.py http://localhost:8080
```

Сценарии: создание пользователей, валидация (400), чтение (200/404), активация, `/slow` → 202 и отзывчивость после него, `/wrong` → 500.

Код выхода `0` — все проверки прошли, `1` — есть ошибки.

### Прогон против Docker

```bash
docker compose up -d --build
python test_endpoints.py http://localhost:8080
```

### Тесты в контейнере (test-stage в Dockerfile)

```bash
# сборка с прогоном go test — упадёт, если тесты красные
docker build --target test -t demo-user-api:test .

# или через compose (профиль test)
docker compose --profile test build test
```

Вывод stage `test`:

```
ok  demo-user-api/handlers  coverage: 100.0%
ok  demo-user-api/store     coverage: 100.0%
ok  demo-user-api/utils     coverage: 100.0%
```

## API

| Метод | Путь | Описание | Успех | Ошибка |
|------|------|----------|-------|--------|
| POST | `/adduser` | Добавить пользователя | 201 | 400 |
| GET | `/user/{id}` | Получить пользователя | 200 | 404 |
| GET, POST | `/activate/{id}` | Отметить активным | 200 | 400 |
| GET | `/slow` | Тяжёлая задача в фоне | 202 | — |
| GET | `/wrong` | Ошибка деления на ноль | 500 | — |

### Примеры curl

```bash
# добавить пользователя
curl -X POST http://localhost:8080/adduser \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice"}'

# получить
curl http://localhost:8080/user/1

# активировать
curl http://localhost:8080/activate/1

# фоновая задача (не блокирует сервер)
curl http://localhost:8080/slow

# обработка ошибки
curl http://localhost:8080/wrong
```

### Формат ответов

**POST /adduser** — body `{"name": "Alice"}`

```json
{"status": "ok", "id": 1, "name": "Alice"}
```

Невалидное имя → `400` `{"error": "invalid_name"}`.

**GET /user/1**

```json
{"id": 1, "name": "Alice"}
```

Нет записи → `404` `{"error": "not_found"}`.

**GET /activate/1**

```json
{"status": "ok", "active": ["1"]}
```

**GET /slow**

```json
{"status": "scheduled"}
```

**GET /wrong**

```json
{"msg": "error", "detail": "division by zero"}
```

## Как это работает

1. **`main`** открывает `store`, регистрирует маршруты и слушает порт.
2. **`handlers`** парсит запрос, валидирует данные и вызывает `store`.
3. **`store`** выполняет параметризованные SQL-запросы и ведёт пул активных id под мьютексом (последние 50).
4. **`models`** описывает контракт JSON — запросы и ответы.
5. **`utils`** — сериализация JSON без дублирования в хендлерах.

Особенности:

- SQLite через `modernc.org/sqlite` (без cgo)
- `POST /slow` считает в отдельной горутине и сразу отвечает `202`
- `GET /wrong` демонстрирует `recover` и ответ `500`

## Быстрая проверка

```bash
go test ./...
go run .
```

Затем в другом терминале:

```bash
curl -s -X POST http://localhost:8080/adduser -H "Content-Type: application/json" -d '{"name":"Test"}'
curl -s http://localhost:8080/user/1
curl -s http://localhost:8080/activate/1
curl -s http://localhost:8080/slow
curl -s http://localhost:8080/wrong
```

Ожидание: `201` → `200` → `200` → `202` → `500`.
