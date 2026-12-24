<#
.SYNOPSIS
    Table-driven arms for GoApiCompat.psm1, the binary-compatibility guard push-nuget.ps1 and nugetgo-pack.ps1 run: a
    member removed from the public surface must read red and be named, the same surface restored must read green, and
    a comparison the guard did not actually make must never read green. Exit code = the number of failed cases.

.DESCRIPTION
    The negative control the guard's ruling requires (COORD, 2026-11-07, condition (b)): the sizing's M2/M3 shape.
    GoTypeOps<T>.Instance made internal read red and named that one member; restored, it read green. Here the member
    is Fixture.Widget.Instance in testdata/apicompat (built by build-apicompat-fixtures.ps1), packed into throwaway
    .nupkg files with one lib/ asset and one runtimes/ asset, so every arm runs the guard as push-nuget.ps1 does: the
    pinned tool from the repository's manifest, one process per asset.
#>
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'GoApiCompat.psm1') -Force
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem
$failed = 0
$ran = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}

$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$fixtures = Join-Path $PSScriptRoot 'testdata/apicompat'
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("go2cs-apicompat-suite-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $work | Out-Null

$lib = 'lib/net10.0/Widget.dll'
$linux = 'runtimes/linux-x64/lib/net10.0/Widget.dll'

# A throwaway package: each asset path maps to a fixture file, or to raw bytes.
function New-Package([string]$Name, [hashtable]$Assets) {
    $path = Join-Path $work "$Name.nupkg"
    $zip = [System.IO.Compression.ZipFile]::Open($path, 'Create')
    try {
        foreach ($asset in $Assets.Keys) {
            $entry = $zip.CreateEntry($asset)
            $stream = $entry.Open()
            try {
                $value = $Assets[$asset]
                if ($value -is [byte[]]) { $bytes = $value } else { $bytes = [System.IO.File]::ReadAllBytes((Join-Path $fixtures $value)) }
                $stream.Write($bytes, 0, $bytes.Length)
            }
            finally { $stream.Dispose() }
        }
    }
    finally { $zip.Dispose() }
    $path
}

function New-Suppressions([string]$Name, [string[]]$Entries) {
    $path = Join-Path $work "$Name.xml"
    $body = ($Entries | ForEach-Object { $_ }) -join "`n"
    Set-Content -LiteralPath $path -Encoding utf8 -Value "<?xml version=`"1.0`" encoding=`"utf-8`"?>`n<Suppressions>`n$body`n</Suppressions>"
    $path
}

function Entry([string]$Id, [string]$Target, [string]$Asset, [string]$Extra = '') {
    "  <Suppression><DiagnosticId>$Id</DiagnosticId><Target>$Target</Target><Left>$Asset</Left><Right>$Asset</Right>$Extra</Suppression>"
}

function Compare-Fixture([string]$Baseline, [string]$Current, [string]$Suppressions) {
    Test-GoApiCompatPackage -Id 'fixture.widget' -Baseline $Baseline -Current $Current -SuppressionFile $Suppressions -RepoRoot $repoRoot -WorkDir $work
}

try {
    # The user-wide resolver cache (the SDK 11 red, 2026-12-10). dotnet tool restore records where it put a tool in
    # <cli home>/.dotnet/toolResolverCache, one entry per SDK target framework; the first restore wins and no later one
    # rewrites it. A restore made while a caller's NUGET_PACKAGES named a private folder (Test-NugetgoCgo.ps1's gpf)
    # left the entry naming that folder after it was deleted, and every later run answered "Run dotnet tool restore".
    # These arms run in throwaway CLI homes, so they do not depend on, or change, the user's own cache.
    # DOTNET_ADD_GLOBAL_TOOLS_TO_PATH=0: dotnet's first start in a home adds that home's tools folder to the user's PATH for
    # good, and one box had 370 such entries, so many that cmd.exe and the linker lost their PATH (2026-12-22, G).
    Write-Host 'the pinned tool survives a caller''s private packages folder, and a poisoned resolver cache is named'
    $isoVars = @('DOTNET_CLI_HOME', 'NUGET_PACKAGES', 'DOTNET_NOLOGO', 'DOTNET_SKIP_FIRST_TIME_EXPERIENCE', 'DOTNET_GENERATE_ASPNET_CERTIFICATE', 'DOTNET_ADD_GLOBAL_TOOLS_TO_PATH')
    $isoSaved = @{}
    foreach ($v in $isoVars) { $isoSaved[$v] = [Environment]::GetEnvironmentVariable($v) }
    function Enter-IsolatedCliHome([string]$Name) {
        $h = Join-Path $work "cli-$Name"
        New-Item -ItemType Directory -Force $h | Out-Null
        $env:DOTNET_CLI_HOME = $h; $env:DOTNET_NOLOGO = '1'; $env:DOTNET_SKIP_FIRST_TIME_EXPERIENCE = '1'; $env:DOTNET_GENERATE_ASPNET_CERTIFICATE = 'false'; $env:DOTNET_ADD_GLOBAL_TOOLS_TO_PATH = '0'
        $h
    }
    function Exit-IsolatedCliHome { foreach ($v in $isoVars) { [Environment]::SetEnvironmentVariable($v, $isoSaved[$v]) } }

    try {
        [void](Enter-IsolatedCliHome 'private')
        $private = Join-Path $work 'private-gpf'
        $env:NUGET_PACKAGES = $private
        $first = $null; $second = $null; $why = ''
        try { $first = Initialize-GoApiCompatTool -RepoRoot $repoRoot } catch { $why = "first restore: $($_.Exception.Message)" }
        Check 'the restore hands the caller''s NUGET_PACKAGES back' ($env:NUGET_PACKAGES -ceq $private) "NUGET_PACKAGES is '$env:NUGET_PACKAGES'"
        Remove-Item -LiteralPath $private -Recurse -Force -ErrorAction SilentlyContinue
        $env:NUGET_PACKAGES = $isoSaved['NUGET_PACKAGES']
        if ($first) { try { $second = Initialize-GoApiCompatTool -RepoRoot $repoRoot } catch { $why = "second restore: $($_.Exception.Message)" } }
        Check 'a restore inside a private packages folder that is then deleted leaves the tool runnable' ($first -and $second -ceq $first) $why
    }
    finally { Exit-IsolatedCliHome }

    try {
        $h = Enter-IsolatedCliHome 'poisoned'
        Push-Location $repoRoot
        try { $sdk = "$(& dotnet --version 2>&1 | Select-Object -Last 1)".Trim() } finally { Pop-Location }
        $tfm = "net$(($sdk -split '\.')[0]).0"
        $manifestPin = "$((Get-Content -Raw -LiteralPath (Join-Path $repoRoot '.config/dotnet-tools.json') | ConvertFrom-Json).tools.'microsoft.dotnet.apicompat.tool'.version)"
        $dead = Join-Path $work 'deleted-gpf/microsoft.dotnet.apicompat.tool/tools/net8.0/any/Microsoft.DotNet.ApiCompat.Tool.dll'
        $cacheDir = Join-Path $h '.dotnet/toolResolverCache/1'
        New-Item -ItemType Directory -Force $cacheDir | Out-Null
        $cacheFile = Join-Path $cacheDir 'microsoft.dotnet.apicompat.tool'
        $poison = [ordered]@{ Version = $manifestPin; TargetFramework = $tfm; RuntimeIdentifier = 'any'; Name = 'apicompat'; Runner = 'dotnet'; PathToExecutable = $dead }
        Set-Content -LiteralPath $cacheFile -Encoding ascii -Value ('[' + ($poison | ConvertTo-Json -Compress) + ']')
        $cacheFull = (Get-Item -LiteralPath $cacheFile).FullName
        $callerPackages = Join-Path $work 'caller-gpf'
        $env:NUGET_PACKAGES = $callerPackages
        $msg = '(Initialize-GoApiCompatTool did not throw)'
        try { [void](Initialize-GoApiCompatTool -RepoRoot $repoRoot) } catch { $msg = $_.Exception.Message }
        Check 'a throw hands the caller''s NUGET_PACKAGES back too' ($env:NUGET_PACKAGES -ceq $callerPackages) "NUGET_PACKAGES is '$env:NUGET_PACKAGES'"
        Check "a poisoned resolver cache ($tfm) is named: the file, its dead path and the repair" ($msg.Contains($cacheFull) -and $msg.Contains($dead) -and $msg.Contains('.bak')) $msg
        Check 'and left in place: the script deletes no user-wide cache entry' (Test-Path -LiteralPath $cacheFile) 'the cache file is gone'
    }
    finally { Exit-IsolatedCliHome }

    Write-Host 'the pinned tool restores from the manifest'
    $pinned = $null
    try { $pinned = Initialize-GoApiCompatTool -RepoRoot $repoRoot } catch { $pinned = $null; $why = $_.Exception.Message }
    Check 'the tool restores and answers the version the manifest pins' ([bool]$pinned) "$why"
    if (-not $pinned) { throw 'the tool did not restore: no later arm can run' }

    $base = New-Package 'base' @{ $lib = 'widget-base.dll'; $linux = 'widget-base.dll' }
    $internal = New-Package 'internal' @{ $lib = 'widget-internal.dll'; $linux = 'widget-base.dll' }
    $added = New-Package 'added' @{ $lib = 'widget-added.dll'; $linux = 'widget-added.dll' }
    $noLinux = New-Package 'nolinux' @{ $lib = 'widget-base.dll' }
    $garbage = New-Package 'garbage' @{ $lib = [System.Text.Encoding]::ASCII.GetBytes('not an assembly'); $linux = 'widget-base.dll' }

    Write-Host 'the same surface is green, and the guard says it compared every asset'
    $r = Compare-Fixture $base $base $null
    Check 'identical packages read green' ($r.Failures.Count -eq 0) ($r.Failures -join '; ')
    Check 'both assets were compared (lib/ and runtimes/)' ($r.Compared -eq 2 -and $r.Assets.Count -eq 2) "compared $($r.Compared) of $($r.Assets.Count)"
    $r = Compare-Fixture $base $added $null
    Check 'an added member is compatible' ($r.Failures.Count -eq 0 -and $r.Compared -eq 2) "compared $($r.Compared); $($r.Failures -join '; ')"

    Write-Host 'THE NEGATIVE CONTROL: a member made internal reads red and is named; restored, it reads green'
    $r = Compare-Fixture $base $internal $null
    Check 'the internalized member reads red' ($r.Failures.Count -eq 1) "failures: $($r.Failures.Count): $($r.Failures -join '; ')"
    Check 'the failure names the member, its rule and its asset' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains('Fixture.Widget.Instance') -and $r.Failures[0].Contains('CP0002') -and $r.Failures[0].Contains($lib)) "$($r.Failures -join '; ')"
    Check 'the red run still compared both assets' ($r.Compared -eq 2) "compared $($r.Compared)"
    $r = Compare-Fixture $base $base $null
    Check 'restored, it reads green again' ($r.Failures.Count -eq 0 -and $r.Compared -eq 2) "compared $($r.Compared); $($r.Failures -join '; ')"

    Write-Host 'a suppression covers its announced break, and nothing else'
    $suppressed = New-Suppressions 'suppressed' @(Entry 'CP0002' 'F:Fixture.Widget.Instance' $lib)
    $r = Compare-Fixture $base $internal $suppressed
    Check 'the suppressed break reads green' ($r.Failures.Count -eq 0 -and $r.Compared -eq 2) "compared $($r.Compared); $($r.Failures -join '; ')"
    $r = Compare-Fixture $base $base $suppressed
    Check 'a suppression that matches nothing reads red (the file empties itself)' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains('unnecessary') -and $r.Failures[0].Contains('Fixture.Widget.Instance')) "$($r.Failures -join '; ')"
    $elsewhere = New-Suppressions 'elsewhere' @(Entry 'CP0002' 'F:Fixture.Widget.Instance' 'runtimes/osx-arm64/lib/net10.0/Widget.dll')
    $r = Compare-Fixture $base $base $elsewhere
    Check 'a suppression naming an asset the baseline lacks reads red' (
        @($r.Failures | Where-Object { $_.Contains('osx-arm64') -and $_.Contains('does not carry') }).Count -eq 1) "$($r.Failures -join '; ')"
    $linuxOnly = New-Suppressions 'linuxonly' @(Entry 'CP0002' 'F:Fixture.Widget.Instance' $linux)
    $r = Compare-Fixture $base $internal $linuxOnly
    Check 'a suppression for another asset does not cover this one' (
        @($r.Failures | Where-Object { $_.Contains('CP0002') -and $_.Contains($lib) -and -not $_.Contains('unnecessary') }).Count -eq 1 -and
        @($r.Failures | Where-Object { $_.Contains('unnecessary') -and $_.Contains($linux) }).Count -eq 1) "$($r.Failures -join '; ')"

    Write-Host 'what the guard cannot see is red, never green'
    $r = Compare-Fixture $base $noLinux $null
    Check 'an asset missing from the current package reads red and is named' (
        @($r.Failures | Where-Object { $_.Contains($linux) -and $_.Contains('missing') }).Count -eq 1) "$($r.Failures -join '; ')"
    $r = Compare-Fixture $base $garbage $null
    Check 'a comparison the tool could not make reads red' (
        @($r.Failures | Where-Object { $_.Contains($lib) -and $_.Contains('verdict') }).Count -eq 1) "$($r.Failures -join '; ')"
    Check 'and is not counted as compared' ($r.Compared -eq 1) "compared $($r.Compared)"

    # go.gen is an analyzer: its one assembly is under analyzers/, so it has no lib/ or runtimes/ asset. The first
    # whole-surface census (2026-11-07) stopped push-nuget.ps1 there: nothing was extracted, so the scratch directory the
    # guard removes at the end did not exist, and the removal threw.
    # The shapes the 1.26.10.3 census packed (362 packages): lib/ only; lib/ plus build/ (318); lib/ plus buildTransitive/
    # (go.lib); lib/ plus the four RID folders plus build/ (41, the L3 packages); analyzers/ only (go.gen). Each assembly
    # has its .pdb beside it, and the two Mac RIDs carry the same darwin bytes.
    Write-Host 'the release''s own package shapes: a .pdb beside each assembly, build/ and buildTransitive/, all five RID folders'
    $pdb = [System.Text.Encoding]::ASCII.GetBytes('not compared')
    $release = @{ 'lib/net10.0/Widget.dll' = 'widget-base.dll'; 'lib/net10.0/Widget.pdb' = $pdb; 'build/go.widget.props' = $pdb; 'buildTransitive/go.widget.targets' = $pdb }
    foreach ($rid in 'win-x64', 'linux-x64', 'osx-x64', 'osx-arm64', 'linux-arm64') { $release["runtimes/$rid/lib/net10.0/Widget.dll"] = 'widget-base.dll'; $release["runtimes/$rid/lib/net10.0/Widget.pdb"] = $pdb }
    $releaseBase = New-Package 'release-base' $release
    $darwinBreak = $release.Clone(); $darwinBreak['runtimes/osx-arm64/lib/net10.0/Widget.dll'] = 'widget-internal.dll'
    $releaseRed = New-Package 'release-red' $darwinBreak
    $r = Compare-Fixture $releaseBase $releaseBase $null
    Check 'the release shape compares its six assemblies and nothing else (no .pdb, no build/)' (
        $r.Failures.Count -eq 0 -and $r.Compared -eq 6 -and $r.Assets.Count -eq 6) "compared $($r.Compared) of $($r.Assets.Count); $($r.Failures -join '; ')"
    $r = Compare-Fixture $releaseBase $releaseRed $null
    Check 'a break in one RID''s flavor alone reads red and names that RID' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains('runtimes/osx-arm64/') -and $r.Failures[0].Contains('Fixture.Widget.Instance') -and $r.Compared -eq 6) "compared $($r.Compared); $($r.Failures -join '; ')"

    # THE NEW-RID RULE (S6 of DESIGN-linux-arm64-flavour.md): a RID the baseline does not ship has no prior surface to
    # compare, so its first release admits it as new surface, compared with nothing. The baseline's own assets are all
    # still compared, so a break on a shipped RID stays red beside it. A package newly RID-split (math gains runtimes/
    # for every RID) is the same case: its lib/ is compared, its runtimes/ folders are new.
    Write-Host 'a RID the baseline does not ship (the first linux-arm64) is new surface: admitted, not compared'
    $fourRid = $release.Clone(); $fourRid.Remove('runtimes/linux-arm64/lib/net10.0/Widget.dll'); $fourRid.Remove('runtimes/linux-arm64/lib/net10.0/Widget.pdb')
    $fourRidBase = New-Package 'release-four-rid' $fourRid
    $r = Compare-Fixture $fourRidBase $releaseBase $null
    Check 'the five-RID release against a four-RID baseline: green, the baseline''s five assets compared, linux-arm64 not' (
        $r.Failures.Count -eq 0 -and $r.Compared -eq 5 -and $r.Assets.Count -eq 5 -and -not ($r.Assets -match 'linux-arm64')) "compared $($r.Compared) of $($r.Assets.Count); $($r.Failures -join '; ')"
    $newRidBreak = $release.Clone(); $newRidBreak['runtimes/linux-arm64/lib/net10.0/Widget.dll'] = 'widget-internal.dll'
    $r = Compare-Fixture $fourRidBase (New-Package 'release-new-rid-differs' $newRidBreak) $null
    Check 'a new RID''s surface is not held to another RID''s: it is new, not a break' ($r.Failures.Count -eq 0 -and $r.Compared -eq 5) "compared $($r.Compared); $($r.Failures -join '; ')"
    $flat = New-Package 'release-flat' @{ 'lib/net10.0/Widget.dll' = 'widget-base.dll'; 'lib/net10.0/Widget.pdb' = $pdb }
    $r = Compare-Fixture $flat $releaseBase $null
    Check 'a package newly RID-split compares its lib/ and admits its five RID folders' ($r.Failures.Count -eq 0 -and $r.Compared -eq 1 -and $r.Assets.Count -eq 1) "compared $($r.Compared) of $($r.Assets.Count); $($r.Failures -join '; ')"

    Write-Host 'a package with no lib/ or runtimes/ asset (go.gen, an analyzer) has no surface to compare, and does not stop the guard'
    $analyzer = New-Package 'analyzer' @{ 'analyzers/dotnet/cs/Widget.dll' = 'widget-base.dll' }
    $r = $null; $threw = $null
    try { $r = Compare-Fixture $analyzer $analyzer $null } catch { $threw = $_.Exception.Message }
    Check 'an analyzer-only package does not throw' ($null -eq $threw) "$threw"
    Check 'it reads green with nothing compared' ($null -ne $r -and $r.Failures.Count -eq 0 -and $r.Compared -eq 0 -and $r.Assets.Count -eq 0) $(if ($r) { "compared $($r.Compared) of $($r.Assets.Count); $($r.Failures -join '; ')" } else { 'no result' })
    $r = $null; $threw = $null
    try { $r = Compare-Fixture $analyzer $analyzer $suppressed } catch { $threw = $_.Exception.Message }
    Check 'a suppression for an analyzer-only package names an asset it does not carry, and reads red' (
        $null -eq $threw -and @($r.Failures | Where-Object { $_.Contains('does not carry') }).Count -eq 1) $(if ($threw) { $threw } else { "$($r.Failures -join '; ')" })

    # OQ4 (docs/phase4/DESIGN-assembly-identity.md section 4; COORD's OQ-D ruling): 1.26.11.1 (planned as 1.26.10.4) names every standard-library
    # assembly after its package ID, so go.fmt's lib/net10.0/fmt.dll became lib/net10.0/go.fmt.dll. The guard compares
    # each renamed assembly's API with its baseline under ONE declaration, for that release only, and reds everything
    # else. Measured with the pinned tool: ApiCompat pairs assemblies by identity name, so Widget against go.Widget
    # compares no member (CP0004 and a CP0001 per type, the same with a member removed); the declared rename must still
    # read a removed member red. go.Widget is the fixture's package ID and the renamed assembly's identity.
    Write-Host 'OQ4: an assembly renamed to its package ID is compared with its baseline, under the declaration only'
    $takesRelease = (Get-Command Test-GoApiCompatPackage).Parameters.ContainsKey('ReleaseVersion')
    function Compare-Release([string]$Id, [string]$Baseline, [string]$Current, [string]$Release, [string]$Suppressions) {
        $p = @{ Id = $Id; Baseline = $Baseline; Current = $Current; SuppressionFile = $Suppressions; RepoRoot = $repoRoot; WorkDir = $work }
        if ($takesRelease -and $Release) { $p.ReleaseVersion = $Release }
        Test-GoApiCompatPackage @p
    }
    # How many renames a result reports; -1 when it reports none at all (no Renamed).
    function RenamedCount($r) { if ($r.PSObject.Properties['Renamed']) { @($r.Renamed).Count } else { -1 } }
    $goLib = 'lib/net10.0/go.Widget.dll'
    $goLinux = 'runtimes/linux-x64/lib/net10.0/go.Widget.dll'
    $renamed = New-Package 'renamed' @{ $goLib = 'gowidget-base.dll'; $goLinux = 'gowidget-base.dll' }
    $renamedInternal = New-Package 'renamed-internal' @{ $goLib = 'gowidget-internal.dll'; $goLinux = 'gowidget-base.dll' }
    $renamedNoLinux = New-Package 'renamed-nolinux' @{ $goLib = 'gowidget-base.dll' }
    $renamedFileOnly = New-Package 'renamed-file-only' @{ $goLib = 'widget-base.dll'; $goLinux = 'gowidget-base.dll' }

    $r = Compare-Release 'go.Widget' $base $renamed '1.26.11.1'
    Check '(1) Widget.dll against go.Widget.dll, the same API, under the declaration: green, both assets compared' (
        $r.Failures.Count -eq 0 -and $r.Compared -eq 2 -and (RenamedCount $r) -eq 2) "compared $($r.Compared); renamed $(RenamedCount $r); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamed '1.26.11.1-ci.7'
    Check '(1) a rehearsal of the declared release takes its numeric version' ($r.Failures.Count -eq 0 -and $r.Compared -eq 2) "compared $($r.Compared); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamedInternal '1.26.11.1'
    Check '(2) the renamed assembly missing a public member reads red and names it, its rule and its baseline asset' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains('Fixture.Widget.Instance') -and $r.Failures[0].Contains('CP0002') -and
        $r.Failures[0].Contains($lib) -and $r.Failures[0].Contains($goLib) -and $r.Compared -eq 2) "compared $($r.Compared); $($r.Failures -join '; ')"
    # 1.26.11.1 also announces the promoted-forwarder move: its entries name the BASELINE asset on both sides
    # (lib/net10.0/bufio.dll), and must still cover the break once the current asset is go.bufio.dll.
    $r = Compare-Release 'go.Widget' $base $renamedInternal '1.26.11.1' $suppressed
    Check '(2) a suppression naming the baseline asset covers the renamed asset''s announced break' ($r.Failures.Count -eq 0 -and $r.Compared -eq 2) "compared $($r.Compared); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamed '1.26.11.2'
    Check '(3) the rename for a release the guard does not declare reads red, each asset named with the declared release' (
        $r.Failures.Count -eq 2 -and @($r.Failures | Where-Object { $_.Contains('missing') -and $_.Contains('1.26.11.1') }).Count -eq 2 -and (RenamedCount $r) -eq 0) "renamed $(RenamedCount $r); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamed '1.26.10.4'
    Check '(3) 1.26.10.4, the release the rename was planned for, never ships (the owner: ".4 ships as 1.26.11.1"), so it is not declared: red' (
        $r.Failures.Count -eq 2 -and @($r.Failures | Where-Object { $_.Contains('missing') -and $_.Contains('1.26.11.1') }).Count -eq 2 -and (RenamedCount $r) -eq 0) "renamed $(RenamedCount $r); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamed ''
    Check '(3) and with no release named at all (nugetgo-pack.ps1''s call)' (
        $r.Failures.Count -eq 2 -and @($r.Failures | Where-Object { $_.Contains('missing') -and $_.Contains('1.26.11.1') }).Count -eq 2 -and (RenamedCount $r) -eq 0) "$($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $renamed $renamed '1.26.11.2'
    Check '(3) a later release, whose baseline already ships go.Widget.dll, compares path to path: the map is inert' (
        $r.Failures.Count -eq 0 -and $r.Compared -eq 2 -and (RenamedCount $r) -eq 0) "compared $($r.Compared); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamedNoLinux '1.26.11.1'
    Check '(4) a baseline asset with neither its own path nor the renamed one reads red, naming both; the other is compared' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains($linux) -and $r.Failures[0].Contains($goLinux) -and $r.Failures[0].Contains('missing') -and $r.Compared -eq 1) "compared $($r.Compared); $($r.Failures -join '; ')"
    $r = Compare-Release 'go.Widget' $base $renamedFileOnly '1.26.11.1'
    Check '(4) a file at the renamed path whose assembly identity is not the package ID reads red, naming the identity' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains($goLib) -and $r.Failures[0].Contains('identity') -and $r.Failures[0].Contains("'Widget'") -and $r.Compared -eq 1) "compared $($r.Compared); $($r.Failures -join '; ')"
    # go.testing shipped testing_package.dll: its rename is to the package ID, not to go.<old name>.
    $testingShape = New-Package 'renamed-testing-shape' @{ 'lib/net10.0/Widget_package.dll' = 'widget-base.dll' }
    $r = Compare-Release 'go.Widget' $testingShape (New-Package 'renamed-lib-only' @{ $goLib = 'gowidget-base.dll' }) '1.26.11.1'
    Check '(4) the target is the package ID (go.testing shipped testing_package.dll): green' ($r.Failures.Count -eq 0 -and $r.Compared -eq 1) "compared $($r.Compared); $($r.Failures -join '; ')"
    foreach ($otherId in 'fixture.widget', 'nugetgo.widget', 'go.lib', 'go.gen') {
        # The current package carries <dir>/<id>.dll, the shape the map looks for, so only the id can keep it out.
        $other = New-Package "renamed-$otherId" @{ "lib/net10.0/$otherId.dll" = 'gowidget-base.dll'; "runtimes/linux-x64/lib/net10.0/$otherId.dll" = 'gowidget-base.dll' }
        $r = Compare-Release $otherId $base $other '1.26.11.1'
        Check "(5) the map does not apply to $otherId under the declaration: each asset missing, nothing renamed" (
            $r.Failures.Count -eq 2 -and @($r.Failures | Where-Object { $_.Contains('missing') -and -not $_.Contains('identity') }).Count -eq 2 -and
            (RenamedCount $r) -eq 0) "renamed $(RenamedCount $r); $($r.Failures -join '; ')"
    }
    $module = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'GoApiCompat.psm1'))
    Check 'the guard passes the release it stands for to each package''s comparison' ($module -match 'Test-GoApiCompatPackage [^\r\n]*-ReleaseVersion') 'Invoke-GoApiCompatGuard does not pass -ReleaseVersion'

    Write-Host 'the suppression file format'
    $pkgMode = New-Suppressions 'pkgmode' @(Entry 'CP0002' 'F:Fixture.Widget.Instance' $lib '<IsBaselineSuppression>true</IsBaselineSuppression>')
    $threw = $false; try { Read-GoApiCompatSuppressions $pkgMode | Out-Null } catch { $threw = $_.Exception.Message.Contains('package-mode') }
    Check 'a package-mode baseline entry is refused by name' $threw 'read without a refusal'
    $split = New-Suppressions 'split' @("  <Suppression><DiagnosticId>CP0002</DiagnosticId><Target>F:Fixture.Widget.Instance</Target><Left>$lib</Left><Right>$linux</Right></Suppression>")
    $threw = $false; try { Read-GoApiCompatSuppressions $split | Out-Null } catch { $threw = $_.Exception.Message.Contains('same asset') }
    Check 'an entry naming two assets is refused' $threw 'read without a refusal'

    # Nearly every converted member's Target names zhe (U+0436, the heap box), and the tree's suppression files carry no
    # BOM. Windows PowerShell 5.1 -- the shell release-nuget.ps1 drives push-nuget.ps1 through -- read them as the ANSI
    # code page, so each such Target came back with zhe as two cp1252 characters (U+00D0 U+00B6), matched nothing, and
    # the guard printed the break beside an "unnecessary" entry for the same member (release-smoke 42533214613,
    # 2026-11-08). TestPushnugetSuitesPassUnderWindowsPowerShell runs this suite under 5.1 as well. This file has no BOM
    # either, so the strings below spell zhe as [char]0x0436, never literally.
    Write-Host 'a suppression file is read as UTF-8, BOM or not, under either PowerShell'
    $zhe = [string][char]0x0436
    $rangeTarget = 'M:go.builtin.range``1(go.' + $zhe + '{``0})'
    $noBom = Join-Path $work 'nobom.xml'
    [System.IO.File]::WriteAllText($noBom, "<?xml version=`"1.0`" encoding=`"utf-8`"?>`n<Suppressions>`n$(Entry 'CP0002' $rangeTarget $lib)`n</Suppressions>", (New-Object System.Text.UTF8Encoding($false)))
    $read = @(Read-GoApiCompatSuppressions $noBom)
    Check "a BOM-less file's non-ASCII Target reads as written (PowerShell $($PSVersionTable.PSVersion))" (
        $read.Count -eq 1 -and $read[0].Target -ceq $rangeTarget) "read '$(@($read | ForEach-Object { $_.Target }) -join ', ')'"
    foreach ($file in @((Get-GoApiCompatSuppressionMap (Join-Path $repoRoot 'src/core')).Values)) {
        $written = @([regex]::Matches([System.IO.File]::ReadAllText($file, [System.Text.Encoding]::UTF8), '<Target>([^<]*)</Target>') | ForEach-Object { [System.Net.WebUtility]::HtmlDecode($_.Groups[1].Value) })
        $readBack = @(Read-GoApiCompatSuppressions $file | ForEach-Object { $_.Target })
        $differ = @(for ($i = 0; $i -lt [Math]::Max($written.Count, $readBack.Count); $i++) { if ($i -ge $written.Count -or $i -ge $readBack.Count -or $written[$i] -cne $readBack[$i]) { $i } })
        $name = Split-Path -Leaf (Split-Path -Parent $file)
        Check "every Target of $name's suppression file reads as written ($(@($written | Where-Object { $_.Contains($zhe) }).Count) of $($written.Count) name zhe)" (
            $differ.Count -eq 0 -and $written.Count -gt 0) "$($differ.Count) of $($written.Count) differ; the first read back as '$(if ($differ.Count -and $differ[0] -lt $readBack.Count) { $readBack[$differ[0]] })'"
    }

    Write-Host 'the baseline is the last published revision on the same line'
    $published = @('1.26.10', '1.26.10.1', '1.26.10.2', '1.26.10.3', '1.26.10.2-local.1', '1.27.0.1', '1.24.13.7')
    Check 'a release takes the revision before it' ((Get-GoApiCompatBaselineVersion $published '1.26.10.3') -ceq '1.26.10.2') "$(Get-GoApiCompatBaselineVersion $published '1.26.10.3')"
    Check 'a local rehearsal compares with the published release below it' ((Get-GoApiCompatBaselineVersion $published '1.26.10.3-local.1') -ceq '1.26.10.2') "$(Get-GoApiCompatBaselineVersion $published '1.26.10.3-local.1')"
    # But push-nuget.ps1 -VersionSuffix packs at version.props' build, which is the LAST-PUBLISHED one: the .3
    # rehearsal packed 1.26.10.2-ci.<run>, whose own baseline is .1, so it compared with a revision the release does not
    # follow and read .2's own changes as breaks (release-smoke 42533214613, 2026-11-08). The guard therefore takes the
    # release version the run stands for, and push-nuget.ps1 passes the would-be version on a pack-only run. (A
    # -VersionSuffix rehearsal now packs a prerelease of the would-be release, release-smoke 43000314806; an unsuffixed
    # pack-only run still packs at the last-published build, so the arm stays.)
    Check 'a pack at the last-published build, by its own version, would compare with the revision before that' ((Get-GoApiCompatBaselineVersion $published '1.26.10.2-ci.1') -ceq '1.26.10.1') "$(Get-GoApiCompatBaselineVersion $published '1.26.10.2-ci.1')"
    $guardParams = (Get-Command Invoke-GoApiCompatGuard).Parameters
    Check 'the guard takes the release version a run stands for' ($guardParams.ContainsKey('ReleaseVersion')) 'Invoke-GoApiCompatGuard has no -ReleaseVersion'
    Check 'the first release of a Go minor has no baseline' ($null -eq (Get-GoApiCompatBaselineVersion $published '1.27.0.0')) "$(Get-GoApiCompatBaselineVersion $published '1.27.0.0')"
    Check 'a new package has no baseline' ($null -eq (Get-GoApiCompatBaselineVersion @() '1.26.10.3')) 'a baseline from nothing'
    Check 'a module revision takes its own module version''s previous revision' ((Get-GoApiCompatBaselineVersion @('1.0.300', '1.0.300.1', '1.0.300.2', '1.0.301') '1.0.300.3') -ceq '1.0.300.2') "$(Get-GoApiCompatBaselineVersion @('1.0.300', '1.0.300.1', '1.0.300.2', '1.0.301') '1.0.300.3')"

    # THE PATCH HOP (COORD 20261113T061237Z, approving R's 01:10Z finding). 1.26.11.1 is the first release ever to cross a
    # Go PATCH release, and under the first-three rule no 1.26.11.x is published, so every go.* package had no baseline:
    # the guard compared nothing and read CLEAN, and the OQ4 rename and the promoted-forwarder move would have shipped
    # unchecked against 1.26.10.3. A standard-library package's line is the Go MINOR (the break floor's line,
    # Test-GoBreakFloor); a nugetgo module revision keeps the first three numbers, since a module version may break.
    Write-Host 'a standard-library package''s baseline is the last published revision on its Go minor; a module''s keeps its version'
    $minorTakes = (Get-Command Get-GoApiCompatBaselineVersion).Parameters.ContainsKey('Line')
    function MinorBaseline([string[]]$Published, [string]$Current) {
        if (-not $minorTakes) { return '<no -Line>' }
        Get-GoApiCompatBaselineVersion -Published $Published -Current $Current -Line Minor
    }
    Check 'a patch hop''s first release compares with the previous patch line''s last revision' ((MinorBaseline $published '1.26.11.1') -ceq '1.26.10.3') "$(MinorBaseline $published '1.26.11.1')"
    Check 'and so does its rehearsal' ((MinorBaseline $published '1.26.11.1-ci.7') -ceq '1.26.10.3') "$(MinorBaseline $published '1.26.11.1-ci.7')"
    Check 'a later revision on the new patch line compares with the one before it' ((MinorBaseline ($published + '1.26.11.1') '1.26.11.2') -ceq '1.26.11.1') "$(MinorBaseline ($published + '1.26.11.1') '1.26.11.2')"
    Check 'the first release of a new Go minor still has no baseline' ($null -eq (MinorBaseline $published '1.27.0.0')) "$(MinorBaseline $published '1.27.0.0')"
    Check 'the default stays the first three numbers (a module revision): no baseline across a patch' ($null -eq (Get-GoApiCompatBaselineVersion $published '1.26.11.1')) "$(Get-GoApiCompatBaselineVersion $published '1.26.11.1')"
    $guardTakesLine = (Get-Command Invoke-GoApiCompatGuard).Parameters.ContainsKey('BaselineLine')
    Check 'the guard takes the line rule from its caller' $guardTakesLine 'Invoke-GoApiCompatGuard has no -BaselineLine'
    Check 'the guard passes the line rule to the baseline picker' ($module -match 'Get-GoApiCompatBaselineVersion [^\r\n]*-Line \$BaselineLine') 'Invoke-GoApiCompatGuard does not pass -Line $BaselineLine'
    $pushText = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/push-nuget.ps1'))
    $packText = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/tools/nugetgo/nugetgo-pack.ps1'))
    $moveText = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/tools/pushnuget/New-GoApiCompatMoveSuppressions.ps1'))
    Check 'push-nuget.ps1 (the standard library) takes the Go-minor line' ($pushText.Contains('-BaselineLine Minor')) 'push-nuget.ps1 does not pass -BaselineLine Minor'
    Check 'New-GoApiCompatMoveSuppressions.ps1 (the standard library) takes the Go-minor line' ($moveText.Contains('-Line Minor')) 'it does not pass -Line Minor'
    Check 'nugetgo-pack.ps1 (a module revision) keeps the default' (-not $packText.Contains('-BaselineLine Minor')) 'nugetgo-pack.ps1 passes -BaselineLine Minor'
    # The arm that would have caught it: no go.* package compared, while some go.* package has a published revision on
    # the release's Go minor below the release. That is a picker on the wrong line, never a first release.
    $coverage = Get-Command Test-GoApiCompatBaselineCoverage -ErrorAction SilentlyContinue
    function Coverage([int]$n, [string[]]$minor) {
        if (-not $coverage) { return @('<no Test-GoApiCompatBaselineCoverage>') }
        @(Test-GoApiCompatBaselineCoverage -PackagesCompared $n -MinorReleased $minor)
    }
    $f = @(Coverage 0 @('go.lib', 'go.fmt'))
    Check 'no go.* package compared while the minor has a published release reads red, naming them' ($f.Count -eq 1 -and $f[0].Contains('go.lib') -and $f[0].Contains('go.fmt')) ($f -join '; ')
    Check 'a guard that compared packages is not red here' ((Coverage 3 @('go.lib')).Count -eq 0) ((Coverage 3 @('go.lib')) -join '; ')
    Check 'a first release of a minor (nothing published on it) is not red here' ((Coverage 0 @()).Count -eq 0) ((Coverage 0 @()) -join '; ')
    Check 'a module (not go.*) is not read by this arm' ((Coverage 0 @('nugetgo.widget')).Count -eq 0) ((Coverage 0 @('nugetgo.widget')) -join '; ')
    Check 'the guard runs the coverage arm' ($module.Contains('Test-GoApiCompatBaselineCoverage -PackagesCompared')) 'Invoke-GoApiCompatGuard does not call it'

    # Any release after 1.26.10.3 compares with 1.26.10.3, which already carries B3's break, so its entries match
    # nothing there and the guard refuses them (REVIEW-go-break-floor.md, item 4). They were deleted when 1.26.10.3 was
    # published (C2, 2026-11-10: every pre-publish pack on master refused on them, release-smoke 42720953059), with the
    # file, as its header said; the record copy stays at docs/phase4/data/binary-compat/. A later announced break adds
    # the file back, so the bound stays.
    # Wall E (COORD 2026-11-20T13:50:29Z and 14:03:02Z) is that later break: the .5 release makes every Go variadic
    # parameter go.variadic<T>, and golib's file carries its 38 generated entries (the 36 Invoke and BeginInvoke of the
    # variadic Action and Func families, slice<T>'s spread property by its getter, and ISlice<T>'s added spread
    # property). The bound is B3's 12 or wall E's
    # 38, whichever break the file announces, and the file cites it while it holds any entry.
    Write-Host 'golib carries at most its announced break (B3, or wall E), and nothing unannounced'
    $golib = Join-Path $repoRoot 'src/core/golib/CompatibilitySuppressions.xml'
    $entries = @()
    if (Test-Path -LiteralPath $golib) { $entries = @(Read-GoApiCompatSuppressions $golib) }
    $text = ''
    if (Test-Path -LiteralPath $golib) { $text = [System.IO.File]::ReadAllText($golib) }
    $b3 = $text.Contains('B3') -and $text.Contains('batch 231')
    $wallE = $text.Contains('variadic retype') -and $text.Contains('2026-11-20T13:50:29Z')
    Check 'golib''s suppression file carries at most the 12 B3 entries or the 38 wall E entries, by the break it cites' (
        $entries.Count -eq 0 -or ($b3 -and $entries.Count -le 12) -or ($wallE -and $entries.Count -le 38)) "$($entries.Count) entries; cites B3 $b3, wall E $wallE"
    Check 'every entry names golib''s lib/ asset' (@($entries | Where-Object { $_.Asset -cne 'lib/net10.0/golib.dll' }).Count -eq 0) 'an entry names another asset'
    Check 'the file cites B3 and batch 231, or wall E and its ruling, while it carries any entry' ($entries.Count -eq 0 -or $b3 -or $wallE) 'no citation'

    # A package id cannot be turned back into its directory: go.vendor.golang.org.x.crypto.cryptobyte lives in
    # vendor/golang.org/x/crypto/cryptobyte, and the reverse mapping looked in vendor/golang/org/... (the whole-surface
    # census, 2026-11-07). The map is built from the directories.
    Write-Host 'a suppression file is found by its directory''s package id, dotted path segments included'
    $core = Join-Path $work 'core'
    foreach ($dir in 'golib', 'fmt', 'vendor/golang.org/x/crypto/cryptobyte') {
        New-Item -ItemType Directory -Force (Join-Path $core $dir) | Out-Null
        Set-Content -LiteralPath (Join-Path (Join-Path $core $dir) 'CompatibilitySuppressions.xml') -Value '<Suppressions />'
    }
    $map = Get-GoApiCompatSuppressionMap $core
    Check 'golib maps to go.lib' ("$($map['go.lib'])".EndsWith('golib' + [System.IO.Path]::DirectorySeparatorChar + 'CompatibilitySuppressions.xml')) "$($map['go.lib'])"
    Check 'a directory with dotted segments maps to its package id' (
        "$($map['go.vendor.golang.org.x.crypto.cryptobyte'])".Contains('golang.org')) "keys: $(@($map.Keys | Sort-Object) -join ', ')"
    Check 'every file is mapped, and nothing else' ($map.Count -eq 3 -and $map.ContainsKey('go.fmt')) "keys: $(@($map.Keys | Sort-Object) -join ', ')"
    # The tree's own files: every one is mapped, none twice. With no announced break the tree carries none at all.
    $real = Get-GoApiCompatSuppressionMap (Join-Path $repoRoot 'src/core')
    $onDisk = @(Get-ChildItem -LiteralPath (Join-Path $repoRoot 'src/core') -Recurse -File -Filter 'CompatibilitySuppressions.xml')
    Check 'every suppression file in the tree is mapped by its package id' ($real.Count -eq $onDisk.Count) "$($real.Count) mapped of $($onDisk.Count) on disk; keys: $(@($real.Keys | Sort-Object) -join ', ')"

    # 1.26.11.1 announced three breaks (docs/NEWS.md, 1.26.11.1, Upgrading): the moves into [GoPromotedHost] and
    # [GoMethodHost] classes, the Delta renames (OQ2) and the dropped value clones. Their entries, generated by
    # New-GoApiCompatMoveSuppressions.ps1 (13,236 in 230 files, each bounded here by a per-package cap), were deleted
    # once 1.26.11.1 was published (COORD 2026-11-20T14:03:17Z), as each file's header said: every later release
    # compares with 1.26.11.1, where those members are already gone, and the guard refuses an entry that matches
    # nothing. The files and their caps are in the history at 429b8fccb4. A later announced break adds its files back
    # with its own bound here.
    # Wall E is that break (the .5 release; COORD 2026-11-20T13:50:29Z, 14:03:02Z): a Go variadic parameter is
    # go.variadic<T>, not System.Span<T>. Its entries are GENERATED (New-GoApiCompatMoveSuppressions.ps1, the variadic
    # tail kind, over the wall E cut's release-smoke pack, run 44762759389): a CP0002 per changed method per asset (a
    # delegate's Invoke and BeginInvoke among them, a spread property by its getter), and a CP0006 per interface member:
    # 393 in 57 files, golib's 38 bounded above and these 355 in 56. Each header says when its file goes: once the .5
    # release is published, the release after it compares with .5 and the entries match nothing.
    Write-Host 'the tree carries at most the wall E break''s generated entries outside golib'
    $variadicCaps = [ordered]@{
        'go.cmp' = 1; 'go.crypto.ed25519' = 2; 'go.crypto.internal.boring' = 1; 'go.crypto.internal.cryptotest' = 1;
        'go.crypto.internal.fips140.aes.gcm' = 1; 'go.crypto.x509.pkix' = 2; 'go.database.sql' = 24;
        'go.debug.macho' = 1; 'go.debug.pe' = 1; 'go.encoding.asn1' = 2; 'go.encoding.json' = 1; 'go.encoding.xml' = 3;
        'go.errors' = 1; 'go.fmt' = 29; 'go.go.doc' = 2; 'go.go.internal.gccgoimporter' = 2; 'go.go.scanner' = 1;
        'go.go.token' = 1; 'go.go.types' = 1; 'go.html.template' = 8; 'go.image.color' = 1; 'go.internal.bisect' = 1;
        'go.internal.fmtsort' = 1; 'go.internal.profile' = 2; 'go.internal.runtime.gc.internal.gen' = 1;
        'go.internal.testenv' = 18; 'go.internal.trace.internal.testgen' = 6; 'go.io' = 2; 'go.log' = 18;
        'go.log.slog' = 40; 'go.log.slog.internal.buffer' = 1; 'go.math.big.internal.asmgen' = 8; 'go.net' = 24;
        'go.net.textproto' = 5; 'go.net.url' = 3; 'go.os.exec' = 12; 'go.os.signal' = 4; 'go.path' = 1;
        'go.path.filepath' = 6; 'go.reflect' = 1; 'go.runtime.pprof' = 6; 'go.runtime.trace' = 1; 'go.slices' = 3;
        'go.sort' = 3; 'go.strings' = 1; 'go.syscall' = 12; 'go.testing' = 66; 'go.testing.fstest' = 1;
        'go.text.template' = 8; 'go.text.template.parse' = 3; 'go.unicode' = 2;
        'go.vendor.golang.org.x.crypto.cryptobyte' = 1; 'go.vendor.golang.org.x.net.idna' = 1;
        'go.vendor.golang.org.x.text.transform' = 1; 'go.vendor.golang.org.x.text.unicode.bidi' = 4;
        'go.vendor.golang.org.x.text.unicode.norm' = 2
    }
    $capTotal = 0
    foreach ($cap in $variadicCaps.Values) { $capTotal += $cap }
    Check 'the caps are the generator''s 355 entries in 56 files' ($capTotal -eq 355 -and $variadicCaps.Count -eq 56) "$capTotal in $($variadicCaps.Count)"
    # D (docs/ConversionStrategies-Reference/struct-types.md, "Every defined func type declares its own delegate")
    # announces the next break: every defined func type is a delegate of its own, where it was its underlying Action or
    # Func, so each exported member whose signature names one changes its signature. Release-smoke's pack of the D seat
    # (54af90e94e, run 45137204259) read 94 failures in 21 packages against 1.26.11.1, all CP0002 but one CP0006; the
    # entries were generated asset by asset by apicompat's generate-suppression-file option over that feed, one per failure.
    # The bound is those counts and no other file. Each header says when its file goes: once the release that ships D
    # is published, the release after it compares with that release and the entries match nothing.
    Write-Host 'the tree carries at most D''s generated entries outside golib'
    $retypeCaps = [ordered]@{
        'go.archive.zip' = 10; 'go.bufio' = 2; 'go.context' = 6; 'go.crypto.internal.cryptotest' = 5; 'go.go.ast' = 5;
        'go.go.doc' = 2; 'go.go.importer' = 2; 'go.go.internal.gccgoimporter' = 3; 'go.go.scanner' = 2;
        'go.go.types' = 6; 'go.internal.coverage.encodecounter' = 2; 'go.internal.profile' = 4;
        'go.internal.testhash' = 2; 'go.internal.trace.traceviewer' = 2; 'go.io.fs' = 1; 'go.os.signal' = 1;
        'go.path.filepath' = 12; 'go.vendor.golang.org.x.crypto.cryptobyte' = 5;
        'go.vendor.golang.org.x.net.idna' = 11; 'go.vendor.golang.org.x.net.nettest' = 6;
        'go.vendor.golang.org.x.text.unicode.bidi' = 5
    }
    $capTotal = 0
    foreach ($cap in $retypeCaps.Values) { $capTotal += $cap }
    Check 'the caps are D''s 94 entries in 21 files' ($capTotal -eq 94 -and $retypeCaps.Count -eq 21) "$capTotal in $($retypeCaps.Count)"
    # The promoted-pointer hop (docs/ConversionStrategies-Reference/struct-embedding.md, "A field promoted through an
    # embedded POINTER is rooted at the POINTED-TO allocation", its cross-package rule): a field promoted through an
    # embedded pointer to another package's struct takes its hop once, so its accessor returns the field's pointer where
    # it returned a ref. Template over *parse.Tree is the one public type it reaches: H's pack at 199442ba5b read its four
    # CP0002s against 1.26.11.1, COORD ruled them a .5 break (2026-12-03), and apicompat's generate-suppression-file
    # option wrote the four entries. Its file goes once .5 is published, as the other .5 files do.
    Write-Host 'the tree carries at most the promoted-pointer hop''s generated entries'
    $hopCaps = [ordered]@{ 'go.text.template' = 4 }
    $capTotal = 0
    foreach ($cap in $hopCaps.Values) { $capTotal += $cap }
    Check 'the caps are the hop''s 4 entries in 1 file' ($capTotal -eq 4 -and $hopCaps.Count -eq 1) "$capTotal in $($hopCaps.Count)"
    # Both breaks ship in .5 against 1.26.11.1, so a package both reach carries one file holding both generators'
    # entries, de-duplicated (a member both change is removed from the baseline once, and both name it alike): its
    # cap is the two counts added, and it cites both rulings. The hop's one file is wall E's too, so its cap is the same sum.
    $known = @('go.lib') + @($variadicCaps.Keys) + @($retypeCaps.Keys | Where-Object { -not $variadicCaps.Contains($_) })
    $known += @($hopCaps.Keys | Where-Object { $known -cnotcontains $_ })
    # The record rename (docs/ConversionStrategies-Reference/shadowing.md): a Go type named record is spelled Delta-record
    # (record begins a C# member as a record declaration), so net/http/fcgi's method holder lost its old name. One CP0001,
    # the one failure release-smoke read on the train 12 union (417fd87146, run 45583774592) against 1.26.11.1; it goes
    # once .5 is published, as the other .5 files do. The ASCII spelling of the target: tee is [char]0x1D1B.
    $known += 'go.net.http.fcgi'
    if ($real.Contains('go.net.http.fcgi')) {
        # The adapter tier's entry in the same file is bounded below with the tier's.
        $fcgiRead = @(Read-GoApiCompatSuppressions $real['go.net.http.fcgi'] | Where-Object { -not ($_.DiagnosticId -ceq 'CP0001' -and $_.Target.Contains([string][char]0x1D20)) })
        $fcgiTarget = 'T:go.net.http.fcgi' + [char]0x1D1B + 'record'
        $fcgiText = [System.IO.File]::ReadAllText($real['go.net.http.fcgi'])
        Check 'fcgi carries only the record rename''s CP0001 and cites its section' (
            $fcgiRead.Count -eq 1 -and $fcgiRead[0].DiagnosticId -ceq 'CP0001' -and $fcgiRead[0].Target -ceq $fcgiTarget -and
            $fcgiText.Contains('shadowing.md')) "$($fcgiRead.Count) entries: $(@($fcgiRead | ForEach-Object { "$($_.DiagnosticId) $($_.Target)" }) -join '; ')"
    }
    # Range over a function as a call (docs/ConversionStrategies-Reference/labels-and-loop-variables.md): a pointer
    # receiver that a lowered loop's body uses takes the box form, so net/http/httptest's (*ResponseRecorder).Result lost
    # its ref form. One CP0002, the one failure the pinned tool read for the assembly against 1.26.11.1 (COORD
    # 2026-11-29T07:19:52Z); it goes once .5 is published, as the other .5 files do. Tee is [char]0x1D1B.
    $known += 'go.net.http.httptest'
    if ($real.Contains('go.net.http.httptest')) {
        $recorderRead = @(Read-GoApiCompatSuppressions $real['go.net.http.httptest'])
        $recorderTarget = 'M:go.net.http.httptest' + [char]0x1D1B + 'ResponseRecorder.Result(go.net.http.httptest_package.ResponseRecorder@)'
        $recorderText = [System.IO.File]::ReadAllText($real['go.net.http.httptest'])
        Check 'httptest carries only the box-form receiver''s CP0002 and cites its section' (
            $recorderRead.Count -eq 1 -and $recorderRead[0].DiagnosticId -ceq 'CP0002' -and $recorderRead[0].Target -ceq $recorderTarget -and
            $recorderText.Contains('labels-and-loop-variables.md')) "$($recorderRead.Count) entries: $(@($recorderRead | ForEach-Object { "$($_.DiagnosticId) $($_.Target)" }) -join '; ')"
    }
    # A type over another package's named basic type wraps the basic underlying
    # (docs/ConversionStrategies-Reference/named-numeric-types.md), so internal/syscall/windows/registry's Key wraps
    # uintptr where it wrapped syscall.Handle, and loses four members over Handle on each of its two windows assets
    # (lib/ and win-x64). Eight CP0002, the failures push-nuget's guard read against 1.26.11.1 at 199442ba5b and the
    # pinned tool generated (COORD 2026-12-03); it goes once .5 is published, as the other .5 files do.
    $known += 'go.internal.syscall.windows.registry'
    if ($real.Contains('go.internal.syscall.windows.registry')) {
        $keyRead = @(Read-GoApiCompatSuppressions $real['go.internal.syscall.windows.registry'])
        $keyText = [System.IO.File]::ReadAllText($real['go.internal.syscall.windows.registry'])
        $keyAssets = @($keyRead | ForEach-Object { $_.Asset } | Sort-Object -Unique)
        Check 'registry carries only the Key wrapper''s eight CP0002 on its two windows assets and cites its section' (
            $keyRead.Count -eq 8 -and @($keyRead | Where-Object { $_.DiagnosticId -cne 'CP0002' -or -not $_.Target.Contains('registry_package.Key.') }).Count -eq 0 -and
            $keyAssets.Count -eq 2 -and $keyText.Contains('named-numeric-types.md')) "$($keyRead.Count) entries: $(@($keyRead | ForEach-Object { "$($_.DiagnosticId) $($_.Target) $($_.Asset)" }) -join '; ')"
    }
    # D6 (docs/phase4/DESIGN-darwin-arm64-flavour.md section 3): osx-arm64 ships the darwin/arm64 flavour, where it
    # shipped the darwin/amd64 flavour's bytes, so every public member darwin/amd64 declares and darwin/arm64 does not
    # leaves the osx-arm64 asset. The D6 census (P5, 2026-11-27, at 4a56f17a3a: the 20 packages with an arch folder built
    # at both arches and compared, a negative control of os, net and time at zero) read 33 such breaks in 5 packages; P2,
    # the floor's owner, ruled them suppressed one per break, CP0001 for the two whole-type removals (P2 inbox reply
    # 2026-11-27T20:49:08Z). Each entry names the osx-arm64 asset and no other, and each file says it goes once the
    # release that ships D6 is published. go.syscall also carries wall E's entries, so its cap is the two counts added.
    Write-Host 'the tree carries at most the D6 census''s osx-arm64 entries'
    $darwinArmCaps = [ordered]@{
        'go.internal.cpu' = 3; 'go.internal.runtime.gc.scan' = 4; 'go.internal.runtime.startlinetest' = 1;
        'go.runtime.race.internal.amd64v1' = 1; 'go.syscall' = 24
    }
    $capTotal = 0
    foreach ($cap in $darwinArmCaps.Values) { $capTotal += $cap }
    Check 'the caps are the D6 census''s 33 entries in 5 files' ($capTotal -eq 33 -and $darwinArmCaps.Count -eq 5) "$capTotal in $($darwinArmCaps.Count)"
    $known += @($darwinArmCaps.Keys | Where-Object { $known -cnotcontains $_ })
    $darwinArmAsset = { param($id) "runtimes/osx-arm64/lib/net10.0/$id.dll" }
    $darwinArmOver = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($darwinArmCaps.Keys)) {
        if (-not $real.Contains($id)) { $darwinArmOver.Add("$id carries no suppression file"); continue }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        $mine = @($read | Where-Object { $_.Asset -ceq (& $darwinArmAsset $id) -and $_.Target -notmatch 'System\.Span\{' })
        if ($mine.Count -ne $darwinArmCaps[$id]) { $darwinArmOver.Add("$id has $($mine.Count) osx-arm64 entries outside wall E, not its $($darwinArmCaps[$id])") }
        $kinds = @($mine | ForEach-Object { $_.DiagnosticId } | Sort-Object -Unique)
        if (@($kinds | Where-Object { $_ -cnotin @('CP0001', 'CP0002') }).Count) { $darwinArmOver.Add("$id has an osx-arm64 entry of kind $($kinds -join ', ')") }
        if (-not $variadicCaps.Contains($id) -and $read.Count -ne $mine.Count) { $darwinArmOver.Add("$id has $($read.Count - $mine.Count) entries that are not D6's") }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if (-not ($text.Contains('DESIGN-darwin-arm64-flavour.md') -and $text.Contains('2026-11-27T20:49:08Z'))) { $darwinArmOver.Add("$id does not cite D6's section and P2's ruling") }
    }
    Check 'each D6 file holds exactly its census count of osx-arm64 entries, CP0001 or CP0002 only, and cites D6 and its ruling' ($darwinArmOver.Count -eq 0) ($darwinArmOver -join '; ')
    # The named-interface embed coverage (H IFACE-INHERIT-ORDER, train 33; std regen 72167b4d55): a converted interface
    # inherits the interfaces it embeds, so go2cs-gen emits no adapter between them, and twelve such adapters that
    # 1.26.11.1 published as public types are gone. Twelve CP0001, the failures push-nuget's guard read against 1.26.11.1
    # at the T33 union d1bc96ab80 (release-smoke 48738230905; COORD 2026-12-11), one per adapter type on its package's
    # lib/ asset. net/textproto also carries wall E's entries, so its cap is the two counts added. Each file says its
    # entries go once 1.26.12.1 is published. The adapter infix is [char]0x1D20.
    Write-Host 'the tree carries at most the embed coverage''s adapter entries'
    $embedCaps = [ordered]@{
        'go.compress.zlib' = 1; 'go.crypto.tls' = 1; 'go.debug.elf' = 1; 'go.net.http.httputil' = 1;
        'go.net.http.pprof' = 1; 'go.net.rpc' = 2; 'go.net.rpc.jsonrpc' = 3; 'go.net.textproto' = 2
    }
    $capTotal = 0
    foreach ($cap in $embedCaps.Values) { $capTotal += $cap }
    Check 'the caps are the embed coverage''s 12 entries in 8 files' ($capTotal -eq 12 -and $embedCaps.Count -eq 8) "$capTotal in $($embedCaps.Count)"
    $known += @($embedCaps.Keys | Where-Object { $known -cnotcontains $_ })
    # The adapter tier (H ADAPTER-TIER-INTERNAL, train 34; COORD ruling 2026-12-11): go2cs-gen makes the interface-sourced
    # and value adapters internal, so every other adapter 1.26.11.1 published as a public type leaves every asset that
    # carried it. 91 CP0001, the failures push-nuget's guard read against 1.26.11.1 at the merged tip d09690e454 (pack
    # ci.hati2), written by New-GoApiCompatAdapterSuppressions.ps1, which found the embed coverage's twelve already held;
    # 45 types, so 57 adapter types in 27 files with the embed coverage's. Each file says its entries go once 1.26.12.1
    # is published. A package both reach carries both counts of adapter entries.
    Write-Host 'the tree carries at most the adapter tier''s and the embed coverage''s adapter entries'
    $adapterTierCaps = [ordered]@{
        'go.archive.tar' = 6; 'go.archive.zip' = 1; 'go.crypto.rand' = 1; 'go.crypto.tls' = 1; 'go.expvar' = 2;
        'go.go.build' = 6; 'go.internal.fuzz' = 6; 'go.internal.testenv' = 4; 'go.internal.trace.traceviewer' = 3;
        'go.log.syslog' = 4; 'go.math.big' = 1; 'go.net' = 6; 'go.net.http' = 8; 'go.net.http.cgi' = 2;
        'go.net.http.fcgi' = 1; 'go.net.http.httputil' = 5; 'go.net.http.pprof' = 1; 'go.net.rpc' = 4;
        'go.net.rpc.jsonrpc' = 1; 'go.net.smtp' = 1; 'go.net.textproto' = 1; 'go.os' = 12; 'go.os.signal' = 1;
        'go.testing.fstest' = 1; 'go.vendor.golang.org.x.net.nettest' = 12
    }
    $capTotal = 0
    foreach ($cap in $adapterTierCaps.Values) { $capTotal += $cap }
    Check 'the caps are the adapter tier''s 91 entries in 25 files' ($capTotal -eq 91 -and $adapterTierCaps.Count -eq 25) "$capTotal in $($adapterTierCaps.Count)"
    $known += @($adapterTierCaps.Keys | Where-Object { $known -cnotcontains $_ })
    # Packages whose files other breaks also reach: their other entries are bounded by those breaks' own checks.
    $shared = @($variadicCaps.Keys) + @($retypeCaps.Keys) + @($hopCaps.Keys) + @($darwinArmCaps.Keys) + @('go.net.http.fcgi', 'go.net.http.httptest', 'go.internal.syscall.windows.registry')
    $isAdapter = { param($e, $id) $e.DiagnosticId -ceq 'CP0001' -and $e.Target.StartsWith("T:$id" + '_package.') -and $e.Target.Contains([string][char]0x1D20) }
    $embedOver = New-Object System.Collections.Generic.List[string]
    $adapterTypes = @{}
    $adapterEntries = 0
    foreach ($id in @(@($embedCaps.Keys) + @($adapterTierCaps.Keys | Where-Object { -not $embedCaps.Contains($_) }))) {
        if (-not $real.Contains($id)) { $embedOver.Add("$id carries no suppression file"); continue }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        $mine = @($read | Where-Object { & $isAdapter $_ $id })
        $cap = 0
        if ($embedCaps.Contains($id)) { $cap += $embedCaps[$id] }
        if ($adapterTierCaps.Contains($id)) { $cap += $adapterTierCaps[$id] }
        if ($mine.Count -ne $cap) { $embedOver.Add("$id has $($mine.Count) adapter CP0001 entries, not its $cap") }
        if ($embedCaps.Contains($id)) {
            $embedLib = @($mine | Where-Object { $_.Asset -ceq "lib/net10.0/$id.dll" })
            if ($embedLib.Count -lt $embedCaps[$id]) { $embedOver.Add("$id has $($embedLib.Count) adapter CP0001 entries on its lib/ asset, under the embed coverage's $($embedCaps[$id])") }
        }
        if ($shared -cnotcontains $id -and $read.Count -ne $mine.Count) { $embedOver.Add("$id has $($read.Count - $mine.Count) entries that are not adapters'") }
        foreach ($e in $mine) { $adapterTypes[$e.Target] = $true }
        $adapterEntries += $mine.Count
        $text = [System.IO.File]::ReadAllText($real[$id])
        if ($embedCaps.Contains($id) -and -not ($text.Contains('IFACE-INHERIT-ORDER') -and $text.Contains('72167b4d55'))) { $embedOver.Add("$id does not cite the embed coverage and its regen") }
        if ($adapterTierCaps.Contains($id) -and -not ($text.Contains('ADAPTER-TIER-INTERNAL') -and $text.Contains('New-GoApiCompatAdapterSuppressions.ps1'))) { $embedOver.Add("$id does not cite the adapter tier and its generator") }
    }
    Check 'each adapter file holds exactly its adapter CP0001 entries (the embed coverage''s on lib/) and cites each change that reaches it' ($embedOver.Count -eq 0) ($embedOver -join '; ')
    Check 'the adapter entries are 103 naming 57 types' ($adapterEntries -eq 103 -and $adapterTypes.Count -eq 57) "$adapterEntries entries naming $($adapterTypes.Count) types"
    # The shape-witness Dyn cut (docs/ConversionStrategies-Reference/generic-constraints.md; COORD's ruling (b),
    # 2026-12-12T15:00:54Z): an exported generic whose type parameter takes a shape witness gains a C# type parameter,
    # decided from its declaration alone, so internal/runtime/gc/internal/gen's Ptr, Array, Deref and ConstArray change
    # arity and their methods move with them. Twenty-eight entries, 2 CP0001 for the two types and 26 CP0002, generated
    # by the ApiCompat tool against 1.26.11.1, all on the lib/ asset. The package is internal, so nothing outside the
    # standard library reaches it and the break floor does not move. The generic constraint forms (2026-12-22) add
    # seventeen CP0002 there, all on the lib/ asset: Arg's constraint is a type parameter of its own, and four value types
    # lose the == and != with the interface that only their pointers implement. gen also carries wall E's entry, so its cap is the
    # two counts added. The file says its entries go once a release carrying the cut is published.
    Write-Host 'the tree carries at most the shape-witness cut''s generated entries'
    $shapeCaps = [ordered]@{ 'go.internal.runtime.gc.internal.gen' = 28 + 17 }
    $known += @($shapeCaps.Keys | Where-Object { $known -cnotcontains $_ })
    $shapeOver = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($shapeCaps.Keys)) {
        if (-not $real.Contains($id)) { $shapeOver.Add("$id carries no suppression file"); continue }
        if (Test-GoBreakFloorReachable $id) { $shapeOver.Add("$id is reachable from outside the standard library") }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        $mine = @($read | Where-Object { $_.Target -notmatch 'System\.Span\{' })
        if ($mine.Count -ne $shapeCaps[$id]) { $shapeOver.Add("$id has $($mine.Count) entries outside wall E, not its $($shapeCaps[$id])") }
        $foreignKinds = @($mine | Where-Object { $_.DiagnosticId -cnotin @('CP0001', 'CP0002') -or $_.Asset -cne "lib/net10.0/$id.dll" })
        if ($foreignKinds.Count) { $shapeOver.Add("$id has $($foreignKinds.Count) entries that are not CP0001 or CP0002 on its lib/ asset") }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if (-not ($text.Contains('shape-witness Dyn cut') -and $text.Contains('2026-12-12T15:00:54Z'))) { $shapeOver.Add("$id does not cite the cut and its ruling") }
        if (-not ($text.Contains('The generic constraint forms') -and $text.Contains('2026-12-22'))) { $shapeOver.Add("$id does not cite the constraint forms") }
    }
    Check 'each shape-witness file holds exactly its generated count on lib/, CP0001 or CP0002 only, and cites the cut' ($shapeOver.Count -eq 0) ($shapeOver -join '; ')
    # The major-version namespace (docs/ConversionStrategies-Reference/struct-types.md, "Major-version import
    # directories"; COORD's ruling A, 2026-12-14T12:23:14Z): a /vN package keeps its version segment in its namespace,
    # so go.math.rand.v2's public types leave namespace go.math.rand for go.math.rand.v2. Seven CP0001 entries, one per
    # public type, enumerated by the ApiCompat tool against 1.26.11.1, all on the lib/ asset. One more outside it:
    # go.crypto.ecdsa's generated ChaCha8 io.Reader adapter takes its ChaCha8 pointer from the new namespace, so its
    # constructor is one CP0002 (found by the release-smoke pack's guard, 2026-12-14). Both packages are published and
    # reachable, so the break rides the .5 break floor (1.26.12.1). Each file says its entries go once a release
    # carrying the move is published.
    Write-Host 'the tree carries at most the major-version namespace move''s generated entries'
    $majorCaps = [ordered]@{ 'go.math.rand.v2' = @(7, 'CP0001'); 'go.crypto.ecdsa' = @(1, 'CP0002') }
    $known += @($majorCaps.Keys | Where-Object { $known -cnotcontains $_ })
    $majorOver = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($majorCaps.Keys)) {
        if (-not $real.Contains($id)) { $majorOver.Add("$id carries no suppression file"); continue }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        $count, $kind = $majorCaps[$id]
        if ($read.Count -ne $count) { $majorOver.Add("$id has $($read.Count) entries, not its $count") }
        $foreignKinds = @($read | Where-Object { $_.DiagnosticId -cne $kind -or $_.Asset -cne "lib/net10.0/$id.dll" })
        if ($foreignKinds.Count) { $majorOver.Add("$id has $($foreignKinds.Count) entries that are not $kind on its lib/ asset") }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if (-not ($text.Contains('major-version package keeps its version') -and $text.Contains('ruling A'))) { $majorOver.Add("$id does not cite the move and its ruling") }
    }
    Check 'each major-version file holds exactly its generated count, of its one kind on lib/, and cites the move' ($majorOver.Count -eq 0) ($majorOver -join '; ')
    # A field hides a promoted method (docs/ConversionStrategies-Reference/struct-embedding.md, "A defined type over a
    # struct takes the methods the struct PROMOTES"; COORD's ruling, 2026-12-17T21:05Z): Go selects the shallowest
    # occurrence of a name, a field counting like a method, so go2cs-gen no longer writes a forwarder a field of the name
    # hides. internal/abi's ArrayType, ChanType, MapType, PtrType and SliceType lose the Elem, Len and Key their embedded
    # Type promoted past their own fields: seven CP0002 on each of the six assets, lib/ and every runtimes/<rid>, forty-two
    # entries generated by the ApiCompat tool against 1.26.11.1. The package is internal, so nothing outside the standard
    # library reaches it and the break floor does not move. The file says its entries go once a release carrying the
    # removal is published.
    Write-Host 'the tree carries at most the field-hidden forwarders'' generated entries'
    $hiddenCaps = [ordered]@{ 'go.internal.abi' = 42 }
    $known += @($hiddenCaps.Keys | Where-Object { $known -cnotcontains $_ })
    $hiddenOver = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($hiddenCaps.Keys)) {
        if (-not $real.Contains($id)) { $hiddenOver.Add("$id carries no suppression file"); continue }
        if (Test-GoBreakFloorReachable $id) { $hiddenOver.Add("$id is reachable from outside the standard library") }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        if ($read.Count -ne $hiddenCaps[$id]) { $hiddenOver.Add("$id has $($read.Count) entries, not its $($hiddenCaps[$id])") }
        $foreignKinds = @($read | Where-Object { $_.DiagnosticId -cne 'CP0002' })
        if ($foreignKinds.Count) { $hiddenOver.Add("$id has $($foreignKinds.Count) entries that are not CP0002") }
        $perAsset = @($read | Group-Object Asset | Where-Object { $_.Count -ne 7 })
        $assetCount = @($read | ForEach-Object { $_.Asset } | Sort-Object -Unique).Count
        if ($perAsset.Count -or $assetCount -ne 6) { $hiddenOver.Add("$id does not carry the same seven entries on each of its six assets") }
        # The seven members by name, so an entry retargeted to another member (ArrayType.Elem to ArrayType.Size) reads
        # red: each is a forwarder its type's own field of the name hides, and each must appear once on every asset.
        $tee = [string][char]0x1D1B
        $hiddenTargets = @(
            @('ArrayType', 'Elem'), @('ArrayType', 'Len'), @('ChanType', 'Elem'), @('MapType', 'Elem'), @('MapType', 'Key'),
            @('PtrType', 'Elem'), @('SliceType', 'Elem')) | ForEach-Object {
            "M:go.internal.abi${tee}$($_[0])${tee}pkg.$($_[1])(go.$([char]0x0436){go.internal.abi_package.$($_[0])})" }
        foreach ($group in @($read | Group-Object Asset)) {
            $names = @($group.Group | ForEach-Object { $_.Target } | Sort-Object)
            $want = @($hiddenTargets | Sort-Object)
            if (($names -join "`n") -cne ($want -join "`n")) { $hiddenOver.Add("$id $($group.Name) names $($names -join ', '), not the seven field-hidden members") }
        }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if (-not ($text.Contains('struct-embedding.md') -and $text.Contains('2026-12-17T21:05Z') -and $text.Contains('generate-suppression-file option'))) { $hiddenOver.Add("$id does not cite the section, its ruling and how it was generated") }
    }
    Check 'each field-hidden file holds the seven named CP0002 on each of its six assets and cites the section' ($hiddenOver.Count -eq 0) ($hiddenOver -join '; ')

    # The defined-pointer struct (option A, the defined-pointer storage reinterpret; COORD 234513Z and 103605Z): a Go
    # defined pointer type is a struct over its box, not a class. The one exported defined pointer type the standard
    # library publishes is windows syscall.Pointer (type Pointer *struct{}), so it changes base type and becomes sealed:
    # one CP0007 and one CP0009 on T:go.syscall_package.Pointer on each asset carrying the windows flavour, lib/ and
    # runtimes/win-x64, generated by the ApiCompat tool's generate-suppression-file option against 1.26.11.1 (the lib/ pair
    # 2026-12-17, named by the hosted aot-smoke guard, which compares lib/ as well). syscall is published and
    # reachable, so the break rides the .5 break floor (1.26.12.1). syscall also carries wall E's and D6's entries, so
    # its cap below is the counts added.
    Write-Host 'the tree carries at most the defined-pointer struct''s generated entries'
    $definedPtrCaps = [ordered]@{ 'go.syscall' = 4 }
    $definedPtrKinds = @('CP0007', 'CP0009')
    $known += @($definedPtrCaps.Keys | Where-Object { $known -cnotcontains $_ })
    $definedPtrOver = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($definedPtrCaps.Keys)) {
        if (-not $real.Contains($id)) { $definedPtrOver.Add("$id carries no suppression file"); continue }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        $mine = @($read | Where-Object { $definedPtrKinds -ccontains $_.DiagnosticId })
        if ($mine.Count -ne $definedPtrCaps[$id]) { $definedPtrOver.Add("$id has $($mine.Count) CP0007/CP0009 entries, not its $($definedPtrCaps[$id])") }
        $definedPtrAssets = @("lib/net10.0/$id.dll", "runtimes/win-x64/lib/net10.0/$id.dll")
        $stray = @($mine | Where-Object { $_.Target -cne 'T:go.syscall_package.Pointer' -or $definedPtrAssets -cnotcontains $_.Asset })
        if ($stray.Count) { $definedPtrOver.Add("$id has $($stray.Count) CP0007/CP0009 entries that are not syscall.Pointer on lib/ or runtimes/win-x64") }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if (-not ($text.Contains('defined-pointer storage reinterpret') -and $text.Contains('generate-suppression-file option'))) { $definedPtrOver.Add("$id does not cite the defined-pointer struct and how it was generated") }
    }
    Check 'each defined-pointer file holds exactly its generated CP0007/CP0009 entries, on syscall.Pointer on lib/ and win-x64, and cites the change' ($definedPtrOver.Count -eq 0) ($definedPtrOver -join '; ')
    # LoadPointer's result (COORD's ruling, 2026-12-21T13:08:30Z): atomic.LoadPointer over a *T variable's address answers
    # unsafe.Pointer, Go's own result type, where 1.26.11.1 answered the box, go.zhe<T>. The parameter is unchanged, so the
    # break is one CP0002 on the one method. go.sync.atomic packs one asset, lib/, in 1.26.11.1 and here: it has no
    # platform flavour, so there is no runtimes/ asset to compare. It is reachable, so the break rides the .5 break floor.
    Write-Host 'the tree carries at most LoadPointer''s result-type entry'
    $loadPointerOver = New-Object System.Collections.Generic.List[string]
    $atomicId = 'go.sync.atomic'
    $known += @($atomicId | Where-Object { $known -cnotcontains $_ })
    if (-not $real.Contains($atomicId)) { $loadPointerOver.Add("$atomicId carries no suppression file") }
    else {
        $zheAtomic = [string][char]0x0436
        $loadPointerTarget = 'M:go.sync.atomic_package.LoadPointer``1(go.' + $zheAtomic + '{go.' + $zheAtomic + '{``0}})'
        $read = @(Read-GoApiCompatSuppressions $real[$atomicId])
        if ($read.Count -ne 1) { $loadPointerOver.Add("$atomicId has $($read.Count) entries, not its 1") }
        $stray = @($read | Where-Object { $_.DiagnosticId -cne 'CP0002' -or $_.Target -cne $loadPointerTarget -or $_.Asset -cne "lib/net10.0/$atomicId.dll" })
        if ($stray.Count) { $loadPointerOver.Add("$atomicId names $(@($stray | ForEach-Object { "$($_.DiagnosticId) $($_.Target) on $($_.Asset)" }) -join ', '), not CP0002 on LoadPointer<T> on lib/") }
        $text = [System.IO.File]::ReadAllText($real[$atomicId])
        if (-not ($text.Contains('2026-12-21T13:08:30Z') -and $text.Contains('LoadPointer'))) { $loadPointerOver.Add("$atomicId does not cite LoadPointer's result type and its ruling") }
    }
    Check 'go.sync.atomic holds exactly its one CP0002, on LoadPointer<T> on lib/, and cites the ruling' ($loadPointerOver.Count -eq 0) ($loadPointerOver -join '; ')
    # A method hides a promoted field (docs/ConversionStrategies-Reference/struct-embedding.md; COORD's ruling,
    # 2026-12-23T13:16Z): a struct that declares a method has no accessor for the field of the name below it.
    # text/template's Template declares Name over parse.Tree's field Name, and 1.26.11.1 published both, so the accessor's
    # removal is one CP0002 on its one asset, lib/. text/template carries wall E's and the hop's entries as well, so its cap
    # below is the counts added. It is reachable, so the break rides the .5 break floor.
    Write-Host 'the tree carries at most the method-hidden accessor''s entry'
    $methodHiddenCaps = [ordered]@{ 'go.text.template' = 1 }
    $methodHiddenOver = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($methodHiddenCaps.Keys)) {
        if (-not $real.Contains($id)) { $methodHiddenOver.Add("$id carries no suppression file"); continue }
        $mine = @(Read-GoApiCompatSuppressions $real[$id] | Where-Object { $_.Target -ceq 'M:go.text.template_package.Template.get_Name' })
        if ($mine.Count -ne $methodHiddenCaps[$id]) { $methodHiddenOver.Add("$id names the accessor $($mine.Count) times, not its $($methodHiddenCaps[$id])") }
        $stray = @($mine | Where-Object { $_.DiagnosticId -cne 'CP0002' -or $_.Asset -cne "lib/net10.0/$id.dll" })
        if ($stray.Count) { $methodHiddenOver.Add("$id's entry is not one CP0002 on its lib/ asset") }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if (-not ($text.Contains('A method hides a promoted field') -and $text.Contains('2026-12-23T13:16Z'))) { $methodHiddenOver.Add("$id does not cite the rule and its ruling") }
    }
    Check 'go.text.template holds exactly its one method-hidden accessor, on lib/, and cites the ruling' ($methodHiddenOver.Count -eq 0) ($methodHiddenOver -join '; ')
    $other = @($real.Keys | Where-Object { $known -cnotcontains $_ } | Sort-Object)
    Check 'no other package carries a suppression file' ($other.Count -eq 0) ($other -join ', ')
    $kinds = @('CP0002', 'CP0006')
    $over = New-Object System.Collections.Generic.List[string]
    foreach ($id in @($real.Keys | Where-Object { $variadicCaps.Contains($_) -or $retypeCaps.Contains($_) -or $hopCaps.Contains($_) } | Sort-Object)) {
        $cap = 0
        if ($variadicCaps.Contains($id)) { $cap += $variadicCaps[$id] }
        if ($retypeCaps.Contains($id)) { $cap += $retypeCaps[$id] }
        if ($hopCaps.Contains($id)) { $cap += $hopCaps[$id] }
        if ($darwinArmCaps.Contains($id)) { $cap += $darwinArmCaps[$id] }
        if ($embedCaps.Contains($id)) { $cap += $embedCaps[$id] }
        if ($adapterTierCaps.Contains($id)) { $cap += $adapterTierCaps[$id] }
        if ($shapeCaps.Contains($id)) { $cap += $shapeCaps[$id] }
        if ($definedPtrCaps.Contains($id)) { $cap += $definedPtrCaps[$id] }
        if ($methodHiddenCaps.Contains($id)) { $cap += $methodHiddenCaps[$id] }
        $read = @(Read-GoApiCompatSuppressions $real[$id])
        if ($read.Count -gt $cap) { $over.Add("$id has $($read.Count) entries, over its $cap") }
        $foreign = @($read | Where-Object { $kinds -cnotcontains $_.DiagnosticId -and -not (($embedCaps.Contains($id) -or $adapterTierCaps.Contains($id) -or $shapeCaps.Contains($id)) -and $_.DiagnosticId -ceq 'CP0001') -and -not ($definedPtrCaps.Contains($id) -and $definedPtrKinds -ccontains $_.DiagnosticId) } | ForEach-Object { $_.DiagnosticId } | Sort-Object -Unique)
        if ($foreign.Count) { $over.Add("$id has an entry neither generator writes: $($foreign -join ', ')") }
        $text = [System.IO.File]::ReadAllText($real[$id])
        if ($variadicCaps.Contains($id) -and -not ($text.Contains('2026-11-20T13:50:29Z') -and $text.Contains('New-GoApiCompatMoveSuppressions.ps1'))) { $over.Add("$id does not cite the wall E ruling and its generator") }
        if ($retypeCaps.Contains($id) -and -not ($text.Contains('struct-types.md') -and $text.Contains('generate-suppression-file option'))) { $over.Add("$id does not cite D's section and how it was generated") }
        if ($hopCaps.Contains($id) -and -not ($text.Contains('struct-embedding.md') -and $text.Contains('ruled 2026-12-03') -and $text.Contains('generate-suppression-file option'))) { $over.Add("$id does not cite the hop's section, its ruling and how it was generated") }
    }
    Check 'each file holds at most its generated count (both counts where both breaks reach it), only CP0002 and CP0006, and cites each break that reaches it' ($over.Count -eq 0) ($over -join '; ')

    # The break floor (DESIGN-go-break-floor.md section 4): go.lib's targets fail a consumer's build for a package built
    # below $(GoBreakFloor), and push-nuget refuses a release whose floor disagrees with its suppression files. Once the
    # guard is green every suppression entry left is a break against the baseline, so a reachable one means this
    # release breaks.
    Write-Host 'the break floor moves with a reachable break and only then'
    $floorCmds = @('Test-GoBreakFloor', 'Test-GoBreakFloorShape', 'Test-GoBreakFloorReachable', 'Get-GoBreakFloor', 'Get-GoBreakFloorFromPackage')
    $missing = @($floorCmds | Where-Object { -not (Get-Command $_ -ErrorAction SilentlyContinue) })
    Check 'the module exports the break-floor functions' ($missing.Count -eq 0) "missing: $($missing -join ', ')"
    if ($missing.Count -eq 0) {
        function FloorFailures([string]$R, [string]$F, [string]$BV, [string]$BF, [string[]]$Breaks) {
            @(Test-GoBreakFloor -ReleaseVersion $R -Floor $F -BaselineVersion $BV -BaselineFloor $BF -ReachableBreaks $Breaks)
        }
        Check 'a reachable break with the floor at the release reads green' ((FloorFailures '1.26.10.5' '1.26.10.5' '1.26.10.4' '1.26.10.3' @('go.lib')).Count -eq 0) ((FloorFailures '1.26.10.5' '1.26.10.5' '1.26.10.4' '1.26.10.3' @('go.lib')) -join '; ')
        $f = @(FloorFailures '1.26.10.5' '1.26.10.3' '1.26.10.4' '1.26.10.3' @('go.lib'))
        Check 'a reachable break that leaves the floor behind reads red, naming the package and both versions' (
            $f.Count -eq 1 -and $f[0].Contains('go.lib') -and $f[0].Contains('1.26.10.3') -and $f[0].Contains('1.26.10.5')) ($f -join '; ')
        Check 'a rehearsal of a breaking release takes its numeric version' ((FloorFailures '1.26.10.5-ci.7' '1.26.10.5' '1.26.10.4' '1.26.10.3' @('go.lib')).Count -eq 0) ((FloorFailures '1.26.10.5-ci.7' '1.26.10.5' '1.26.10.4' '1.26.10.3' @('go.lib')) -join '; ')
        Check 'no break keeps the baseline''s floor: green' ((FloorFailures '1.26.10.5' '1.26.10.3' '1.26.10.4' '1.26.10.3' @()).Count -eq 0) ((FloorFailures '1.26.10.5' '1.26.10.3' '1.26.10.4' '1.26.10.3' @()) -join '; ')
        $f = @(FloorFailures '1.26.10.5' '1.26.10.5' '1.26.10.4' '1.26.10.3' @())
        Check 'no break, and the floor moved anyway: red (it would force a rebuild wave for nothing)' ($f.Count -eq 1 -and $f[0].Contains('1.26.10.3')) ($f -join '; ')
        Check 'the first release with the floor may name a published release' ((FloorFailures '1.26.10.4' '1.26.10.3' '1.26.10.3' '' @()).Count -eq 0) ((FloorFailures '1.26.10.4' '1.26.10.3' '1.26.10.3' '' @()) -join '; ')
        Check 'and not one above its baseline' ((FloorFailures '1.26.10.4' '1.26.10.4' '1.26.10.3' '' @()).Count -eq 1) ((FloorFailures '1.26.10.4' '1.26.10.4' '1.26.10.3' '' @()) -join '; ')
        Check 'nor one on another Go line' ((FloorFailures '1.26.10.4' '1.24.13.3' '1.26.10.3' '' @()).Count -eq 1) ((FloorFailures '1.26.10.4' '1.24.13.3' '1.26.10.3' '' @()) -join '; ')
        Check 'the first release of a Go minor sets the floor to itself' ((FloorFailures '1.27.0.1' '1.27.0.1' '' '' @()).Count -eq 0) ((FloorFailures '1.27.0.1' '1.27.0.1' '' '' @()) -join '; ')
        Check 'and reads red when it keeps the old minor''s floor' ((FloorFailures '1.27.0.1' '1.26.10.3' '' '' @()).Count -eq 1) ((FloorFailures '1.27.0.1' '1.26.10.3' '' '' @()) -join '; ')
        Check 'a missing floor reads red' ((FloorFailures '1.26.10.5' '' '1.26.10.4' '1.26.10.3' @()).Count -eq 1) ((FloorFailures '1.26.10.5' '' '1.26.10.4' '1.26.10.3' @()) -join '; ')
        Check 'golib is reachable' (Test-GoBreakFloorReachable 'go.lib') 'unreachable'
        Check 'a public package is reachable' (Test-GoBreakFloorReachable 'go.encoding.json') 'unreachable'
        Check 'a std-vendored package is not' (-not (Test-GoBreakFloorReachable 'go.vendor.golang.org.x.crypto.cryptobyte')) 'reachable'
        Check 'an internal package is not' (-not (Test-GoBreakFloorReachable 'go.crypto.internal.fips140.v1.0.0')) 'reachable'
        Check 'a package whose path only contains the word is reachable' (Test-GoBreakFloorReachable 'go.example.internals') 'unreachable'
        Check 'the floor is read from a targets text' ((Get-GoBreakFloor '<P><GoBreakFloor>1.26.10.3</GoBreakFloor></P>') -ceq '1.26.10.3') "$(Get-GoBreakFloor '<P><GoBreakFloor>1.26.10.3</GoBreakFloor></P>')"
        Check 'a targets text without one reads as none' ($null -eq (Get-GoBreakFloor '<Project />')) 'a floor from nothing'
        $treeFloor = Get-GoBreakFloor ([System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/core/golib/buildTransitive/go.lib.targets')))
        Check 'the tree''s go.lib.targets states a floor' ($treeFloor -match '^\d+\.\d+\.\d+\.\d+$') "$treeFloor"

        # What holds in every one of the four cases needs no baseline: the floor parses, sits on the release's Go line
        # and is at most the release. -VerifyOnly packs nothing and compares with nothing, so this is the part it runs.
        Write-Host 'the floor''s baseline-free cases'
        function ShapeFailures([string]$R, [string]$F) { @(Test-GoBreakFloorShape -ReleaseVersion $R -Floor $F) }
        Check 'a floor at the release reads green' ((ShapeFailures '1.26.10.4' '1.26.10.4').Count -eq 0) ((ShapeFailures '1.26.10.4' '1.26.10.4') -join '; ')
        Check 'a floor below the release on its line reads green' ((ShapeFailures '1.26.10.4' '1.26.10.3').Count -eq 0) ((ShapeFailures '1.26.10.4' '1.26.10.3') -join '; ')
        Check 'a rehearsal takes its numeric version' ((ShapeFailures '1.26.10.4-ci.3' '1.26.10.4').Count -eq 0) ((ShapeFailures '1.26.10.4-ci.3' '1.26.10.4') -join '; ')
        $f = @(ShapeFailures '1.26.10.4' '1.26.10.5')
        Check 'a floor above the release reads red, naming both' ($f.Count -eq 1 -and $f[0].Contains('1.26.10.5') -and $f[0].Contains('1.26.10.4')) ($f -join '; ')
        $f = @(ShapeFailures '1.27.0.1' '1.26.10.3')
        Check 'a floor on another Go line reads red, naming both' ($f.Count -eq 1 -and $f[0].Contains('1.26.10.3') -and $f[0].Contains('1.27.0.1')) ($f -join '; ')
        Check 'a missing floor reads red' ((ShapeFailures '1.26.10.4' '').Count -eq 1) ((ShapeFailures '1.26.10.4' '') -join '; ')
        Check 'a three-part floor reads red' ((ShapeFailures '1.26.10.4' '1.26.10').Count -eq 1) ((ShapeFailures '1.26.10.4' '1.26.10') -join '; ')
        Check 'the full check refuses a floor above the release too' ((FloorFailures '1.26.10.4' '1.26.10.5' '1.26.10.3' '1.26.10.3' @()).Count -eq 1) ((FloorFailures '1.26.10.4' '1.26.10.5' '1.26.10.3' '1.26.10.3' @()) -join '; ')

        # push-nuget reads the floor from the go.lib it packed, which is what ships.
        Write-Host 'the floor is read from a packed go.lib'
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $nupkg = Join-Path $work 'go.lib.1.26.10.9.nupkg'
        $zip = [System.IO.Compression.ZipFile]::Open($nupkg, 'Create')
        try {
            $writer = New-Object System.IO.StreamWriter($zip.CreateEntry('buildTransitive/go.lib.targets').Open())
            try { $writer.Write('<Project><PropertyGroup><GoBreakFloor>1.26.10.7</GoBreakFloor></PropertyGroup></Project>') } finally { $writer.Dispose() }
        }
        finally { $zip.Dispose() }
        Check 'a packed go.lib states its floor' ((Get-GoBreakFloorFromPackage $nupkg) -ceq '1.26.10.7') "$(Get-GoBreakFloorFromPackage $nupkg)"
    }

    # The floor read from the consumer's side (Test-GoPackFloor): a pack is consumed with the go.lib it ships, whose
    # targets fail the build for a go.* package below its floor, a prerelease counting as its release. Release-smoke
    # 43000314806 packed 1.26.10.3-ci.<run> beside a floor of 1.26.10.4 and every consumer build failed GO2CS3002.
    Write-Host 'a pack passes the floor of the go.lib it ships'
    $packFloorExported = [bool](Get-Command Test-GoPackFloor -ErrorAction SilentlyContinue)
    Check 'the module exports Test-GoPackFloor' $packFloorExported 'not exported'
    if ($packFloorExported) {
        function Pack([string]$Version, [string[]]$Ids) { @($Ids | ForEach-Object { [pscustomobject]@{ Id = $_; Version = $Version } }) }
        function PackFloorFailures([object[]]$Packages, [string]$Floor) { @(Test-GoPackFloor -Packages $Packages -Floor $Floor) }
        $rehearsal = Pack '1.26.10.4-ci.7' @('go.lib', 'go.cmp')
        Check 'a rehearsal of the release the floor names passes it' ((PackFloorFailures $rehearsal '1.26.10.4').Count -eq 0) ((PackFloorFailures $rehearsal '1.26.10.4') -join '; ')
        Check 'a release at its floor passes it' ((PackFloorFailures (Pack '1.26.10.4' @('go.lib')) '1.26.10.4').Count -eq 0) ((PackFloorFailures (Pack '1.26.10.4' @('go.lib')) '1.26.10.4') -join '; ')
        Check 'a pack above the floor passes it' ((PackFloorFailures (Pack '1.26.10.5-ci.1' @('go.lib')) '1.26.10.4').Count -eq 0) ((PackFloorFailures (Pack '1.26.10.5-ci.1' @('go.lib')) '1.26.10.4') -join '; ')
        $f = @(PackFloorFailures (Pack '1.26.10.3-ci.43000314806' @('go.lib', 'go.cmp')) '1.26.10.4')
        Check 'a pack labelled with the last-published build reads red, naming its packages, its version, the release it reads as and the floor' (
            $f.Count -eq 1 -and $f[0].Contains('go.cmp, go.lib') -and $f[0].Contains('packed at 1.26.10.3-ci.43000314806') -and
            $f[0].Contains('reads as 1.26.10.3,') -and $f[0].Contains('<GoBreakFloor> 1.26.10.4') -and $f[0].Contains('GO2CS3002')) ($f -join '; ')
        $f = @(PackFloorFailures (Pack '1.26.10.3' @('go.a', 'go.b', 'go.c', 'go.d', 'go.e')) '1.26.10.4')
        Check 'past three packages the rest are counted' ($f.Count -eq 1 -and $f[0].Contains('go.a, go.b, go.c and 2 more are packed at 1.26.10.3')) ($f -join '; ')
        $f = @(PackFloorFailures (@(Pack '1.26.10.4-ci.1' @('go.lib')) + @(Pack '1.26.10.3' @('go.bufio'))) '1.26.10.4')
        Check 'only the versions below the floor are named' ($f.Count -eq 1 -and $f[0].StartsWith('pack floor: go.bufio is packed at 1.26.10.3,')) ($f -join '; ')
        Check 'a package outside go.* is not read' ((PackFloorFailures (Pack '1.0.0' @('nugetgo.example')) '1.26.10.4').Count -eq 0) ((PackFloorFailures (Pack '1.0.0' @('nugetgo.example')) '1.26.10.4') -join '; ')
        Check 'go.* is matched as go.lib.targets matches it, ignoring case' ((PackFloorFailures (Pack '1.26.10.3' @('Go.Cmp')) '1.26.10.4').Count -eq 1) 'Go.Cmp was not read'
        Check 'a version that does not parse counts as below' ((PackFloorFailures (Pack 'unknown' @('go.lib')) '1.26.10.4').Count -eq 1) 'it passed'
        Check 'a floor that does not parse reads red' ((PackFloorFailures $rehearsal '').Count -eq 1 -and (PackFloorFailures $rehearsal 'x').Count -eq 1) 'it passed'
    }

    # A MODULE'S BASELINE BELOW THE BREAK FLOOR (W-ng-apicompat, COORD 20261119T230653Z, option A). The 1.26.11.1 wave
    # rebuilds every module on go.* 1.26.11.1, and the guard compared each with its previous revision, built on
    # 1.26.10.3: hashset rev 6 refused on 56 CP0002 (every method moved to its type's holder class) and uuid rev 4 on
    # 65 CP0002 and 4 CP0001. go.lib 1.26.11.1's floor refuses that baseline to every consumer (GO2CS3002), so its
    # surface binds nobody: a baseline whose go.lib range starts below the CURRENT floor is reported and not compared.
    # A baseline at the floor is compared and refuses as before, and a go.lib range that cannot be read refuses.
    Write-Host 'a module baseline built below the break floor is reported, not compared; at the floor it is compared'
    $baselineFloor = Get-Command Test-GoApiCompatBaselineFloor -ErrorAction SilentlyContinue
    Check 'the module exports Test-GoApiCompatBaselineFloor' ([bool]$baselineFloor) 'not exported'
    function Nuspec([string[]]$Dependencies) {
        $deps = ($Dependencies | ForEach-Object { "<dependency $_ exclude=`"Build,Analyzers`" />" }) -join ''
        # The comma keeps the byte[] whole: a function's output is enumerated, and New-Package reads only a byte[] as bytes.
        ,[System.Text.Encoding]::UTF8.GetBytes("<?xml version=`"1.0`" encoding=`"utf-8`"?><package xmlns=`"http://schemas.microsoft.com/packaging/2013/05/nuspec.xsd`"><metadata><id>fixture.widget</id><version>1.0.300.2</version><dependencies><group targetFramework=`"net10.0`">$deps</group></dependencies></metadata></package>")
    }
    function FloorPackage([string]$Name, [string[]]$Dependencies) {
        New-Package $Name @{ $lib = 'widget-base.dll'; 'fixture.widget.nuspec' = (Nuspec $Dependencies) }
    }
    function BaselineFloor([string]$Package, [string]$Floor) {
        if (-not $baselineFloor) { return [pscustomobject]@{ Skip = $false; Line = $null; Failure = '<no Test-GoApiCompatBaselineFloor>' } }
        Test-GoApiCompatBaselineFloor -Baseline $Package -BaselineVersion '1.0.300.2' -Floor $Floor
    }
    function Compared($r) { -not $r.Skip -and -not $r.Failure }
    function Refused($r, [string]$fragment) { -not $r.Skip -and $r.Failure -and $r.Failure.Contains($fragment) }
    $below = FloorPackage 'floor-below' @('id="go.fmt" version="[1.26.11.1, 1.27.0)"', 'id="go.lib" version="[1.26.10.3, 1.27.0)"')
    $atFloor = FloorPackage 'floor-at' @('id="go.lib" version="[1.26.11.1, 1.27.0)"')

    $r = BaselineFloor $below '1.26.11.1'
    Check 'a baseline built on go.* 1.26.10.3 is skipped under the floor 1.26.11.1' ($r.Skip -and -not $r.Failure) "skip $($r.Skip); $($r.Failure)"
    Check 'the skip line names the baseline, the floor and the go.lib range, and says it was not compared' (
        $r.Line -ceq 'baseline 1.0.300.2 built below the break floor 1.26.11.1 (go.lib [1.26.10.3, 1.27.0)): not compared (reported, not gated)') "$($r.Line)"
    Check 'the floor reads go.lib, not the first go.* dependency' ($r.Line -and $r.Line.Contains('[1.26.10.3,')) "$($r.Line)"
    $r = BaselineFloor $atFloor '1.26.11.1'
    Check 'a baseline built at the floor is compared' (Compared $r) "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-above' @('id="go.lib" version="[1.26.11.2, 1.27.0)"')) '1.26.11.1'
    Check 'a baseline built above the floor is compared' (Compared $r) "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-pre' @('id="go.lib" version="[1.26.11.1-ci.4, 1.27.0)"')) '1.26.11.1'
    Check 'a prerelease lower bound reads as its release, as go.lib.targets reads it: at the floor, compared' (Compared $r) "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-bare' @('id="go.lib" version="1.26.10.3"')) '1.26.11.1'
    Check 'a bare minimum version is an inclusive lower bound: below the floor, skipped' ($r.Skip -and -not $r.Failure) "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-case' @('id="Go.Lib" version="[1.26.10.3, 1.27.0)"')) '1.26.11.1'
    Check 'the go.lib id is matched ignoring case, as NuGet matches ids' ($r.Skip -and -not $r.Failure) "skip $($r.Skip); $($r.Failure)"

    Write-Host 'THE NEGATIVE CONTROL: an at-floor baseline is compared, and a planted removal still refuses'
    $plantedRemoval = New-Package 'floor-internal' @{ $lib = 'widget-internal.dll' }
    $r = Compare-Fixture $atFloor $plantedRemoval $null
    Check 'the at-floor baseline against a member made internal reads red, naming it' (
        $r.Failures.Count -eq 1 -and $r.Failures[0].Contains('Fixture.Widget.Instance') -and $r.Failures[0].Contains('CP0002') -and $r.Compared -eq 1) "compared $($r.Compared); $($r.Failures -join '; ')"
    $r = Compare-Fixture $atFloor $atFloor $null
    Check 'restored, it reads green' ($r.Failures.Count -eq 0 -and $r.Compared -eq 1) "compared $($r.Compared); $($r.Failures -join '; ')"

    Write-Host 'a baseline the floor cannot read refuses, never skips'
    $r = BaselineFloor (FloorPackage 'floor-nolib' @('id="go.fmt" version="[1.26.10.3, 1.27.0)"')) '1.26.11.1'
    Check 'a nuspec with no go.lib dependency refuses' (Refused $r 'no go.lib dependency') "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-excl' @('id="go.lib" version="(1.26.10.3, 1.27.0)"')) '1.26.11.1'
    Check 'an exclusive lower bound refuses' (Refused $r '(1.26.10.3, 1.27.0)') "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-garbled' @('id="go.lib" version="latest"')) '1.26.11.1'
    Check 'a range that does not parse refuses' (Refused $r "'latest'") "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-noversion' @('id="go.lib"')) '1.26.11.1'
    Check 'a go.lib dependency with no version refuses' (Refused $r "''") "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (FloorPackage 'floor-two' @('id="go.lib" version="[1.26.11.1, 1.27.0)"', 'id="go.lib" version="junk"')) '1.26.11.1'
    Check 'one unreadable go.lib range among several refuses' (Refused $r "'junk'") "skip $($r.Skip); $($r.Failure)"
    $r = BaselineFloor (New-Package 'floor-nonuspec' @{ $lib = 'widget-base.dll' }) '1.26.11.1'
    Check 'a baseline with no nuspec refuses' (Refused $r 'nuspec') "skip $($r.Skip); $($r.Failure)"
    foreach ($bad in @('', '1.26.11', 'x')) {
        $r = BaselineFloor $below $bad
        Check "a floor of '$bad' refuses, never skips" (Refused $r 'break floor') "skip $($r.Skip); $($r.Failure)"
    }

    Write-Host 'the guard and the module pack run it'
    $guardTakesFloor = (Get-Command Invoke-GoApiCompatGuard).Parameters.ContainsKey('BreakFloor')
    Check 'the guard takes the break floor from its caller' $guardTakesFloor 'Invoke-GoApiCompatGuard has no -BreakFloor'
    $floorAt = $module.IndexOf('Test-GoApiCompatBaselineFloor -Baseline')
    $compareAt = $module.IndexOf('$result = Test-GoApiCompatPackage')
    Check 'the guard judges the baseline against the floor before it compares' ($floorAt -ge 0 -and $compareAt -gt $floorAt) "floor at $floorAt, compare at $compareAt"
    Check 'the guard returns the baselines it did not compare' ($module.Contains('BelowFloor = @($belowFloor)')) 'no BelowFloor in the result'
    $packText = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/tools/nugetgo/nugetgo-pack.ps1'))
    Check 'nugetgo-pack.ps1 reads the floor from the go.lib it restored' ($packText -match '\$breakFloor = Get-GoBreakFloor ') 'no floor read'
    Check 'nugetgo-pack.ps1 passes the floor to the guard' ($packText -match 'Invoke-GoApiCompatGuard [^\r\n]*-BreakFloor \$breakFloor') 'no -BreakFloor'
    Check 'nugetgo-pack.ps1 reports a baseline below the floor' ($packText.Contains('$apiCompat.BelowFloor')) 'no report'
    $pushText = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/push-nuget.ps1'))
    Check 'push-nuget.ps1 (the standard library) does not pass -BreakFloor: a go.* break is held by its suppressions' (-not $pushText.Contains('-BreakFloor')) 'push-nuget.ps1 passes -BreakFloor'
    $repackText = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/tools/nugetgo/Invoke-NugetgoRepack.ps1'))
    Check 'Invoke-NugetgoRepack.ps1 passes -ApiCompatSuppressions to the pack' ($repackText -match "packArgs \+= @\('-ApiCompatSuppressions', \`$ApiCompatSuppressions\)") 'no pass-through'

    Write-Host 'the feed is asked again before the guard gives up on it'
    # PowerShell 7 references the whole framework by default; Windows PowerShell has to be given the HTTP client.
    $references = @{}
    if ($PSVersionTable.PSVersion.Major -lt 6) { $references.ReferencedAssemblies = 'System.Net.Http' }
    Add-Type @references -TypeDefinition @'
using System.Collections.Generic;
using System.Net;
using System.Net.Http;
using System.Threading;
using System.Threading.Tasks;

// Answers each request with the next scripted status: 0 is a request that fails, 200 carries Body.
public sealed class ScriptedFeed : HttpMessageHandler
{
    public readonly Queue<int> Statuses = new Queue<int>();
    public readonly List<string> Requests = new List<string>();
    public byte[] Body = new byte[0];

    protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken cancel)
    {
        bool uncached = request.Headers.CacheControl != null && request.Headers.CacheControl.NoCache;
        Requests.Add(request.RequestUri.AbsolutePath + (uncached ? " no-cache" : ""));
        int status = Statuses.Dequeue();
        if (status == 0) throw new HttpRequestException("the connection was reset");
        return Task.FromResult(new HttpResponseMessage((HttpStatusCode)status) { Content = new ByteArrayContent(status == 200 ? Body : new byte[0]) });
    }
}
'@
    $guardModule = Get-Module GoApiCompat
    $pauses = @(& $guardModule { $script:GoNuGetFeedRetryPauses })
    Check 'the guard asks five times, with a pause before each repeat' ($pauses.Count -eq 4 -and -not ($pauses | Where-Object { $_ -le 0 })) "pauses: $($pauses -join ', ')"
    & $guardModule { $script:GoNuGetFeedRetryPauses = @(0, 0, 0, 0) }
    try {
        # Runs $Ask against a feed that answers $Statuses in turn; returns what it answered or threw, and the feed.
        function Ask-Feed([int[]]$Statuses, [scriptblock]$Ask) {
            $feed = New-Object ScriptedFeed
            foreach ($status in $Statuses) { $feed.Statuses.Enqueue($status) }
            $feed.Body = [System.Text.Encoding]::UTF8.GetBytes('{"versions":["1.26.11.1","1.26.12.2"]}')
            $client = New-Object System.Net.Http.HttpClient $feed
            $answer = $null; $threw = ''
            try { $answer = @(& $Ask $client) } catch { $threw = "$_" }
            finally { $client.Dispose() }
            [pscustomobject]@{ Answer = $answer; Threw = $threw; Feed = $feed }
        }
        $list = { param($client) Get-GoApiCompatPublishedVersions $client 'https://feed.test/' 'go.Fmt' 3>$null }

        $r = Ask-Feed @(200) $list
        Check 'a version list that answers is asked for once' (($r.Answer -join ' ') -ceq '1.26.11.1 1.26.12.2' -and ($r.Feed.Requests -join ', ') -ceq '/go.fmt/index.json') "answered '$($r.Answer -join ' ')' $($r.Threw); requests: $($r.Feed.Requests -join ', ')"
        $r = Ask-Feed @(304, 200) $list
        Check 'a 304 is asked again, uncached, and the list is read' (($r.Answer -join ' ') -ceq '1.26.11.1 1.26.12.2' -and ($r.Feed.Requests -join ', ') -ceq '/go.fmt/index.json, /go.fmt/index.json no-cache') "answered '$($r.Answer -join ' ')' $($r.Threw); requests: $($r.Feed.Requests -join ', ')"
        $r = Ask-Feed @(0, 503, 429, 0, 200) $list
        Check 'so are a dropped connection, a 503 and a 429, to the fifth try' (($r.Answer -join ' ') -ceq '1.26.11.1 1.26.12.2' -and $r.Feed.Requests.Count -eq 5) "answered '$($r.Answer -join ' ')' $($r.Threw); $($r.Feed.Requests.Count) requests"
        $r = Ask-Feed @(404) $list
        Check 'a 404 is an answer: an id never published lists nothing, on the first try' ($r.Threw -ceq '' -and $r.Answer.Count -eq 0 -and $r.Feed.Requests.Count -eq 1) "answered '$($r.Answer -join ' ')' $($r.Threw); $($r.Feed.Requests.Count) requests"
        $r = Ask-Feed @(304, 304, 304, 304, 304) $list
        Check 'a feed that never answers still stops the pack, naming the id and the status' ($r.Threw.Contains('go.Fmt') -and $r.Threw.EndsWith('answered 304') -and $r.Feed.Requests.Count -eq 5) "$($r.Threw); $($r.Feed.Requests.Count) requests"
        $r = Ask-Feed @(0, 0, 0, 0, 0) $list
        Check 'and so does one that never connects' ($r.Threw.Contains('the connection was reset') -and $r.Feed.Requests.Count -eq 5) "$($r.Threw); $($r.Feed.Requests.Count) requests"

        $cache = Join-Path $work 'retry-baselines'
        $r = Ask-Feed @(304, 200) { param($client) Save-GoApiCompatBaseline $client 'https://feed.test/' 'go.Fmt' '1.26.12.2' $cache 3>$null }
        Check 'a baseline package is downloaded again the same way' ($r.Threw -ceq '' -and (Test-Path -LiteralPath (Join-Path $cache 'go.fmt.1.26.12.2.nupkg')) -and $r.Feed.Requests.Count -eq 2) "$($r.Threw); $($r.Feed.Requests.Count) requests"
    }
    finally { & $guardModule { param($pauses) $script:GoNuGetFeedRetryPauses = $pauses } $pauses }

    Write-Host 'the release path runs it'
    $push = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/push-nuget.ps1'))
    Check 'push-nuget.ps1 restores the pinned tool' ($push.Contains('Initialize-GoApiCompatTool')) 'no restore call'
    Check 'push-nuget.ps1 runs the guard over the merged packages' ($push.Contains('Invoke-GoApiCompatGuard')) 'no guard call'
    Check 'push-nuget.ps1 finds suppression files through the directory map' ($push.Contains('Get-GoApiCompatSuppressionMap')) 'no map call'
    Check 'push-nuget.ps1 refuses a suppression file that names no packed package' ($push.Contains('names no packed package')) 'no orphan check'
    Check 'push-nuget.ps1 checks the break floor after the guard' ($push.Contains('Test-GoBreakFloor ')) 'no floor check'
    $shapeAt = $push.IndexOf('Test-GoBreakFloorShape')
    $verifyExitAt = $push.IndexOf('if ($VerifyOnly) {')
    Check 'push-nuget.ps1 checks the floor''s baseline-free cases before -VerifyOnly exits' ($shapeAt -ge 0 -and $verifyExitAt -ge 0 -and $shapeAt -lt $verifyExitAt) "shape check at $shapeAt, -VerifyOnly exit at $verifyExitAt"
    Check 'push-nuget.ps1 reads the floor from the packed go.lib' ($push -match '\$breakFloor = Get-GoBreakFloorFromPackage') 'the floor is not read from the packed go.lib'
    Check 'push-nuget.ps1 compares a pack-only run with what its release would follow' ($push -match '-ReleaseVersion \$guardReleaseVersion' -and $push -match '\$guardReleaseVersion = if \(\$dryRun\) \{ \$wouldBeVersion \} else \{ \$fullVersion \}') 'the guard is not given the would-be version'
    $packFloorAt = $push.IndexOf('Test-GoPackFloor -Packages')
    $floorReadAt = $push.IndexOf('$breakFloor = Get-GoBreakFloorFromPackage')
    $pushGateAt = $push.IndexOf('# --- Push gate')
    Check 'push-nuget.ps1 checks every packed package against the floor of the go.lib it ships, before the push gate' (
        $floorReadAt -ge 0 -and $packFloorAt -gt $floorReadAt -and $packFloorAt -lt $pushGateAt -and $push -match 'Test-GoPackFloor -Packages .*-Floor \$breakFloor') "floor read at $floorReadAt, pack floor at $packFloorAt, push gate at $pushGateAt"
    Check 'push-nuget.ps1 packs a -VersionSuffix rehearsal as a prerelease of the release it rehearses' (
        $push -match '\$packVersion = if \(\$VersionSuffix\) \{ "\$wouldBeVersion-\$VersionSuffix" \} else \{ \$fullVersion \}') 'a rehearsal is not packed at the would-be version'
    $pack = [System.IO.File]::ReadAllText((Join-Path $repoRoot 'src/tools/nugetgo/nugetgo-pack.ps1'))
    Check 'nugetgo-pack.ps1 compares a module with its previous revision' ($pack.Contains('Invoke-GoApiCompatGuard')) 'no guard call'
}
finally {
    Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Host "ran $ran, failed $failed"
exit $failed
