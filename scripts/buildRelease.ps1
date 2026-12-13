$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

Remove-Item Env:VENCORD_DEV_INSTALL -ErrorAction SilentlyContinue

Write-Host "[1/4] TypeScript check..."
corepack pnpm test:ts
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "[2/4] Building ErlikDiscord desktop bundles..."
corepack pnpm build
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$embeddedDir = Join-Path $repoRoot "installer\embedded"
$releaseDir = Join-Path $repoRoot "release"
New-Item -ItemType Directory -Force -Path $embeddedDir | Out-Null
New-Item -ItemType Directory -Force -Path $releaseDir | Out-Null

# Remove old legacy exe if present
Remove-Item -Path (Join-Path $releaseDir "VencordPhoenix.exe") -Force -ErrorAction SilentlyContinue

Write-Host "[3/4] Staging embedded payloads (no source maps)..."
foreach ($file in @("patcher.js", "preload.js", "renderer.js", "renderer.css")) {
    $src = Join-Path $repoRoot "dist\$file"
    if (-not (Test-Path $src)) {
        throw "Missing build artifact: $src"
    }
    Copy-Item -Path $src -Destination (Join-Path $embeddedDir $file) -Force
}

Write-Host "[4/4] Building standalone ErlikDiscord.exe..."
Push-Location (Join-Path $repoRoot "installer")
try {
    $outExe = Join-Path $releaseDir "ErlikDiscord.exe"
    go build -trimpath -ldflags="-H windowsgui -s -w" -o $outExe .
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}

$hash = (Get-FileHash -Path (Join-Path $releaseDir "ErlikDiscord.exe") -Algorithm SHA256).Hash
Write-Host "Release built successfully: $releaseDir\ErlikDiscord.exe"
Write-Host "SHA-256: $hash"
