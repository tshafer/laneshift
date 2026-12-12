#!/usr/bin/env bash
# Idempotent: point every tracked reference at the dply-io org. Re-run after merging old branches.
set -euo pipefail
cd "$(dirname "$0")/.."
git grep -I -l -E "tshafer/laneshift|tomshafer/laneshift" -- . ':!scripts/rename-org.sh' | xargs -r sed -i '' -E 's#tomshafer/laneshift#dply-io/laneshift#g; s#tshafer/laneshift#dply-io/laneshift#g'
git grep -I -n -E "tshafer/laneshift|tomshafer/laneshift" -- . ':!scripts/rename-org.sh' && { echo "leftovers above"; exit 1; } || echo "clean"
