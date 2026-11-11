#!/usr/bin/env bash
set -euo pipefail
cd "/mnt/d/belajar/software engineer/notif-wa"

echo "=== login bad creds via web proxy ==="
curl -sS -D - -o /tmp/login_body.json -X POST 'http://127.0.0.1:3000/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:3000' \
  -H 'Accept: application/json' \
  --data '{"email":"test@example.com","password":"wrongpass"}' || true
echo
echo "BODY:"; cat /tmp/login_body.json; echo

echo "=== login via api direct ==="
curl -sS -D - -o /tmp/login_direct.json -X POST 'http://127.0.0.1:8080/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:3000' \
  -H 'Accept: application/json' \
  --data '{"email":"test@example.com","password":"wrongpass"}' || true
echo
echo "BODY:"; cat /tmp/login_direct.json; echo

echo "=== options preflight ==="
curl -sS -D - -o /dev/null -X OPTIONS 'http://127.0.0.1:3000/api/v1/auth/login' \
  -H 'Origin: http://localhost:3000' \
  -H 'Access-Control-Request-Method: POST' \
  -H 'Access-Control-Request-Headers: content-type' || true
