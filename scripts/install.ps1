param([string]$Version)
$ErrorActionPreference = 'Stop'
$repo = 'vbobovoz/ssherpa'
if (!$Version) {
    $Version = (Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest").tag_name
}
if ($Version -cnotmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') { throw 'Expected vX.Y.Z' }

$cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($cpu) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "Unsupported architecture: $cpu" }
}

$base = "https://github.com/$repo/releases/download/$Version"
$archive = "ssherpa-$Version-windows-$arch.zip"
$bin = Join-Path $env:LOCALAPPDATA 'ssherpa'
$tmp = Join-Path $bin ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
try {
    $zip = Join-Path $tmp $archive
    $sums = Join-Path $tmp 'SHA256SUMS'
    Invoke-WebRequest -UseBasicParsing "$base/$archive" -OutFile $zip
    Invoke-WebRequest -UseBasicParsing "$base/SHA256SUMS" -OutFile $sums
    $hash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash
    if ((Get-Content -LiteralPath $sums) -notcontains "$hash  $archive") {
        throw 'SHA-256 mismatch'
    }
    Expand-Archive -LiteralPath $zip -DestinationPath $tmp
    Move-Item -LiteralPath (Join-Path $tmp 'ssherpa.exe') -Destination $bin -Force
    Write-Host "Installed ssherpa $Version at $bin\ssherpa.exe"
    if ($bin -notin ($env:Path -split ';')) {
        Write-Host "Add $bin to your user Path to run ssherpa by name."
    }
} finally {
    Remove-Item -LiteralPath $tmp -Recurse -Force
}
