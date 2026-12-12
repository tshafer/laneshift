# Demo-only settings, sourced by e2e.sh. Not secrets: a throwaway key for a local demo.
export TZ=UTC HOST=127.0.0.1 PORT=18621 NODE_ENV=development LOG_LEVEL=info
export APP_KEY=${APP_KEY:-laneshift-adonis-demo-key-000000}
export APP_URL=http://127.0.0.1:18621
export SESSION_DRIVER=${SESSION_DRIVER:-redis}
export REDIS_HOST=127.0.0.1 REDIS_PORT=${REDIS_PORT:-6379} REDIS_DB=14
export REDIS_KEY_PREFIX=ls-adonis-demo:
export DB_DATABASE=db.sqlite3
