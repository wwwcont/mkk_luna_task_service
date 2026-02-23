#!/usr/bin/env bash

BASE_URL="${BASE_URL:-http://localhost:8081}"
API_BASE_URL="${API_BASE_URL:-${BASE_URL}/api/v1}"
ES_URL="${ES_URL:-http://localhost:9200}"
KIBANA_URL="${KIBANA_URL:-http://localhost:5601}"

wait_http() {
  local url="$1"
  local timeout_s="${2:-120}"
  local end=$((SECONDS + timeout_s))
  until curl -fsS "$url" >/dev/null 2>&1; do
    if ((SECONDS >= end)); then
      echo "timeout waiting for $url" >&2
      return 1
    fi
    sleep 2
  done
}

wait_http "${BASE_URL}/healthz" 120
wait_http "${ES_URL}" 120

end=$((SECONDS + 180))
until curl -fsS "${KIBANA_URL}/api/status" -H 'kbn-xsrf: true' | grep -q '"level":"available"'; do
  if ((SECONDS >= end)); then
    echo "timeout waiting for kibana" >&2
    exit 1
  fi
  sleep 2
done

curl -sS -X GET "${API_BASE_URL}/login" >/dev/null 2>&1 || true
curl -sS "${BASE_URL}/healthz" >/dev/null
curl -sS "${BASE_URL}/metrics" >/dev/null

existing=$(curl -sS -X GET "${KIBANA_URL}/api/data_views/data_view" -H 'kbn-xsrf: true')
if ! echo "$existing" | grep -q 'logs-task-service-\*'; then
  curl -sS -X POST "${KIBANA_URL}/api/data_views/data_view" \
    -H 'kbn-xsrf: true' -H 'Content-Type: application/json' \
    -d '{"data_view":{"name":"task-service-logs","title":"logs-task-service-*","timeFieldName":"timestamp"}}' >/dev/null
fi

default_id=$(curl -sS -X GET "${KIBANA_URL}/api/data_views/data_view" -H 'kbn-xsrf: true' | sed -n 's/.*"id":"\([^"]*\)".*logs-task-service-.*/\1/p' | head -n1)
if [[ -n "$default_id" ]]; then
  curl -sS -X POST "${KIBANA_URL}/api/data_views/default" \
    -H 'kbn-xsrf: true' -H 'Content-Type: application/json' \
    -d "{\"data_view_id\":\"$default_id\",\"force\":true}" >/dev/null
fi

echo "elk init done"
