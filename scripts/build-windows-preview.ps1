[CmdletBinding()]
param([string]$GoExe = 'go.exe')

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'Build the preview on Windows.' }
$compiler = (Get-Command -Name $GoExe -CommandType Application -TotalCount 1).Source
$version = '0.2.0-rc.1'
$name = "agent-failure-inspector-$version-windows-amd64"
$repo = Split-Path -Parent $PSScriptRoot
$dist = New-Item -ItemType Directory -Force -Path (Join-Path $repo 'dist')
if ($dist.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'dist must be a local directory.' }
$build = New-Item -ItemType Directory -Path (Join-Path $dist.FullName ([guid]::NewGuid().ToString('N')))
$telemetry = New-Item -ItemType Directory -Path (Join-Path $build.FullName 'go-telemetry')
Set-Content -LiteralPath (Join-Path $telemetry.FullName 'mode') -Value 'off' -Encoding Ascii -NoNewline
$settings = @{
    GOENV = 'off'
    GOFLAGS = ''
    GOWORK = 'off'
    GOTOOLCHAIN = 'local'
    GOPROXY = 'off'
    GOSUMDB = 'off'
    GOOS = 'windows'
    GOARCH = 'amd64'
    GOAMD64 = 'v1'
    CGO_ENABLED = '0'
    TEST_TELEMETRY_DIR = $telemetry.FullName
}
$previous = @{}
$packagePath = Join-Path $build.FullName $name
$binary = Join-Path $packagePath 'agent-failure-inspector.exe'

Push-Location -LiteralPath $repo
try {
    foreach ($key in $settings.Keys) {
        $previous[$key] = [Environment]::GetEnvironmentVariable($key)
        [Environment]::SetEnvironmentVariable($key, $settings[$key])
    }
    $goVersion, $goTelemetry, $goRoot = & $compiler env GOVERSION GOTELEMETRY GOROOT
    if ($LASTEXITCODE -ne 0 -or $goVersion -ne 'go1.27.4' -or $goTelemetry -ne 'off') {
        throw 'Use the verified Go 1.27.4 SDK with telemetry off.'
    }
    New-Item -ItemType Directory -Path $packagePath | Out-Null
    & $compiler build -trimpath -buildvcs=false -ldflags "-X=main.version=$version" -o $binary ./cmd/agent-failure-inspector
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
} finally {
    foreach ($key in $previous.Keys) {
        [Environment]::SetEnvironmentVariable($key, $previous[$key])
    }
    Pop-Location
}

$files = [ordered]@{
    'README.md'      = Join-Path $repo 'docs/WINDOWS-PREVIEW.md'
    'LICENSE'        = Join-Path $repo 'LICENSE'
    'GO-LICENSE.txt' = Join-Path $goRoot 'LICENSE'
    'GO-PATENTS.txt' = Join-Path $goRoot 'PATENTS'
}
$fixtures = @('codex-ok', 'codex-retry', 'claude-ok', 'claude-retry')
New-Item -ItemType Directory -Path (Join-Path $packagePath 'fixtures') | Out-Null
foreach ($fixture in $fixtures) {
    $relative = "fixtures/$fixture.jsonl.fixture"
    $files[$relative] = Join-Path $repo "spikes/issue-1/$relative"
}
foreach ($file in $files.Keys) {
    Copy-Item -LiteralPath $files[$file] -Destination (Join-Path $packagePath $file)
}

$hashes = foreach ($file in (@('agent-failure-inspector.exe') + @($files.Keys))) {
    $hash = (Get-FileHash -LiteralPath (Join-Path $packagePath $file) -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $file"
}
Set-Content -LiteralPath (Join-Path $packagePath 'SHA256SUMS.txt') -Value $hashes -Encoding Ascii
$zip = "$packagePath.zip"
$archiveFiles = [string[]](@('agent-failure-inspector.exe', 'SHA256SUMS.txt') + @($files.Keys))
[Array]::Sort($archiveFiles, [StringComparer]::Ordinal)
$archiveTime = [DateTimeOffset]::new(1980, 1, 1, 0, 0, 0, [TimeSpan]::Zero)
$archive = [IO.Compression.ZipFile]::Open($zip, [IO.Compression.ZipArchiveMode]::Create)
try {
    foreach ($file in $archiveFiles) {
        $entry = $archive.CreateEntry("$name/$file", [IO.Compression.CompressionLevel]::Optimal)
        $entry.LastWriteTime = $archiveTime
        $entry.ExternalAttributes = 0
        $source = [IO.File]::OpenRead((Join-Path $packagePath $file))
        try {
            $destination = $entry.Open()
            try {
                $source.CopyTo($destination)
            } finally {
                $destination.Dispose()
            }
        } finally {
            $source.Dispose()
        }
    }
} finally {
    $archive.Dispose()
}
$zipHash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLowerInvariant()
Set-Content -LiteralPath "$zip.sha256" -Value "$zipHash  $name.zip" -Encoding Ascii
Get-Item -LiteralPath $zip
