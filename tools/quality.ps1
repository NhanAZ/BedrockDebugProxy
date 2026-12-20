[CmdletBinding()]
param(
    [switch]$Race,
    [switch]$LowMemory
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$golangCILintVersion = "v2.14.0"
$govulncheckVersion = "v1.9.0"
$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$previousGoMaxProcs = [Environment]::GetEnvironmentVariable("GOMAXPROCS", "Process")
$previousGoFlags = [Environment]::GetEnvironmentVariable("GOFLAGS", "Process")

if ($LowMemory) {
    $env:GOMAXPROCS = "2"
    $existingGoFlags = if ($null -eq $previousGoFlags) { "" } else { $previousGoFlags }
    $goFlagsWithoutParallelism = [regex]::Replace($existingGoFlags, "(^|\s)-p=\S+", '$1').Trim()
    $env:GOFLAGS = if ([string]::IsNullOrWhiteSpace($goFlagsWithoutParallelism)) { "-p=1" } else { "$goFlagsWithoutParallelism -p=1" }
    Write-Host "==> low-memory Go settings (GOMAXPROCS=2, package parallelism=1)"
}

function Invoke-QualityCommand {
    param(
        [Parameter(Mandatory)]
        [string]$Label,
        [Parameter(Mandatory)]
        [string]$Executable,
        [Parameter(Mandatory)]
        [string[]]$Arguments
    )

    Write-Host "==> $Label"
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Label failed with exit code $LASTEXITCODE."
    }
}

Push-Location $projectRoot
try {
    $goFiles = @(Get-ChildItem -LiteralPath $projectRoot -Recurse -File -Filter "*.go" |
        Where-Object { $_.FullName -notmatch "[\\/]\.git[\\/]" -and $_.FullName -notmatch "[\\/]vendor[\\/]" -and $_.FullName -notmatch "[\\/]\.local[\\/]" } |
        ForEach-Object { $_.FullName })
    if ($goFiles.Count -eq 0) {
        throw "No Go source files were found."
    }

    Write-Host "==> gofmt"
    $unformatted = [System.Collections.Generic.List[string]]::new()
    foreach ($file in $goFiles) {
        $formattedOutput = @(& gofmt -l $file)
        if ($LASTEXITCODE -ne 0) {
            throw "gofmt failed for $file with exit code $LASTEXITCODE."
        }
        foreach ($entry in $formattedOutput) {
            [void]$unformatted.Add([string]$entry)
        }
    }
    if ($unformatted.Count -ne 0) {
        $unformatted | ForEach-Object { Write-Host $_ }
        throw "Go source is not formatted. Run tools/format.ps1."
    }

    Write-Host "==> PowerShell syntax"
    $powerShellFiles = @(Get-ChildItem -LiteralPath $projectRoot -Recurse -File -Filter "*.ps1" |
        Where-Object { $_.FullName -notmatch "[\\/]\.git[\\/]" } |
        ForEach-Object { $_.FullName })
    $parseFailures = @()
    foreach ($file in $powerShellFiles) {
        $tokens = $null
        $parseErrors = $null
        [System.Management.Automation.Language.Parser]::ParseFile($file, [ref]$tokens, [ref]$parseErrors) | Out-Null
        foreach ($parseError in @($parseErrors)) {
            $parseFailures += "$file`:$($parseError.Extent.StartLineNumber) $($parseError.Message)"
        }
    }
    if ($parseFailures.Count -ne 0) {
        $parseFailures | ForEach-Object { Write-Host $_ }
        throw "PowerShell source contains syntax errors."
    }

    $phpCommand = Get-Command php -ErrorAction SilentlyContinue
    if ($null -eq $phpCommand) {
        throw "PHP 8.4 is required to validate the GolemAgent adapter."
    }
    $phpVersionId = @(& $phpCommand.Source -r "echo PHP_VERSION_ID;")
    if ($LASTEXITCODE -ne 0 -or [int]$phpVersionId[0] -lt 80400) {
        throw "PHP 8.4 or newer is required to validate the GolemAgent adapter."
    }
    $phpFiles = @(Get-ChildItem -LiteralPath (Join-Path $projectRoot "integrations/golemagent") -Recurse -File -Filter "*.php" |
        ForEach-Object { $_.FullName })
    foreach ($file in $phpFiles) {
        Invoke-QualityCommand "PHP syntax: $([System.IO.Path]::GetRelativePath($projectRoot, $file))" $phpCommand.Source @("-l", $file)
    }
    Invoke-QualityCommand "GolemAgent personality checks" $phpCommand.Source @((Join-Path $projectRoot "integrations/golemagent/tests/personality.php"))
    $adapterPhar = Join-Path ([System.IO.Path]::GetTempPath()) ("bedrock-engineering-suite-golemagent-" + [guid]::NewGuid().ToString("N") + ".phar")
    try {
        Invoke-QualityCommand "GolemAgent adapter PHAR build" $phpCommand.Source @("-d", "phar.readonly=0", (Join-Path $projectRoot "integrations/golemagent/build.php"), $adapterPhar)
        Invoke-QualityCommand "GolemAgent adapter PHAR contents" $phpCommand.Source @((Join-Path $projectRoot "integrations/golemagent/tests/package.php"), $adapterPhar)
    } finally {
        Remove-Item -LiteralPath $adapterPhar -Force -ErrorAction SilentlyContinue
    }

    $nodeCommand = Get-Command node -ErrorAction SilentlyContinue
    if ($null -eq $nodeCommand) {
        throw "Node.js is required to validate the embedded viewer JavaScript."
    }
    Invoke-QualityCommand "viewer JavaScript syntax" $nodeCommand.Source @("--check", (Join-Path $projectRoot "internal/viewer/assets/app.js"))

    Invoke-QualityCommand "module tidiness" "go" @("mod", "tidy", "-diff")
    Invoke-QualityCommand "module integrity" "go" @("mod", "verify")
    Invoke-QualityCommand "third-party license inventory" "pwsh" @("-NoProfile", "-File", (Join-Path $PSScriptRoot "collect-third-party-licenses.ps1"))

    $testArguments = @("test", "-count=1")
    if ($Race) {
        $testArguments += "-race"
    }
    $testArguments += "./..."
    Invoke-QualityCommand "tests" "go" $testArguments

    Invoke-QualityCommand "build" "go" @("build", "./...")
    Invoke-QualityCommand "golangci-lint config" "go" @("run", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$golangCILintVersion", "config", "verify")
    Invoke-QualityCommand "static analysis" "go" @("run", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$golangCILintVersion", "run", "./...")
    Invoke-QualityCommand "vulnerability scan" "go" @("run", "golang.org/x/vuln/cmd/govulncheck@$govulncheckVersion", "./...")

    Write-Host "==> tracked capture artifacts"
    $trackedFiles = @(& git ls-files)
    if ($LASTEXITCODE -ne 0) {
        throw "git ls-files failed with exit code $LASTEXITCODE."
    }
    $blockedArtifacts = @($trackedFiles | Where-Object {
            $_ -match '(^|/)(captures|exports|resource-packs|decrypted-resource-packs)/' -or
            $_ -match '\.(bdpcap|pcap|pcapng|mcpack|mcaddon|mctemplate|mcworld)$'
        })
    if ($blockedArtifacts.Count -ne 0) {
        $blockedArtifacts | ForEach-Object { Write-Host $_ }
        throw "Tracked capture or resource-pack artifacts are forbidden. Use synthetic source-generated fixtures."
    }

    Invoke-QualityCommand "whitespace errors" "git" @("diff", "--check", "HEAD")
} finally {
    if ($LowMemory) {
        if ($null -eq $previousGoMaxProcs) {
            Remove-Item Env:GOMAXPROCS -ErrorAction SilentlyContinue
        } else {
            $env:GOMAXPROCS = $previousGoMaxProcs
        }
        if ($null -eq $previousGoFlags) {
            Remove-Item Env:GOFLAGS -ErrorAction SilentlyContinue
        } else {
            $env:GOFLAGS = $previousGoFlags
        }
    }
    Pop-Location
}

Write-Host "Quality checks passed."
