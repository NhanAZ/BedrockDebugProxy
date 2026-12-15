[CmdletBinding()]
param([string]$Output = "bin/desktop", [switch]$Race)

$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $true
Set-StrictMode -Version Latest
if (-not $IsWindows) { throw "The desktop workspace targets Windows." }
$project = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$previous = $env:BDP_DESKTOP_BIN
Push-Location $project
try {
    $dest = [System.IO.Path]::GetFullPath($Output, $project)
    [System.IO.Directory]::CreateDirectory($dest) | Out-Null
    $proxy = Join-Path $dest "bedrock-debug-proxy.exe"
    $archive = Join-Path $dest "bedrock-pack-archive.exe"
    $gui = Join-Path $dest "BedrockDebugProxy.exe"
    Set-Location (Join-Path $project "internal/viewer/web")
    npm run build:desktop
    if ($LASTEXITCODE) { throw "The desktop frontend failed to build." }
    Set-Location $project
    if (git status --porcelain --untracked-files=normal) {
        Write-Host "Building an unstamped CLI from a modified checkout."
        go build -trimpath -o $proxy ./cmd/bedrock-debug-proxy
    } else {
        & ./tools/build.ps1 -Output $proxy
    }
    go build -trimpath -o $archive ./cmd/bedrock-pack-archive
    Set-Location (Join-Path $project "desktop")
    go mod tidy -diff
    go mod verify
    go vet -tags production ./...
    $env:BDP_DESKTOP_BIN = $dest
    node --test ../internal/viewer/web/desktop/commands.test.mjs
    $extra = @()
    if ($Race) { $extra = @("-race") }
    go test -count=1 -tags production @extra ./...
    $resourceFile = Join-Path $PWD "icon_windows_amd64.syso"
    $icon = (go env GOARCH) -eq "amd64" -and (Get-Command windres -ErrorAction SilentlyContinue)
    if (Test-Path -LiteralPath $resourceFile) { throw "Unexpected resource file at $resourceFile." }
    try {
        if ($icon) { windres -i icon.rc -o $resourceFile -O coff }
        go build -tags production -trimpath -ldflags "-H windowsgui" -o $gui .
    } finally {
        if ($icon -and (Test-Path -LiteralPath $resourceFile)) { Remove-Item -LiteralPath $resourceFile }
    }
    Set-Location $project
    Copy-Item -LiteralPath LICENSE,THIRD_PARTY_NOTICES.md -Destination $dest
    foreach ($package in @("./desktop", "./cmd/bedrock-debug-proxy", "./cmd/bedrock-pack-archive")) {
        $name = Split-Path $package -Leaf
        $bundle = Join-Path $dest ("licenses-" + $name + ".txt")
        $staging = Join-Path $dest ([guid]::NewGuid().ToString("N") + ".tmp")
        & ./tools/collect-third-party-licenses.ps1 -Package $package -Output $staging
        Move-Item -LiteralPath $staging -Destination $bundle -Force
    }
    Write-Host "Built $gui"
} finally {
    $env:BDP_DESKTOP_BIN = $previous
    Pop-Location
}
