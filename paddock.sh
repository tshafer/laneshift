#!/usr/bin/env bash
# Register https://laneshift.test with Paddock. Paddock starts ./run.sh on the first visit
# (PORT={port} ./run.sh) and stops it when idle. Run from anywhere; re-run to replace an old registration.
set -euo pipefail
cd "$(dirname "$0")"
PADDOCK=${PADDOCK:-/Applications/Paddock.app/Contents/MacOS/paddock}
[ -x "$PADDOCK" ] || PADDOCK=$(command -v paddock) || { echo "paddock CLI not found (set PADDOCK=/path/to/paddock)"; exit 1; }
"$PADDOCK" unproxy laneshift >/dev/null 2>&1 || true
"$PADDOCK" proxy laneshift 8080 --secure --command "PORT={port} ./run.sh"
echo "registered: open https://laneshift.test/ (first visit builds everything and can take a few minutes)"
