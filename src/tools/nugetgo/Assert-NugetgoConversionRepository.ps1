<#
.SYNOPSIS
    Refuses a conversion repository's folder that lacks a license or NOTICE file its package carries, or carries another
    one, or whose README.md is not in the form of the pages. Run on the folder before the conversion commit is pushed (docs/NugetgoPublish.md, section 4, step 5).

.DESCRIPTION
    The package is the reference: nugetgo-pack.ps1 has read it back against the module's own files. Each of them lies at the
    repository's root, byte for byte (Apache-2.0 section 4(d) for a NOTICE; COORD ruling 2026-12-26). README.md has every badge and
    section of the form, in order, and names the package (owner, 2026-12-27; NugetgoPages.psm1). Exit code = findings.

.PARAMETER Package
    The packed <ID>.<PV>.nupkg.
.PARAMETER Folder
    The conversion repository's root folder.
#>
#Requires -Version 5.1
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Package, [Parameter(Mandatory)][string]$Folder)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoLicense.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoPages.psm1') -Force

$legal = Join-Path ([System.IO.Path]::GetTempPath()) ('nugetgo-legal-' + [guid]::NewGuid().ToString('N'))
try {
    $files = @(Expand-NugetgoLegalFiles -Nupkg (Resolve-Path -LiteralPath $Package).Path -Folder $legal)
    $findings = @(Find-NugetgoUncarriedFiles -Files $files -Folder (Resolve-Path -LiteralPath $Folder).Path)
    if (-not $files.Count) { $findings += "$(Split-Path -Leaf $Package) carries no license file" }
    $page = Join-Path (Resolve-Path -LiteralPath $Folder).Path 'README.md'
    if (-not (Test-Path -LiteralPath $page -PathType Leaf)) { $findings += 'no README.md' }
    else {
        $id = (Split-Path -Leaf $Package) -replace '\.\d+(\.\d+)+(-[\w.]+)?\.nupkg$', ''
        $findings += @(Test-NugetgoPageForm -Text ([System.IO.File]::ReadAllText($page)) -Kind repository -Id $id | ForEach-Object { "README.md: $_" })
    }
    foreach ($finding in $findings) { Write-Host "REFUSED: ${Folder}: $finding" }
    if (-not $findings.Count) { Write-Host "OK  $Folder carries $((@($files | ForEach-Object { Split-Path -Leaf $_ })) -join ', ') as the package does" }
}
finally { Remove-Item -Recurse -Force -LiteralPath $legal -ErrorAction SilentlyContinue }
exit $findings.Count
