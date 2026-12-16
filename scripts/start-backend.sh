#!/usr/bin/env bash
# Start padrao do backend IonDomo: sempre com env completo + restart real + smoke.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/backend-api"

go build -o bin/server ./cmd/server

for pid in $(lsof -tiTCP:8080 -sTCP:LISTEN 2>/dev/null); do kill "$pid" 2>/dev/null || true; done
sleep 2
for pid in $(lsof -tiTCP:8080 -sTCP:LISTEN 2>/dev/null); do kill -9 "$pid" 2>/dev/null || true; done
sleep 1

export DATABASE_URL=$(grep "^DATABASE_URL=" .env | cut -d= -f2-)
export JWT_SECRET=$(grep '^JWT_SECRET=' .env | cut -d= -f2-)
export CORS_ORIGINS="${CORS_ORIGINS:-http://localhost:3000,http://192.168.3.109:3000}"
nohup ./bin/server > /tmp/iondomo-backend.log 2>&1 &
echo $! > /tmp/iondomo-backend.pid
sleep 2

TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"pai@iondomo.com","password":"senha1234"}' \
  | python3 -c 'import sys,json; print(json.load(sys.stdin)["access_token"])')
curl -s -o /dev/null -w 'dashboard COM JWT: %{http_code}\n' \
  -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/dashboard?device_id=416fd3c8a63a8b26"
echo "backend pid $(cat /tmp/iondomo-backend.pid); log /tmp/iondomo-backend.log"
