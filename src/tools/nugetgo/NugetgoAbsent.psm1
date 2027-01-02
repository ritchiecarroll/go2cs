# NugetgoAbsent.psm1 - Gbtc
# Copyright (c) 2027 The go2cs Authors. All rights reserved.
#
# SPDX-License-Identifier: AGPL-3.0-only
# Use of this source code is governed by the GNU Affero General Public License
# version 3 only, which can be found in the LICENSE file.

# A PACKAGE THAT ONLY SOME SYSTEMS HAVE (golang.org/x/sys, 2027-01-01).
#
# Go leaves a package out where none of its files is for the target: golang.org/x/sys/windows is there on Windows alone, and
# golang.org/x/sys/unix everywhere else. A NuGet package declares one set of assemblies, and lib/ holds the reference system's. So a
# package gets a place on every system, as in the go.* release, where such a package builds to an assembly without types: on the systems
# that do not have it, its project is the same and its only C# file declares the package's class, empty. A `using` of the package then
# compiles everywhere, and naming something of it stops the build where Go stops it too.

$script:Utf8 = New-Object System.Text.UTF8Encoding($false)
$script:Marker = '// go2cs: Go has no file of this package for this system.'

# Each library project of a converted module folder, as its path from there with '/'.
function Get-NugetgoLibraryProjects([Parameter(Mandatory)][string]$ModuleFolder) {
    if (-not (Test-Path -LiteralPath $ModuleFolder -PathType Container)) { return }
    $root = (Resolve-Path -LiteralPath $ModuleFolder).Path
    foreach ($project in Get-ChildItem -LiteralPath $root -Recurse -Filter '*.csproj' -File | Sort-Object FullName) {
        if ($project.Name.EndsWith('.tests.csproj') -or $project.FullName -match '[\\/](bin|obj)[\\/]') { continue }
        if ([System.IO.File]::ReadAllText($project.FullName) -notmatch '<OutputType>Library</OutputType>') { continue }
        $project.FullName.Substring($root.Length).TrimStart('\', '/').Replace('\', '/')
    }
}

function Test-NugetgoAbsentPackage([Parameter(Mandatory)][string]$ProjectFile) {
    $info = Join-Path (Split-Path $ProjectFile) 'package_info.cs'
    (Test-Path -LiteralPath $info -PathType Leaf) -and [System.IO.File]::ReadAllText($info).StartsWith($script:Marker)
}

# The C# of a package where it is absent, from the package_info.cs of a system that has it.
function New-NugetgoAbsentPackageInfo([Parameter(Mandatory)][string]$PackageInfo) {
    $match = [regex]::Match($PackageInfo, '(?ms)^namespace\s+(?<ns>[\w.@]+)\s*;.*?^(?<attribute>\[GoPackage\("\w+"[^\]]*\)\])\s*public\s+static\s+(?:unsafe\s+)?partial\s+class\s+(?<class>@?\w+)')
    if (-not $match.Success) { throw 'the package_info.cs declares no namespace and [GoPackage] class' }
    @"
$($script:Marker)
// Its class is here, and empty, so that a using of the package compiles on every system.

// <ExportedTypeAliases>
// </ExportedTypeAliases>

namespace $($match.Groups['ns'].Value);

$($match.Groups['attribute'].Value)
public static partial class $($match.Groups['class'].Value)
{
}
"@.Replace("`r`n", "`n") + "`n"
}

# Gives every root the library packages that another root has: -Roots maps a name ('linux/amd64') to the module's folder in that
# conversion, in the order in which one is asked for the package. Returns package folder -> the names of the roots that have it from Go, for
# the packages that not all of them have. -Exclude: package folders that are not packed.
function Add-NugetgoAbsentPackages {
    param([Parameter(Mandatory)]$Roots, [string[]]$Exclude = @())
    $have = [ordered]@{}   # project path -> roots
    foreach ($name in $Roots.Keys) {
        foreach ($project in Get-NugetgoLibraryProjects $Roots[$name]) {
            if (Test-NugetgoAbsentPackage (Join-Path $Roots[$name] $project)) { continue } # of an earlier pack of the same conversion: written again below
            if (-not $have.Contains($project)) { $have[$project] = [System.Collections.Generic.List[string]]::new() }
            $have[$project].Add($name)
        }
    }
    $partial = [ordered]@{}
    foreach ($project in @($have.Keys | Sort-Object)) {
        $folder = if ($project.Contains('/')) { $project.Substring(0, $project.LastIndexOf('/')) } else { '' }
        if ($have[$project].Count -eq $Roots.Count -or $Exclude -ccontains $folder) { continue }
        $partial[$folder] = $have[$project].ToArray()
        $from = Join-Path $Roots[$have[$project][0]] $folder; $leaf = Split-Path -Leaf $project
        $info = New-NugetgoAbsentPackageInfo ([System.IO.File]::ReadAllText((Join-Path $from 'package_info.cs')))
        $digest = 'sha256-' + [System.BitConverter]::ToString([System.Security.Cryptography.SHA256]::Create().ComputeHash($script:Utf8.GetBytes($info))).Replace('-', '').ToLowerInvariant()
        # The project as it is where the package is, without what its files import: an empty class needs go.lib and the generator alone.
        $text = [System.IO.File]::ReadAllText((Join-Path $from $leaf))
        $text = [regex]::Replace($text, '(?m)^[ \t]*<(Package|Project)Reference Include="(?!go\.(lib|gen)")[^"]*"[^>]*/>\r?\n', '')
        $text = [regex]::Replace($text, '<GoInputDigest>[^<]*</GoInputDigest>', "<GoInputDigest>$digest</GoInputDigest>")
        foreach ($name in @($Roots.Keys | Where-Object { $have[$project] -cnotcontains $_ })) {
            $to = Join-Path $Roots[$name] $folder
            New-Item -ItemType Directory -Force $to | Out-Null
            foreach ($file in Get-ChildItem -LiteralPath $from -File | Where-Object { $_.Extension -notin '.cs', '.csproj', '.editorconfig' }) { [System.IO.File]::Copy($file.FullName, (Join-Path $to $file.Name), $true) }
            [System.IO.File]::WriteAllText((Join-Path $to 'package_info.cs'), $info, $script:Utf8)
            [System.IO.File]::WriteAllText((Join-Path $to $leaf), $text, $script:Utf8)
        }
    }
    $partial
}

# The line of the proof page for the packages that the system of the tests does not have; nothing when it has all of them.
function Get-NugetgoAbsentDisclosure {
    param([Parameter(Mandatory)][string]$ModulePath, [Parameter(Mandatory)]$Partial, [Parameter(Mandatory)][string]$ProofFlavor)
    $untested = @($Partial.Keys | Where-Object { $Partial[$_] -cnotcontains $ProofFlavor } | ForEach-Object { "``$ModulePath$(if ($_) { "/$_" })``" })
    if (-not $untested.Count) { return $null }
    "Not tested: $($untested -join ', '). Go has no file of $(if ($untested.Count -eq 1) { 'this package' } else { 'these packages' }) on $ProofFlavor, where the tests ran. $(if ($untested.Count -eq 1) { 'It was' } else { 'They were' }) converted and built for the systems that have $(if ($untested.Count -eq 1) { 'it' } else { 'them' }), and no test of $(if ($untested.Count -eq 1) { 'it' } else { 'them' }) ran."
}

# A folder from which the package metadata of every system is read (internal/gensourcemeta -src): the package_info.cs of each packed
# package, once where the systems agree, else in a folder for each system or target, as in the converted standard library.
function New-NugetgoDescriptionTree {
    param([Parameter(Mandatory)]$Roots, [Parameter(Mandatory)][string[]]$Projects, [Parameter(Mandatory)][string]$To)
    New-Item -ItemType Directory -Force $To | Out-Null
    foreach ($project in $Projects) {
        $folder = if ($project.Contains('/')) { $project.Substring(0, $project.LastIndexOf('/')) } else { '' }
        $at = Join-Path $To $folder; New-Item -ItemType Directory -Force $at | Out-Null
        [System.IO.File]::WriteAllText((Join-Path $at (Split-Path -Leaf $project)), "<Project />`n", $script:Utf8)
        $texts = [ordered]@{}; foreach ($name in $Roots.Keys) { $texts[$name] = [System.IO.File]::ReadAllText((Join-Path (Join-Path $Roots[$name] $folder) 'package_info.cs')) }
        # Where a system's source lines are is in the file too, and is no metadata.
        $plain = { param($text) [regex]::Replace($text, '(?m)^\[assembly: GoPositionMap\(.*\r?\n', '') }
        if (@($texts.Values | ForEach-Object { & $plain $_ } | Select-Object -Unique).Count -eq 1) { [System.IO.File]::WriteAllText((Join-Path $at 'package_info.cs'), @($texts.Values)[0], $script:Utf8); continue }
        foreach ($goos in @($Roots.Keys | ForEach-Object { ($_ -split '/')[0] } | Select-Object -Unique)) {
            $of = @($Roots.Keys | Where-Object { $_.StartsWith("$goos/") }); $agree = @($of | ForEach-Object { & $plain $texts[$_] } | Select-Object -Unique).Count -eq 1
            foreach ($name in $(if ($agree) { $of[0] } else { $of })) {
                $key = Join-Path $at $(if ($agree) { $goos } else { $name -replace '/', '-' })
                New-Item -ItemType Directory -Force $key | Out-Null
                if (Test-Path -LiteralPath (Join-Path $key 'package_info.cs')) { throw "$folder differs by system, and $key is a package of the module" }
                [System.IO.File]::WriteAllText((Join-Path $key 'package_info.cs'), $texts[$name], $script:Utf8)
            }
        }
    }
}

Export-ModuleMember -Function Get-NugetgoLibraryProjects, Test-NugetgoAbsentPackage, New-NugetgoAbsentPackageInfo, Add-NugetgoAbsentPackages, Get-NugetgoAbsentDisclosure, New-NugetgoDescriptionTree
