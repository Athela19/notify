#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
docker run --rm \
  -v "$(pwd)/backend:/src" \
  -w /src \
  -e GOPROXY=https://goproxy.io,https://proxy.golang.org,direct \
  golang:1.26-alpine \
  sh -c '
    apk add --no-cache git ca-certificates >/dev/null
    for i in 1 2 3 4 5 6 7 8; do
      if go mod download && go mod vendor; then
        echo "vendor ok"
        exit 0
      fi
      echo "go mod failed (attempt $i), retrying..."
      sleep $((i * 3))
    done
    exit 1
  '
