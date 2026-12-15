#!/usr/bin/env python3
"""Smoke-тесты всех эндпоинтов demo-user-api."""

from __future__ import annotations

import json
import sys
import urllib.error
import urllib.request

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080"


def request(method: str, path: str, payload: dict | None = None) -> tuple[int, dict | str]:
    data = None
    headers = {}
    if payload is not None:
        data = json.dumps(payload).encode("utf-8")
        headers["Content-Type"] = "application/json"

    req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            body = resp.read().decode("utf-8")
            status = resp.status
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8")
        status = e.code

    try:
        return status, json.loads(body)
    except json.JSONDecodeError:
        return status, body


def check(name: str, method: str, path: str, want_status: int, payload: dict | None = None,
          want_keys: list[str] | None = None, want_values: dict | None = None) -> bool:
    status, body = request(method, path, payload)
    ok = status == want_status

    if ok and want_keys and isinstance(body, dict):
        for key in want_keys:
            if key not in body:
                ok = False
                break

    if ok and want_values and isinstance(body, dict):
        for key, value in want_values.items():
            if body.get(key) != value:
                ok = False
                break

    mark = "PASS" if ok else "FAIL"
    print(f"[{mark}] {name}")
    print(f"       {method} {path} -> {status} {body}")
    return ok


def main() -> int:
    print(f"Base URL: {BASE}")
    print("-" * 60)

    results = [
        check("adduser Alice", "POST", "/adduser", 201,
              {"name": "Alice"}, ["status", "id", "name"], {"status": "ok", "name": "Alice"}),
        check("adduser Bob", "POST", "/adduser", 201,
              {"name": "Bob"}, ["status", "id", "name"], {"status": "ok", "name": "Bob"}),
        check("adduser empty name", "POST", "/adduser", 400,
              {"name": ""}, ["error"], {"error": "invalid_name"}),
        check("adduser missing json", "POST", "/adduser", 400, None, ["error"]),
        check("get user 1", "GET", "/user/1", 200,
              None, ["id", "name"], {"name": "Alice"}),
        check("get user 2", "GET", "/user/2", 200,
              None, ["id", "name"], {"name": "Bob"}),
        check("get user missing", "GET", "/user/999", 404,
              None, ["error"], {"error": "not_found"}),
        check("activate GET", "GET", "/activate/1", 200,
              None, ["status", "active"], {"status": "ok"}),
        check("activate POST", "POST", "/activate/2", 200,
              None, ["status", "active"], {"status": "ok"}),
        check("slow scheduled", "GET", "/slow", 202,
              None, ["status"], {"status": "scheduled"}),
        check("wrong division by zero", "GET", "/wrong", 500,
              None, ["msg", "detail"], {"msg": "error", "detail": "division by zero"}),
    ]

    # /slow не должен блокировать другие запросы
    print("-" * 60)
    results.append(
        check("api responsive after slow", "GET", "/user/1", 200,
              None, ["id", "name"], {"name": "Alice"})
    )

    passed = sum(results)
    total = len(results)
    print("-" * 60)
    print(f"Result: {passed}/{total} passed")

    return 0 if passed == total else 1


if __name__ == "__main__":
    sys.exit(main())
