#!/usr/bin/env sh
set -eu

nohup /tmp/project-admin/api > /tmp/project-admin/api.log 2>&1 &
API_PID=$!

echo "Waiting for API to be healthy..."
for i in $(seq 1 90); do
  # Bail early if the process died
  if ! kill -0 $API_PID 2>/dev/null; then
    echo "API process exited unexpectedly. Last log lines:"
    tail -20 /tmp/project-admin/api.log
    exit 1
  fi
  if [ "$(curl -fsS http://localhost:9001/status 2>/dev/null)" = "ok" ]; then
    echo "API is healthy"
    exit 0
  fi
  if [ "$i" -eq 90 ]; then
    echo "API failed to start within 90s. Last log lines:"
    tail -20 /tmp/project-admin/api.log
    exit 1
  fi
  sleep 1
done
