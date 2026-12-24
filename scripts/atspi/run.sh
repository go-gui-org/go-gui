#!/usr/bin/env bash
# Runs a command in a headless X session with the real AT-SPI stack (#1677).
#
# It builds the gogui-atspi image (Dockerfile next to it) on first use, mounts
# the repo at /src, and runs the command under Xvfb, openbox, a session bus and
# the accessibility bus.
#
# Usage: scripts/atspi/run.sh <command> [args...]
#
# The command runs inside the container, so build Go binaries for linux first:
#
#   GOOS=linux GOARCH=arm64 go build -o .atspi/get_started ./examples/get_started
#   scripts/atspi/run.sh bash scripts/atspi/smoke.sh .atspi/get_started
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
here="$root/scripts/atspi"
[[ $# -gt 0 ]] || { sed -n '2,13p' "$0" >&2; exit 2; }

# Tag the image with a hash of the Dockerfile, so that only an edit rebuilds.
tag=gogui-atspi:$(shasum -a 256 "$here/Dockerfile" | cut -c1-12)
if ! docker image inspect "$tag" >/dev/null 2>&1; then
  docker build -q -t "$tag" "$here" >/dev/null
fi

exec docker run --rm -v "$root:/src" -w /src \
  -e GOGUI_DEBUG="${GOGUI_DEBUG:-}" \
  "$tag" bash /src/scripts/atspi/in-container.sh "$@"
