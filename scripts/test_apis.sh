#!/usr/bin/env bash
set -euo pipefail

TIMESTAMP=$(date +%s)
LOG="logger-manager-api-test.log"
BASE_URL="http://localhost:8090"

# remove previous run log to avoid accumulating many files
if [ -f "$LOG" ]; then
  rm -f "$LOG"
fi

exec > >(tee "$LOG") 2>&1

echo "== Logger-manager API test: $(date) =="
echo "Log file: $LOG"

command -v jq >/dev/null 2>&1 || { echo "jq is required (brew install jq)"; exit 1; }

echo "\n-- Health checks --"
curl -sS "$BASE_URL/health" | jq '.' || true
curl -sS "$BASE_URL/ready" | jq '.' || true

NAME="myapp_${TIMESTAMP}"
echo "\n-- Register service: $NAME --"
resp=$(curl -s -X POST "$BASE_URL/api/v1/services" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"$NAME\",\"host\":\"10.0.0.5\",\"port\":8080,\"log_paths\":[\"/var/log/myapp/*.log\"]}")
echo "$resp" | jq '.' || true

echo "\n-- Create log config --"
cfg_resp=$(curl -s -X POST "$BASE_URL/api/v1/log-configs" \
  -H "Content-Type: application/json" \
  -d "{\"service_name\":\"$NAME\",\"backend\":\"zerolog\",\"level\":\"info\",\"format\":\"json\",\"fluentd_enabled\":true}")
echo "$cfg_resp" | jq '.' || true
CFG_ID=$(echo "$cfg_resp" | jq -r '.data.id // empty')

echo "\n-- Ingest single log entry --"
curl -s -X POST "$BASE_URL/api/v1/logs" \
  -H "Content-Type: application/json" \
  -d "{\"service_name\":\"$NAME\",\"level\":\"info\",\"message\":\"hello from $NAME\",\"fields\":{\"request_id\":\"r-$TIMESTAMP\"}}" | jq '.' || true

echo "\n-- Ingest batch logs --"
curl -s -X POST "$BASE_URL/api/v1/logs/batch" \
  -H "Content-Type: application/json" \
  -d "[{\"service_name\":\"$NAME\",\"level\":\"info\",\"message\":\"batch one\"},{\"service_name\":\"$NAME\",\"level\":\"error\",\"message\":\"batch two\"}]" | jq '.' || true

sleep 1
echo "\n-- Query logs for service --"
curl -s "$BASE_URL/api/v1/logs?service=$NAME&page=1&page_size=20" | jq '.' || true

echo "\n-- Start collection job --"
collect_resp=$(curl -s -X POST "$BASE_URL/api/v1/collect" -H "Content-Type: application/json" -d "{\"services\":[\"$NAME\"]}")
echo "$collect_resp" | jq '.' || true
JOB_ID=$(echo "$collect_resp" | jq -r '.data.id // empty')

if [ -n "$JOB_ID" ]; then
  echo "\n-- Get collection job $JOB_ID --"
  curl -s "$BASE_URL/api/v1/collect/$JOB_ID" | jq '.' || true
fi

echo "\n-- List services --"
curl -s "$BASE_URL/api/v1/services" | jq '.' || true

echo "\n-- Deregister service --"
curl -s -X DELETE "$BASE_URL/api/v1/services/$NAME" | jq '.' || true

echo "\n-- Delete log config (if created) --"
if [ -n "$CFG_ID" ]; then
  curl -s -X DELETE "$BASE_URL/api/v1/log-configs/$CFG_ID" | jq '.' || true
fi

echo "\n== Done: $(date) =="
echo "Log file saved to $LOG"

exit 0
