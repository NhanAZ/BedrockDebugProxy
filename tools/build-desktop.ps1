[CmdletBinding()]
param([string]$Output = "bin/desktop", [switch]$Race, [string]$Version = "dev")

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
    $proxy = Join-Path $dest "bedrock-engineering-suite.exe"
    $archive = Join-Path $dest "bedrock-pack-archive.exe"
    $gui = Join-Path $dest "BedrockEngineeringSuite.exe"
    Set-Location (Join-Path $project "internal/viewer/web")
    npm run build:desktop
    if ($LASTEXITCODE) { throw "The desktop frontend failed to build." }
    Set-Location $project
    if (git status --porcelain --untracked-files=normal) {
        if ($Version -ne "dev") { throw "Release builds require a clean checkout." }
        Write-Host "Building an unstamped CLI from a modified checkout."
        go build -trimpath -o $proxy ./cmd/bedrock-engineering-suite
    } else {
        & ./tools/build.ps1 -Version $Version -Output $proxy
    }
    go build -trimpath -o $archive ./cmd/bedrock-pack-archive
    # Golem resolves its report generator relative to the bundled CLI working directory.
    $reportDir = Join-Path $dest "tools"
    [System.IO.Directory]::CreateDirectory($reportDir) | Out-Null
    $reportScript = Join-Path $reportDir "create-validation-report.ps1"
    Copy-Item -LiteralPath ./tools/create-validation-report.ps1 -Destination $reportScript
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
    foreach ($package in @("./desktop", "./cmd/bedrock-engineering-suite", "./cmd/bedrock-pack-archive")) {
        $name = Split-Path $package -Leaf
        $bundle = Join-Path $dest ("licenses-" + $name + ".txt")
        $staging = Join-Path $dest ([guid]::NewGuid().ToString("N") + ".tmp")
        & ./tools/collect-third-party-licenses.ps1 -Package $package -Output $staging
        Move-Item -LiteralPath $staging -Destination $bundle -Force
    }
    if ($Version -ne "dev") {
        if ((go env GOARCH) -ne "amd64") { throw "The Windows release bundle requires x64." }
        $zip = Join-Path $dest "BedrockEngineeringSuite-desktop-windows-x64.zip"
        $files = @($gui, $proxy, $archive)
        foreach ($file in @("LICENSE", "THIRD_PARTY_NOTICES.md", "licenses-desktop.txt", "licenses-bedrock-engineering-suite.txt", "licenses-bedrock-pack-archive.txt")) {
            $files += Join-Path $dest $file
        }
        Compress-Archive -LiteralPath $files -DestinationPath $zip -Force
        $bundle = [IO.Compression.ZipFile]::Open($zip, [IO.Compression.ZipArchiveMode]::Update)
        try {
            [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($bundle, $reportScript, "tools/create-validation-report.ps1") | Out-Null
        } finally {
            $bundle.Dispose()
        }
        foreach ($file in @($zip, $proxy, $archive)) {
            $hash = (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()
            [IO.File]::WriteAllText("$file.sha256", "$hash  $(Split-Path $file -Leaf)", [Text.Encoding]::ASCII)
        }
    }
    Write-Host "Built $gui"
} finally {
    $env:BDP_DESKTOP_BIN = $previous
    Pop-Location
}
