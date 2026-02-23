#!/usr/bin/env bash

BASE_URL="${BASE_URL:-http://localhost:8081}"
API_BASE_URL="${API_BASE_URL:-${BASE_URL}/api/v1}"
EMAIL="${EMAIL:-owner@example.com}"
PASSWORD="${PASSWORD:-password}"

MODE="${MODE:-tasks_db}" # tasks_db | history_heavy | reports_heavy
RATES="${RATES:-50,100,200,400,800}"
STAGE_DURATION_S="${STAGE_DURATION_S:-60}"
WORKERS="${WORKERS:-120}"

TEAM_ID="${TEAM_ID:-1}"
TASK_ID="${TASK_ID:-1}"
REPORT_PATH="${REPORT_PATH:-/reports/teams/top-creators-monthly}"

TEST_RUN_ID="${TEST_RUN_ID:-ramp-$(date +%Y%m%d-%H%M%S)}"
OUT_DIR="docs/load_reports"
RAW_FILE="${OUT_DIR}/${TEST_RUN_ID}.raw.log"
SUMMARY_FILE="${OUT_DIR}/${TEST_RUN_ID}.summary.txt"

TOKEN=""
TARGET_URL=""

wait_for_api() {
  local timeout_s="${1:-120}"
  local end=$((SECONDS + timeout_s))
  until curl -sS "${BASE_URL}/healthz" >/dev/null 2>&1; do
    if ((SECONDS >= end)); then
      echo "API readiness timeout" >&2
      return 1
    fi
    sleep 2
  done
}

login() {
  local resp
  resp=$(curl -sS -X POST "${API_BASE_URL}/login" \
    -H 'Content-Type: application/json' \
    -H "X-Test-Run: ${TEST_RUN_ID}" \
    -d "{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}")

  TOKEN=$(printf '%s' "${resp}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
  if [[ -z "${TOKEN:-}" ]]; then
    echo "failed login: ${resp}" >&2
    return 1
  fi
}

build_target() {
  case "${MODE}" in
    tasks_db)
      TARGET_URL="${API_BASE_URL}/tasks?team_id=${TEAM_ID}&offset=0&limit=50&no_cache=1"
      ;;
    history_heavy)
      TARGET_URL="${API_BASE_URL}/tasks/${TASK_ID}/history"
      ;;
    reports_heavy)
      TARGET_URL="${API_BASE_URL}${REPORT_PATH}"
      ;;
    *)
      echo "unknown MODE=${MODE}" >&2
      return 1
      ;;
  esac
}

run_request() {
  curl -s -o /dev/null -w '%{http_code} %{time_total}\n' \
    "${TARGET_URL}" \
    -H "Authorization: Bearer ${TOKEN}" \
    -H "X-Test-Run: ${TEST_RUN_ID}" || true
}

run_stage() {
  local rate="$1"
  local duration_s="$2"

  local stage_file
  stage_file=$(mktemp)
  local start_ts
  start_ts=$(date +%s)

  echo "stage start: rate=${rate} rps duration=${duration_s}s" | tee -a "${SUMMARY_FILE}"

  for _ in $(seq 1 "${duration_s}"); do
    seq "${rate}" | xargs -I{} -P "${WORKERS}" sh -c '
      curl -s -o /dev/null -w "%{http_code} %{time_total}\n" "$0" -H "$1" -H "$2" || true
    ' "${TARGET_URL}" "Authorization: Bearer ${TOKEN}" "X-Test-Run: ${TEST_RUN_ID}" >>"${stage_file}"
  done

  local end_ts
  end_ts=$(date +%s)
  summarize_stage "${rate}" "$start_ts" "$end_ts" "${stage_file}"

  cat "${stage_file}" >>"${RAW_FILE}"
  rm -f "${stage_file}"
}

summarize_stage() {
  local target_rate="$1"
  local start_ts="$2"
  local end_ts="$3"
  local file="$4"

  local total elapsed
  total=$(wc -l <"${file}" | tr -d ' ')
  elapsed=$((end_ts - start_ts))
  if ((elapsed <= 0)); then
    elapsed=1
  fi

  local achieved_rps error_rate
  achieved_rps=$(awk -v t="$total" -v e="$elapsed" 'BEGIN {printf "%.2f", t/e}')
  error_rate=$(awk '
    {n++; if ($1 !~ /^2/) err++}
    END {if (n==0) printf "0.00"; else printf "%.2f", (err*100)/n}
  ' "${file}")

  local latency
  latency=$(awk '
    {
      n++
      t[n]=$2
      if ($2>max) max=$2
    }
    END {
      if (n==0) {print "p50=0 p95=0 p99=0 max=0"; exit}
      asort(t)
      p50=t[int((n*0.50)+0.5)]; if (p50=="") p50=t[n]
      p95=t[int((n*0.95)+0.5)]; if (p95=="") p95=t[n]
      p99=t[int((n*0.99)+0.5)]; if (p99=="") p99=t[n]
      printf "p50=%.4fs p95=%.4fs p99=%.4fs max=%.4fs", p50, p95, p99, max
    }
  ' "${file}")

  {
    echo "stage done: target_rps=${target_rate} achieved_rps=${achieved_rps} error_rate=${error_rate}% ${latency}"
  } | tee -a "${SUMMARY_FILE}"
}

main() {
  mkdir -p "${OUT_DIR}"
  : >"${RAW_FILE}"
  : >"${SUMMARY_FILE}"

  echo "test_run_id=${TEST_RUN_ID}" | tee -a "${SUMMARY_FILE}"
  echo "mode=${MODE}" | tee -a "${SUMMARY_FILE}"

  wait_for_api
  login
  build_target

  IFS=',' read -r -a stage_rates <<<"${RATES}"
  for rate in "${stage_rates[@]}"; do
    run_stage "$rate" "${STAGE_DURATION_S}"
  done

  echo "raw_results=${RAW_FILE}" | tee -a "${SUMMARY_FILE}"
  echo "summary=${SUMMARY_FILE}" | tee -a "${SUMMARY_FILE}"
}

main "$@"
