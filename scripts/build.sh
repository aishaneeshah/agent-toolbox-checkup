#!/usr/bin/env bash
# Builds the agent-toolbox-checkup CLI into bin/, run on first /audit-skills use.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if ! command -v go >/dev/null 2>&1; then
  echo "agent-toolbox-checkup: 'go' was not found on PATH. Install a Go toolchain (https://go.dev/dl/) and try again." >&2
  exit 1
fi

mkdir -p "$ROOT/bin"
( cd "$ROOT" && go build -o "$ROOT/bin/agent-toolbox-checkup" ./cmd/agent-toolbox-checkup )
