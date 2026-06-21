#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
BINARY="$PROJECT_DIR/newsbot"
SCHEDULE_FILE="$PROJECT_DIR/schedule.json"

cd "$PROJECT_DIR"

# Build if needed
go build -o "$BINARY" .

echo "Starting dashboard..."
"$BINARY" --serve &
SERVE_PID=$!

# Cleanup on Ctrl+C or terminal close
trap "echo 'Stopping...'; kill $SERVE_PID 2>/dev/null; exit 0" SIGINT SIGTERM

echo "Dashboard running at http://localhost:8080"
echo "Press Ctrl+C to stop."
echo ""

get_interval() {
  if command -v jq &>/dev/null && [ -f "$SCHEDULE_FILE" ]; then
    jq -r '.interval_hours // 3' "$SCHEDULE_FILE"
  else
    python3 -c "import json; d=json.load(open('$SCHEDULE_FILE')); print(d.get('interval_hours', 3))" 2>/dev/null || echo 3
  fi
}

while true; do
  INTERVAL=$(get_interval)
  echo "[$(date '+%Y-%m-%d %H:%M')] Fetching (interval: ${INTERVAL}h)..."
  "$BINARY" --fetch
  echo "[$(date '+%Y-%m-%d %H:%M')] Translating & extracting keywords..."
  "$BINARY" --translate
  echo "[$(date '+%Y-%m-%d %H:%M')] Analyzing..."
  "$BINARY" --analyze
  echo "[$(date '+%Y-%m-%d %H:%M')] Done. Next run in ${INTERVAL} hours."
  sleep $(( INTERVAL * 60 * 60 ))
done
