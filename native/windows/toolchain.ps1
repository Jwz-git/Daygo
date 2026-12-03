function Get-DaygoWindowsToolchain {
    param([ValidateSet('amd64', 'arm64')][string]$Arch = 'amd64')

    if ($Arch -eq 'arm64') {
        return @{
            CC = 'aarch64-w64-mingw32-clang'
            CXX = 'aarch64-w64-mingw32-clang++'
            Ar = 'llvm-ar'
            Objdump = 'llvm-objdump'
            RuntimeFlags = @('-static')
            SparkleDir = 'ARM64'
            Machine = 0xaa64
        }
    }
    return @{
        CC = 'gcc'
        CXX = 'g++'
        Ar = 'ar'
        Objdump = 'objdump'
        RuntimeFlags = @('-static-libgcc', '-static-libstdc++')
        SparkleDir = 'x64'
        Machine = 0x8664
    }
}

function Assert-DaygoWindowsBinary {
    param([Parameter(Mandatory = $true)][string]$Path, [string]$Arch = 'amd64')

    $headers = [System.IO.BinaryReader]::new([System.IO.File]::OpenRead($Path))
    try {
        if ($headers.BaseStream.Length -lt 64 -or $headers.ReadUInt16() -ne 0x5a4d) {
            throw "Missing DOS executable header: $Path"
        }
        $headers.BaseStream.Position = 0x3c
        $offset = $headers.ReadUInt32()
        if ($offset -lt 64 -or $offset -gt $headers.BaseStream.Length - 24) {
            throw "Invalid PE header offset: $Path"
        }
        $headers.BaseStream.Position = $offset
        if ($headers.ReadUInt32() -ne 0x00004550) {
            throw "Missing PE signature: $Path"
        }
        $machine = $headers.ReadUInt16()
        if ($machine -ne (Get-DaygoWindowsToolchain -Arch $Arch).Machine) {
            throw ('Unexpected PE machine 0x{0:x4} for {1}: {2}' -f $machine, $Arch, $Path)
        }
    }
    finally { $headers.Dispose() }
}
