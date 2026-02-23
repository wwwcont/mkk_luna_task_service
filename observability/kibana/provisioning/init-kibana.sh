#!/bin/sh
set -eu

KIBANA_URL="${KIBANA_URL:-http://kibana:5601}"
DATA_VIEW_TITLE="${DATA_VIEW_TITLE:-logs-task-service-*}"
DATA_VIEW_NAME="${DATA_VIEW_NAME:-Task Service Logs}"

printf 'Waiting for Kibana at %s ...\n' "$KIBANA_URL"
until curl -sS "$KIBANA_URL/api/status" | grep -q '"level":"available"'; do
  sleep 3
done

find_data_view_id() {
  curl -sS "$KIBANA_URL/api/data_views" \
    -H 'kbn-xsrf: true' \
    | sed -n "s/.*\"id\":\"\([^\"]*\)\",\"name\":\"$DATA_VIEW_NAME\".*/\1/p" \
    | head -n 1
}

DATA_VIEW_ID="$(find_data_view_id || true)"

if [ -z "$DATA_VIEW_ID" ]; then
  printf 'Creating Kibana data view: %s\n' "$DATA_VIEW_TITLE"
  CREATE_RESPONSE="$(
    curl -sS \
      -X POST "$KIBANA_URL/api/data_views/data_view" \
      -H 'Content-Type: application/json' \
      -H 'kbn-xsrf: true' \
      -d "{\"data_view\":{\"title\":\"$DATA_VIEW_TITLE\",\"name\":\"$DATA_VIEW_NAME\",\"timeFieldName\":\"@timestamp\",\"allowNoIndex\":true}}"
  )"

  DATA_VIEW_ID="$(printf '%s' "$CREATE_RESPONSE" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')"
fi

if [ -n "$DATA_VIEW_ID" ]; then
  printf 'Setting default Kibana data view: %s\n' "$DATA_VIEW_ID"
  curl -sS \
    -X POST "$KIBANA_URL/api/data_views/default" \
    -H 'Content-Type: application/json' \
    -H 'kbn-xsrf: true' \
    -d "{\"data_view_id\":\"$DATA_VIEW_ID\",\"force\":true}" >/dev/null
  printf 'Kibana provisioning completed.\n'
  exit 0
fi

printf 'Failed to ensure Kibana data view (%s).\n' "$DATA_VIEW_TITLE"
exit 1
