#!/usr/bin/env bash
set -euo pipefail

# collect_logs.sh - CLI tool to trigger and download log collections
# from the logger-manager service.

LOGGER_MGR_URL="${LOGGER_MGR_URL:-http://localhost:8090}"

usage() {
    cat <<EOF
Usage: $0 <command> [options]

Commands:
  start      Start a new log collection job
  status     Check status of a collection job
  list       List recent collection jobs

Options for 'start':
  --services <svc1,svc2>   Comma-separated service names (empty = all)
  --from <RFC3339>         Collect logs from this time
  --to <RFC3339>           Collect logs until this time
  --compress               Compress output as tar.gz (default: true)

Options for 'status':
  --id <job-id>            Job ID to check

Environment:
  LOGGER_MGR_URL           Logger-manager base URL (default: http://localhost:8090)

Examples:
  $0 start --services myapp,gateway --compress
  $0 start --from 2024-01-01T00:00:00Z --to 2024-01-02T00:00:00Z
  $0 status --id abc123
  $0 list
EOF
    exit 1
}

cmd_start() {
    local services=""
    local from=""
    local to=""
    local compress="true"

    while [[ $# -gt 0 ]]; do
        case $1 in
            --services) services="$2"; shift 2 ;;
            --from) from="$2"; shift 2 ;;
            --to) to="$2"; shift 2 ;;
            --compress) compress="true"; shift ;;
            --no-compress) compress="false"; shift ;;
            *) echo "Unknown option: $1"; usage ;;
        esac
    done

    local svc_json="[]"
    if [[ -n "$services" ]]; then
        svc_json=$(echo "$services" | tr ',' '\n' | jq -R . | jq -s .)
    fi

    local body
    body=$(jq -n \
        --argjson services "$svc_json" \
        --arg from "$from" \
        --arg to "$to" \
        --argjson compress "$compress" \
        '{
            services: $services,
            include_from: $from,
            include_to: $to,
            compress_output: $compress
        } | del(.[] | select(. == ""))' \
    )

    echo "Starting collection job..."
    curl -s -X POST "${LOGGER_MGR_URL}/api/v1/collect" \
        -H "Content-Type: application/json" \
        -d "$body" | jq .
}

cmd_status() {
    local job_id=""

    while [[ $# -gt 0 ]]; do
        case $1 in
            --id) job_id="$2"; shift 2 ;;
            *) echo "Unknown option: $1"; usage ;;
        esac
    done

    if [[ -z "$job_id" ]]; then
        echo "Error: --id is required"
        usage
    fi

    curl -s "${LOGGER_MGR_URL}/api/v1/collect/${job_id}" | jq .
}

cmd_list() {
    curl -s "${LOGGER_MGR_URL}/api/v1/collect?limit=20" | jq .
}

[[ $# -lt 1 ]] && usage

command="$1"
shift

case "$command" in
    start)  cmd_start "$@" ;;
    status) cmd_status "$@" ;;
    list)   cmd_list ;;
    *)      echo "Unknown command: $command"; usage ;;
esac
