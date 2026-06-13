#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
BINARY="$PROJECT_DIR/newsbot"
LOG_FILE="$PROJECT_DIR/newsbot.log"

# Build the binary first
echo "Building newsbot…"
cd "$PROJECT_DIR"
go build -o "$BINARY" .
echo "Binary built at $BINARY"

# Cron job: 3am & 3pm daily — fetch + analyze
FETCH_CRON="0 3,15 * * * cd $PROJECT_DIR && $BINARY --fetch --analyze >> $LOG_FILE 2>&1"

install_cron() {
  local entry="$1"
  local marker="$2"
  ( crontab -l 2>/dev/null | grep -v "$marker" ; echo "$entry" ) | crontab -
  echo "Cron installed: $entry"
}

install_cron "$FETCH_CRON" "newsbot.*--fetch"

echo ""
echo "Done. Current newsbot cron entries:"
crontab -l | grep newsbot || true

echo ""
echo "To start the dashboard manually:"
echo "  $BINARY --serve"
echo ""
echo "To fetch + analyze immediately:"
echo "  $BINARY --fetch --analyze"
