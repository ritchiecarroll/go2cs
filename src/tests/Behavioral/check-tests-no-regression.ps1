<#
.SYNOPSIS
    TESTS-CNR: the -tests twin of check-no-regression.ps1. Re-convert every validated row's Go tests
    and fail on any difference from the COMMITTED -tests emission. No build, no run.

.DESCRIPTION
    Nothing else ever reads the committed -tests bytes. run-validated-sweep.ps1 runs
    `-tests -test-action all`, which RE-CONVERTS each row before building it; the os-matrix census
    globs src/core/*.csproj and drops *.tests.csproj; deploy-core.ps1 excludes them; the roster tools
    only COUNT them; neither solution lists one; and check-no-regression.ps1 covers the -stdlib
    production emission alone. So a converter change that alters -tests emission left the committed
    *_test.cs stale with no red anywhere: reflect's abi_test.cs was found that way by hand (G,
    2026-12-10, TestReflectMakeFuncCallABI). This script is the gate that reads them.

    SCOPE: every directory under src/core holding a tracked *.tests.csproj, which is the release
    census's tests.csproj identity: the roster's banked rows plus the exclusion rows that keep
    artifacts. The reconciliation against docs/ValidatedTestPackages.md is printed. Each tracked test
    file lives in one of those directories (measured at the cut: 0 outside).

    COMPARED, per row, non-recursively (a sub-directory is another package): *_test.cs,
    package_test_info.cs, package_info_internal_test.cs, go2cs_test_host.cs and *.tests.csproj,
    CR-stripped, against the committed blob. NOT compared: *.cs.auto review siblings (a regen never
    refreshes them), build output, manifests and run reports, and the HAND-OWNED test files: the
    *_impl_test.cs companions and any file carrying a whole-file [module: GoManualConversion]. Those stay
    in place during the convert (the converter reads their declarations) and are never a verdict.

    A PRODUCTION file the -tests convert rewrites is CNR's verdict, not this one: it is printed on its
    own PRODUCTION line and does not fail this gate, so neither gate owns the other's diff. That scan is
    advisory and covers only a row's top-level files that existed before the convert: a production file
    rewritten in a sub-directory (an L3 <goos>/ folder) or newly emitted is never listed; CNR owns that verdict.

    METHOD (G's design note, COORD-accepted 2026-12-10):
      1. The seed is `git archive HEAD` of src/core plus src/version.props, extracted into a fresh
         scratch root OUTSIDE the repository. So the comparison side is exactly the committed bytes,
         whatever sweep dirt the working tree carries, and nothing is ever written into the tree
         (safety floor 2). One run, one root (floor 1): the root is created new and refused if it exists.
      2. The converter is built from this tree's src/go2cs, so a seat measures its own change.
      3. Per row: snapshot the committed in-scope files, DELETE the generated ones from the seed row
         (the converter skips writing a file whose bytes are unchanged, so only a pre-clean shows a
         file that is no longer emitted), then `go2cs -tests -test-action convert -platforms <flavour>`.
      4. FAIL on: a content diff (DIFF, naming row, file and the first differing line), a file emitted
         but not tracked (UNTRACKED), a file tracked but no longer emitted (NOT-EMITTED), and a convert
         that did not fully regenerate the row (NOT-MEASURED: non-zero exit, "did not fully
         type-check", "visit file error" -- CNR's own markers).
      Unconditional: there is no up-to-date skip (safety floor 10).

    FLAVOUR, not host: the committed -tests emission is windows/amd64 (caa099bc4e step 3a), and a
    convert takes -platforms, so every row is checked at the flavour it was emitted at on any host. A
    row emitted at another flavour goes in $RowFlavours below. GOROOT is `go env GOROOT` as printed.

    The DIFF/UNTRACKED/NOT-EMITTED list it writes (-ReportPath) is also a TEST-REGEN's sizing.

    PROBE-CACHE HAZARD (until the T34 seat PROBE-CACHE-SILENT-DROP lands): the -tests convert takes its
    stack-append hints (the `new stackAppend<T>(...)` buffers) from the escape probe, whose Go build
    cache is the per-user probe cache (go2cs/probe-cache under the user cache directory) unless
    GO2CS_PROBE_CACHE or -probe-cache names another. A bad entry there makes the probe report no
    qualifying site SILENTLY: the convert exits 0 with no warning, and this gate then reads a wholesale
    red of stack-append lines that belongs to the box, not the tree (H, 2026-12-11, at 5fbef45921: 124
    DIFF in 48 rows on the default cache; 0 in 243 rows with a fresh one, same binary). So when
    GO2CS_PROBE_CACHE is unset this run uses <SeedRoot>/probe-cache, created fresh with the root and
    removed with it: every box converts on an empty cache, as the green run did, at the cost of a cold
    probe per run (P3's nit 1, ruled by COORD 2026-12-11). A GO2CS_PROBE_CACHE the caller set is used as
    given; treat any red made only of stack-append lines there as the cache until shown otherwise. The
    run passes its choice to the convert as -probe-cache and never writes the variable, so a second run
    in the same session starts from the caller's environment, not the first run's deleted root (P3's
    nit on 7286ebcc6c, ruled by COORD 2026-12-11).

.PARAMETER Rows
    DIAGNOSTIC: check only these rows (exact package paths, e.g. reflect,net/http). A filtered run is
    not the gate, and says so on its verdict line.

.PARAMETER InjectByte
    NEGATIVE CONTROL (safety floor 13) without a tracked-file edit: 'row|file' flips one byte of that
    committed file's snapshot in memory before the compare. Exactly that row and file must be named.

.PARAMETER SeedRoot
    The scratch root to create (must not exist, must be outside the repository). Default: a new
    directory under the system temp (RUNNER_TEMP on a hosted runner).

.PARAMETER KeepSeed
    Leave the seed root in place afterwards (default: removed after a run that reached its verdict).

.PARAMETER ReportPath
    Where to write the failure list. Default: tests-cnr-report.txt beside the seed root.

.EXAMPLE
    pwsh -NoProfile -File check-tests-no-regression.ps1
    pwsh -NoProfile -File check-tests-no-regression.ps1 -Rows reflect -InjectByte 'reflect|type_test.cs'
#>
[CmdletBinding()]
param(
    [string[]] $Rows = @(),
    [string] $InjectByte = '',
    [string] $SeedRoot = '',
    [switch] $KeepSeed,
    [string] $ReportPath = ''
)

$ErrorActionPreference = 'Stop'

if ($PSVersionTable.PSVersion.Major -lt 7) {
    Write-Host ("check-tests-no-regression.ps1 needs PowerShell 7 (pwsh); this is PowerShell {0}." -f $PSVersionTable.PSVersion) -ForegroundColor Red
    exit 2
}

# The flavour each row's committed -tests emission was converted at. Every row today is windows/amd64;
# a row banked and emitted at another flavour is listed here, and is still converted on any host.
$DefaultFlavour = 'windows/amd64'
$RowFlavours = @{}

foreach ($tool in 'git', 'go') {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        Write-Host "check-tests-no-regression.ps1: '$tool' is not on PATH; nothing was converted." -ForegroundColor Red
        exit 2
    }
}

$repoRoot = (& git -C $PSScriptRoot rev-parse --show-toplevel).Trim()
if ($LASTEXITCODE -ne 0 -or -not $repoRoot) { Write-Host 'Not inside a git work tree.' -ForegroundColor Red; exit 2 }
$repoRoot = [System.IO.Path]::GetFullPath($repoRoot)
$head = (& git -C $repoRoot rev-parse HEAD).Trim()

$goroot = (& go env GOROOT).Trim()
if (-not $goroot -or -not (Test-Path (Join-Path $goroot 'src'))) { Write-Host "GOROOT '$goroot' has no src." -ForegroundColor Red; exit 2 }

# ---- the scratch root: new, outside the repository ------------------------------------------------
if (-not $SeedRoot) {
    $tempBase = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [System.IO.Path]::GetTempPath() }
    $SeedRoot = Join-Path $tempBase ("go2cs-tests-cnr-{0}-{1}" -f $head.Substring(0, 10), [System.Diagnostics.Process]::GetCurrentProcess().Id)
}
$SeedRoot = [System.IO.Path]::GetFullPath($SeedRoot)
$sep = [System.IO.Path]::DirectorySeparatorChar
if ($SeedRoot.StartsWith($repoRoot.TrimEnd($sep) + $sep, [System.StringComparison]::OrdinalIgnoreCase) -or $SeedRoot -ieq $repoRoot) {
    Write-Host "SeedRoot $SeedRoot is inside the repository; the twin never converts into the tree." -ForegroundColor Red
    exit 2
}
if (Test-Path $SeedRoot) {
    Write-Host "SeedRoot $SeedRoot already exists; one run, one root (refusing to convert into it)." -ForegroundColor Red
    exit 2
}
if (-not $ReportPath) { $ReportPath = "$SeedRoot-report.txt" }

$seedSrc = Join-Path $SeedRoot 'src'
$seedCore = Join-Path $seedSrc 'core'
[void](New-Item -ItemType Directory -Path $seedSrc -Force)

Write-Host "==> TESTS-CNR at $head" -ForegroundColor Cyan
Write-Host "    GOROOT $goroot"
Write-Host "    seed   $SeedRoot (git archive HEAD: src/core, src/version.props)"

# The probe cache (PROBE-CACHE HAZARD above): a fresh one under the root unless the caller named one.
# Passed as -probe-cache, never written to $env: the caller's session is left as it was.
if (-not $env:GO2CS_PROBE_CACHE) {
    $probeCache = Join-Path $SeedRoot 'probe-cache'
    [void](New-Item -ItemType Directory -Path $probeCache -Force)
    Write-Host "    probe  $probeCache (fresh, removed with the root)"
}
else {
    $probeCache = $env:GO2CS_PROBE_CACHE
    Write-Host "    probe  $probeCache (GO2CS_PROBE_CACHE, as given)"
}

# ---- 1. seed from the committed tree -------------------------------------------------------------
$archive = Join-Path $SeedRoot 'seed.tar'
& git -C $repoRoot archive --format=tar -o $archive HEAD src/core src/version.props
if ($LASTEXITCODE -ne 0) { throw "git archive failed ($LASTEXITCODE)" }
# .NET's own reader rather than a `tar` on PATH: a GNU tar (git-bash's) reads 'C:' as a remote host.
[System.Formats.Tar.TarFile]::ExtractToDirectory($archive, $SeedRoot, $false)
Remove-Item -LiteralPath $archive

$trackedCs = @(& git -C $repoRoot ls-files -- 'src/core/*.cs').Count
$seededCs = @(Get-ChildItem $seedCore -Recurse -File -Filter '*.cs').Count
if ($seededCs -ne $trackedCs) { throw "seed holds $seededCs .cs files where HEAD tracks $trackedCs" }
Write-Host "    seeded $seededCs .cs (= tracked)"

# ---- 2. the converter, from this tree ------------------------------------------------------------
$exeName = if ($IsWindows) { 'go2cs.exe' } else { 'go2cs' }
$go2csExe = Join-Path $SeedRoot $exeName
Push-Location (Join-Path $repoRoot 'src/go2cs')
try {
    & go build -o $go2csExe .
    if ($LASTEXITCODE -ne 0) { throw "go build failed ($LASTEXITCODE)" }
}
finally { Pop-Location }

# ---- the rows ------------------------------------------------------------------------------------
$allRows = @(& git -C $repoRoot ls-files -- 'src/core/*.tests.csproj' |
    ForEach-Object { ($_ -replace '^src/core/', '') -replace '/[^/]+$', '' } | Sort-Object -Unique)

. (Join-Path $repoRoot 'src/_roster.ps1')
$rosterPath = Join-Path $repoRoot 'docs/ValidatedTestPackages.md'
$banked = @(Get-ValidatedRosterRows -Path $rosterPath | ForEach-Object { $_.Package })
$excluded = @(Get-ExclusionLedgerRows -Path $rosterPath | ForEach-Object { $_.Package })
$bankedIn = @($allRows | Where-Object { $_ -in $banked }).Count
$excludedIn = @($allRows | Where-Object { $_ -in $excluded }).Count
$neither = @($allRows | Where-Object { $_ -notin $banked -and $_ -notin $excluded })
Write-Host ("    rows   {0} tracked .tests.csproj = {1} banked + {2} exclusion rows keeping artifacts + {3} other{4}" -f `
    $allRows.Count, $bankedIn, $excludedIn, $neither.Count, $(if ($neither.Count) { " ($($neither -join ', '))" }))
$bankedNoArtifacts = @($banked | Where-Object { $_ -notin $allRows })
if ($bankedNoArtifacts.Count) { Write-Host "    SCOPE  banked rows with no tracked .tests.csproj: $($bankedNoArtifacts -join ', ')" -ForegroundColor Yellow }

# `pwsh -File ... -Rows a,b` passes ONE string; split it, so both spellings name the same rows.
$Rows = @($Rows | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
$filtered = $Rows.Count -gt 0
if ($filtered) {
    $unknown = @($Rows | Where-Object { $_ -notin $allRows })
    if ($unknown.Count) { Write-Host "-Rows names no tracked -tests row: $($unknown -join ', ')" -ForegroundColor Red; exit 2 }
    $rowsToRun = @($allRows | Where-Object { $_ -in $Rows })
}
else { $rowsToRun = $allRows }

$injectRow = ''; $injectFile = ''
if ($InjectByte) {
    $parts = $InjectByte.Split('|')
    if ($parts.Count -ne 2) { Write-Host "-InjectByte takes 'row|file'." -ForegroundColor Red; exit 2 }
    $injectRow, $injectFile = $parts
    if ($injectRow -notin $rowsToRun) { Write-Host "-InjectByte row '$injectRow' is not in this run." -ForegroundColor Red; exit 2 }
}

$inScope = '(_test\.cs|^package_test_info\.cs|^package_info_internal_test\.cs|^go2cs_test_host\.cs|\.tests\.csproj)$'

function Read-Stripped([string] $Path) {
    return [System.IO.File]::ReadAllText($Path).Replace("`r", '')
}

function Test-HandOwned([string] $Name, [string] $Text) {
    if ($Name -like '*_impl_test.cs') { return $true }
    return [regex]::IsMatch($Text, '(?m)^\[module:\s*(go\.)?GoManualConversion\]')
}

function Get-FirstDifference([string] $Committed, [string] $Emitted) {
    $a = $Committed.Split("`n"); $b = $Emitted.Split("`n")
    $n = [Math]::Max($a.Count, $b.Count)
    for ($i = 0; $i -lt $n; $i++) {
        $x = if ($i -lt $a.Count) { $a[$i] } else { '<end of file>' }
        $y = if ($i -lt $b.Count) { $b[$i] } else { '<end of file>' }
        if ($x -cne $y) {
            $cut = { param($s) if ($s.Length -gt 140) { $s.Substring(0, 140) + '...' } else { $s } }
            return "line $($i + 1): committed '$(& $cut $x.Trim())' emitted '$(& $cut $y.Trim())'"
        }
    }
    return 'identical'
}

# ---- 3. convert and compare, one row at a time (never two conversions at once) -------------------
$failures = New-Object System.Collections.Generic.List[string]
$production = New-Object System.Collections.Generic.List[string]
$failedRows = New-Object System.Collections.Generic.HashSet[string]
$started = Get-Date
$index = 0

foreach ($row in $rowsToRun) {
    $index++
    $rowDir = Join-Path $seedCore $row
    $goDir = Join-Path $goroot "src/$row"
    $flavour = if ($RowFlavours.ContainsKey($row)) { $RowFlavours[$row] } else { $DefaultFlavour }

    # The committed side: every file in the row directory, read before the convert touches anything.
    $committed = @{}; $handOwned = @{}; $otherBefore = @{}
    foreach ($file in Get-ChildItem -LiteralPath $rowDir -File) {
        $text = Read-Stripped $file.FullName
        if ($file.Name -match $inScope) {
            if (Test-HandOwned $file.Name $text) { $handOwned[$file.Name] = $true; continue }
            $committed[$file.Name] = $text
        }
        elseif ($file.Name -notlike '*.cs.auto' -and ($file.Name -like '*.cs' -or $file.Name -like '*.csproj')) {
            $otherBefore[$file.Name] = $text
        }
    }
    if ($row -eq $injectRow) {
        if (-not $committed.ContainsKey($injectFile)) { throw "-InjectByte: row '$row' has no compared file '$injectFile'." }
        # A LETTER near the middle, so the DIFF line shows the flip (a trailing newline would print as identical).
        $t = $committed[$injectFile]
        $at = [int]($t.Length / 2)
        while ($at -lt $t.Length -and -not [char]::IsLetter($t[$at])) { $at++ }
        if ($at -ge $t.Length) { throw "-InjectByte: $row/$injectFile has no letter to flip after its midpoint." }
        $committed[$injectFile] = $t.Substring(0, $at) + [char]([int]$t[$at] -bxor 0x20) + $t.Substring($at + 1)
        Write-Host "    [control] flipped the case of one letter of $row/$injectFile's committed snapshot" -ForegroundColor Yellow
    }
    foreach ($name in $committed.Keys) { Remove-Item -LiteralPath (Join-Path $rowDir $name) }

    $rowStart = Get-Date
    $convertArgs = @('-tests', '-test-action', 'convert', '-platforms', $flavour, '-go2cspath', ($seedSrc + $sep), '-probe-cache', $probeCache, $goDir, $rowDir)
    $savedPref = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    $out = & $go2csExe @convertArgs 2>&1 | ForEach-Object { "$_" }
    $rc = $LASTEXITCODE
    $ErrorActionPreference = $savedPref
    $secs = [int]((Get-Date) - $rowStart).TotalSeconds

    $rowFailures = New-Object System.Collections.Generic.List[string]
    $markers = @($out | Where-Object { $_ -match 'did not fully type-check|visit file error' })
    if ($rc -ne 0 -or $markers.Count) {
        $why = if ($rc -ne 0) { "exit $rc" } else { $markers[0].Trim() }
        $rowFailures.Add("NOT-MEASURED $row`: the convert did not fully regenerate the row ($why)")
    }

    $emitted = @{}
    foreach ($file in Get-ChildItem -LiteralPath $rowDir -File) {
        if ($file.Name -match $inScope -and -not $handOwned.ContainsKey($file.Name)) { $emitted[$file.Name] = Read-Stripped $file.FullName }
        elseif ($otherBefore.ContainsKey($file.Name)) {
            $now = Read-Stripped $file.FullName
            if ($now -cne $otherBefore[$file.Name]) {
                $production.Add("PRODUCTION $row/$($file.Name) $(Get-FirstDifference $otherBefore[$file.Name] $now)")
            }
        }
    }
    foreach ($name in ($committed.Keys | Sort-Object)) {
        if (-not $emitted.ContainsKey($name)) { $rowFailures.Add("NOT-EMITTED $row/$name`: tracked, and this converter no longer emits it"); continue }
        if ($emitted[$name] -cne $committed[$name]) { $rowFailures.Add("DIFF $row/$name $(Get-FirstDifference $committed[$name] $emitted[$name])") }
    }
    foreach ($name in ($emitted.Keys | Sort-Object)) {
        if (-not $committed.ContainsKey($name)) { $rowFailures.Add("UNTRACKED $row/$name`: emitted, and not in the committed tree") }
    }

    $verdict = if ($rowFailures.Count) { 'FAIL' } else { 'ok' }
    Write-Host ("[{0}/{1}] {2,-4} {3} ({4} files, {5}s)" -f $index, $rowsToRun.Count, $verdict, $row, $committed.Count, $secs) -ForegroundColor $(if ($rowFailures.Count) { 'Red' } else { 'Gray' })
    foreach ($line in $rowFailures) { Write-Host "    $line" -ForegroundColor Red; $failures.Add($line) }
    if ($rowFailures.Count) { [void]$failedRows.Add($row) }
}

$elapsed = [int]((Get-Date) - $started).TotalSeconds

# ---- 4. the report and the verdict ---------------------------------------------------------------
$report = New-Object System.Collections.Generic.List[string]
$report.Add("TESTS-CNR $head rows=$($rowsToRun.Count)$(if ($filtered) { ' (FILTERED)' }) failed-rows=$($failedRows.Count) failures=$($failures.Count) production=$($production.Count) seconds=$elapsed")
foreach ($l in $failures) { $report.Add($l) }
foreach ($l in $production) { $report.Add($l) }
[System.IO.File]::WriteAllLines($ReportPath, [string[]]$report)

if ($production.Count) {
    Write-Host "==> PRODUCTION ($($production.Count)): the -tests convert rewrote production files; that is CNR's verdict, reported here, not failed:" -ForegroundColor Yellow
    foreach ($l in $production) { Write-Host "    $l" -ForegroundColor Yellow }
}

if (-not $KeepSeed) {
    # This run created the root (it refuses one that exists), so it removes it; never a drive or a root.
    $resolved = [System.IO.Path]::GetFullPath($SeedRoot)
    if ($resolved -ne [System.IO.Path]::GetPathRoot($resolved) -and (Test-Path (Join-Path $resolved 'src/core'))) {
        Remove-Item -LiteralPath $resolved -Recurse -Force -ErrorAction SilentlyContinue
    }
}

Write-Host "    report $ReportPath"
$scopeNote = if ($filtered) { " -- FILTERED to $($rowsToRun.Count) row(s): a diagnostic, not the gate" } else { '' }
if ($failures.Count) {
    Write-Host ("==> TESTS-CNR REGRESSION: {0} failure(s) in {1} of {2} row(s) ({3}s){4}" -f $failures.Count, $failedRows.Count, $rowsToRun.Count, $elapsed, $scopeNote) -ForegroundColor Red
    exit 1
}
Write-Host ("==> TESTS-CNR NO REGRESSION: the committed -tests emission is reproduced byte for byte (CR-stripped) in all {0} row(s) ({1}s){2}" -f $rowsToRun.Count, $elapsed, $scopeNote) -ForegroundColor Green
exit 0
