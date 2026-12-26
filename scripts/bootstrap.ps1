[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Name,
    [Parameter(Mandatory)][string]$Slug,
    [Parameter(Mandatory)][string]$Module,
    [Parameter(Mandatory)][string]$Bundle,
    [Parameter(Mandatory)][string]$Prefix,
    [switch]$DryRun
)
$ErrorActionPreference = 'Stop'
$oldCgo = $env:CGO_ENABLED
$oldProxy = $env:GOPROXY
Push-Location (Join-Path $PSScriptRoot '..')
try {
    $env:CGO_ENABLED = '0'
    $env:GOPROXY = 'off'
    $options = @('--name', $Name, '--slug', $Slug, '--module', $Module, '--bundle', $Bundle, '--prefix', $Prefix)
    if ($DryRun) { $options += '--dry-run' }
    go run ./scripts/bootstrap.go @options
    if ($LASTEXITCODE -ne 0) { throw 'Bootstrap failed' }
} finally {
    $env:CGO_ENABLED = $oldCgo
    $env:GOPROXY = $oldProxy
    Pop-Location
}
