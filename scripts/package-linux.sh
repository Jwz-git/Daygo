#!/usr/bin/env bash
# Native Ubuntu 24.04 Debian package; never enables capture or starts Daygo.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"
version="${1:-}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo 'Expected version X.Y.Z.' >&2; exit 1; }
[[ "$(uname -s)" == Linux ]] || { echo 'Linux host required.' >&2; exit 1; }
arch="$(dpkg --print-architecture)"
case "$arch" in amd64|arm64) ;; *) echo "Unsupported architecture: $arch" >&2; exit 1 ;; esac
# Release packages must not inherit development/QA or cross-compilation flags.
unset DAYGO_EXTRA_TAGS EXTRA_TAGS DAYGO_LINUX_WEBKIT_TAG
export DAYGO_ARCH="$arch" GOARCH="$arch" GOOS=linux
export DAYGO_VERSION="$version" DAYGO_DEV=0 VITE_DAYGO_TEST_TOOLS=0 DAYGO_SKIP_FRONTEND=0
pkg-config --exists gtk4 webkitgtk-6.0
./scripts/build-linux.sh
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
install -Dm755 build/bin/Daygo "$stage/usr/bin/daygo"
install -Dm644 build/appicon.png "$stage/usr/share/pixmaps/io.github.jwz-git.Daygo.png"
install -Dm644 LICENSE "$stage/usr/share/doc/daygo/copyright"
mkdir -p "$stage/DEBIAN" "$stage/usr/share/applications" dist
cat > "$stage/usr/share/applications/io.github.jwz-git.Daygo.desktop" <<'DESKTOP'
[Desktop Entry]
Type=Application
Name=Daygo
Exec=daygo
Icon=io.github.jwz-git.Daygo
StartupWMClass=io.github.jwz-git.Daygo
Terminal=false
Categories=Utility;
DESKTOP
desktop-file-validate "$stage/usr/share/applications/io.github.jwz-git.Daygo.desktop"
cat > "$stage/DEBIAN/control" <<CONTROL
Package: daygo
Version: $version
Section: utils
Priority: optional
Architecture: $arch
Maintainer: Daygo contributors <noreply@github.com>
Depends: libc6 (>= 2.39), libgtk-4-1, libwebkitgtk-6.0-4, libstdc++6, libgcc-s1, libsecret-tools, ffmpeg
Installed-Size: $(du -sk "$stage/usr" | cut -f1)
Homepage: https://github.com/Jwz-git/Daygo
Description: Local-first desktop activity agent
 Desktop shell for Daygo. Capture availability depends on the desktop session
 and separately configured platform integration.
CONTROL
asset="Daygo-${version}-ubuntu-24.04-${arch}.deb"
dpkg-deb --root-owner-group --build "$stage" "dist/$asset"
(cd dist && sha256sum "$asset" > "$asset.sha256")
