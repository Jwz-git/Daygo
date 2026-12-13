param(
    [switch]$RunSmoke,
    [switch]$RequirePrivacyAdapter,
    [ValidateSet('amd64', 'arm64')][string]$Arch = 'amd64'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'toolchain.ps1')
$toolchain = Get-DaygoWindowsToolchain -Arch $Arch
$runtimeFlags = $toolchain.RuntimeFlags

$RootDir = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$Source = Join-Path $PSScriptRoot 'Sources\daygo_capture.cpp'
$ApplicationSource = Join-Path $PSScriptRoot 'Sources\daygo_application_proxy.cpp'
$NativeSource = Join-Path $PSScriptRoot 'Sources\daygo_windows_native.cpp'
$NotificationSource = Join-Path $PSScriptRoot 'Sources\daygo_notifications.cpp'
$SystemSource = Join-Path $PSScriptRoot 'Sources\daygo_system.cpp'
$StatusItemSource = Join-Path $PSScriptRoot 'Sources\daygo_status_item.cpp'
$SegmentSource = Join-Path $PSScriptRoot 'Sources\daygo_segment.cpp'
$IncludeDir = Join-Path $RootDir 'native\include'
$OutDir = Join-Path $RootDir "build\native\windows\$Arch"
$Object = Join-Path $OutDir 'daygo_capture.o'
$ApplicationObject = Join-Path $OutDir 'daygo_application_proxy.o'
$SystemObject = Join-Path $OutDir 'daygo_system.o'
$StatusItemObject = Join-Path $OutDir 'daygo_status_item.o'
$SegmentObject = Join-Path $OutDir 'daygo_segment.o'
$Archive = Join-Path $OutDir 'libdaygo_capture.a'
$NativeDLL = Join-Path $OutDir 'daygo_windows_native.dll'
$NativeObjectDir = "$OutDir/"
$NativeImportLibrary = Join-Path $OutDir 'daygo_windows_native.lib'
$BinDir = Join-Path $RootDir 'build\bin'
$WinSparkleVersion = '0.9.4'
$WinSparkleSHA256 = '6037df37fc263bd1650a1c4949681a9d40ffe991d01f35892a406cb5d103c976'
$DepsDir = Join-Path $RootDir 'build\deps'
$WinSparkleArchive = Join-Path $DepsDir "WinSparkle-$WinSparkleVersion.zip"
$WinSparkleDir = Join-Path $DepsDir "WinSparkle-$WinSparkleVersion"

function Get-DaygoSHA256 {
    param([Parameter(Mandatory = $true)][string]$Path)

    $stream = [System.IO.File]::OpenRead($Path)
    try {
        $sha256 = [System.Security.Cryptography.SHA256]::Create()
        try {
            $bytes = $sha256.ComputeHash($stream)
            return -join ($bytes | ForEach-Object { $_.ToString('x2') })
        }
        finally {
            $sha256.Dispose()
        }
    }
    finally {
        $stream.Dispose()
    }
}

foreach ($tool in @($toolchain.CXX, $toolchain.Ar)) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        throw "The Windows/$Arch compiler tool $tool is required in PATH."
    }
}

New-Item -ItemType Directory -Path $OutDir -Force | Out-Null
New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
New-Item -ItemType Directory -Path $DepsDir -Force | Out-Null

if (-not (Test-Path -LiteralPath $WinSparkleArchive -PathType Leaf) -or
    (Get-DaygoSHA256 -Path $WinSparkleArchive) -ne $WinSparkleSHA256) {
    Invoke-WebRequest -UseBasicParsing `
        -Uri "https://github.com/vslavik/winsparkle/releases/download/v$WinSparkleVersion/WinSparkle-$WinSparkleVersion.zip" `
        -OutFile $WinSparkleArchive
}
if ((Get-DaygoSHA256 -Path $WinSparkleArchive) -ne $WinSparkleSHA256) {
    throw 'WinSparkle archive checksum mismatch.'
}
if (-not (Test-Path -LiteralPath $WinSparkleDir -PathType Container)) {
    Expand-Archive -LiteralPath $WinSparkleArchive -DestinationPath $WinSparkleDir -Force
}
$WinSparkleDLL = Join-Path $WinSparkleDir "WinSparkle-$WinSparkleVersion\$($toolchain.SparkleDir)\Release\WinSparkle.dll"
if (-not (Test-Path -LiteralPath $WinSparkleDLL -PathType Leaf)) {
    throw "WinSparkle $Arch DLL was not found in the verified archive."
}
Assert-DaygoWindowsBinary -Path $WinSparkleDLL -Arch $Arch
Copy-Item -LiteralPath $WinSparkleDLL -Destination (Join-Path $BinDir 'WinSparkle.dll') -Force

# Windows.Graphics.Capture's window-exclusion interface requires the 26100 SDK.
# Keep that privacy adapter optional so contributors with an older SDK can still
# run the Windows development shell and the baseline capture implementation.
$PrivacyHeader = Get-ChildItem -Path (Join-Path ${env:ProgramFiles(x86)} 'Windows Kits\10\Include') `
    -Filter 'windows.ui.interop.h' -File -Recurse -ErrorAction SilentlyContinue |
    Sort-Object FullName -Descending |
    Select-Object -First 1
$InstalledNativeDLL = Join-Path $BinDir 'daygo_windows_native.dll'

if ($PrivacyHeader) {
    $VsWhere = Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio\Installer\vswhere.exe'
    if (-not (Test-Path -LiteralPath $VsWhere -PathType Leaf)) {
        throw 'Visual Studio with the Desktop development with C++ workload is required.'
    }
    $component = if ($Arch -eq 'arm64') { 'Microsoft.VisualStudio.Component.VC.Tools.ARM64' } else { 'Microsoft.VisualStudio.Component.VC.Tools.x86.x64' }
    $VisualStudio = & $VsWhere -latest -products '*' -requires $component -property installationPath | Select-Object -First 1
    if (-not $VisualStudio) {
        throw "Visual Studio C++ tools for $Arch were not found."
    }
    $VCVars = Join-Path ($VisualStudio.Trim()) 'VC\Auxiliary\Build\vcvarsall.bat'
    if (-not (Test-Path -LiteralPath $VCVars -PathType Leaf)) {
        throw 'vcvarsall.bat was not found in the selected Visual Studio installation.'
    }
    $HostArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant().Replace('x64', 'amd64')
    $CompilerArch = if ($HostArch -eq $Arch) { $Arch } else { "${HostArch}_$Arch" }
    $NativeCompile = '"{0}" {7} >nul && cl.exe /nologo /std:c++20 /utf-8 /EHsc /O2 /MT /LD /DUNICODE /D_UNICODE /I"{1}" "{2}" "{6}" /Fo:"{3}" /Fe:"{4}" d3d11.lib dxgi.lib windowsapp.lib runtimeobject.lib windowscodecs.lib ole32.lib user32.lib shell32.lib bcrypt.lib version.lib gdi32.lib onecoreuap.lib advapi32.lib /link /IMPLIB:"{5}"' -f $VCVars, $IncludeDir, $NativeSource, $NativeObjectDir, $NativeDLL, $NativeImportLibrary, $NotificationSource, $CompilerArch
    & $env:ComSpec /d /s /c $NativeCompile
    if ($LASTEXITCODE -ne 0) {
        throw "C++/WinRT native adapter compilation failed ($LASTEXITCODE)."
    }
    Assert-DaygoWindowsBinary -Path $NativeDLL -Arch $Arch
    Copy-Item -LiteralPath $NativeDLL -Destination $InstalledNativeDLL -Force
} else {
    Remove-Item -LiteralPath $NativeDLL, $InstalledNativeDLL -Force -ErrorAction SilentlyContinue
    $Message = 'Windows SDK 26100 header windows.ui.interop.h was not found; building without per-application capture exclusion.'
    if ($RequirePrivacyAdapter) {
        throw $Message
    }
    Write-Warning $Message
}

& $toolchain.CXX -std=c++17 -O2 -Wall -Wextra -Wpedantic -DDAYGO_CAPTURE_BUILD=1 -I $IncludeDir -c $Source -o $Object
if ($LASTEXITCODE -ne 0) {
    throw "C++ compilation failed ($LASTEXITCODE)."
}

& $toolchain.CXX -std=c++17 -O2 -Wall -Wextra -Wpedantic -DDAYGO_APPLICATION_BUILD=1 -I $IncludeDir -c $ApplicationSource -o $ApplicationObject
if ($LASTEXITCODE -ne 0) {
    throw "C++ application ABI proxy compilation failed ($LASTEXITCODE)."
}

& $toolchain.CXX -std=c++17 -O2 -Wall -Wextra -Wpedantic -I $IncludeDir -c $SystemSource -o $SystemObject
if ($LASTEXITCODE -ne 0) {
    throw "C++ system event compilation failed ($LASTEXITCODE)."
}

& $toolchain.CXX -std=c++17 -O2 -Wall -Wextra -Wpedantic -I $IncludeDir -c $StatusItemSource -o $StatusItemObject
if ($LASTEXITCODE -ne 0) {
    throw "C++ status item compilation failed ($LASTEXITCODE)."
}

& $toolchain.CXX -std=c++17 -O2 -Wall -Wextra -Wpedantic -DDAYGO_CAPTURE_STATIC=1 -I $IncludeDir -c $SegmentSource -o $SegmentObject
if ($LASTEXITCODE -ne 0) {
    throw "C++ Media Foundation segment compilation failed ($LASTEXITCODE)."
}

& $toolchain.Ar rcs $Archive $Object $ApplicationObject $SystemObject $StatusItemObject $SegmentObject
if ($LASTEXITCODE -ne 0) {
    throw "Static archive creation failed ($LASTEXITCODE)."
}

Write-Host "Built $Archive"

if ($RunSmoke) {
    $WriterTest = Join-Path $OutDir 'daygo-segment-writer-test.exe'
    & $toolchain.CXX -std=c++17 -O2 (Join-Path $PSScriptRoot 'segment_writer_test.cpp') @runtimeFlags -o $WriterTest
    if ($LASTEXITCODE -ne 0) { throw 'Segment writer fixture compilation failed.' }
    & $WriterTest
    if ($LASTEXITCODE -ne 0) { throw 'Segment writer preference checks failed.' }

    $SmokeSource = Join-Path $PSScriptRoot 'smoke.cpp'
    $SmokeBinary = Join-Path $OutDir 'daygo-capture-smoke.exe'
    $SmokeOutputDir = Join-Path $RootDir 'temp'
    $SmokeOutput = Join-Path $SmokeOutputDir 'windows-capture-smoke.jpg'
    New-Item -ItemType Directory -Path $SmokeOutputDir -Force | Out-Null
    & $toolchain.CXX -std=c++17 -O2 $SmokeSource $Archive -I $IncludeDir `
        -ld3d11 -ldxgi -ldxguid -lole32 -loleaut32 -lwindowscodecs `
        -luser32 -lgdi32 -ladvapi32 -lmfplat -lmfreadwrite -lmfuuid `
        @runtimeFlags -o $SmokeBinary
    if ($LASTEXITCODE -ne 0) {
        throw "Smoke executable link failed ($LASTEXITCODE)."
    }
    Write-Host 'Running native capture smoke...'
    $env:DAYGO_SMOKE_OUTPUT = $SmokeOutput
    & $SmokeBinary
    Remove-Item Env:DAYGO_SMOKE_OUTPUT -ErrorAction SilentlyContinue
    if ($LASTEXITCODE -ne 0) {
        throw "Native capture smoke failed ($LASTEXITCODE)."
    }

    $SystemSmokeSource = Join-Path $PSScriptRoot 'system_smoke.cpp'
    $SystemSmokeBinary = Join-Path $OutDir 'daygo-system-smoke.exe'
    & $toolchain.CXX -std=c++17 -O2 $SystemSmokeSource $Archive -I $IncludeDir `
        -lwtsapi32 -lshell32 -luser32 @runtimeFlags -o $SystemSmokeBinary
    if ($LASTEXITCODE -ne 0) {
        throw "System event smoke executable link failed ($LASTEXITCODE)."
    }
    Write-Host 'Running native system event smoke...'
    & $SystemSmokeBinary
    if ($LASTEXITCODE -ne 0) {
        throw "Native system event smoke failed ($LASTEXITCODE)."
    }
}
