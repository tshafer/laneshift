#!/usr/bin/env bash
# CI recipe for typed contracts (ARCHITECTURE §31B): generated files fresh, no breaking change vs main, lane code builds.
set -euo pipefail
cd "$(dirname "$0")/../demo"        # in your app: run these from the app root
php artisan laneshift:contracts:generate --check
php artisan laneshift:contracts:diff --git="${BASE_REF:-origin/main}" || [ "${ALLOW_BREAKING:-0}" = 1 ]
(cd lanes/rust && cargo test --quiet)
(cd lanes/go && go vet ./... && go test ./...)
# with the stack up (./run.sh): php artisan laneshift:contracts:test --base=http://127.0.0.1:8080
