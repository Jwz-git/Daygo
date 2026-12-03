#!/usr/bin/env bash

# Linux counterpart to the macOS `wails3 build` and the Windows
# `native/windows/build.ps1` script.
#
# Same shared helpers as dev-linux.sh — only difference is which wails
# subcommand gets executed at the end. Keeping both scripts thin means the
# production build tracks the development run exactly: change the WebKit2GTK
# tag detection or the Wails version in one place.
#
# GNOME 46 capture uses an explicitly installed Shell extension and a pure-Go
# D-Bus adapter. This build does not install/enable it or link a native archive.
# See scripts/install-gnome-capture.sh and the Linux capture decision. Other
# Linux desktops and general System integration remain unavailable.

set -euo pipefail

# shellcheck source=bootstrap-frontend.sh
source "$(dirname "${BASH_SOURCE[0]}")/bootstrap-frontend.sh"

require_tool go 'Install Go from https://go.dev/dl/ or via your package manager.'
require_tool npm 'Install Node.js 20.19+ (or 22.12+) from https://nodejs.org/.'

DAYGO_WAILS_TAG="$(webkit_tag)"
printf 'Selected WebKit2GTK build tag: %s\n' "$DAYGO_WAILS_TAG"

printf 'Syncing frontend dependencies...\n'
# `npm ci` here (instead of `npm install`) because production builds are run
# from a clean clone / CI runner and the lockfile is the source of truth.
npm --prefix "$ROOT_DIR/frontend" ci --no-audit --no-fund

printf 'Running bootstrap (placeholder dist → bindings → bundle)...\n'
daygo_bootstrap

printf 'Running wails3 build with tag %s...\n' "$DAYGO_WAILS_TAG"
run_wails build "$@"
