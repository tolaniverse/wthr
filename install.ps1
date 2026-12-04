# Install wthr from GitHub Releases on Windows.
#
#   irm https://raw.githubusercontent.com/tolaniverse/wthr/main/install.ps1 | iex
#
# Environment:
#   WTHR_VERSION      release tag to install, e.g. v0.1.0 (default: latest)
#   WTHR_INSTALL_DIR  where to put wthr.exe (default: %LOCALAPPDATA%\Programs\wthr)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$Repo = 'tolaniverse/wthr'
$InstallDir = if ($env:WTHR_INSTALL_DIR) { $env:WTHR_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\wthr' }

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "wthr: unsupported architecture $($env:PROCESSOR_ARCHITECTURE)" }
}

$tag = $env:WTHR_VERSION
if (-not $tag) {
    # /releases/latest redirects to /releases/tag/<tag>; this avoids API rate limits.
    $resp = Invoke-WebRequest -Uri "https://github.com/$Repo/releases/latest" -UseBasicParsing
    $tag = ($resp.BaseResponse.ResponseUri, $resp.BaseResponse.RequestMessage.RequestUri | Where-Object { $_ } | Select-Object -First 1).Segments[-1]
}
if ($tag -notmatch '^v') { $tag = "v$tag" }
$version = $tag.Substring(1)

$asset = "wthr_${version}_windows_${arch}.zip"
$base = "https://github.com/$Repo/releases/download/$tag"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("wthr-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
    Write-Host "wthr: downloading $asset"
    Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $tmp $asset) -UseBasicParsing
    Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt') -UseBasicParsing

    $line = Get-Content (Join-Path $tmp 'checksums.txt') | Where-Object { ($_ -split '\s+')[1] -eq $asset }
    if (-not $line) { throw "wthr: $asset is not listed in checksums.txt" }
    $want = ($line -split '\s+')[0].ToLower()
    $got = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $asset)).Hash.ToLower()
    if ($want -ne $got) { throw "wthr: checksum mismatch for $asset (want $want, got $got)" }

    Expand-Archive -Path (Join-Path $tmp $asset) -DestinationPath (Join-Path $tmp 'x') -Force
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item (Join-Path $tmp 'x\wthr.exe') (Join-Path $InstallDir 'wthr.exe') -Force

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($userPath -split ';') -notcontains $InstallDir) {
        [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ";$InstallDir"), 'User')
        Write-Host "wthr: added $InstallDir to your user PATH (open a new terminal to use it)"
    }
    Write-Host "wthr: installed $tag to $InstallDir\wthr.exe"
}
finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
