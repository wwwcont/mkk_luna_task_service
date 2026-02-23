
API_BASE_URL="${API_BASE_URL:-http://localhost:8081/api/v1}"
BASE_URL="${BASE_URL:-http://localhost:8081}"
OWNER_EMAIL="${OWNER_EMAIL:-owner@example.com}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.com}"
PASSWORD="${PASSWORD:-password}"

wait_for_api() {
  local timeout_s="${1:-120}"
  local end=$((SECONDS + timeout_s))
  echo "== wait api ${BASE_URL}/healthz =="
  until curl -sS "${BASE_URL}/healthz" >/dev/null 2>&1; do
    if ((SECONDS >= end)); then
      echo "api wait timeout" >&2
      return 1
    fi
    sleep 2
  done
}

register_users() {
  echo "== register users =="
  for email in "${OWNER_EMAIL}" "${ADMIN_EMAIL}"; do
    curl -sS -X POST "${API_BASE_URL}/register" -H 'Content-Type: application/json' \
      -d "{\"email\":\"${email}\",\"password\":\"${PASSWORD}\"}" || true
    echo
  done
}

login_owner() {
  echo "== login owner =="
  TOKEN=$(curl -sS -X POST "${API_BASE_URL}/login" -H 'Content-Type: application/json' \
    -d "{\"email\":\"${OWNER_EMAIL}\",\"password\":\"${PASSWORD}\"}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
  if [[ -z "${TOKEN:-}" ]]; then
    echo "login failed" >&2
    return 1
  fi
  AUTH=(-H "Authorization: Bearer ${TOKEN}" -H 'Content-Type: application/json')
}

create_team_and_task() {
  echo "== create team =="
  curl -sS -X POST "${API_BASE_URL}/teams" "${AUTH[@]}" -d '{"name":"DX Team"}'
  echo

  TEAM_ID=$(curl -sS "${API_BASE_URL}/teams" "${AUTH[@]}" | sed -n 's/.*"id":\([0-9]*\).*/\1/p' | head -n1)
  TEAM_ID="${TEAM_ID:-1}"
  echo "team_id=${TEAM_ID}"

  echo "== invite admin =="
  curl -sS -X POST "${API_BASE_URL}/teams/${TEAM_ID}/invite" "${AUTH[@]}" -d '{"user_id":2,"role":"member"}'
  echo

  echo "== create task #1 =="
  curl -sS -X POST "${API_BASE_URL}/tasks" "${AUTH[@]}" \
    -d "{\"title\":\"Task one\",\"description\":\"from smoke\",\"team_id\":${TEAM_ID},\"assignee_id\":2}"
  echo

  echo "== create task #2 =="
  curl -sS -X POST "${API_BASE_URL}/tasks" "${AUTH[@]}" \
    -d "{\"title\":\"Task two\",\"description\":\"from smoke\",\"team_id\":${TEAM_ID},\"assignee_id\":2}"
  echo

  TASK_ID=$(curl -sS "${API_BASE_URL}/tasks?team_id=${TEAM_ID}&limit=1&offset=0" "${AUTH[@]}" | sed -n 's/.*"id":\([0-9]*\).*/\1/p' | head -n1)
  TASK_ID="${TASK_ID:-1}"
  echo "task_id=${TASK_ID}"
}

hit_all_endpoints_multiple_times() {
  echo "== teams list x2 =="
  for _ in 1 2; do curl -sS "${API_BASE_URL}/teams" "${AUTH[@]}"; echo; done

  echo "== tasks list x3 (with filters/cache bypass) =="
  curl -sS "${API_BASE_URL}/tasks?team_id=${TEAM_ID}&status=todo&assignee_id=2&limit=10&offset=0" "${AUTH[@]}"; echo
  curl -sS "${API_BASE_URL}/tasks?team_id=${TEAM_ID}&status=todo&assignee_id=2&limit=10&offset=0" "${AUTH[@]}"; echo
  curl -sS "${API_BASE_URL}/tasks?team_id=${TEAM_ID}&status=todo&assignee_id=2&limit=10&offset=0&no_cache=1" "${AUTH[@]}"; echo

  echo "== update task x2 =="
  curl -sS -X PUT "${API_BASE_URL}/tasks/${TASK_ID}" "${AUTH[@]}" \
    -d '{"title":"Task updated 1","description":"updated","status":"in_progress","assignee_id":2}'; echo
  curl -sS -X PUT "${API_BASE_URL}/tasks/${TASK_ID}" "${AUTH[@]}" \
    -d '{"title":"Task updated 2","description":"updated again","status":"done","assignee_id":2}'; echo

  echo "== add comments x2 =="
  curl -sS -X POST "${API_BASE_URL}/tasks/${TASK_ID}/comments" "${AUTH[@]}" -d '{"content":"first comment"}'; echo
  curl -sS -X POST "${API_BASE_URL}/tasks/${TASK_ID}/comments" "${AUTH[@]}" -d '{"content":"second comment"}'; echo

  echo "== history x2 =="
  curl -sS "${API_BASE_URL}/tasks/${TASK_ID}/history" "${AUTH[@]}"; echo
  curl -sS "${API_BASE_URL}/tasks/${TASK_ID}/history" "${AUTH[@]}"; echo

  echo "== reports x2 each =="
  for path in \
    "/reports/teams/done-last-7-days" \
    "/reports/teams/top-creators-monthly" \
    "/reports/tasks/assignee-not-in-team"; do
    curl -sS "${API_BASE_URL}${path}" "${AUTH[@]}"; echo
    curl -sS "${API_BASE_URL}${path}" "${AUTH[@]}"; echo
  done

  echo "== healthz + metrics x2 =="
  curl -sS "${BASE_URL}/healthz"; echo
  curl -sS "${BASE_URL}/healthz"; echo
  curl -sS "${BASE_URL}/metrics" | head -n 20
  curl -sS "${BASE_URL}/metrics" | head -n 20
}

wait_for_api
register_users
login_owner
create_team_and_task
hit_all_endpoints_multiple_times

echo "== done =="
