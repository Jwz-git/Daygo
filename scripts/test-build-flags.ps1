# Exercise the production build function with anonymous metadata and tool doubles.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
$fixture = Join-Path ([System.IO.Path]::GetTempPath()) ('daygo-flags-' + [guid]::NewGuid())
$previousDev = $env:DAYGO_DEV
$previousTestTools = $env:VITE_DAYGO_TEST_TOOLS
try {
    New-Item -ItemType Directory -Path (Join-Path $fixture 'build\windows') -Force | Out-Null
    Copy-Item (Join-Path $DaygoRootDir 'build\windows\info.json') (Join-Path $fixture 'build\windows\info.json')
    $DaygoRootDir = $fixture
    function Install-DaygoDwarf5Workaround { return $env:GOEXPERIMENT }
    function Invoke-DaygoNative {
        param([string]$FilePath, [string[]]$ArgumentList)
        if ($ArgumentList -contains 'syso') { $script:resourceArguments = $ArgumentList }
        if ($ArgumentList[0] -eq 'build') {
            $script:buildArguments = $ArgumentList
            $script:buildArch = $env:GOARCH
            $script:buildCompiler = $env:CC
        }
    }
    foreach ($development in @($false, $true)) {
        $env:DAYGO_DEV = if ($development) { '1' } else { '0' }
        Build-DaygoWindowsDesktop
        $flags = $buildArguments[[array]::IndexOf($buildArguments, '-ldflags') + 1] -split ' '
        if (($flags -join ' ') -notmatch '-H windowsgui') { throw 'GUI subsystem flag missing' }
        foreach ($flag in @('-s', '-w')) {
            if (($flags -contains $flag) -eq $development) { throw "Incorrect dev=$development linker flags: $flags" }
        }
        $tags = $buildArguments[[array]::IndexOf($buildArguments, '-tags') + 1] -split ','
        if (($tags -contains 'production') -eq $development) { throw 'Incorrect production tag' }
        if (($flags -join ' ') -cnotmatch [regex]::Escape("-X $DaygoVersionSymbol=0.0.0")) { throw "Default version stamp missing: $flags" }
    }
    $env:DAYGO_DEV = '0'
    foreach ($optIn in @($false, $true)) {
        $env:VITE_DAYGO_TEST_TOOLS = if ($optIn) { '1' } else { $null }
        Build-DaygoWindowsDesktop
        $tags = $buildArguments[[array]::IndexOf($buildArguments, '-tags') + 1] -split ','
        if (($tags -contains 'daygo_test_tools') -ne $optIn) { throw "Incorrect test tools tag for opt-in=$optIn" }
    }
    $env:VITE_DAYGO_TEST_TOOLS = $previousTestTools
    Build-DaygoWindowsDesktop -Version '1.2.3'
    $flags = $buildArguments[[array]::IndexOf($buildArguments, '-ldflags') + 1]
    if ($flags -cnotmatch [regex]::Escape("-X $DaygoVersionSymbol=1.2.3")) { throw "Version stamp missing: $flags" }
    $previousArch = $env:GOARCH
    $previousCompiler = $env:CC
    Build-DaygoWindowsDesktop -Arch arm64
    $resourceArch = $resourceArguments[[array]::IndexOf($resourceArguments, '-arch') + 1]
    if ($resourceArch -ne 'arm64' -or $buildArch -ne 'arm64' -or $buildCompiler -ne 'aarch64-w64-mingw32-clang') {
        throw 'ARM64 resource and cgo target do not match'
    }
    if ($env:GOARCH -ne $previousArch -or $env:CC -ne $previousCompiler) { throw 'Build target leaked into the environment' }
    foreach ($malformed in @('1.2 3', '1.2.3 -X other=1', '$(id)')) {
        $script:buildArguments = $null
        $rejected = $false
        try { Build-DaygoWindowsDesktop -Version $malformed } catch { $rejected = $true }
        if (-not $rejected -or $null -ne $buildArguments) { throw "Malformed version was not rejected: $malformed" }
    }
    Write-Host 'Windows production/dev build arguments passed'
} finally {
    if ($null -eq $previousDev) { Remove-Item Env:DAYGO_DEV -ErrorAction SilentlyContinue }
    else { $env:DAYGO_DEV = $previousDev }
    $env:VITE_DAYGO_TEST_TOOLS = $previousTestTools
    Remove-Item -LiteralPath $fixture -Recurse -Force -ErrorAction SilentlyContinue
}
