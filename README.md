# User Service — Flask API + утилиты

Сервис на Flask с безопасной работой SQLite и утилитами для управления пользователями.

После аудита и рефакторинга убраны SQL-инъекции, гонки потоков, утечки соединений и файлов; добавлена валидация и корректные HTTP-статусы.

## Структура проекта

```
.
├── api.py            # Flask REST API (порт 8080)
├── utils.py          # Утилиты: пользователи, пароли, потоки
├── requirements.txt  # Зависимости Python
├── audit.md          # Отчёт аудита (найденные и исправленные проблемы)
└── README.md         # Этот файл
```

## Требования

- Python 3.10+
- pip

## Установка

```bash
# из корня проекта
python -m venv .venv
.venv\Scripts\activate        # Windows
# source .venv/bin/activate   # Linux/macOS

pip install -r requirements.txt
```

## Запуск

### Утилиты (self-test)

```bash
python utils.py
```

Скрипт создаёт `users.db`, прогоняет проверки и демонстрирует потокобезопасное добавление активных пользователей.

### REST API

```bash
python api.py
```

Сервер: `http://localhost:8080`  
При старте создаётся `test.db` с таблицей `users`.

## API

| Метод | Путь | Описание | Успех | Ошибка |
|------|------|----------|-------|--------|
| POST | `/adduser` | Добавить пользователя | 201 | 400 |
| GET | `/user/<id>` | Получить пользователя | 200 | 404 |
| GET/POST | `/activate/<id>` | Отметить пользователя активным | 200 | — |
| GET | `/slow` | Поставить тяжёлую задачу в фон | 202 | — |
| GET | `/wrong` | Демонстрация обработки ошибки | 500 | — |

### Примеры

```bash
# добавить пользователя
curl -X POST http://localhost:8080/adduser \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice"}'

# получить пользователя
curl http://localhost:8080/user/1

# активировать
curl http://localhost:8080/activate/1

# фоновая задача (не блокирует сервер)
curl http://localhost:8080/slow

# обработка деления на ноль
curl http://localhost:8080/wrong
```

### Ответы

**POST /adduser** — body: `{"name": "Alice"}`

```json
{"status": "ok", "id": 1, "name": "Alice"}
```

Пустое имя, не-строка или отсутствие JSON → `400` `{"error": "invalid_name"}`.

**GET /user/1**

```json
{"id": 1, "name": "Alice"}
```

Нет пользователя → `404` `{"error": "not_found"}`.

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

## Утилиты (`utils.py`)

| Функция | Назначение |
|---------|------------|
| `init_db()` | Создать таблицу `users` |
| `add_user(name, tags=None)` | Добавить пользователя, вернуть `int` id |
| `get_user_by_name(name)` | Найти пользователя; `None` если нет |
| `store_password(user_id, password)` | Сохранить PBKDF2-hash с солью |
| `set_active(user_id)` | Добавить в список активных (потокобезопасно) |
| `get_active_users_snapshot()` | Снимок списка активных |
| `is_admin(user)` | Проверка роли `admin` |
| `long_running_task(n)` | Долгий расчёт |
| `run_long_running_task_in_thread(n)` | Запуск задачи в отдельном потоке |
| `self_test()` | Самопроверка |

Файлы данных: `users.db`, `passwords.txt` (создаются автоматически).

## Безопасность

- SQL-запросы только с параметрами (`?`), без склейки строк
- Соединения БД закрываются через контекстный менеджер / `teardown_appcontext`
- Пароли: `hashlib.pbkdf2_hmac` + случайная соль (`salt$hash`)
- Общий список активных пользователей защищён `threading.Lock`
- Входное имя валидируется перед записью

## Зависимости

См. `requirements.txt`:

```
flask>=3.0
```

Стандартная библиотека: `sqlite3`, `threading`, `hashlib`, `json`, `os`.
