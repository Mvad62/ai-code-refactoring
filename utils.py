import hashlib
import json
import os
import sqlite3
import threading
from contextlib import contextmanager
from typing import Dict, Iterable, List, Optional

DBPATH = "users.db"
PASSWORDSPATH = "passwords.txt"


@contextmanager
def db_connection(dbpath: str = DBPATH):
    conn = sqlite3.connect(dbpath)
    try:
        yield conn
    finally:
        conn.close()


def init_db(dbpath: str = DBPATH) -> None:
    with db_connection(dbpath) as conn:
        cur = conn.cursor()
        cur.execute(
            "CREATE TABLE IF NOT EXISTS users ("
            "id INTEGER PRIMARY KEY AUTOINCREMENT, "
            "name TEXT NOT NULL, "
            "tags TEXT NOT NULL"
            ")"
        )
        conn.commit()


def add_user(name: str, tags: Optional[Iterable[str]] = None) -> int:
    if tags is None:
        tags_list: List[str] = []
    else:
        tags_list = list(tags)
    if "new" not in tags_list:
        tags_list.append("new")
    tags_json = json.dumps(tags_list, ensure_ascii=False)
    with db_connection() as conn:
        cur = conn.cursor()
        cur.execute(
            "INSERT INTO users (name, tags) VALUES (?, ?)",
            (name, tags_json),
        )
        conn.commit()
        userid = cur.lastrowid
    return int(userid)


def _hash_password(password: str, salt: Optional[bytes] = None) -> str:
    if salt is None:
        salt = os.urandom(16)
    hash_digest = hashlib.pbkdf2_hmac(
        "sha256", password.encode("utf-8"), salt, 100_000
    )
    return salt.hex() + "$" + hash_digest.hex()


def store_password(
    user_id: int, password: str, path: str = PASSWORDSPATH
) -> None:
    hashed = _hash_password(password)
    with open(path, "a", encoding="utf-8") as f:
        f.write(f"{user_id}:{hashed}\n")


_active_users: List[int] = []
_active_users_lock = threading.Lock()


def set_active(user_id: int, max_active: int = 50) -> None:
    with _active_users_lock:
        _active_users.append(user_id)
        if len(_active_users) > max_active:
            overflow = len(_active_users) - max_active
            del _active_users[:overflow]


def get_active_users_snapshot() -> List[int]:
    with _active_users_lock:
        return list(_active_users)


def get_user_by_name(name: str) -> Optional[Dict]:
    with db_connection() as conn:
        cur = conn.cursor()
        cur.execute(
            "SELECT id, name, tags FROM users WHERE name = ?",
            (name,),
        )
        row = cur.fetchone()
        if not row:
            return None
        uid, uname, tags_json = row
        try:
            tags = json.loads(tags_json)
            if not isinstance(tags, list):
                tags = [str(tags)]
        except Exception:
            tags = [str(tags_json)]
        return {"id": int(uid), "name": uname, "tags": tags}


def is_admin(user: Optional[Dict]) -> bool:
    if not isinstance(user, dict):
        return False
    role = user.get("role")
    return role == "admin"


def long_running_task(n: int) -> int:
    result = 0
    for i in range(n):
        result += i * i
    return result


def run_long_running_task_in_thread(n: int) -> threading.Thread:
    def worker():
        long_running_task(n)

    t = threading.Thread(target=worker, daemon=True)
    t.start()
    return t


def self_test() -> None:
    init_db()
    userid = add_user("testuser", tags=["starter"])
    assert isinstance(userid, int)
    user = get_user_by_name("testuser")
    assert user is not None
    assert user["name"] == "testuser"
    assert "new" in user["tags"]
    assert is_admin({"role": "admin"}) is True
    assert is_admin({"role": "user"}) is False
    assert is_admin(None) is False
    set_active(userid)
    snapshot = get_active_users_snapshot()
    assert userid in snapshot
    store_password(userid, "secretpassword")
    assert os.path.exists(PASSWORDSPATH)
    print("self_test passed")


if __name__ == "__main__":
    self_test()
    threads: List[threading.Thread] = []
    for i in range(5):
        t = threading.Thread(target=set_active, args=(i,))
        t.start()
        threads.append(t)
    for t in threads:
        t.join()
    print("Active users snapshot:", get_active_users_snapshot())
