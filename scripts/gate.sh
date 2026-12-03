#!/usr/bin/env bash

# Runs the per-commit gate from docs/08 §8.8.
#
# The gate has an ordering requirement the document does not spell out: the Go
# commands import internal/app, which imports frontend, whose go:embed needs
# frontend/dist to exist. On a clean checkout dist does not exist, so the
# bootstrap has to run before any Go command — otherwise `go build ./...` fails
# with "pattern all:dist: no matching files found".
#
# The same bootstrap also produces frontend/bindings, which vue-tsc needs.

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

printf '== frontend dependencies ==\n'
if [[ -d "$ROOT_DIR/frontend/node_modules" ]] && npm --prefix frontend ls --depth=0 >/dev/null 2>&1; then
  printf 'Frontend dependencies installed; skipping npm ci\n'
else
  # An existing dependency tree may predate the current package manifest.
  npm --prefix frontend ci
fi

printf '\n== bootstrap: generated frontend artifacts ==\n'
./scripts/bootstrap-frontend.sh

printf '\n== go ==\n'
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test ./internal/...
go vet ./...
./scripts/check-gofmt.sh

printf '\n== cross-platform core build ==\n'
# The host build above only compiles the platform files for this GOOS. The
# windows/darwin adapters and their //go:build stubs (unavailable_*.go,
# lock_windows.go, zone_windows.go, credential_windows.go, factory selectors)
# never get compiled otherwise, so a broken build tag would surface only on
# that OS. Cross-compile the core with cgo off — the cgo adapters stay
# excluded, but every pure-Go platform file has to build on every GOOS.
for goos in linux darwin windows; do
  GOOS="$goos" CGO_ENABLED=0 go build ./internal/...
  printf 'build: GOOS=%s CGO_ENABLED=0 ./internal/... ok\n' "$goos"
done

printf '\n== frontend ==\n'
node --test tests/linux/*.test.mjs
npm --prefix frontend run test:unit
npm --prefix frontend run typecheck
npm --prefix frontend run build

printf '\n== whitespace ==\n'
# Tracked changes only: a new file is checked once it is added.
git diff --check HEAD
printf 'git diff --check: clean\n'

printf '\n== docs and script fixtures ==\n'
# Link and anchor rot in docs/ is mechanical, so it is checked mechanically.
# Skipped rather than failed when python3 is absent: the documentation check
# must not be the reason a Go/frontend gate cannot run on a machine. The skip is
# repeated in the final line so it is never read as a full pass.
skipped=()
if command -v python3 >/dev/null 2>&1; then
  python3 scripts/check-docs.py
  python3 scripts/test-entrypoints.py
  python3 scripts/test-build-flags.py
  python3 scripts/windows-installer/test_installer.py
else
  printf 'python3 not found; skipping docs check and script fixtures\n'
  skipped+=("check-docs.py" "test-entrypoints.py" "test-build-flags.py" "test_installer.py")
fi

if (( ${#skipped[@]} > 0 )); then
  printf '\ngate: passed with skipped checks: %s\n' "${skipped[*]}"
else
  printf '\ngate: passed\n'
fi
