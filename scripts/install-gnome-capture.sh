#!/usr/bin/env bash
# Explicit local installation only; never invoked by a build or release job.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
uuid='daygo-capture@io.github.jwz-git.Daygo'
case "$(gnome-shell --version)" in
  'GNOME Shell 46.'*) ;;
  *) printf 'This experimental extension is limited to GNOME Shell 46.\n' >&2; exit 1 ;;
esac
command -v gnome-extensions >/dev/null
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
gnome-extensions pack "$root/native/linux/gnome-extension" --extra-source=policy.js --out-dir="$work"
gnome-extensions install --force "$work/$uuid.shell-extension.zip"
# A new extension may need a new Wayland session before Shell discovers it.
if gnome-extensions info "$uuid" >/dev/null 2>&1; then
  gnome-extensions enable "$uuid"
  gnome-extensions info "$uuid"
else
  printf 'Installed. Log out and back in, then run: gnome-extensions enable %s\n' "$uuid"
fi
