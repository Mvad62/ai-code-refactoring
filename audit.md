# Аудит кода и исправления

## `utils.py`

| Проблема | Исправление |
|---|---|
| Мутируемый `tags=[]` | `tags=None` + копия списка |
| SQL-инъекции | Параметризованные запросы `?` |
| Соединения не закрывались | Контекстный менеджер `db_connection` |
| Псевдо-хеш `password[::-1]` | `hashlib.pbkdf2_hmac` + соль |
| Файл паролей не закрывался | `with open(...)` |
| Гонка потоков в `active_users` | `threading.Lock` + `get_active_users_snapshot` |
| Неверные типы возврата | `int` из `add_user`, `int` из `long_running_task` |
| `is_admin` → `True` при ошибке | Строгая проверка `dict` + `role == "admin"` |
| `get_user_by_name` возвращал `{}` | `None` + `json.loads` для тегов |
| Ложный `self_test` | Реальные проверки |

## `api.py`

| Проблема | Исправление |
|---|---|
| Глобальное соединение с БД | `get_db()` через `g` + `teardown_appcontext` |
| Маршрут `/adducer`, `addUser`/`GETUSER` | `/adduser`, `add_user`/`get_user` (PEP8) |
| SQL-инъекции | Параметризованные запросы |
| Нет валидации | 400 при пустом/некорректном `name` |
| Статус 201 вместо 200, 404 без статуса | 201 на создание, 200 на чтение, 404 на отсутствие |
| Гонка в `/activate` | Блокировка `_active_lock` |
| `/slow` блокировал сервер | Фоновый поток + 202 |
| `/wrong` падал на `err` | Ловит `ZeroDivisionError` → 500 |

## Проверки

- `python utils.py` → `self_test passed`
- `POST /adduser` → 201
- `GET /user/<id>` → 200 / 404
- `GET /activate/<id>` → 200
- `GET /slow` → 202
- `GET /wrong` → 500

Добавлен `requirements.txt` (`flask>=3.0`).
