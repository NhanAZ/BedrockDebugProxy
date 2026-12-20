[CmdletBinding()]
param(
    [string]$WorkDirectory = ".local/golemagent-build",
    [string]$OutputDirectory = "bin/golemagent"
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path

function Resolve-ProjectPath {
    param([Parameter(Mandatory)][string]$Path)

    if ([System.IO.Path]::IsPathRooted($Path)) {
        return [System.IO.Path]::GetFullPath($Path)
    }

    return [System.IO.Path]::GetFullPath((Join-Path $projectRoot $Path))
}

function Invoke-BuildCommand {
    param(
        [Parameter(Mandatory)][string]$Label,
        [Parameter(Mandatory)][string]$Executable,
        [Parameter(Mandatory)][string[]]$Arguments
    )

    Write-Host "==> $Label"
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Label failed with exit code $LASTEXITCODE."
    }
}

$git = Get-Command git -ErrorAction SilentlyContinue
$php = Get-Command php -ErrorAction SilentlyContinue
if ($null -eq $git) {
    throw "Git is required to fetch the pinned Golem runtime."
}
if ($null -eq $php) {
    throw "PHP 8.4 or newer is required to build the Golem PHAR files."
}

$versionOutput = @(& $php.Source -r 'echo PHP_MAJOR_VERSION . "." . PHP_MINOR_VERSION;')
if ($LASTEXITCODE -ne 0 -or [version]$versionOutput[0] -lt [version]"8.4") {
    throw "PHP 8.4 or newer is required."
}
$pharEnabled = @(& $php.Source -r 'exit(extension_loaded("phar") ? 0 : 1);')
if ($LASTEXITCODE -ne 0) {
    throw "The PHP Phar extension is required."
}

$workRoot = Resolve-ProjectPath $WorkDirectory
$outputRoot = Resolve-ProjectPath $OutputDirectory
$runtimeRoot = Join-Path $workRoot "runtime"
$runtimeRevision = "18c86ea25b1d67fa9ceb6079c46ade2f8f99fc31"
$runtimeSource = "https://github.com/achedon12/golem.git"

$outputPaths = @(
    (Join-Path $outputRoot "Golem.phar"),
    (Join-Path $outputRoot "GolemAgent.phar"),
    (Join-Path $outputRoot "SHA256SUMS.txt")
)
foreach ($path in $outputPaths) {
    if (Test-Path -LiteralPath $path) {
        throw "Output already exists at $path. Choose a new output directory or move the file yourself."
    }
}

New-Item -ItemType Directory -Force -Path $workRoot, $outputRoot | Out-Null
if (Test-Path -LiteralPath $runtimeRoot) {
    $existingRevision = @(& $git.Source -C $runtimeRoot rev-parse HEAD)
    if ($LASTEXITCODE -ne 0 -or $existingRevision[0] -ne $runtimeRevision) {
        throw "The existing runtime checkout at $runtimeRoot is not the pinned revision. Inspect or move it before building."
    }
    $existingStatus = @(& $git.Source -C $runtimeRoot status --porcelain)
    if ($LASTEXITCODE -ne 0 -or $existingStatus.Count -ne 0) {
        throw "The existing runtime checkout at $runtimeRoot has local changes. Inspect or move it before building."
    }
    Write-Host "Reusing clean pinned runtime checkout at $runtimeRoot."
} else {
    Invoke-BuildCommand "clone Golem source" $git.Source @("clone", "--no-checkout", $runtimeSource, $runtimeRoot)
}
Invoke-BuildCommand "select pinned Golem revision" $git.Source @("-C", $runtimeRoot, "checkout", "--detach", $runtimeRevision)
$checkedOutRevision = @(& $git.Source -C $runtimeRoot rev-parse HEAD)
if ($LASTEXITCODE -ne 0 -or $checkedOutRevision[0] -ne $runtimeRevision) {
    throw "The runtime checkout does not match the pinned revision."
}

$patch = Join-Path $projectRoot "integrations/golemagent/golem-0.7.0.patch"
Invoke-BuildCommand "check Golem compatibility patch" $git.Source @("-C", $runtimeRoot, "apply", "--ignore-whitespace", "--unidiff-zero", "--check", $patch)
Invoke-BuildCommand "apply Golem compatibility patch" $git.Source @("-C", $runtimeRoot, "apply", "--ignore-whitespace", "--unidiff-zero", $patch)
Invoke-BuildCommand "verify locked runtime source" $php.Source @((Join-Path $projectRoot "integrations/golemagent/tests/runtime-lock.php"), $runtimeRoot)
Invoke-BuildCommand "build Golem runtime PHAR" $php.Source @("-d", "phar.readonly=0", (Join-Path $runtimeRoot ".github/scripts/build-phar.php"), (Join-Path $outputRoot "Golem.phar"))
Invoke-BuildCommand "build GolemAgent plugin PHAR" $php.Source @("-d", "phar.readonly=0", (Join-Path $projectRoot "integrations/golemagent/build.php"), (Join-Path $outputRoot "GolemAgent.phar"))
Invoke-BuildCommand "verify GolemAgent plugin PHAR" $php.Source @((Join-Path $projectRoot "integrations/golemagent/tests/package.php"), (Join-Path $outputRoot "GolemAgent.phar"))

$sumLines = foreach ($path in $outputPaths[0..1]) {
    $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $([System.IO.Path]::GetFileName($path))"
}
[System.IO.File]::WriteAllLines($outputPaths[2], $sumLines, [System.Text.UTF8Encoding]::new($false))
Write-Host "Built and verified Golem.phar and GolemAgent.phar in $outputRoot."
