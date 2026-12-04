# scripts/

Entry points outside standard `go test` / `npm test` runs live here, organized by **role** rather than language: platform dev launchers, desktop builders, release packagers, headless commit gates, shared bootstrap helpers, and diagnostic/regression tools.

> Daygo runs on **Wails v3.1.0** with **Go 1.26.10**. Root [`Taskfile.yml`](../Taskfile.yml) and [`build/config.yml`](../build/config.yml) coordinate `wails3 dev` / task dispatch, while native libraries are built explicitly by the scripts below (no v2 `preBuildHooks`, and v2 flags like `-platform`, `-nsis`, `-s` are not forwarded). See the [Wails v3 GA migration record](../docs/decisions/wails-v3-migration.md).

## Script inventory

### Bootstrap & shared helpers

| Script | Purpose | Typical caller |
|---|---|---|
| `bootstrap-frontend.sh` | Standalone: placeholder `dist` → Wails TS bindings (`-ts -i -names` with `-tags=daygo_desktop,server`) → frontend build. Sourced: exports `ROOT_DIR`, `WAILS_VERSION`, `require_tool`, `webkit_tag`, `run_wails`, `daygo_bootstrap`. | `dev*.sh`, `build-*.sh`, `gate.sh`, `package-macos.sh` |
| `windows-common.ps1` | Shared Windows tool checks, native-before-bindings bootstrap, `Build-DaygoWindowsDesktop`, PE import guard against unbundled MinGW DLLs, and Go 1.25 DWARF-5 debug workaround. | `dev.ps1`, `build.ps1`, `package-windows.ps1` |
| `bootstrap-updaters.sh` | Downloads Sparkle 2.10.0 into ignored `build/deps`, verifies pinned SHA-256, and exposes the framework and signing tools. | macOS release build / appcast job |

### Local development & desktop builds

| Script | Purpose | Typical caller |
|---|---|---|
| `dev.sh` | macOS `wails3 dev` launcher; checks `clang`, stops leftover Daygo processes running this checkout’s development binary, recreates `build/bin/Daygo.app` (preventing stale Dock icon cache), then runs Wails dev. | Local macOS development |
| `dev.ps1` | Windows `wails3 dev` launcher; prepares native artifacts + `npm install` and applies the DWARF-5 debug workaround when needed. | Local Windows development |
| `dev-linux.sh` | Linux `wails3 dev` launcher; detects GTK4/WebKitGTK 6.0 (or legacy `gtk3`) via `webkit_tag`. | Local Linux development |
| `build-desktop.sh` | Compiles the macOS / Linux desktop host with `daygo_desktop` (plus `production` and `-ldflags '-s -w'` unless `DAYGO_DEV=1`) after building native prerequisites. `VITE_DAYGO_TEST_TOOLS=1` adds the `daygo_test_tools` tag so an opt-in QA build keeps the Go test-only bindings. A set `DAYGO_VERSION` (plain `[0-9A-Za-z.+-]` only) is stamped into `GetCapabilities.appVersion` via `-X github.com/Jwz-git/Daygo/internal/app.appVersion=…`; unset builds report `0.0.0`. | `Taskfile.yml`, `package-macos.sh` |
| `build.ps1` | Reproducible `windows/amd64` build (`npm ci`); verifies `Daygo.exe` and `daygo_windows_native.dll`. Pass `-RunSmoke` to run native smoke tests. | `Taskfile.yml`, Windows packaging |
| `build-linux.sh` | Production Linux `wails3 build` wrapper using `npm ci` and `webkit_tag`. | Linux production builds, `package-linux.sh` |
| `install-gnome-capture.sh` | Packs and installs the GNOME Shell 46 capture extension for the current user and enables it when Shell already knows it; refuses other Shell versions. Never called by builds or packaging. | Manual, Linux ([details](#gnome-46-discrete-capture-extension-experimental)) |
| `install-linux-desktop.py` | Registers a locally built executable as `io.github.jwz-git.Daygo.desktop` with an absolute-path icon under `${XDG_DATA_HOME:-~/.local/share}`. | Manual, Linux ([details](#linux-application-icon)) |

### Packaging & release signing

| Script | Purpose | Typical caller |
|---|---|---|
| `package-macos.sh` | macOS packager: bootstrap → `build-desktop.sh` → `Info.plist` metadata → `codesign` → `create-dmg` → optional notarize + staple. Defaults to ad-hoc locally; supports `DAYGO_DEV_SIGN_IDENTITY` (stable self-signed) or `DAYGO_SIGN_IDENTITY` / `DAYGO_NOTARY_PROFILE` (Developer ID). | macOS release packaging |
| `dev-cert-macos.sh` | Creates a reusable local self-signed code-signing certificate with optional password-protected PKCS#12 export outside the repo. Does not notarize or publish. | Local TCC-stable signing / CI cert setup |
| `package-windows.ps1` | Windows packager: bootstrap → build EXE + DLLs → sign payloads → compile NSIS (`windows-installer/project.nsi`) → sign installer → write `dist/windows-package.json` SHA-256 manifest. Supports `-InstallScope machine\|user` and `-RunSmoke`. | Windows release packaging |
| `windows-installer/project.nsi` | Modern UI 2 NSIS installer (9 languages, optional desktop shortcut, WebView2 & in-use-file guards). Installs `Daygo.exe`, `daygo_windows_native.dll`, and `WinSparkle.dll`; uninstall preserves user data. | `package-windows.ps1` |
| `package-linux.sh` | Ubuntu 24.04 amd64 / arm64 `.deb` packager: `build-linux.sh` with the release version, then binary, desktop entry, icon and license → `dpkg-deb` + SHA-256. Linux host only; never enables the GNOME extension or starts Daygo. | Release workflow, [Linux package check](../.github/workflows/linux-package-check.yml) ([details](#linux-debian-packages)) |
| `generate-appcast.py` | Generates dual-platform RSS `appcast.xml` from pre-signed macOS/Windows assets without touching the Ed25519 private key. | Protected GitHub `release` job |

### Gates, fixtures & diagnostics

| Script | Purpose | Typical caller |
|---|---|---|
| `gate.sh` | Headless pre-commit gate: checks/installs frontend deps → bootstrap → `CGO_ENABLED=0` Go build/test/vet → `check-gofmt.sh` → 3-OS core cross-build → Linux extension Node fixtures → frontend unit/typecheck/build → `git diff --check HEAD` → Python doc/entrypoint/build-flag/installer checks. | Local pre-commit & [core CI](../.github/workflows/core-checks.yml) |
| `check-gofmt.sh` | Fails (exit 1) when `gofmt` would rewrite any Git-tracked or new non-ignored Go file; ignored scratch such as `.tmp/` never counts. | `gate.sh`, manual |
| `check-docs.py` | Stdlib-only checker for broken relative Markdown links, missing heading anchors, and unlinked docs under `docs/`. Checks Git-tracked and new non-ignored Markdown only (walks the whole tree outside Git), so ignored scratch such as `.tmp/` is neither checked nor counted. | `gate.sh`, manual |
| `test-entrypoints.py` | Runs macOS/Linux dev & build scripts in temporary checkouts with tool doubles to verify bootstrap and Wails CLI dispatch without GUI or real process mutation; `GofmtCheck` pins `check-gofmt.sh` failing on unformatted tracked/new files and ignoring ignored scratch; `CheckDocsScope` pins the same file scope for `check-docs.py`. | `gate.sh`, manual |
| `test-build-flags.py` / `test-build-flags.ps1` | Verifies dev vs production linker flags (`-s -w`, `-H windowsgui`), the `appVersion` `-X` stamp, the `daygo_test_tools` QA tag, and rejection of malformed versions using anonymous temp fixtures without compiling an app. The `.py` half runs in `gate.sh`; the `.ps1` half needs a Windows host. | `gate.sh` (`.py`), manual (`.ps1`) |
| `windows-installer/test_installer.py` | Anonymous NSIS fixtures: 9-language coverage, machine/user `makensis -WX` compiles, missing-DLL rejection, plus Windows-only silent install/uninstall, WebView2 failure, and locked-file checks. | `gate.sh`, Windows installer workflow |
| [`native/darwin/updater-smoke.sh`](../native/darwin/updater-smoke.sh) | Compiles the production Sparkle delegate and exercises anonymous discovery/download/late-finalize/cancel/failure callbacks (requires bootstrapped Sparkle framework). | Updater changes (`bash`); [workflow](../.github/workflows/macos-updater-check.yml) |
| `test-linux-desktop.py` / `test-linux-package.py` | Anonymous fixtures for desktop-entry registration and Debian package layout / version rejection. Linux host only (macOS fails on `/private/var` temp paths and the Linux host check); not part of `gate.sh`. | Manual, [Linux package check](../.github/workflows/linux-package-check.yml) |
| `tests/linux/*.test.mjs` | Node fixtures for the GNOME extension's request flow and capture policy (token, lock screen, foreground/background privacy, overlapping requests, sleep/resume waits). | `gate.sh` |
| `sample-memory.py` | Read-only macOS fixed-PID RSS / physical-footprint CSV sampler; verifies process identity and collects no user activity content. | Manual memory diagnostics |

> **Gate caveats**: When `python3` is missing, `gate.sh` skips the Python checks and ends with `gate: passed with skipped checks: …`; never report skipped checks as passed. Historical acceptance scope and evidence boundaries are tracked in [09 §9.1.1](../docs/09-roadmap.md#911-本轮验收记录与证据边界).

---

## Shared helpers and orchestration

- **`bootstrap-frontend.sh`** is the single source of truth for `WAILS_VERSION` (`v3.1.0`), `require_tool`, `webkit_tag`, and `run_wails`. Note that binding generation uses `-tags=daygo_desktop,server` purely for Go type analysis without requiring native SDKs — Daygo does not ship a server-mode product.
- **`run_wails`** passes the selected `DAYGO_WAILS_TAG` to `go run` before the Wails CLI package name, because the CLI itself compiles a cgo WebKit probe; `build-desktop.sh` selects the application's GTK tag independently.
- **`webkit_tag`** auto-detects GTK4 + WebKitGTK 6.0 via `pkg-config` (falling back to GTK3 + WebKit2GTK 4.1) and honors `DAYGO_LINUX_WEBKIT_TAG=gtk3` for legacy hosts.
- **`windows-common.ps1`** centralizes Windows tool discovery, native-before-bindings ordering, `npm install` (dev) vs `npm ci` (production), and PE runtime import checks.

---

## Linux runtime setup

Building succeeds without any of the following; each is checked only when the feature is used.

### Linux secret storage runtime dependencies

API keys are stored through libsecret's `secret-tool`
([`secret_service_linux.go`](../internal/platform/secrets/secret_service_linux.go)). The adapter looks the
command up once at startup; if it is missing, every save fails with
`daygo:native_unavailable: storing the api key failed` (the same message covers other storage failures).
It also needs the desktop user's D-Bus session and a Secret Service provider such as GNOME Keyring
with an unlocked default collection, so run Daygo as that user, not with `sudo`.

```bash
sudo apt-get install libsecret-tools   # Ubuntu / Debian
command -v secret-tool
```

After installing, quit Daygo completely (tray **Quit**, not just closing the window) and start it again.
Never pass API keys on a command line, or put them in logs or issue reports.

### Linux startup: AppArmor and WebKit sandbox

On Ubuntu 24.04 a correct build can still abort at launch with `bwrap: setting up uid map: Permission denied`
and `Failed to fully launch dbus-proxy`, followed by `SIGTRAP`; a trailing `exit status 2` from the task
runner is only the summary. WebKitGTK starts its sandbox through `bwrap`, and Ubuntu 24.04 restricts
unprivileged user namespaces through AppArmor
([release notes](https://documentation.ubuntu.com/release-notes/24.04/#unprivileged-user-namespace-restrictions)).
Confirm the cause in the kernel log before changing anything:

```bash
journalctl -k --since '10 minutes ago' --no-pager | grep -E 'apparmor|userns|bwrap'
```

For a trusted local checkout, an administrator can allow user namespaces for that exact executable path,
keeping WebKit's sandbox and the system-wide restriction for everything else. Do not disable AppArmor
or the WebKit sandbox instead. Write the profile with the checkout's real absolute path (`pwd -P`; no `~`
or wildcards), inspect any existing `/etc/apparmor.d/daygo-local` first, then load it:

```text
abi <abi/4.0>,
include <tunables/global>

profile daygo-local "/absolute/path/to/Daygo/build/bin/Daygo" flags=(unconfined) {
  userns,
}
```

```bash
apparmor_parser --skip-kernel-load --skip-cache .tmp/daygo-local.apparmor   # syntax check only
sudo install -o root -g root -m 0644 .tmp/daygo-local.apparmor /etc/apparmor.d/daygo-local
sudo apparmor_parser -r /etc/apparmor.d/daygo-local
```

The rule also covers any future binary at that path, and a moved checkout needs a new path. It is a
development-only exception, not part of the `.deb`. Roll back with
`sudo apparmor_parser -R /etc/apparmor.d/daygo-local && sudo rm /etc/apparmor.d/daygo-local`.
Status: the steps are documented, but a successful launch after loading the profile has not been recorded.

### GNOME 46 discrete capture extension (experimental)

Linux capture needs the companion GNOME Shell 46 extension in
[`native/linux/gnome-extension/`](../native/linux/gnome-extension/); builds and packages never install it.
Behaviour, privacy rules and scope are in the
[Linux capture decision §7](../docs/decisions/recording-screen-capture-linux.md#7-决策gnome-46-wayland-配套扩展离散截图试点).

```bash
./scripts/install-gnome-capture.sh
# First install on Wayland: log out and back in, then
gnome-extensions enable daygo-capture@io.github.jwz-git.Daygo
gnome-extensions info daygo-capture@io.github.jwz-git.Daygo
```

While the extension is disabled, the recording control shows "service unavailable" and Daygo never falls
back to a continuous stream. A nonempty privacy blocklist blocks every capture except a redacted placeholder
for a blocked foreground app, so recording only stores real pixels with an empty blocklist; do not delete a
real blocklist to make a test pass. `node --test tests/linux/*.test.mjs` runs in `gate.sh`; the Go fixtures in
`internal/platform/linux` need a Linux host. The real-Shell smoke (`DAYGO_GNOME_CAPTURE_SMOKE=1`) belongs in an
anonymous, isolated desktop session only.

Disabling or uninstalling keeps existing screenshots, the database and settings:

```bash
gnome-extensions disable daygo-capture@io.github.jwz-git.Daygo
gnome-extensions uninstall daygo-capture@io.github.jwz-git.Daygo
```

The tray icon needs an AppIndicator / StatusNotifier host; stock GNOME needs an extension for it.

### Linux application icon

The host embeds `build/appicon.png` and uses the GTK application ID `io.github.jwz-git.Daygo`. GTK4 / GNOME
look the icon up through a desktop entry with the same ID, so register a local build for the current user:

```bash
python3 scripts/install-linux-desktop.py                      # build/bin/Daygo of this checkout
python3 scripts/install-linux-desktop.py /absolute/path/to/Daygo
```

It writes `applications/io.github.jwz-git.Daygo.desktop` and `icons/io.github.jwz-git.Daygo.png` under
`${XDG_DATA_HOME:-$HOME/.local/share}` (absolute icon path, no icon-theme cache) and refreshes the desktop
database when available. Rerun after moving the checkout; restart Daygo to pick up the ID. Undo by deleting
those two files. Installed `.deb` packages ship their own entry and do not need this.

---

## Windows build dependencies

`build.ps1` and `package-windows.ps1` default to `amd64`. Use `-Arch arm64` on a Windows ARM64 host. The ARM64 CI job uses the pinned LLVM MinGW toolchain and the Visual Studio ARM64 C++ workload. See [`windows-common.ps1`](windows-common.ps1), [`native/windows/build.ps1`](../native/windows/build.ps1) and the [CI toolchain](../.github/actions/setup-windows-arm64/action.yml).

| Dependency | Role and setup |
|---|---|
| Git for Windows | Source checkout and revision metadata (`git` on PATH). Git Bash is needed to run `gate.sh`, not the PowerShell build scripts. |
| Go | Windows host toolchain matching [`go.mod`](../go.mod). Desktop builds require cgo; core gate uses `CGO_ENABLED=0`. |
| Node.js & npm | Node 20.19+ (20.x) or 22.12+ (release CI uses Node 22) with npm and the existing `package-lock.json`. |
| MinGW-w64 x64 (GCC & binutils) | `gcc`, `g++`, `ar`, and `objdump` from the same x64 toolchain on PATH. Used by Go cgo, `libdaygo_capture.a`, and PE DLL import checks (CI installs Chocolatey `mingw`). |
| LLVM MinGW ARM64 (UCRT) | ARM64 builds use `aarch64-w64-mingw32-clang`, `aarch64-w64-mingw32-clang++`, `llvm-ar`, and `llvm-objdump` on PATH. |
| Visual Studio C++ tools | **Desktop development with C++** workload plus the target component (`Microsoft.VisualStudio.Component.VC.Tools.x86.x64` or `Microsoft.VisualStudio.Component.VC.Tools.ARM64`). Compiles C++20/C++/WinRT `daygo_windows_native.dll` with `vswhere.exe` and `vcvarsall.bat`. |
| Windows SDK 10.0.26100 | Installed via Visual Studio Installer (headers & libs). The build looks for `windows.ui.interop.h` under `Windows Kits\10\Include`. |
| Windows PowerShell | Entry points invoke `powershell -NoProfile -ExecutionPolicy Bypass` (PowerShell 7 alone does not substitute). |
| WebView2 Runtime | Required at runtime for `dev.ps1` and desktop UI execution (separate from build compilers). |
| NSIS (`makensis`) | Required only for `package-windows.ps1` and installer fixture compilation. |
| Windows SDK `signtool` | Required only when signing is enabled (`bin\<version>\x64` on PATH + cert env vars). |
| Python 3 | Required only for doc / installer fixture checks (invoke `python` on Windows). |

Both MinGW-w64 and MSVC/Windows SDK are required for a full Windows build: if SDK headers are missing, `native/windows/build.ps1` warns and emits only the baseline archive, which `scripts/build.ps1` then rejects for lacking `daygo_windows_native.dll`. Runtime OS requirements are documented in the [project README](../README.md#下载与安装).

The scripts run the pinned Wails CLI through `go run`. The native build fetches and SHA-256-verifies WinSparkle 0.9.4 and places the matching `WinSparkle.dll` in `build/bin`. Keep `Daygo.exe`, `daygo_windows_native.dll`, and `WinSparkle.dll` together. The packaging script checks their PE machine types before distribution.

Verify discovery from a fresh PowerShell session at the repo root before building:

```powershell
Get-Command git, go, node, npm, gcc, g++, ar, objdump, powershell
go version
node --version
npm --version
gcc -dumpmachine  # expect an x86_64 Windows target, not i686
$vswhere = Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio\Installer\vswhere.exe'
& $vswhere -latest -products * -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\Include" -Filter windows.ui.interop.h -Recurse
```

Start development with `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev.ps1` or produce an EXE with `scripts/build.ps1` — do not begin a clean checkout with bare `go build ./...` or `npm run build`.

---

## Windows acceptance packaging

Run release-candidate packaging on a Windows host with MinGW-w64, Visual Studio 2022 C++ tools, Windows SDK 26100, and NSIS (`-RunSmoke` required for acceptance records):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/package-windows.ps1 `
  -Version 0.1.0 -InstallScope machine -RunSmoke
```

- **Signing**: Optional locally (`DAYGO_WIN_CERT_FILE` / `DAYGO_WIN_CERT_PASSWORD` or `DAYGO_WIN_CERT_THUMBPRINT`). When configured, `Daygo.exe`, `daygo_windows_native.dll`, and `WinSparkle.dll` are signed before NSIS packaging, then the installer is signed and `dist/windows-package.json` records SHA-256 digests.
- **Installer behavior**: Follows Windows UI language across the 9 supported locales (`windows-installer/languages.nsh`, fallback English). Desktop shortcuts are opt-in on new installs and preserved on upgrade; `/S` creates only the Start menu shortcut. Machine-scope installs never launch Daygo from an elevated token.
- **Silent exit codes & `/DAYGO_UPDATE`**: `10` (required files in use/inaccessible), `20` (WebView2 unavailable after bootstrap), `30` (missing update target), `64`/`65` (Wails OS/arch checks). Setup never force-kills the resident agent; `/DAYGO_UPDATE` waits up to 30 seconds for EXE/DLL release and resolves existing install location (via trailing `/D=` or registry `InstallLocation` / legacy `DisplayIcon`). Launch/UAC failures restore previously active recording.
- **Fixture checks without a full release build**:

```bash
python3 scripts/windows-installer/test_installer.py   # use `python` on Windows
```

---

## Release appcast signing

[`.github/workflows/publish-release.yml`](../.github/workflows/publish-release.yml) builds any missing installers for a published GitHub Release. For formal releases (prereleases skipped), the appcast job in the protected `release` environment signs the final macOS and Windows assets with `SPARKLE_ED25519_PRIVATE_KEY` and uploads `appcast.xml`; missing keys or assets fail the job without uploading.

### Linux Debian packages

`./scripts/package-linux.sh X.Y.Z` builds a production desktop binary on Ubuntu 24.04 with GTK4 / WebKitGTK 6.0 and creates a native amd64 or arm64 `.deb` plus SHA-256 checksum. Install build dependencies with `sudo apt-get install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libsecret-tools desktop-file-utils`, plus Go from `go.mod` and Node 22. The script stamps the version into both Debian metadata and the application.

Install or upgrade with `sudo apt install ./Daygo-X.Y.Z-ubuntu-24.04-amd64.deb` (use `arm64` on ARM). The `.deb` includes the desktop entry and icon. Enable the GNOME capture extension separately after installation. See the [Linux packaging decision](../docs/decisions/delivery-linux-packaging.md) for scope and rollback.

Run `python3 scripts/test-linux-package.py` for anonymous package-layout checks and `python3 scripts/test-build-flags.py` for application-version injection. These checks do not establish real desktop capture or lifecycle acceptance.

### Enable automatic release packaging

1. Ensure the release tag includes `publish-release.yml` and the packaging scripts. The workflow checks out that tag, so an older tag does not pick up later build fixes.
2. Configure the GitHub environment named `release` with the existing signing material below. Never commit or paste private keys into workflow files or logs.

   | Environment secret | Used by | Requirement |
   |---|---|---|
   | `DAYGO_DEV_CERT_P12_BASE64` | macOS packaging | Base64-encoded P12 for the existing pinned Daygo Dev identity; a newly generated certificate will fail the workflow fingerprint check. |
   | `DAYGO_DEV_CERT_P12_PASSWORD` | macOS packaging | Nonempty password for that P12. |
   | `SPARKLE_ED25519_PRIVATE_KEY` | Stable-release appcast | Existing signing key matching the public key embedded in the applications. |

3. Publish a GitHub Release with a tag such as `v0.7.0` (exactly `vX.Y.Z`). Saving a draft or only pushing a tag does not match this workflow's `release: published` trigger. A prerelease uses the same numeric tag format and skips appcast generation.
4. Inspect **Actions → Build release installers**. If the `release` environment requires approval, approve its pending jobs. Current tags upload `Daygo-X.Y.Z-universal.dmg`, `Daygo-X.Y.Z-amd64-installer.exe`, `Daygo-X.Y.Z-arm64-installer.exe`, and both `Daygo-X.Y.Z-ubuntu-24.04-<arch>.deb` packages. The Linux job verifies each package against its generated `.sha256` file before upload. An older tag uses its original target architectures and filenames.
5. For a stable release, verify that `appcast.xml` is also attached. The shared feed references the Universal DMG and selects the Windows payload by process architecture. Verify upgrades from shipped macOS Apple Silicon and Windows x64 installers, and from the first Windows ARM64 release to a later build.

To recover a failed build, use **Run workflow** with the existing published Release tag, or rerun the failed jobs. Manual dispatch checks for existing installer filenames and rebuilds only missing installers; it does not replace an existing installer with changed source. Windows packaging currently runs without Authenticode secrets; the macOS workflow requires the pinned self-signed identity, not Developer ID notarization.

- `SPARKLE_ED25519_PRIVATE_KEY` authenticates update archives for Sparkle / WinSparkle only — it does **not** grant Apple Developer ID / Gatekeeper trust or Windows Authenticode / SmartScreen reputation.
- When promoting a prerelease or recovering a missed release event, manually dispatch `publish-release.yml` with the `tag` input and confirm `appcast.xml` is uploaded (existing installers are reused).

---

## Naming and conventions

- **Prefixes**: `dev-*` runs `wails3 dev`; `build-*` builds a desktop binary; `package-*` produces signed/distributable installers (`*.sh` on Unix/macOS, `*.ps1` on Windows).
- **Strict mode & CWD independence**: Bash scripts use `set -euo pipefail` and anchor at `cd "$(dirname "$0")/.."`; PowerShell scripts use `Set-StrictMode -Version Latest`, `$ErrorActionPreference = 'Stop'`, and `$PSScriptRoot`. Python scripts stay stdlib-only.
- **Placement**: Keep one-off scripts in `.tmp/` or system temp (never commit them). Reusable diagnostics belong in `scripts/probe/<topic>.{go,sh}`, not at `scripts/` root. Add a script only when orchestrating multiple tools in a fixed order, shared across callers, or encapsulating host checks.

---

## Retired diagnostics

- **2026-10-07**: Removed legacy `probe/analysis.go` and `internal/analysis/probe.go` (read deprecated staging files directly, rejected nonzero frame indices, and opened the DB read-write via `storage.Open`). Also removed machine-specific `internal/analysis/local_probe_test.go` (hardcoded Windows `APPDATA` path and local endpoint; historical observations remain in [providers verification records](../docs/modules/providers.md#验证记录)).
- **2026-10-13**: Audited all tracked scripts against CI, Wails hooks, npm scripts, and documented manual checks. Removed untracked/ignored local snippets (`build/diagnostics/readme-locales/render.py` and `/tmp/daygo-*` probes); no tracked entry point was removed.
