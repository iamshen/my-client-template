[CmdletBinding()]
param(
    [string[]]$Targets = @(),
    [switch]$DryRun,
    [switch]$Uninstall,
    [switch]$Force
)
$ErrorActionPreference = 'Stop'

$skillName = 'native-client-starter'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$skillSource = (Resolve-Path (Join-Path $repoRoot "skill\$skillName")).Path
$homeDir = [Environment]::GetFolderPath('UserProfile')

if ($Targets.Count -eq 0) {
    $candidates = @(
        (Join-Path $homeDir '.agents\skills'),
        (Join-Path $homeDir '.claude\skills'),
        (Join-Path $homeDir '.codex\skills'),
        (Join-Path $homeDir '.workbuddy\skills'),
        (Join-Path $homeDir '.dsh\skills'),
        (Join-Path $homeDir '.gemini\config\skills'),
        (Join-Path $homeDir '.cursor\skills'),
        (Join-Path $homeDir '.codebuddy\skills'),
        (Join-Path $homeDir '.qwen\skills')
    )
    $selected = New-Object System.Collections.Generic.List[string]
    foreach ($dir in $candidates) {
        if ((Test-Path -LiteralPath $dir) -or ($dir -eq (Join-Path $homeDir '.agents\skills') -and -not $Uninstall)) {
            $selected.Add($dir)
        }
    }
    $Targets = $selected.ToArray()
}

function Normalize-FullPath([string]$p) {
    return [System.IO.Path]::GetFullPath($p).TrimEnd('\', '/')
}

$normSource = Normalize-FullPath $skillSource

foreach ($root in $Targets) {
    $dest = Join-Path $root $skillName
    $exists = Test-Path -LiteralPath $dest

    if ($Uninstall) {
        if (-not $exists) {
            Write-Output "[skip]    $dest (not installed)"
            continue
        }
        $item = Get-Item -LiteralPath $dest -Force
        $isLink = ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0
        if (-not $isLink -and -not $Force) {
            Write-Output "[skip]    $dest (not a junction/symlink; pass -Force to remove)"
            continue
        }
        if ($DryRun) {
            Write-Output "[dry-run] remove $dest"
        } else {
            if ($isLink) {
                [System.IO.Directory]::Delete($dest, $false)
            } else {
                Remove-Item -LiteralPath $dest -Recurse -Force
            }
            Write-Output "[removed] $dest"
        }
        continue
    }

    if (-not (Test-Path -LiteralPath $root)) {
        if ($DryRun) {
            Write-Output "[dry-run] mkdir $root"
        } else {
            New-Item -ItemType Directory -Path $root -Force | Out-Null
        }
    }

    if ($exists) {
        $item = Get-Item -LiteralPath $dest -Force
        $isLink = ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0
        $linkTarget = ''
        if ($isLink -and $item.Target) {
            $rawTarget = if ($item.Target -is [array]) { $item.Target[0] } else { [string]$item.Target }
            try { $linkTarget = Normalize-FullPath $rawTarget } catch { $linkTarget = $rawTarget }
        }
        if ($isLink -and ($linkTarget -ieq $normSource)) {
            Write-Output "[ok]      $dest -> $skillSource (already linked)"
            continue
        }
        if (-not $Force) {
            Write-Output "[skip]    $dest (already exists with different target; pass -Force to replace)"
            continue
        }
        if (-not $DryRun) {
            if ($isLink) {
                [System.IO.Directory]::Delete($dest, $false)
            } else {
                Remove-Item -LiteralPath $dest -Recurse -Force
            }
        }
    }

    if ($DryRun) {
        Write-Output "[dry-run] link $dest -> $skillSource"
    } else {
        New-Item -ItemType Junction -Path $dest -Target $skillSource | Out-Null
        Write-Output "[linked]  $dest -> $skillSource"
    }
}
