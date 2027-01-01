#Requires -Version 7
<#
.SYNOPSIS
    FULL-TRIM: publish the behavioral programs a full trim can break, with TrimMode=full, and compare each with Go. With
    -Mode go-only, the same reading of the trim every program gets by default. With -Mode all, that trim over every program
    of the suite, native only.

.DESCRIPTION
    go.lib and every converted project publish with TrimMode=partial: the trimmer removes unused code from the .NET framework
    and from golib and the go.* packages, which carry the IsTrimmable mark, and keeps the program's own code and every other
    library whole. That is -Mode go-only. A full trim also removes from those (-Mode full, the default of this script). Either
    way a Go method or a struct field that is reached only by reflection can disappear, and a program can then print something
    else than Go with no error. The behavioral suite builds and never publishes, so nothing read that. This script does; it
    is a reading, not a gate a seat has to pass.

    WHICH PROGRAMS. A project of src/tests/Behavioral whose Go files import reflect, an encoding/ package or a template
    package, or that print with %v or %T and declare a String, Error, Format or GoString method (the one shape known to
    have broken: docs/PLAN-golib-full-trim.md section 9.12, a named type printed as 17). -Mode go-only
    also takes every program marked for the platform of the run, and every one that starts a process through os/exec: that
    trim cuts the packages, and reflection inside them, a Windows callback's for one, does not show in the program's own
    files. A Native AOT program for Linux could not start a process at all. A program marked for another platform, or one the
    suite does not compare with Go, is skipped and listed by name. -Mode all takes every program the suite compares, some 1,800:
    for hosted machines, in many parts, before a large release.

    THE MUST-PASS LIST ($mustPass in the script) is short. A program named there is in the plan of every mode, and a red
    arm of it fails the run even when it is red with the packages whole too, so that the trim is not the cause.

    A program with an expected-output.txt is compared with that file, as BehavioralRunner does: its converted form stops on
    purpose where Go's goes on.

    PER PROGRAM, two publishes with the mode's trim: `jit` (self-contained, ILLink) and `native` (Native AOT); with -Mode all
    the native one alone. Each is run and compared as BehavioralRunner compares: exit code, all of stdout, the first line of stderr. A difference is run
    again on both sides, up to three times; agreement on a later try is GREEN-ON-RERUN, listed by name. An arm that stays
    red is published once more with TrimMode=partial and GoTrimPackages=false, which keeps golib and the go.* packages
    whole: red there too means that trimming converted code is not the cause. That publish is the same in both modes. A plain
    partial trim cannot be the comparison: since the packages carry the mark it IS the go-only trim.

    RESULTS ARE WRITTEN AS THEY COME: one line per arm, appended to results.tsv the moment it is known, so a job that is
    stopped still says what it read. No program starts after -DeadlineMinutes. A program of the plan with no line is
    counted NOT REACHED, by name, and never as green.

    -ProveRed first publishes one program against a golib whose keep marks for Go types are taken out
    (GoTypeRegistry.StructMembers), which must go RED, restores the file byte for byte, and publishes it again, which must
    go GREEN. A run whose proof fails is red whatever its other rows say.

    EXIT 0 only when nothing is red because of the trim, nothing on the must-pass list is red, everything was measured,
    and the proof, if asked for, held. Any other program that is red with the packages whole too is listed and does not
    fail the run.

.PARAMETER Mode
    full (default): TrimMode=full. go-only: TrimMode=partial, the default of a converted project. all: that trim, for every
    program that has an output to compare, under Native AOT only.

.PARAMETER Shard
    i/n: run the i-th of n parts of the plan (every n-th program, in ordinal name order). i,j/n runs those parts. Default 1/1.
    With -Merge it says which parts were asked for.

.PARAMETER Only
    Comma-separated project names: run these instead of a shard, whether or not the plan selects them.

.PARAMETER OutDir
    Where plan.tsv, results.tsv, summary.md and the logs of red arms go. Must be empty of a results.tsv.

.PARAMETER Merge
    Read no program: read every results.tsv below this folder against the plan, or against the parts of it that -Shard names,
    and write ONE summary to -OutDir.

.PARAMETER List
    Print the plan and stop.

.PARAMETER SelfTest
    Check the summary's rules on made-up rows and stop. repoguard's TestFullTrimSummarySelfTestPasses runs it.

.EXAMPLE
    pwsh ./check-full-trim.ps1 -Only DeepEqual,LocalTypeLift -OutDir D:/scratch/trim
#>
param(
    [ValidateSet('full', 'go-only', 'all')] [string] $Mode = 'full',
    [string] $Shard = '1/1',
    [string] $Only,
    [string] $OutDir,
    [string] $Goos = $(if ($env:GoTargetOS) { $env:GoTargetOS } elseif ($IsWindows) { 'windows' } elseif ($IsMacOS) { 'darwin' } else { 'linux' }),
    [string] $Goarch = $(if ([System.Runtime.InteropServices.RuntimeInformation]::ProcessArchitecture -eq 'Arm64') { 'arm64' } else { 'amd64' }),
    [int] $DeadlineMinutes = 265,
    [int] $PublishTimeoutMinutes = 40,
    [int] $RunTimeoutSeconds = 120,
    [int] $MaxCpu = [Environment]::ProcessorCount,
    [string] $ProofProgram = 'DeepEqual',
    [switch] $ProveRed,
    [string] $Merge,
    [switch] $List,
    [switch] $SelfTest
)

$ErrorActionPreference = 'Stop'
# The build takes the packages of this system, and without the variable those of Windows on any host.
if (-not $env:GoTargetOS) { $env:GoTargetOS = $Goos }
$behavioral = $PSScriptRoot
$src = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$fullArms = @(if ($Mode -ne 'all') { 'jit' }; 'native')
$proofArms = @('proof-red', 'proof-green')
$modeTrim = if ($Mode -eq 'full') { 'full' } else { 'partial' }
$modeName = if ($Mode -eq 'full') { 'the full trim' } else { 'the go-only trim' }
# Each guards a fault that only a published program shows and that the suite, which builds and never publishes, cannot
# see. Such a fault is not the trim's: it is red with the packages whole too, which for any other program is listed and
# passes. For these a red arm fails the run.
#   CrashDeferringFrames: Native AOT has no metadata token; golib asked for one while a deferred panic unwound, and the
#   program ended with InvalidOperationException (J584).
$mustPass = @('CrashDeferringFrames')

# ---------------------------------------------------------------------------------------------------------------------
# The plan: Name, Why, Skip. Read from the tree, so a program added tomorrow is in tomorrow's plan.
# ---------------------------------------------------------------------------------------------------------------------
function Get-Marked([string] $Info, [string] $Marker) {
    $m = [regex]::Match($Info, "(?m)^\s*\[(?:go\.)?$Marker\s*\(([^)]*)\)\]")
    if (-not $m.Success) { return @() }
    return @([regex]::Matches($m.Groups[1].Value, '"([^"]+)"') | ForEach-Object { $_.Groups[1].Value })
}

function Get-Plan {
    $names = [string[]] @(Get-ChildItem -LiteralPath $behavioral -Directory | Where-Object { Test-Path -LiteralPath (Join-Path $_.FullName "$($_.Name).csproj") } | ForEach-Object Name)
    [Array]::Sort($names, [StringComparer]::Ordinal)
    foreach ($name in $names) {
        $dir = Join-Path $behavioral $name
        $go = @(Get-ChildItem -LiteralPath $dir -Recurse -File -Filter '*.go' | ForEach-Object { [System.IO.File]::ReadAllText($_.FullName) }) -join "`n"
        if (-not $go) { continue }
        $infoFile = Join-Path $dir 'package_info.cs'
        $info = if (Test-Path -LiteralPath $infoFile) { [System.IO.File]::ReadAllText($infoFile) } else { '' }
        $os = @(Get-Marked $info 'GoPlatformExclusive')
        $why = @(
            if ($go -cmatch '"reflect"') { 'reflect' }
            if ($go -cmatch '"encoding/[a-z0-9]+"') { 'encoding' }
            if ($go -cmatch '"(text|html)/template"') { 'template' }
            if ($go -cmatch '%[+#]?v|%T' -and $go -cmatch '\) (String|Error|Format|GoString)\(') { 'print-method' }
            if ($Mode -eq 'go-only' -and $Goos -cin $os) { 'platform' }
            if ($Mode -eq 'go-only' -and $go -cmatch '"os/exec"') { 'exec' }
            if ($name -cin $mustPass) { 'must-pass' }
        )
        if ($why.Count -eq 0 -and $Mode -eq 'all') { $why = @('all') }
        if ($why.Count -eq 0) { continue }
        $arch = @(Get-Marked $info 'GoArchExclusive')
        $skip = if ($os.Count -gt 0 -and $Goos -cnotin $os) { "for $($os -join ', ') only" }
            elseif ($arch.Count -gt 0 -and $Goarch -cnotin $arch) { "for $($arch -join ', ') only" }
            elseif ($info -cnotmatch '(?m)^\s*\[(?:go\.)?GoTestMatchingConsoleOutput' -and -not (Test-Path -LiteralPath (Join-Path $dir 'expected-output.txt'))) { "the suite does not compare it with Go" }
            else { '' }
        [pscustomobject]@{ Name = $name; Why = $why -join ','; Skip = $skip }
    }
}

# The parts i,j of n: every n-th program from each. The skipped programs are dealt out apart from the others, so every part
# gets an equal share of the work.
function Select-Part([object[]] $Plan, [string] $Part) {
    if ($Part -notmatch '^([1-9][0-9]*(?:,[1-9][0-9]*)*)/([1-9][0-9]*)$') { throw "-Shard must be i/n or i,j/n; got '$Part'" }
    $count = [int] $Matches[2]
    $indexes = @($Matches[1].Split(',') | ForEach-Object { [int] $_ } | Sort-Object -Unique)
    if ($indexes[-1] -gt $count) { throw "-Shard must be i/n with 1 <= i <= n; got '$Part'" }
    foreach ($kind in @($Plan | Where-Object { -not $_.Skip }), @($Plan | Where-Object { $_.Skip })) {
        for ($i = 0; $i -lt $kind.Count; $i++) { if (($i % $count + 1) -in $indexes) { $kind[$i] } }
    }
}

function Short([string] $Text, [int] $Max = 160) {
    $t = ($Text -replace '\s+', ' ').Trim()
    if ($t.Length -gt $Max) { return $t.Substring(0, $Max) + '...' }
    return $t
}

# '' when the two runs agree as BehavioralRunner reads them, else what differs first.
function Compare-Runs($Cs, $Go) {
    if ($Cs.Code -ne $Go.Code) { return "exit $($Cs.Code), Go $($Go.Code); stderr: $(Short $Cs.Err)" }
    if ($Cs.Out -cne $Go.Out) {
        $a = $Cs.Out.Split("`n"); $b = $Go.Out.Split("`n")
        for ($i = 0; $i -lt [Math]::Max($a.Count, $b.Count); $i++) {
            if ($i -ge $a.Count -or $i -ge $b.Count -or $a[$i] -cne $b[$i]) { return "stdout line $($i + 1): '$(Short $a[$i] 70)', Go '$(Short $b[$i] 70)'" }
        }
    }
    if ($Cs.Err.Split("`n")[0] -cne $Go.Err.Split("`n")[0]) { return "stderr line 1: '$(Short $Cs.Err.Split("`n")[0] 70)', Go '$(Short $Go.Err.Split("`n")[0] 70)'" }
    return ''
}

# What a program with an expected-output.txt has in place of a run of Go: that text, exit 2, and a refusal of go2cs as the first
# line of stderr, whichever one it is.
function Get-ExpectedRun([string] $File, $Cs) {
    $first = $Cs.Err.Split("`n")[0]
    $refusal = if ($first.StartsWith('panic: go2cs:', [StringComparison]::Ordinal)) { $first } else { 'panic: go2cs: (a refusal)' }
    return [pscustomobject]@{ Code = 2; TimedOut = $false; Out = [System.Text.Encoding]::Latin1.GetString([System.IO.File]::ReadAllBytes($File)).Replace("`r", ''); Err = $refusal }
}

# ---------------------------------------------------------------------------------------------------------------------
# The summary: what the rows say about the plan. A row is Program, Arm, State, Seconds, MB, Detail.
# ---------------------------------------------------------------------------------------------------------------------
function Get-Summary([object[]] $Plan, [object[]] $Rows, [bool] $WantProof) {
    # The last row wins, so a rerun shard's reading replaces its first attempt's.
    $last = @{}
    foreach ($r in $Rows) { $last["$($r.Program)|$($r.Arm)"] = $r }

    $run = @($Plan | Where-Object { -not $_.Skip })
    $trim = @(); $both = @(); $must = @(); $unread = @(); $rerun = @(); $missing = @(); $green = @{}
    foreach ($arm in $fullArms) { $green[$arm] = 0 }

    foreach ($p in $run) {
        $reached = $true
        foreach ($arm in $fullArms) {
            $r = $last["$($p.Name)|$arm"]
            if (-not $r) { $reached = $false; continue }
            if ($r.State -in 'GREEN', 'GREEN-ON-RERUN') {
                $green[$arm]++
                if ($r.State -eq 'GREEN-ON-RERUN') { $rerun += "$($p.Name) $arm" }
                continue
            }
            if ($r.State -ne 'RED') { $unread += "$($p.Name) ${arm}: $($r.State) $($r.Detail)"; continue }
            if ($p.Name -cin $mustPass) { $must += "$($p.Name) ${arm}: $($r.Detail)" }
            $c = $last["$($p.Name)|$arm-whole"]
            if ($c -and $c.State -in 'GREEN', 'GREEN-ON-RERUN') { $trim += "$($p.Name) ${arm}: $($r.Detail)" }
            elseif ($c -and $c.State -eq 'RED') { $both += "$($p.Name) ${arm}: $($r.Detail)" }
            else { $unread += "$($p.Name) ${arm}: RED, and no reading with the packages whole says why ($($r.Detail))" }
        }
        if (-not $reached) { $missing += $p.Name }
    }

    $proof = if (-not $WantProof) { '' } else {
        $red = @($Rows | Where-Object { $_.Arm -eq 'proof-red' }) | Select-Object -Last 1
        $grn = @($Rows | Where-Object { $_.Arm -eq 'proof-green' }) | Select-Object -Last 1
        if ($red -and $grn -and $red.State -eq 'RED' -and $grn.State -eq 'GREEN') { "held: $($red.Program) went RED without the keep marks ($($red.Detail)) and GREEN with them" }
        else { "FAILED: without the keep marks $(if ($red) { "$($red.State) $($red.Detail)" } else { 'no reading' }), with them $(if ($grn) { "$($grn.State) $($grn.Detail)" } else { 'no reading' })" }
    }

    $ok = $trim.Count -eq 0 -and $must.Count -eq 0 -and $unread.Count -eq 0 -and $missing.Count -eq 0 -and ($green.Values | Measure-Object -Sum).Sum -gt 0 -and -not $proof.StartsWith('FAILED')
    $skipped = @($Plan | Where-Object { $_.Skip })
    $lines = @(
        "$(if ($ok) { 'PASS' } else { 'NOT PASSED' }): $($run.Count) programs to run; green with ${modeName}: $(@($fullArms | ForEach-Object { "$($green[$_]) $_" }) -join ', ')"
        "red because of ${modeName}: $($trim.Count); red with the packages whole too: $($both.Count); not measured: $($unread.Count); not reached: $($missing.Count); skipped: $($skipped.Count); red on the must-pass list: $($must.Count)"
        if ($WantProof) { "proof that the comparison can fail: $proof" }
        $must | ForEach-Object { "MUST PASS    $_" }
        $trim | ForEach-Object { "TRIM         $_" }
        $unread | ForEach-Object { "NOT MEASURED $_" }
        $both | ForEach-Object { "NOT THE TRIM $_" }
        $rerun | ForEach-Object { "ON A RERUN   $_" }
        if ($missing.Count) { "NOT REACHED  $($missing -join ', ')" }
        $skipped | ForEach-Object { "SKIPPED      $($_.Name): $($_.Skip)" }
    )
    return [pscustomobject]@{ Ok = $ok; Lines = [string[]] $lines }
}

if ($SelfTest) {
    $fail = 0
    function Row($p, $a, $s, $d = '') { [pscustomobject]@{ Program = $p; Arm = $a; State = $s; Seconds = '1'; MB = '1'; Detail = $d } }
    function Plan([string[]] $n) { $n | ForEach-Object { [pscustomobject]@{ Name = $_; Why = 'reflect'; Skip = '' } } }
    function Check([string] $what, $plan, $rows, [bool] $proof, [bool] $ok, [string] $has) {
        $s = Get-Summary @($plan) @($rows) $proof
        if ($s.Ok -ne $ok -or -not (($s.Lines -join "`n").Contains($has))) { Write-Host "FAIL $what`n  want ok=$ok and '$has', got ok=$($s.Ok)`n  $($s.Lines -join "`n  ")"; $script:fail++ } else { Write-Host "ok   $what" }
    }
    $g = @((Row 'A' 'jit' 'GREEN'), (Row 'A' 'native' 'GREEN'))
    $proved = @((Row 'P' 'proof-red' 'RED' 'exit 2'), (Row 'P' 'proof-green' 'GREEN'))
    Check 'every program green' (Plan 'A') $g $false $true 'PASS: 1 programs'
    Check 'a program with no row is not reached' (Plan 'A', 'B') $g $false $false 'NOT REACHED  B'
    Check 'a program with one of its two arms is not reached' (Plan 'A') @($g[0]) $false $false 'NOT REACHED  A'
    Check 'no rows at all is not green' (Plan 'A') @() $false $false 'not reached: 1'
    Check 'an empty plan is not green' @() @() $false $false 'NOT PASSED'
    Check 'red in the trim, green with the packages whole: the trim' (Plan 'A') @($g[0], (Row 'A' 'native' 'RED' 'stdout'), (Row 'A' 'native-whole' 'GREEN')) $false $false 'TRIM         A native: stdout'
    Check 'red in both: not the trim, and listed' (Plan 'A') @($g[0], (Row 'A' 'native' 'RED' 'stdout'), (Row 'A' 'native-whole' 'RED')) $false $true 'NOT THE TRIM A native: stdout'
    $mustPass = @('M')
    $m = @((Row 'M' 'jit' 'GREEN'), (Row 'M' 'native' 'RED' 'stdout'), (Row 'M' 'native-whole' 'RED'))
    Check 'a must-pass program red with the packages whole too fails the run' (Plan 'A', 'M') ($g + $m) $false $false 'MUST PASS    M native: stdout'
    Check 'a green must-pass program passes' (Plan 'M') @((Row 'M' 'jit' 'GREEN'), (Row 'M' 'native' 'GREEN')) $false $true 'must-pass list: 0'
    Check 'nothing green is not a pass: the build itself is wrong' (Plan 'A') @('jit', 'jit-whole', 'native', 'native-whole' | ForEach-Object { Row 'A' $_ 'RED' 'exit 2' }) $false $false 'NOT PASSED'
    Check 'red with no reading of the packages whole is not measured' (Plan 'A') @($g[0], (Row 'A' 'native' 'RED' 'stdout')) $false $false 'NOT MEASURED A native: RED'
    Check 'a publish with the packages whole that timed out answers nothing' (Plan 'A') @($g[0], (Row 'A' 'native' 'RED' 'x'), (Row 'A' 'native-whole' 'TIMEOUT')) $false $false 'NOT MEASURED A native: RED'
    Check 'a timeout is not measured' (Plan 'A') @($g[0], (Row 'A' 'native' 'TIMEOUT' 'publish')) $false $false 'NOT MEASURED A native: TIMEOUT publish'
    Check 'green on a rerun is green, and named' (Plan 'A') @($g[0], (Row 'A' 'native' 'GREEN-ON-RERUN')) $false $true 'ON A RERUN   A native'
    Check 'a later attempt replaces an earlier one' (Plan 'A') @((Row 'A' 'jit' 'TIMEOUT'), $g[0], $g[1]) $false $true 'PASS'
    Check 'the proof held' (Plan 'A') ($g + $proved) $true $true 'held: P went RED'
    Check 'a proof that stayed green fails the run' (Plan 'A') ($g + @((Row 'P' 'proof-red' 'GREEN'), $proved[1])) $true $false 'FAILED: without the keep marks GREEN'
    Check 'a proof that was not read fails the run' (Plan 'A') $g $true $false 'FAILED: without the keep marks no reading'
    Check 'a proof that did not go green again fails the run' (Plan 'A') ($g + @($proved[0], (Row 'P' 'proof-green' 'RED' 'x'))) $true $false 'with them RED x'
    Check 'a skipped program is named, not run' @((Plan 'A'), [pscustomobject]@{ Name = 'L'; Why = 'reflect'; Skip = 'for linux only' }) $g $false $true 'SKIPPED      L: for linux only'
    function Same([string] $what, [string] $got, [string] $want) {
        if ($got -cne $want) { Write-Host "FAIL $what`n  want '$want', got '$got'"; $script:fail++ } else { Write-Host "ok   $what" }
    }
    $five = @(Plan 'A', 'B', 'C', 'D', 'E')
    Same 'a part is every n-th program' (@(Select-Part $five '2/3') | ForEach-Object Name) 'B E'
    Same 'two parts are both, each program once' (@(Select-Part $five '3,1,3/3') | ForEach-Object Name) 'A C D'
    Same 'the parts together are the plan' @(1..3 | ForEach-Object { Select-Part $five "$_/3" }).Count '5'
    foreach ($bad in '4/3', '1,4/3', '0/3', '1,/3', 'all') {
        $refused = try { [void] (Select-Part $five $bad); 'no' } catch { 'yes' }
        Same "part $bad is refused" $refused 'yes'
    }
    $file = [System.IO.Path]::GetTempFileName()
    try {
        [System.IO.File]::WriteAllText($file, "one`r`n")
        function Expected([int] $code, [string] $out, [string] $err) { $cs = [pscustomobject]@{ Code = $code; Out = $out; Err = $err }; Compare-Runs $cs (Get-ExpectedRun $file $cs) }
        Same 'the expected output and a refusal agree' (Expected 2 "one`n" "panic: go2cs: x`nmore") ''
        Same 'another output differs' ((Expected 2 "two`n" 'panic: go2cs: x') -like 'stdout line 1*') 'True'
        Same 'another panic differs' ((Expected 2 "one`n" 'panic: y') -like 'stderr line 1*') 'True'
        Same 'a program that went on differs' ((Expected 0 "one`n" '') -like 'exit 0*') 'True'
    }
    finally { Remove-Item -LiteralPath $file -Force }
    $fullArms = @('native')
    Check 'with -Mode all the native arm is the whole reading' (Plan 'A') @($g[1]) $false $true 'green with the full trim: 1 native'
    Check 'with -Mode all a program without it is not reached' (Plan 'A') @($g[0]) $false $false 'NOT REACHED  A'
    if ($fail) { Write-Host "check-full-trim self-test: $fail FAILED"; exit 1 }
    Write-Host 'check-full-trim self-test: all passed'
    exit 0
}

$plan = @(Get-Plan)
if ($Only) {
    $asked = @($Only.Split(',') | ForEach-Object { $_.Trim() } | Where-Object { $_ })
    $unknown = @($asked | Where-Object { -not (Test-Path -LiteralPath (Join-Path $behavioral "$_/$_.csproj")) })
    if ($unknown.Count) { throw "no such behavioral project: $($unknown -join ', ')" }
    $mine = @($asked | ForEach-Object { [pscustomobject]@{ Name = $_; Why = 'asked for'; Skip = '' } })
}
else { $mine = @(Select-Part $plan $Shard) }

if ($List) {
    $mine | ForEach-Object { "$($_.Name)`t$($_.Why)`t$($_.Skip)" }
    Write-Host "$(@($mine | Where-Object { -not $_.Skip }).Count) to run, $(@($mine | Where-Object { $_.Skip }).Count) skipped"
    exit 0
}

if (-not $OutDir) { throw '-OutDir is required' }
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$OutDir = (Resolve-Path $OutDir).Path
$planFile = Join-Path $OutDir 'plan.tsv'
$resultFile = Join-Path $OutDir 'results.tsv'
$utf8 = [System.Text.UTF8Encoding]::new($false)

function Read-Rows([string[]] $Files) {
    foreach ($f in $Files) {
        foreach ($line in [System.IO.File]::ReadAllLines($f)) {
            $c = $line.Split("`t")
            if ($c.Count -eq 6 -and $c[0] -ne 'program') { [pscustomobject]@{ Program = $c[0]; Arm = $c[1]; State = $c[2]; Seconds = $c[3]; MB = $c[4]; Detail = $c[5] } }
        }
    }
}

function Complete-Run([object[]] $Plan, [object[]] $Rows, [bool] $WantProof) {
    $s = Get-Summary $Plan $Rows $WantProof
    [System.IO.File]::WriteAllLines((Join-Path $OutDir 'summary.md'), $s.Lines, $utf8)
    Write-Host ''
    $s.Lines | ForEach-Object { Write-Host $_ }
    exit $(if ($s.Ok) { 0 } else { 1 })
}

if ($Merge) {
    # A rerun shard's folder ends in its attempt number, so by name its rows come last and win.
    $files = @(Get-ChildItem -LiteralPath $Merge -Recurse -File -Filter 'results.tsv' | Sort-Object FullName | ForEach-Object FullName)
    Write-Host "$($files.Count) results file(s) under $Merge"
    Complete-Run $mine @(Read-Rows $files) $true
}

if (Test-Path -LiteralPath $resultFile) { throw "$resultFile exists: give each run its own -OutDir" }
[System.IO.File]::WriteAllLines($planFile, [string[]] @($mine | ForEach-Object { "$($_.Name)`t$($_.Why)`t$($_.Skip)" }), $utf8)
[System.IO.File]::WriteAllText($resultFile, "program`tarm`tstate`tseconds`tmb`tdetail`n", $utf8)
$started = [System.Diagnostics.Stopwatch]::StartNew()
$rid = "$(@{ windows = 'win'; linux = 'linux'; darwin = 'osx' }[$Goos])-$(@{ amd64 = 'x64'; arm64 = 'arm64' }[$Goarch])"
$exe = if ($IsWindows) { '.exe' } else { '' }
$work = Join-Path ([System.IO.Path]::GetTempPath()) "full-trim-$([guid]::NewGuid().ToString('N').Substring(0, 8))"
New-Item -ItemType Directory -Path $work | Out-Null

# The Native AOT link step calls vswhere.exe by name; the hosted image and a lane box keep it in the installer's folder.
if ($IsWindows) { $env:PATH = "$(Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio\Installer');$env:PATH" }
$env:MSBUILDDISABLENODEREUSE = '1'; $env:DOTNET_CLI_TELEMETRY_OPTOUT = '1'; $env:DOTNET_NOLOGO = '1'

# Runs one process with a time limit. Out and Err are its bytes less every CR, as Latin-1 text, so a comparison is of bytes.
function Invoke-Process([string] $File, [string[]] $Arguments, [string] $Dir, [int] $Seconds) {
    $info = [System.Diagnostics.ProcessStartInfo]::new($File)
    foreach ($a in $Arguments) { $info.ArgumentList.Add($a) }
    $info.WorkingDirectory = $Dir; $info.UseShellExecute = $false; $info.CreateNoWindow = $true
    $info.RedirectStandardOutput = $true; $info.RedirectStandardError = $true
    $p = [System.Diagnostics.Process]::Start($info)
    $o = [System.IO.MemoryStream]::new(); $e = [System.IO.MemoryStream]::new()
    $copy = @($p.StandardOutput.BaseStream.CopyToAsync($o), $p.StandardError.BaseStream.CopyToAsync($e))
    $timedOut = -not $p.WaitForExit($Seconds * 1000)
    if ($timedOut) { try { $p.Kill($true) } catch { } ; [void] $p.WaitForExit(5000) }
    # A grandchild that outlives the program can hold a pipe open; five seconds is then the most it gets.
    [void] [System.Threading.Tasks.Task]::WaitAll($copy, 5000)
    $text = { param($s) [System.Text.Encoding]::Latin1.GetString($s.ToArray()).Replace("`r", '') }
    return [pscustomobject]@{ Code = $(if ($timedOut) { -1 } else { $p.ExitCode }); TimedOut = $timedOut; Out = & $text $o; Err = & $text $e }
}

function Write-Row([string] $Program, [string] $Arm, [string] $State, [double] $Seconds, [double] $MB, [string] $Detail) {
    $row = @($Program, $Arm, $State, $Seconds.ToString('0'), $MB.ToString('0.0', [cultureinfo]::InvariantCulture), (Short $Detail 300)) -join "`t"
    [System.IO.File]::AppendAllText($resultFile, "$row`n", $utf8)
    Write-Host "[$([int] $started.Elapsed.TotalMinutes) min] $($row.Replace("`t", '  '))"
}

# Publishes one arm, runs it, compares it, writes its row and returns the state. TrimMode reaches the build as a global
# property, which wins over the project's own partial; Native AOT is asked for by project name (src/Directory.Build.targets,
# GoAotFor), because a global PublishAot reaches the netstandard2.0 generator project and fails it.
function Measure-Arm([string] $Name, [string] $Arm, [string] $GoExe, [bool] $Native, [bool] $Whole) {
    $dir = Join-Path $behavioral $Name
    $out = Join-Path $work "$Name-$Arm"
    $expected = Join-Path $dir 'expected-output.txt'
    $log = Join-Path $OutDir "$Name-$Arm.log"
    $arguments = @('publish', (Join-Path $dir "$Name.csproj"), '-c', 'Release', '-r', $rid, "-m:$MaxCpu", '-nologo', '-o', $out,
        '-p:UseSharedCompilation=false', "-p:go2csPath=$($src.Replace('\', '/'))/", "-p:TrimMode=$(if ($Whole) { 'partial' } else { $modeTrim })") +
        $(if ($Whole) { '-p:GoTrimPackages=false' }) +
        $(if ($Native) { "-p:GoAotFor=$Name", '-p:IlcFoldIdenticalMethodBodies=false', '-p:NativeDebugSymbols=false' } else { '--self-contained', 'true' })
    # ILLink runs again only when a file it reads is newer than its last output, and a property is not a file. So after the
    # trimmed publish this one would take over the trimmed assemblies and read that program a second time (run 52024785469,
    # DefinedPointerStorageReinterpret: 96.2 MB in both arms).
    if ($Whole) { Remove-Output $Name }
    $watch = [System.Diagnostics.Stopwatch]::StartNew()
    $left = [int] (($DeadlineMinutes + 20) * 60 - $started.Elapsed.TotalSeconds)
    $p = Invoke-Process 'dotnet' $arguments $dir ([Math]::Max(60, [Math]::Min($PublishTimeoutMinutes * 60, $left)))
    $seconds = $watch.Elapsed.TotalSeconds
    $bin = Join-Path $out "$Name$exe"
    $mb = 0; $state = ''; $detail = ''
    if ($p.TimedOut) { $state = 'TIMEOUT'; $detail = "publish, after $([int] $seconds) s" }
    elseif ($p.Code -ne 0 -or -not (Test-Path -LiteralPath $bin)) {
        $state = 'RED'
        $detail = "publish exit $($p.Code): $(@($p.Out.Split("`n") | Where-Object { $_ -match '\berror\b.*:' }) | Select-Object -First 1)"
    }
    else {
        $mb = if ($Native) { (Get-Item -LiteralPath $bin).Length / 1e6 } else { (Get-ChildItem -LiteralPath $out -Recurse -File | Measure-Object Length -Sum).Sum / 1e6 }
        for ($try = 1; $try -le 3; $try++) {
            $cs = Invoke-Process $bin @() $behavioral $RunTimeoutSeconds
            $go = if (Test-Path -LiteralPath $expected) { Get-ExpectedRun $expected $cs } else { Invoke-Process $GoExe @() $behavioral $RunTimeoutSeconds }
            if ($cs.TimedOut -or $go.TimedOut) { $state = 'TIMEOUT'; $detail = "run, after $RunTimeoutSeconds s ($(if ($go.TimedOut) { 'Go' } else { 'C#' }) side)"; break }
            $difference = Compare-Runs $cs $go
            if (-not $difference) { $state = if ($try -eq 1) { 'GREEN' } else { 'GREEN-ON-RERUN' }; if ($try -gt 1) { $detail = "try ${try}; before: $detail" }; break }
            $state = 'RED'; $detail = $difference
        }
    }
    if ($state -ne 'GREEN') {
        $text = "==== publish exit $($p.Code)`n$($p.Out)`n$($p.Err)"
        if ($cs) { $text += "`n==== C# exit $($cs.Code)`n$($cs.Out)`n---- stderr`n$($cs.Err)`n==== Go exit $($go.Code)`n$($go.Out)`n---- stderr`n$($go.Err)" }
        [System.IO.File]::WriteAllText($log, $text, [System.Text.Encoding]::Latin1)
    }
    Write-Row $Name $Arm $state $seconds $mb $detail
    Remove-Item -LiteralPath $out -Recurse -Force -ErrorAction SilentlyContinue
    return $state
}

function Get-GoExe([string] $Name) {
    $goExe = Join-Path $work "$Name-go$exe"
    $b = Invoke-Process 'go' @('build', '-o', $goExe, '.') (Join-Path $behavioral $Name) 600
    if ($b.Code -eq 0) { return $goExe }
    foreach ($arm in $fullArms) { Write-Row $Name $arm 'NO-GO-SIDE' 0 0 "go build exit $($b.Code): $($b.Err)" }
    return ''
}

# A native publish leaves hundreds of megabytes in the project's own bin and obj; the packages it was built from stay.
function Remove-Output([string] $Name) {
    foreach ($d in 'bin', 'obj') { Remove-Item -LiteralPath (Join-Path $behavioral "$Name/$d") -Recurse -Force -ErrorAction SilentlyContinue }
}

try {
    if ($ProveRed) {
        $marks = Join-Path $src 'core/golib/GoTypeRegistry.cs'
        $original = [System.IO.File]::ReadAllBytes($marks)
        $pattern = '(public const DynamicallyAccessedMemberTypes StructMembers =)[^;]*;'
        $text = $utf8.GetString($original)
        if ([regex]::Matches($text, $pattern).Count -ne 1) { throw "${marks}: want one StructMembers constant to take out for the proof" }
        $goExe = Get-GoExe $ProofProgram
        if (-not $goExe) { throw "no Go side for the proof program $ProofProgram" }
        try {
            [System.IO.File]::WriteAllBytes($marks, $utf8.GetBytes([regex]::Replace($text, $pattern, '$1 DynamicallyAccessedMemberTypes.None;')))
            [void] (Measure-Arm $ProofProgram 'proof-red' $goExe $true $false)
        }
        finally { [System.IO.File]::WriteAllBytes($marks, $original) }
        Remove-Output $ProofProgram
        [void] (Measure-Arm $ProofProgram 'proof-green' $goExe $true $false)
        Remove-Output $ProofProgram
    }

    foreach ($p in @($mine | Where-Object { -not $_.Skip })) {
        if ($started.Elapsed.TotalMinutes -ge $DeadlineMinutes) { Write-Host "the $DeadlineMinutes-minute deadline has passed: no further program starts"; break }
        $goExe = Get-GoExe $p.Name
        if (-not $goExe) { continue }
        foreach ($arm in $fullArms) {
            $native = $arm -eq 'native'
            if ((Measure-Arm $p.Name $arm $goExe $native $false) -eq 'RED') { [void] (Measure-Arm $p.Name "$arm-whole" $goExe $native $true) }
        }
        Remove-Output $p.Name
        Remove-Item -LiteralPath $goExe -Force -ErrorAction SilentlyContinue
    }
}
finally { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }

Complete-Run $mine @(Read-Rows @($resultFile)) ([bool] $ProveRed)
