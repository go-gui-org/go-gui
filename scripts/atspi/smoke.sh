#!/usr/bin/env bash
# Starts an application and reads it with the libatspi client. Run it through
# run.sh. Extra arguments go to atspi-client.py.
#
# Usage: scripts/atspi/run.sh bash scripts/atspi/smoke.sh <binary> [args...]
set -euo pipefail
bin=$1
shift
GOGUI_DEBUG=1 "./$bin" >/tmp/app.log 2>&1 &
app=$!
rc=0
timeout 60 python3 scripts/atspi/atspi-client.py "$@" || rc=$?
grep -i access /tmp/app.log || true
# An application that ended on its own is a failure, unless it ended well.
if ! kill "$app" 2>/dev/null; then
  echo "application exited:"
  cat /tmp/app.log
  wait "$app" || rc=$?
fi
exit "$rc"
