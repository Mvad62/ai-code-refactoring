import sqlite3
import threading
import time
from typing import List

from flask import Flask, g, jsonify, request

app = Flask(__name__)

DBPATH = "test.db"


def get_db() -> sqlite3.Connection:
    if "db" not in g:
        g.db = sqlite3.connect(DBPATH, check_same_thread=False)
    return g.db


@app.teardown_appcontext
def close_db(exception=None) -> None:
    db = g.pop("db", None)
    if db is not None:
        db.close()


def init_db() -> None:
    with sqlite3.connect(DBPATH) as conn:
        conn.execute(
            "CREATE TABLE IF NOT EXISTS users("
            "id INTEGER PRIMARY KEY, "
            "name TEXT"
            ")"
        )
        conn.commit()


@app.before_request
def _ensure_db() -> None:
    init_db()


_active_users: List[str] = []
_active_lock = threading.Lock()


def add_active_user(uid: str, max_active: int = 50) -> List[str]:
    with _active_lock:
        _active_users.append(uid)
        if len(_active_users) > max_active:
            overflow = len(_active_users) - max_active
            del _active_users[:overflow]
        return list(_active_users)


def get_active_users() -> List[str]:
    with _active_lock:
        return list(_active_users)


def _slow_task(n: int = 200_000) -> int:
    result = 0
    for i in range(n):
        result += i * i
    return result


@app.route("/adduser", methods=["POST"])
def add_user():
    data = request.get_json(silent=True) or {}
    name = data.get("name")
    if not isinstance(name, str) or not name.strip():
        return jsonify({"error": "invalid_name"}), 400
    name = name.strip()
    conn = get_db()
    cur = conn.cursor()
    cur.execute("INSERT INTO users(name) VALUES (?)", (name,))
    conn.commit()
    return (
        jsonify({"status": "ok", "id": cur.lastrowid, "name": name}),
        201,
    )


@app.route("/user/<int:uid>")
def get_user(uid: int):
    conn = get_db()
    cur = conn.cursor()
    cur.execute("SELECT id, name FROM users WHERE id = ?", (uid,))
    row = cur.fetchone()
    if not row:
        return jsonify({"error": "not_found"}), 404
    return jsonify({"id": row[0], "name": row[1]}), 200


@app.route("/activate/<int:uid>", methods=["GET", "POST"])
def activate(uid: int):
    active = add_active_user(str(uid))
    return jsonify({"status": "ok", "active": active}), 200


@app.route("/slow")
def slow():
    def worker():
        _slow_task()

    threading.Thread(target=worker, daemon=True).start()
    return jsonify({"status": "scheduled"}), 202


@app.route("/wrong")
def wrong():
    try:
        x = 1 / 0
        return jsonify({"msg": "ok", "x": x}), 200
    except ZeroDivisionError:
        return (
            jsonify({"msg": "error", "detail": "division by zero"}),
            500,
        )


if __name__ == "__main__":
    init_db()
    app.run(host="0.0.0.0", port=8080, debug=True)
