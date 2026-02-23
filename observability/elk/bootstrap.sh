#!/bin/sh
set -eu

APP_URL="${APP_URL:-http://app:8080}"
ES_URL="${ES_URL:-http://elasticsearch:9200}"
INDEX_GLOB="${INDEX_GLOB:-logs-task-service-*}"

wait_http() {
  url="$1"
  name="$2"

  echo "Waiting for ${name} at ${url}"
  until curl -fsS "$url" >/dev/null 2>&1; do
    sleep 2
  done
}

wait_http "$APP_URL/healthz" "app"
wait_http "$ES_URL" "elasticsearch"

echo "Generating bootstrap traffic for logs..."
for _ in 1 2 3 4 5; do
  curl -sS "$APP_URL/healthz" >/dev/null || true
  curl -sS \
    -X POST "$APP_URL/api/v1/login" \
    -H 'Content-Type: application/json' \
    -d '{"email":"bootstrap@example.com","password":"invalid"}' >/dev/null || true
  sleep 1
done

echo "Waiting for Elasticsearch index pattern ${INDEX_GLOB}"
for _ in $(seq 1 60); do
  if curl -sS "$ES_URL/_cat/indices/$INDEX_GLOB?h=index" | grep -q "logs-task-service-"; then
    echo "Detected Elasticsearch logs index."
    exit 0
  fi
  sleep 2
done

echo "Warning: no logs index detected yet; Vector may still be buffering."
exit 0
