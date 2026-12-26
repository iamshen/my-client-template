[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Dest,
    [Parameter(Mandatory)][string]$Name,
    [string]$Slug = '',
    [string]$Module = '',
    [string]$Bundle = '',
    [string]$Prefix = '',
    [string]$Template = '',
    [switch]$DryRun,
    [switch]$Verify,
    [switch]$GitInit
)
$ErrorActionPreference = 'Stop'
$scriptPath = Join-Path $PSScriptRoot 'create_app.go'
if (-not $Template) {
    $skillDir = Split-Path -Parent $PSScriptRoot
    $skillItem = Get-Item -LiteralPath $skillDir -Force
    if ($skillItem.Target) {
        $rawTarget = if ($skillItem.Target -is [array]) { $skillItem.Target[0] } else { [string]$skillItem.Target }
        $Template = (Resolve-Path (Join-Path $rawTarget '..\..')).Path
    }
}
$oldCgo = $env:CGO_ENABLED
$oldProxy = $env:GOPROXY
try {
    $env:CGO_ENABLED = '0'
    $env:GOPROXY = 'off'
    $argsList = @('run', $scriptPath, '--dest', $Dest, '--name', $Name)
    if ($Slug) { $argsList += @('--slug', $Slug) }
    if ($Module) { $argsList += @('--module', $Module) }
    if ($Bundle) { $argsList += @('--bundle', $Bundle) }
    if ($Prefix) { $argsList += @('--prefix', $Prefix) }
    if ($Template) { $argsList += @('--template', $Template) }
    if ($DryRun) { $argsList += '--dry-run' }
    if ($Verify) { $argsList += '--verify' }
    if ($GitInit) { $argsList += '--git-init' }
    & go @argsList
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    $env:CGO_ENABLED = $oldCgo
    $env:GOPROXY = $oldProxy
}
