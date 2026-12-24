#!/usr/bin/env bash
# Draws the update window with anonymous copy and checks its buttons, size and
# theme. Set DAYGO_UPDATE_WINDOW_SNAPSHOTS=<dir> to keep a PNG of every state,
# and DAYGO_UPDATE_WINDOW_LABELS=<native-labels json> to draw shipped copy.
set -euo pipefail
task_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
task_output="$(mktemp -d)"
trap 'rm -rf "$task_output"' EXIT
xcrun swiftc -swift-version 6 -parse-as-library -D DAYGO_NATIVE_TESTS \
  -import-objc-header "$task_root/native/include/daygo_update_window.h" \
  -framework AppKit -framework SwiftUI \
  "$task_root/native/darwin/Sources/UpdateWindowView.swift" \
  "$task_root/native/darwin/Sources/UpdateWindowABI.swift" \
  "$task_root/native/darwin/update_window_smoke.swift" -o "$task_output/update-window-smoke"
DAYGO_UPDATE_WINDOW_ICON="$task_root/build/appicon.png" "$task_output/update-window-smoke"
