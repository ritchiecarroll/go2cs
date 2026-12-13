<#
.SYNOPSIS
    Adds a CP0001 suppression for every public interface adapter (a type whose name carries U+1D20, the adapter tier) that a
    go.* package's baseline published and the packed package no longer makes public, to that package's
    CompatibilitySuppressions.xml.

.DESCRIPTION
    The adapter tier (U+1D20) is internal (COORD ruling ADAPTER-TIER-INTERNAL, 2026-12-11; ImplementGenerator.AdapterTierScope),
    so every public adapter a baseline published reads to push-nuget's binary-compatibility guard as a removed type,
    CP0001. So does an adapter that stopped existing (the named-interface embed coverage, train 33). Each such type is the
    same announced break, and this script writes its entries, so that the list can be re-derived in one command at any
    tree: run it over the merged packages of a pack-only run (push-nuget.ps1 -VersionSuffix <s> -OutDir <dir>), in the
    tree that packed them.

    For each package it downloads the baseline the guard will compare with (the highest published version below
    -ReleaseVersion on its Go minor line), reads every asset of both with System.Reflection.Metadata, and lists each
    adapter type that is public in the baseline (every enclosing type public too) and is not public in the package, or
    is absent from it. Each is one entry, Left = Right = the asset, Target T:<namespace>.<enclosing types>.<name>, the
    form the guard reports.

    A package that already carries a suppression file keeps every entry it has: an adapter entry it already holds is
    not written twice (one entry per type), and the new entries are added after the existing ones, under a comment
    naming this break. A new file gets the comment as its header. Both keep the encoding and line ending the stdlib's
    suppression files use (UTF-8 with a byte-order mark, CRLF).

    The guard is the judge of the result, not this script: pack again and read "Binary compatibility: CLEAN". An entry
    the guard does not need reads red there as unnecessary, and a break with no entry reads red by name.

    At the end it prints the per-package counts of adapter CP0001 entries on lib/ assets, which are the caps
    Test-GoApiCompat.ps1 bounds the break with.

.PARAMETER PackageDir
    The directory of merged .nupkg files (its _flavors subdirectory is not read).

.PARAMETER ReleaseVersion
    The release the packages stand for, such as 1.26.12.1.

.PARAMETER ReportOnly
    Reads and reports, and writes no file.
#>
#Requires -Version 7.0
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$PackageDir,
    [Parameter(Mandatory)][string]$ReleaseVersion,
    [string]$FlatContainer = 'https://api.nuget.org/v3-flatcontainer/',
    [string]$CoreDir,
    [switch]$ReportOnly
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2
Import-Module (Join-Path $PSScriptRoot 'GoApiCompat.psm1') -Force
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem
Add-Type -AssemblyName System.Net.Http
Add-Type -AssemblyName System.Reflection.Metadata

$adapterInfix = [string][char]0x1D20

$comment = @(
    'The interface adapter tier is internal (H ADAPTER-TIER-INTERNAL, train 34; COORD ruling 2026-12-11): an adapter'
    'between a type and an interface, or between two interfaces, is converter plumbing that only the package declaring'
    'it names, so the generator no longer makes it public. Each entry is one adapter that the baseline published as'
    'public and this release does not (CP0001), written by New-GoApiCompatAdapterSuppressions.ps1. Announced in the'
    '1.26.12.1 release notes, Upgrading. Delete these entries once 1.26.12.1 is published: the release after it'
    'compares with 1.26.12.1.'
)

if (-not $CoreDir) { $CoreDir = Join-Path $PSScriptRoot '../../core' }
$core = [System.IO.Path]::GetFullPath($CoreDir).TrimEnd('\', '/')

# Each project directory under src/core by the package id push-nuget.ps1 gives it (as New-GoApiCompatMoveSuppressions.ps1).
$directoryOf = @{}
foreach ($project in @(Get-ChildItem -LiteralPath $core -Recurse -File -Filter '*.csproj')) {
    $rel = $project.Directory.FullName.Substring($core.Length).TrimStart('\', '/') -replace '[\\/]', '.'
    if ($rel -match '(^|\.)(bin|obj)(\.|$)') { continue }
    $id = if ($rel -ceq 'golib') { 'go.lib' } else { "go.$rel" }
    if (-not $directoryOf.ContainsKey($id)) { $directoryOf[$id] = $project.Directory.FullName }
}

function Get-Identity([string]$Package) {
    $zip = [System.IO.Compression.ZipFile]::OpenRead($Package)
    try {
        $entry = @($zip.Entries | Where-Object { $_.FullName -notmatch '[\\/]' -and $_.FullName.EndsWith('.nuspec') })[0]
        $reader = New-Object System.IO.StreamReader($entry.Open())
        try { $xml = [xml]$reader.ReadToEnd() } finally { $reader.Dispose() }
        [pscustomobject]@{ Id = "$($xml.package.metadata.id)"; Version = "$($xml.package.metadata.version)" }
    }
    finally { $zip.Dispose() }
}

function Read-AssetBytes([string]$Package, [string]$Asset) {
    $zip = [System.IO.Compression.ZipFile]::OpenRead($Package)
    try {
        $entry = @($zip.Entries | Where-Object { ($_.FullName -replace '\\', '/') -ceq $Asset })[0]
        if (-not $entry) { return $null }
        $stream = $entry.Open(); $memory = New-Object System.IO.MemoryStream
        try { $stream.CopyTo($memory) } finally { $stream.Dispose() }
        $memory.ToArray()
    }
    finally { $zip.Dispose() }
}

# Every type name in an assembly that carries the adapter infix, as its documentation id (T:ns.Outer.Name), mapped to
# whether it is public from outside the assembly (it and every enclosing type public).
function Get-AdapterTypes([byte[]]$Bytes) {
    $result = @{}
    if (-not $Bytes) { return $result }
    $pe = New-Object System.Reflection.PortableExecutable.PEReader -ArgumentList (, [System.Collections.Immutable.ImmutableArray]::Create([byte[]]$Bytes))
    try {
        if (-not $pe.HasMetadata) { return $result }
        $md = [System.Reflection.Metadata.PEReaderExtensions]::GetMetadataReader($pe)
        foreach ($handle in $md.TypeDefinitions) {
            $type = $md.GetTypeDefinition($handle)
            $name = $md.GetString($type.Name)
            if (-not $name.Contains($adapterInfix)) { continue }
            $public = $true; $parts = @($name); $current = $type
            while ($true) {
                $visibility = ([int]$current.Attributes) -band 7
                if ($visibility -ne 1 -and $visibility -ne 2) { $public = $false }   # Public, NestedPublic
                $outer = $current.GetDeclaringType()
                if ($outer.IsNil) { break }
                $current = $md.GetTypeDefinition($outer)
                $parts = @($md.GetString($current.Name)) + $parts
            }
            $namespace = $md.GetString($current.Namespace)
            $docId = 'T:' + $(if ($namespace) { "$namespace." } else { '' }) + ($parts -join '.')
            $result[$docId] = $public
        }
    }
    finally { $pe.Dispose() }
    $result
}

function Format-Entry([string]$Target, [string]$Asset) {
    @(
        '  <Suppression>'
        '    <DiagnosticId>CP0001</DiagnosticId>'
        "    <Target>$([System.Security.SecurityElement]::Escape($Target))</Target>"
        "    <Left>$Asset</Left>"
        "    <Right>$Asset</Right>"
        '  </Suppression>'
    )
}

$work = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-apicompat-adapters-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $work | Out-Null
$client = New-Object System.Net.Http.HttpClient
$client.Timeout = [TimeSpan]::FromMinutes(5)
$flat = $FlatContainer.TrimEnd('/') + '/'
$utf8Bom = New-Object System.Text.UTF8Encoding $true

$read = 0; $noBaseline = 0; $files = 0; $entryCount = 0; $already = 0
$caps = [ordered]@{}
$problems = New-Object System.Collections.Generic.List[string]

try {
    foreach ($package in @(Get-ChildItem -LiteralPath $PackageDir -File -Filter '*.nupkg' | Sort-Object Name)) {
        $identity = Get-Identity $package.FullName
        $published = @(Get-GoApiCompatPublishedVersions $client $flat $identity.Id)
        $baselineVersion = Get-GoApiCompatBaselineVersion -Published $published -Current $ReleaseVersion -Line Minor
        if (-not $baselineVersion) { $noBaseline++; continue }

        $baseline = Save-GoApiCompatBaseline $client $flat $identity.Id $baselineVersion (Join-Path $work '_baselines')
        $read++
        $found = New-Object System.Collections.Generic.List[object]
        foreach ($asset in @(Get-GoApiCompatAssets $baseline)) {
            $was = Get-AdapterTypes (Read-AssetBytes $baseline $asset)
            if ($was.Count -eq 0) { continue }
            $currentBytes = Read-AssetBytes $package.FullName $asset
            if (-not $currentBytes) { continue }   # a missing asset is the guard's own failure, not this break
            $now = Get-AdapterTypes $currentBytes
            foreach ($target in @($was.Keys | Where-Object { $was[$_] } | Sort-Object -CaseSensitive -Culture '')) {
                if ($now.ContainsKey($target) -and $now[$target]) { continue }
                $found.Add([pscustomobject]@{ Asset = $asset; Target = $target })
            }
        }
        Remove-Item -LiteralPath $baseline -Force
        if ($found.Count -eq 0) { continue }

        if (-not $directoryOf.ContainsKey($identity.Id)) { $problems.Add("$($identity.Id): no project directory under $core has this package id; its $($found.Count) entries were not written"); continue }
        $path = Join-Path $directoryOf[$identity.Id] 'CompatibilitySuppressions.xml'

        # One entry per type and asset: an entry the file already holds (the embed coverage's, say) is not written again.
        $held = @{}
        if (Test-Path -LiteralPath $path) {
            foreach ($entry in @(Read-GoApiCompatSuppressions $path)) { $held["$($entry.DiagnosticId)|$($entry.Target)|$($entry.Asset)"] = $true }
        }
        $new = @($found | Where-Object { -not $held.ContainsKey("CP0001|$($_.Target)|$($_.Asset)") })
        $already += $found.Count - $new.Count

        $lib = @($found | Where-Object { $_.Asset -like 'lib/*' }).Count
        if ($lib) { $caps[$identity.Id] = $lib }

        if ($new.Count -eq 0) { continue }
        $entryCount += $new.Count; $files++
        Write-Host ("  {0,-48} {1,5} new, {2} held" -f $identity.Id, $new.Count, ($found.Count - $new.Count))
        if ($ReportOnly) { continue }

        $lines = New-Object System.Collections.Generic.List[string]
        $encoding = $utf8Bom
        if (Test-Path -LiteralPath $path) {
            # A file the tree already holds keeps its own preamble: a BOM added or dropped is a line of churn in its diff.
            $head = [System.IO.File]::ReadAllBytes($path)
            if (-not ($head.Length -ge 3 -and $head[0] -eq 0xEF -and $head[1] -eq 0xBB -and $head[2] -eq 0xBF)) { $encoding = New-Object System.Text.UTF8Encoding $false }
            $text = [System.IO.File]::ReadAllText($path)
            $close = $text.LastIndexOf('</Suppressions>')
            if ($close -lt 0) { $problems.Add("${path}: no </Suppressions> to add the entries before"); continue }
            foreach ($line in ($text.Substring(0, $close) -split "`r?`n")) { $lines.Add($line) }
            if ($lines.Count -and $lines[$lines.Count - 1] -eq '') { $lines.RemoveAt($lines.Count - 1) }
            $lines.Add('  <!--')
            foreach ($line in $comment) { $lines.Add("    $line") }
            $lines.Add('  -->')
        }
        else {
            $lines.Add('<?xml version="1.0" encoding="utf-8"?>')
            $lines.Add('<!--')
            foreach ($line in $comment) { $lines.Add("  $line") }
            $lines.Add('-->')
            $lines.Add('<Suppressions>')
        }
        foreach ($entry in $new) { foreach ($line in (Format-Entry $entry.Target $entry.Asset)) { $lines.Add($line) } }
        $lines.Add('</Suppressions>')
        [System.IO.File]::WriteAllText($path, (($lines -join "`r`n") + "`r`n"), $encoding)
    }
}
finally {
    $client.Dispose()
    Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Host ("Adapters: {0} package(s) read against a baseline below {1}, {2} with none; {3} file(s){4}, {5} new entr(ies), {6} already held" -f `
    $read, $ReleaseVersion, $noBaseline, $files, $(if ($ReportOnly) { ' would be written' } else { ' written' }), $entryCount, $already)
$total = 0; foreach ($cap in $caps.Values) { $total += $cap }
Write-Host "Caps (adapter CP0001 entries on lib/ assets, per package): $total in $($caps.Count) file(s)"
foreach ($id in $caps.Keys) { Write-Host ("        '{0}' = {1}" -f $id, $caps[$id]) }
foreach ($line in $problems) { Write-Host "PROBLEM: $line" -ForegroundColor Red }
if ($problems.Count) { exit 1 }
exit 0
