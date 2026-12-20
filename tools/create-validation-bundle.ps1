[CmdletBinding()]
param(
    [Parameter(Mandatory)]
    [string]$ReleaseTag,
    [Parameter(Mandatory)]
    [string]$ReportsDirectory,
    [Parameter(Mandatory)]
    [string]$Output
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

if ($ReleaseTag -notmatch '^v\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$') {
    throw "ReleaseTag must be a version tag such as v0.9.1."
}

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$reportsPath = if ([System.IO.Path]::IsPathRooted($ReportsDirectory)) {
    [System.IO.Path]::GetFullPath($ReportsDirectory)
} else {
    [System.IO.Path]::GetFullPath((Join-Path $projectRoot $ReportsDirectory))
}
if (-not (Test-Path -LiteralPath $reportsPath -PathType Container)) {
    throw "Validation report directory does not exist at $reportsPath."
}

$reportFiles = @(Get-ChildItem -LiteralPath $reportsPath -File -Filter "*.json" |
    Where-Object { $_.Name -ne "validation.json" } |
    Sort-Object Name)
if ($reportFiles.Count -eq 0) {
    throw "No per-server validation reports were found in $reportsPath."
}

$entries = [System.Collections.Generic.List[string]]::new()
foreach ($file in $reportFiles) {
    $rawReport = Get-Content -Raw -LiteralPath $file.FullName
    try {
        $report = $rawReport | ConvertFrom-Json
    } catch {
        throw "Validation report $($file.Name) is not valid JSON. $($_.Exception.Message)"
    }
    if ([string]$report.schema -ne "bedrockdebugproxy.validation.v1") {
        throw "Validation report $($file.Name) does not use bedrockdebugproxy.validation.v1."
    }
    if ([string]::IsNullOrWhiteSpace([string]$report.target_server)) {
        throw "Validation report $($file.Name) has no target_server value."
    }
    if ([string]$report.tested_revision -notmatch '^[0-9a-f]{40}$') {
        throw "Validation report $($file.Name) has no exact tested_revision."
    }

    $fileNameJson = ConvertTo-Json -InputObject $file.Name -Compress
    $indentedReport = [regex]::Replace($rawReport.Trim(), '(?m)^', '        ')
    $entry = "    {`n      `"file`": $fileNameJson,`n      `"report`":`n$indentedReport`n    }"
    [void]$entries.Add($entry)
}

$reportsJson = [string]::Join(",`n", $entries)
$releaseTagJson = ConvertTo-Json -InputObject $ReleaseTag -Compress
$bundle = @"
{
  "schema": "bedrockdebugproxy.validation-bundle.v1",
  "release_tag": $releaseTagJson,
  "report_count": $($entries.Count),
  "reports": [
$reportsJson
  ]
}
"@

try {
    [void][System.Text.Json.JsonDocument]::Parse($bundle)
} catch {
    throw "The generated validation bundle is not valid JSON. $($_.Exception.Message)"
}

$bundleObject = $bundle | ConvertFrom-Json
if ([string]$bundleObject.schema -ne "bedrockdebugproxy.validation-bundle.v1" -or
    [string]$bundleObject.release_tag -ne $ReleaseTag -or
    [int]$bundleObject.report_count -ne $entries.Count -or
    @($bundleObject.reports).Count -ne $entries.Count) {
    throw "The generated validation bundle failed its structure check."
}

$outputPath = if ([System.IO.Path]::IsPathRooted($Output)) {
    [System.IO.Path]::GetFullPath($Output)
} else {
    [System.IO.Path]::GetFullPath((Join-Path $projectRoot $Output))
}
if (Test-Path -LiteralPath $outputPath) {
    throw "Refusing to replace existing validation bundle $outputPath."
}
[System.IO.Directory]::CreateDirectory((Split-Path -Parent $outputPath)) | Out-Null
[System.IO.File]::WriteAllText($outputPath, $bundle + "`n", [System.Text.UTF8Encoding]::new($false))

Write-Host "Wrote $($entries.Count) sanitized validation reports for $ReleaseTag to $outputPath."
