<#
.SYNOPSIS
    The module license file a nugetgo package packs (docs/PLAN-nugetgo.md B6): the upstream file, verbatim, under
    its own name. Nothing is ever inferred from its contents.

.DESCRIPTION
    The accepted names, and their order of preference, are the converter's own: moduleLicenseNames in
    src/go2cs/licensing.go, which a -recurse conversion uses to copy a dependency module's license. This module
    keeps a copy because PowerShell cannot read the Go list; Test-NugetgoIdentity.ps1 pins the two against each
    other, so the copy cannot drift.
#>
#Requires -Version 5.1

$script:NugetgoLicenseNames = @(
    'LICENSE', 'LICENSE.md', 'LICENSE.txt',
    'LICENCE', 'LICENCE.md', 'LICENCE.txt',
    'COPYING', 'COPYING.md', 'COPYING.txt'
)

function Get-NugetgoLicenseNames { $script:NugetgoLicenseNames }

# Returns @{ Name; Path; Reason }: the module root's license file in preference order, matched case-insensitively and
# spelled as the directory spells it (Name and Path set, Reason $null), or Name/Path $null with a Reason naming the
# directory and the names looked for.
function Find-NugetgoModuleLicense {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$ModuleDir)

    if (-not (Test-Path -LiteralPath $ModuleDir -PathType Container)) {
        return [pscustomobject]@{ Name = $null; Path = $null; Reason = "no module directory at $ModuleDir" }
    }

    $files = @(Get-ChildItem -LiteralPath $ModuleDir -File)

    foreach ($want in $script:NugetgoLicenseNames) {
        foreach ($file in $files) {
            if ([string]::Equals($file.Name, $want, [StringComparison]::OrdinalIgnoreCase)) {
                return [pscustomobject]@{ Name = $file.Name; Path = $file.FullName; Reason = $null }
            }
        }
    }

    [pscustomobject]@{ Name = $null; Path = $null; Reason = "no license file in $ModuleDir (looked for $($script:NugetgoLicenseNames -join ', '))" }
}

# A module's NOTICE files, which Apache-2.0 section 4(d) asks a redistribution to carry (COORD ruling 2026-12-26). They
# are carried under every license: an upstream that ships one means it to be read. A Go file such as notice.go is none.
$script:NugetgoNoticeNames = @('NOTICE', 'NOTICE.md', 'NOTICE.txt')

# The paths of the module root's NOTICE files, matched case-insensitively, in the order above. None is an empty list.
function Find-NugetgoModuleNotices {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$ModuleDir)

    $files = @(Get-ChildItem -LiteralPath $ModuleDir -File)
    foreach ($want in $script:NugetgoNoticeNames) {
        foreach ($file in $files) { if ([string]::Equals($file.Name, $want, [StringComparison]::OrdinalIgnoreCase)) { $file.FullName } }
    }
}

# What keeps -Folder from carrying each of -Files under its own name, byte for byte: one line a file, empty when it does.
function Find-NugetgoUncarriedFiles {
    [CmdletBinding()]
    param([Parameter(Mandatory)][AllowEmptyCollection()][string[]]$Files, [Parameter(Mandatory)][string]$Folder)

    foreach ($file in $Files) {
        $name = Split-Path -Leaf $file
        $carried = @(Get-ChildItem -LiteralPath $Folder -File | Where-Object { $_.Name -ceq $name })
        if (-not $carried.Count) { "$name is missing" }
        elseif ((Get-FileHash -LiteralPath $file).Hash -ne (Get-FileHash -LiteralPath $carried[0].FullName).Hash) { "$name is not the upstream file" }
    }
}

# The license file a package names and the NOTICE files at its root, written to -Folder, as their paths: what the module's
# conversion repository carries too.
function Expand-NugetgoLegalFiles {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$Nupkg, [Parameter(Mandatory)][string]$Folder)

    Add-Type -AssemblyName System.IO.Compression.FileSystem
    New-Item -ItemType Directory -Force $Folder | Out-Null
    $zip = [System.IO.Compression.ZipFile]::OpenRead($Nupkg)
    try {
        $reader = New-Object System.IO.StreamReader(($zip.Entries | Where-Object { $_.FullName -like '*.nuspec' } | Select-Object -First 1).Open())
        try { [xml]$nuspec = $reader.ReadToEnd() } finally { $reader.Dispose() }
        $names = @([string]$nuspec.package.metadata.license.'#text') + $script:NugetgoNoticeNames
        foreach ($entry in @($zip.Entries | Where-Object { $names -contains $_.FullName })) {
            $out = Join-Path $Folder $entry.FullName
            [System.IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $out, $true)
            $out
        }
    }
    finally { $zip.Dispose() }
}

# The upstream license file's Copyright lines, trimmed, in file order: the lines the nupkg's Copyright field carries
# (B6) and that head each packed assembly's copyright attribute. A line counts only when it STARTS with "Copyright"
# (case-sensitive), so a license's "copyright notice, this list of conditions" clause is not one.
function Get-NugetgoCopyrightLines {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$LicenseFile)

    @(Get-Content -LiteralPath $LicenseFile | Where-Object { $_ -cmatch '^\s*Copyright\b' } | ForEach-Object { $_.Trim() })
}

# The distinct Copyright lines of the module's own source headers: the leading // comment block of each non-test .go
# file under -ModuleDir (testdata excluded), each with the number of files that carry it.
function Get-NugetgoSourceCopyrightLines {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$ModuleDir)

    $counts = [ordered]@{}
    $files = Get-ChildItem -LiteralPath $ModuleDir -Recurse -File -Filter '*.go' |
        Where-Object { $_.Name -notlike '*_test.go' -and $_.FullName -notmatch '[\\/]testdata[\\/]' } | Sort-Object FullName
    foreach ($file in $files) {
        foreach ($line in [System.IO.File]::ReadAllLines($file.FullName)) {
            if ($line -notmatch '^\s*//') { break }
            if ($line -cmatch '^\s*//\s*(?<text>Copyright\b.*\S)\s*$') {
                $text = $Matches['text']
                $counts[$text] = 1 + $(if ($counts.Contains($text)) { $counts[$text] } else { 0 })
            }
        }
    }
    foreach ($text in $counts.Keys) { [pscustomobject]@{ Line = $text; Files = $counts[$text] } }
}

# The Copyright lines the package and its assemblies carry (COORD ruling 2026-10-26): the license file's own, or, when
# it carries none (cobra's Apache LICENSE.txt), the one line the caller states with -Stated. A stated line is used ONLY
# then, and only when it is one of the module's own source-header lines, which Evidence names. Returns @{ Lines; Source
# ('license' or 'stated'); Evidence; Reason }, Reason set when refused.
function Resolve-NugetgoCopyright {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$LicenseFile, [string]$Stated, [Parameter(Mandatory)][string]$ModuleDir)

    $lines = @(Get-NugetgoCopyrightLines -LicenseFile $LicenseFile)
    if ($lines.Count -and $Stated) {
        return [pscustomobject]@{ Lines = @(); Source = $null; Evidence = $null
            Reason = "the upstream license file carries $($lines.Count) Copyright line(s), so -Copyright applies only to a license that carries none: $LicenseFile" }
    }
    if ($lines.Count) { return [pscustomobject]@{ Lines = $lines; Source = 'license'; Evidence = $null; Reason = $null } }
    $headers = @(Get-NugetgoSourceCopyrightLines -ModuleDir $ModuleDir)
    $seen = if ($headers.Count) { ($headers | ForEach-Object { "'$($_.Line)' ($($_.Files) file(s))" }) -join ', ' } else { 'none' }
    if (-not $Stated) {
        return [pscustomobject]@{ Lines = @(); Source = $null; Evidence = $null
            Reason = "the upstream license file carries no Copyright line: $LicenseFile. State the holder with -Copyright; the module's source headers read: $seen" }
    }
    $match = @($headers | Where-Object { $_.Line -ceq $Stated.Trim() })
    if (-not $match.Count) {
        return [pscustomobject]@{ Lines = @(); Source = $null; Evidence = $null
            Reason = "-Copyright '$Stated' is not a Copyright line of the module's own source headers: $seen" }
    }
    [pscustomobject]@{ Lines = @($match[0].Line); Source = 'stated'; Reason = $null
        Evidence = "'$($match[0].Line)', the header of $($match[0].Files) source file(s)" }
}

# The last line of every packed third-party assembly's copyright: the go2cs-written scaffolding the conversion adds.
$script:NugetgoScaffoldingCopyright = 'go2cs scaffolding: Copyright (c) 2018-2026 The go2cs Authors'
$script:Go2csHolder = 'The go2cs Authors'

# Returns @{ Copyright; Skip; Reason }: the copyright attribute a packed library assembly carries (owner ruling
# 2026-10-04: the UPSTREAM holder) -- the upstream Copyright line(s), then the go2cs scaffolding line, joined by "; ".
# Skip is set when every upstream line already names The go2cs Authors (hashset): the csproj template's own value
# names that holder, so the assembly keeps it. A license file with no Copyright line is refused (Copyright $null,
# Skip $false, Reason set).
function Get-NugetgoAssemblyCopyright {
    [CmdletBinding()]
    # -Lines: the resolved lines (Resolve-NugetgoCopyright), in place of the license file's own.
    param([Parameter(Mandatory)][string]$LicenseFile, [string[]]$Lines)

    $lines = if ($PSBoundParameters.ContainsKey('Lines')) { @($Lines) } else { @(Get-NugetgoCopyrightLines -LicenseFile $LicenseFile) }
    if ($lines.Count -eq 0) {
        return [pscustomobject]@{ Copyright = $null; Skip = $false; Reason = "the upstream license file carries no Copyright line: $LicenseFile" }
    }
    if (@($lines | Where-Object { -not $_.Contains($script:Go2csHolder) }).Count -eq 0) {
        return [pscustomobject]@{ Copyright = $null; Skip = $true; Reason = "every upstream Copyright line names $($script:Go2csHolder), whom the csproj template's own value already names" }
    }
    [pscustomobject]@{ Copyright = (@($lines) + $script:NugetgoScaffoldingCopyright) -join '; '; Skip = $false; Reason = $null }
}

# A value as an MSBuild property literal inside XML: MSBuild's special characters as %XX (so a ';' is never a list
# separator and a '$' or '@' never an expansion), then XML-escaped.
function ConvertTo-NugetgoMSBuildLiteral([string]$Value) {
    $msbuild = [regex]::Replace($Value, '[%$@'';?*]', { param($m) '%{0:X2}' -f [int][char]$m.Value })
    [System.Security.SecurityElement]::Escape($msbuild)
}

# The marker that identifies a Directory.Build.targets this pack wrote, so a later pack refreshes its own file and
# never overwrites a foreign one.
$script:NugetgoTargetsMarker = '<!-- Generated by nugetgo-pack.ps1. -->'
function Get-NugetgoTargetsMarker { $script:NugetgoTargetsMarker }

# The Directory.Build.targets that sits in the converted module's own directory (<root>/src/<module path>/) and makes
# its packed library assemblies carry the upstream holder. It lives in the converted tree, so the conversion
# repository pushed from that tree rebuilds the same attribute. MSBuild imports only the NEAREST
# Directory.Build.targets, so this one imports the output root's (go2cs -recurse writes it) before its own properties.
function New-NugetgoAssemblyMetadataTargets {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)][string]$ModulePath,
        [Parameter(Mandatory)][string]$Copyright,
        [Parameter(Mandatory)][string]$Company,
        [Parameter(Mandatory)][string]$Authors
    )

    @(
        '<Project>',
        '',
        "  $script:NugetgoTargetsMarker",
        '',
        "  <!-- The packed library assemblies of $ModulePath name their UPSTREAM copyright holder: the upstream license",
        '       file''s Copyright line(s), then the go2cs scaffolding line. This file is imported after each project body,',
        '       so it overrides the csproj template''s values; a Go main package and a converted test project are not',
        '       packed and keep the template''s. MSBuild imports only the nearest Directory.Build.targets, so the output',
        '       root''s (written by go2cs -recurse) is imported first. -->',
        '  <PropertyGroup>',
        '    <NugetgoParentBuildTargets>$([MSBuild]::GetPathOfFileAbove(''Directory.Build.targets'', ''$(MSBuildThisFileDirectory)../''))</NugetgoParentBuildTargets>',
        '  </PropertyGroup>',
        '  <Import Project="$(NugetgoParentBuildTargets)" Condition="''$(NugetgoParentBuildTargets)'' != ''''" />',
        '',
        "  <PropertyGroup Condition=`"'`$(OutputType)' == 'Library' and !`$(MSBuildProjectName.EndsWith('.tests'))`">",
        "    <Copyright>$(ConvertTo-NugetgoMSBuildLiteral $Copyright)</Copyright>",
        "    <Company>$(ConvertTo-NugetgoMSBuildLiteral $Company)</Company>",
        "    <Authors>$(ConvertTo-NugetgoMSBuildLiteral $Authors)</Authors>",
        '  </PropertyGroup>',
        '',
        '</Project>',
        ''
    ) -join "`r`n"
}

# The licenses whose terms ask each modified file to carry a prominent notice that it was changed (Apache-2.0 section
# 4(b)). For a module under one, the pack converts with go2cs -provenance, whose notice says so in every converted file
# (DESIGN-provenance-header.md). Another license with a like clause joins this list when a module under it is packed.
$script:NugetgoProvenanceLicenses = @('Apache-2.0')

# The notice's second line as sourceProvenance (src/go2cs/licensing.go) writes it, up to the go2cs release;
# Test-NugetgoIdentity.ps1 pins the two against each other.
$script:NugetgoProvenanceNotice = 'Modified from the original by conversion to C# with go2cs'

function Get-NugetgoProvenanceNotice { $script:NugetgoProvenanceNotice }

# Whether the stated SPDX expression names one of those licenses as a LICENSE identifier: alone or joined with AND, OR
# or WITH, a trailing + (or-later) allowed, matched case-insensitively as SPDX matches identifiers. The identifier after
# WITH names an exception, never a license. Nothing is inferred from a license file.
function Test-NugetgoProvenanceLicense([string]$Expression) {
    $tokens = @($Expression.Trim() -split '\s+' | Where-Object { $_ })
    for ($i = 0; $i -lt $tokens.Count; $i++) {
        if ($tokens[$i] -cin @('AND', 'OR', 'WITH')) { continue }
        if ($i -gt 0 -and $tokens[$i - 1] -ceq 'WITH') { continue }
        $id = $tokens[$i].TrimEnd('+')
        foreach ($license in $script:NugetgoProvenanceLicenses) {
            if ([string]::Equals($id, $license, [StringComparison]::OrdinalIgnoreCase)) { return $true }
        }
    }
    $false
}

# The converted files of the packed projects that carry no -provenance notice, by full path. A packed project's
# converted files are the .cs files beside it, each the conversion of one Go file; package_info.cs is the converter's
# package metadata, not a conversion, and build output under obj/ and bin/ is not beside it. Nor is package_init.cs one, the
# order a package initializes in (go2cs 1.26.12.1): it is known by the converter's own first line, since a Go file may have its name.
function Find-NugetgoFilesWithoutProvenance {
    [CmdletBinding()]
    param([Parameter(Mandatory)][System.IO.FileInfo[]]$ProjectFiles)

    $marker = "// $script:NugetgoProvenanceNotice "
    foreach ($project in $ProjectFiles) {
        $files = Get-ChildItem -LiteralPath $project.DirectoryName -File -Filter '*.cs' |
            Where-Object { $_.Extension -ceq '.cs' -and $_.Name -cne 'package_info.cs' } | Sort-Object FullName
        foreach ($file in $files) {
            $text = [System.IO.File]::ReadAllText($file.FullName)
            if ($file.Name -ceq 'package_init.cs' -and $text.StartsWith('// Code generated by go2cs. DO NOT EDIT.', [StringComparison]::Ordinal)) { continue }
            if (-not $text.Contains($marker)) { $file.FullName }
        }
    }
}

Export-ModuleMember -Function Get-NugetgoLicenseNames, Find-NugetgoModuleLicense, Find-NugetgoModuleNotices, Find-NugetgoUncarriedFiles, Expand-NugetgoLegalFiles, Get-NugetgoCopyrightLines, Get-NugetgoSourceCopyrightLines,
    Resolve-NugetgoCopyright, Get-NugetgoAssemblyCopyright,
    ConvertTo-NugetgoMSBuildLiteral, Get-NugetgoTargetsMarker, New-NugetgoAssemblyMetadataTargets,
    Get-NugetgoProvenanceNotice, Test-NugetgoProvenanceLicense, Find-NugetgoFilesWithoutProvenance
