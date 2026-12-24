#!/usr/bin/env bash
# Starts Orca, then an application, moves focus with Tab, and prints what Orca
# would speak (orca-unbuffered.py). Run it through run.sh.
#
# Usage: scripts/atspi/run.sh bash scripts/atspi/orca.sh <binary> [tabs]
set -euo pipefail
bin=$1
tabs=${2:-3}

log=$XDG_RUNTIME_DIR/orca.log
python3 scripts/atspi/orca-unbuffered.py "$log" >/tmp/orca.out 2>&1 &
sleep 6
GOGUI_DEBUG=1 "./$bin" >/tmp/app.log 2>&1 &
sleep 5
for _ in $(seq "$tabs"); do
  xdotool key Tab
  sleep 3
done
grep -E "SPEECH OUTPUT|Traceback" "$log" | cut -c1-90 ||
  { echo "no speech output"; tail -50 /tmp/orca.out; }
