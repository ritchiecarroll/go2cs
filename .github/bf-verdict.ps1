<#
.SYNOPSIS
    behavioral-full's shards and their one verdict: what each shard records, and the job that reads all of them.

.DESCRIPTION
    behavioral-full runs the whole behavioral enumeration in slices (BehavioralRunner --slice i/n), and since the
    bf-shard seat each slice is its own job on its own runner (os-matrix.yml, plan: $bfShards). This script has both
    halves of that, so the format one half writes is the format the other half reads, and -SelfTest proves both.

    -Shard (each shard job, at the end of its step): reads the shard's three logs -- the unsliced `--list`, the
    `--list --slice i/n`, and the slice run itself -- and writes three files into -OutDir:
        list-all.txt    the measurable enumeration, one name a line, as this host discovered it;
        list-slice.txt  this shard's slice of it;
        result.json     the run's exit code, its SLICE header, its verdict line and its failing projects.
    result.json is written LAST, so a shard killed before it finished (a job timeout runs the always() upload, and
    that artifact then holds the lists without a result) reads as killed, never as a pass.

    -Verdict (one job per run): expects every shard the plan's matrix names. It is RED, naming the shard, when a shard
    is red, when a shard left no result (killed or timed out), when the shard's job concluded other than success, or
    when the partition is not proven: every shard's unsliced list must be identical, the slices disjoint, and their
    union, in shard order, that list row for row. It never MASKS a red. A red shard whose every failing project is
    the known Go-side host fatal (golang/go#81238: exit 4, "exception dispatched below goroutine stack bottom" on
    Go's stderr, or by name its stdout variant) is NAMED as that, so a reader can tell a rerun from a regression, and
    it stays red.

    What a shard runs, compares and asserts is BehavioralRunner's and unchanged; this only splits and reassembles.

.NOTES
    A rerun of failed jobs uploads under a new attempt suffix (-a<attempt>); the verdict reads each shard's LATEST
    attempt, so a shard that was rerun green replaces its red, and a shard that was not rerun keeps its result.
#>
[CmdletBinding(DefaultParameterSetName = 'Verdict')]
param(
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [switch] $Shard,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [string] $OutDir,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [string] $ListAllLog,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [string] $ListSliceLog,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [string] $RunLog,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [int] $RunExit,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [string] $Goos,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [string] $Rid,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [int] $Index,
    [Parameter(ParameterSetName = 'Shard', Mandatory)] [int] $Count,

    # The plan job's matrix JSON (needs.plan.outputs.matrix); the entries carrying `shard` are the expected shards.
    [Parameter(ParameterSetName = 'Verdict', Mandatory)] [string] $MatrixJson,
    # A directory holding one sub-directory per downloaded shard artifact (bf-shard-<goos>-<rid>-<i>of<n>-a<attempt>).
    [Parameter(ParameterSetName = 'Verdict', Mandatory)] [string] $ShardRoot,
    # The run's jobs (GET .../actions/runs/{id}/jobs?filter=latest), as a file. Optional: without it, job conclusions
    # are not read, and a shard is judged by its own result alone.
    [Parameter(ParameterSetName = 'Verdict')] [string] $JobsJson,
    # Where the verdict's markdown goes (the job summary); stdout always gets it too.
    [Parameter(ParameterSetName = 'Verdict')] [string] $SummaryPath,

    [Parameter(ParameterSetName = 'SelfTest', Mandatory)] [switch] $SelfTest
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

# The known Go-side host fatal (CIMatrix.md, behavioral-full): golang/go#81238, windows/amd64 exception recovery
# writing below a goroutine stack, which go1.26.12 turned from silent heap corruption into this throw (rooted by P6,
# 2026-12-13; the 1.26 backport is golang/go#82977, so the Go 1.26.13 pin retires this naming). A host that has it
# fails the same programs every time -- each takes a hardware fault on a goroutine -- and the runner's roster shows
# it in one of two shapes. The usual one, matched by its text: the Go side exits 4 with this stderr line.
$script:HostFatalPattern = '^exit code mismatch: C# (-?\d+) vs Go 4 -- C# stderr: .*; Go stderr: "fatal error: exception dispatched below goroutine stack bottom"$'
$script:HostFatalIssue = 'golang/go#81238'
# The other, matched by NAME: a program whose child process's stderr reaches its own stdout, so the fatal shows only
# as a stdout mismatch, and the roster does not quote stdout. Bare, that message is any regression's message, so a
# program here counts only in a shard where at least one program shows the text-matched signature: the host is then
# proven to have the fault.
$script:HostFatalStdoutVariant = @{ 'PanicWhilePrintingPanic' = 'stdout mismatch C# vs Go' }

# The names a `BehavioralRunner --list` printed: the lines after its MODE line up to "(N projects)", checked against N.
function Get-ListedNames([string[]] $Lines) {
    $mode = -1
    for ($k = 0; $k -lt $Lines.Count; $k++) { if ($Lines[$k] -match '^MODE ') { $mode = $k; break } }
    if ($mode -lt 0) { throw 'the --list output has no MODE line: the runner did not reach the enumeration' }

    $names = [System.Collections.Generic.List[string]]::new()
    for ($k = $mode + 1; $k -lt $Lines.Count; $k++) {
        $line = $Lines[$k].TrimEnd()
        if ($line -eq '') { continue }
        if ($line -match '^\((\d+) projects\)$') {
            if ([int]$Matches[1] -ne $names.Count) { throw "the --list output says $($Matches[1]) projects and lists $($names.Count)" }
            return , $names.ToArray()
        }
        if ($line -notmatch '^[A-Za-z0-9_.-]+$') { throw "the --list output has a line that is not a project name: '$line'" }
        $names.Add($line)
    }
    throw 'the --list output has no "(N projects)" line: it was cut short'
}

# The failing-project roster of a runner summary: "  Name [Phase,...]" then its "      message" lines.
function Get-FailingProjects([string[]] $Lines) {
    $out = [System.Collections.Generic.List[object]]::new()
    $in = $false
    $current = $null
    foreach ($raw in $Lines) {
        $line = $raw.TrimEnd()
        if ($line -match '^---- \d+ failing project\(s\) ----$') { $in = $true; continue }
        if (-not $in) { continue }
        if ($line -eq '' -or $line -match '^---- ') { $in = $false; $current = $null; continue }
        if ($line -match '^      (.*)$' -and $current) { $current.messages += $Matches[1]; continue }
        if ($line -match '^  (\S+) \[([^\]]*)\]$') {
            $current = [pscustomobject]@{ name = $Matches[1]; phases = $Matches[2]; messages = @() }
            $out.Add($current)
        }
    }
    return , $out.ToArray()
}

# True when a shard's red is the known Go-side host fatal and nothing else: every failing project failed Output only,
# with the text-matched signature or, by name, the stdout variant; at least one shows the text; and the run reported
# no unmeasured project and no Go build problem.
function Test-KnownHostFatal($Result) {
    if ($Result.exit -eq 0 -or @($Result.failing).Count -eq 0) { return $false }
    if ($Result.notMeasured -or $Result.goBuildProblems) { return $false }
    $byText = 0
    foreach ($p in @($Result.failing)) {
        if ($p.phases -ne 'Output' -or @($p.messages).Count -eq 0) { return $false }
        if (@($p.messages | Where-Object { $_ -notmatch $script:HostFatalPattern }).Count -eq 0) { $byText++; continue }
        $variant = $script:HostFatalStdoutVariant[$p.name]
        if ($variant -and @($p.messages).Count -eq 1 -and $p.messages[0] -ceq $variant) { continue }
        return $false
    }
    return $byText -gt 0
}

# The failing programs a known host fatal matched by NAME (the stdout variant), for the verdict to say so.
function Get-HostFatalByName($Result) {
    return @(@($Result.failing) | Where-Object {
        @($_.messages | Where-Object { $_ -notmatch $script:HostFatalPattern }).Count -gt 0 } | ForEach-Object { $_.name })
}

function Read-Lines([string] $Path) {
    if (-not (Test-Path -LiteralPath $Path)) { return @() }
    return @(Get-Content -LiteralPath $Path)
}

function Write-ShardResult {
    param([string] $OutDir, [string[]] $ListAll, [string[]] $ListSlice, [string[]] $Run, [int] $RunExit,
          [string] $Goos, [string] $Rid, [int] $Index, [int] $Count)

    New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
    $problems = [System.Collections.Generic.List[string]]::new()

    # The lists first: they exist even when the run below did not get far, and the verdict proves the partition from them.
    try { $all = Get-ListedNames $ListAll; Set-Content -LiteralPath (Join-Path $OutDir 'list-all.txt') -Value $all -Encoding utf8 }
    catch { $problems.Add("unsliced --list: $($_.Exception.Message)"); $all = $null }
    try { $slice = Get-ListedNames $ListSlice; Set-Content -LiteralPath (Join-Path $OutDir 'list-slice.txt') -Value $slice -Encoding utf8 }
    catch { $problems.Add("--list --slice $Index/$($Count): $($_.Exception.Message)"); $slice = $null }

    $size = $null; $measurable = $null
    $hdr = $Run | Select-String -Pattern '^SLICE (\d+)/(\d+): (\d+) of (\d+) measurable' | Select-Object -First 1
    if (-not $hdr) { $problems.Add("the run printed no SLICE header: it did not reach the enumeration") }
    else {
        $g = $hdr.Matches[0].Groups
        if ([int]$g[1].Value -ne $Index -or [int]$g[2].Value -ne $Count) { $problems.Add("the run's SLICE header is $($g[1].Value)/$($g[2].Value), this shard is $Index/$Count") }
        $size = [int]$g[3].Value; $measurable = [int]$g[4].Value
        # The run and the lists must describe the same slice of the same enumeration.
        if ($null -ne $slice -and $slice.Count -ne $size) { $problems.Add("the run measured $size projects and --list --slice names $($slice.Count)") }
        if ($null -ne $all -and $all.Count -ne $measurable) { $problems.Add("the run says $measurable measurable and the unsliced --list names $($all.Count)") }
    }

    $verdict = $Run | Where-Object { $_ -match '^(PASS|FAIL)\b.*\(\d[\d,]* projects, ' } | Select-Object -Last 1
    $result = [ordered]@{
        goos            = $Goos
        rid             = $Rid
        shard           = $Index
        shards          = $Count
        exit            = $RunExit
        size            = $size
        measurable      = $measurable
        verdict         = if ($verdict) { "$verdict".Trim() } else { $null }
        # NOT @(...): the function returns its array whole (the comma operator), and @() would nest it one level
        # deeper, so result.json's failing would be [[...]] and every per-program read would see an array.
        failing         = Get-FailingProjects $Run
        notMeasured     = [bool]($Run | Where-Object { $_ -match '^---- \d+ project\(s\) NOT MEASURED ----$' })
        goBuildProblems = [bool]($Run | Where-Object { $_ -match '^---- \d+ Go build problem\(s\)' })
        problems        = @($problems)
    }
    # LAST: a shard killed before this line leaves lists and no result, and reads as killed.
    $result | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $OutDir 'result.json') -Encoding utf8
    return [pscustomobject]$result
}

# One shard's line in the verdict, and whether it is red.
function Get-ShardLine($Key, $Index, $Count, $Result, $JobConclusion) {
    $label = "shard $Index/$Count"
    if ($null -eq $Result) {
        $job = if ($JobConclusion) { "job $JobConclusion" } else { 'job conclusion not read' }
        return @{ red = $true; line = "- $label **RED** -- no result artifact ($job): killed or timed out before it finished; rerun this shard" }
    }
    if (@($Result.problems).Count -gt 0) {
        return @{ red = $true; line = "- $label **RED** -- $(@($Result.problems) -join '; ')" }
    }
    if ($Result.exit -ne 0) {
        $names = @($Result.failing | ForEach-Object { $_.name })
        if (Test-KnownHostFatal $Result) {
            $csharp = @($Result.failing | Where-Object { @($_.messages | Where-Object { $_ -match $script:HostFatalPattern -and $Matches[1] -ne '0' }).Count -gt 0 }).Count
            $also = if ($csharp -gt 0) { " ($csharp also exited non-zero on the C# side)" } else { '' }
            $byName = @(Get-HostFatalByName $Result)
            $named = if ($byName.Count -gt 0) { " $($byName -join ', ') matched by name: its child's stderr reaches its stdout, which the roster does not quote." } else { '' }
            return @{ red = $true; known = $true; line = "- $label **RED** -- Go-side host fatal (known signature, $($script:HostFatalIssue), $($names.Count) programs): rerun this shard$also.$named $($names -join ', ')" }
        }
        $shown = if ($names.Count -gt 12) { ($names[0..11] -join ', ') + ", ... $($names.Count - 12) more" } else { $names -join ', ' }
        $what = if ($Result.verdict) { $Result.verdict } else { "exit $($Result.exit)" }
        $list = if ($names.Count -gt 0) { "; failing: $shown" } else { '' }
        return @{ red = $true; line = "- $label **RED** -- $what$list" }
    }
    if ($JobConclusion -and $JobConclusion -ne 'success') {
        return @{ red = $true; line = "- $label **RED** -- the slice passed and its job concluded $JobConclusion" }
    }
    return @{ red = $false; line = "- $label green -- $($Result.size) of $($Result.measurable) measurable$(if ($Result.verdict -match 'NOT COMPARED|COMPARED WITH A REBUILT GO PROGRAM') { " ($($Result.verdict))" })" }
}

function Get-Verdict {
    param([object[]] $Expected, [string] $ShardRoot, [hashtable] $Jobs)

    $lines = [System.Collections.Generic.List[string]]::new()
    $redTargets = [System.Collections.Generic.List[string]]::new()
    $known = 0
    $targets = $Expected | Group-Object { "$($_.goos)/$($_.rid)" }

    # Each shard's latest attempt: bf-shard-<goos>-<rid>-<i>of<n>-a<attempt>.
    $dirs = @(if (Test-Path -LiteralPath $ShardRoot) { Get-ChildItem -LiteralPath $ShardRoot -Directory })
    $latest = @{}
    foreach ($d in $dirs) {
        if ($d.Name -notmatch '^bf-shard-(.+)-(\d+)of(\d+)-a(\d+)$') { continue }
        $k = "$($Matches[1])|$($Matches[2])|$($Matches[3])"; $a = [int]$Matches[4]
        if (-not $latest.ContainsKey($k) -or $latest[$k].attempt -lt $a) { $latest[$k] = @{ attempt = $a; dir = $d.FullName } }
    }

    foreach ($t in $targets) {
        $first = $t.Group[0]
        $n = [int]$first.shards
        $tlines = [System.Collections.Generic.List[string]]::new()
        $red = $false
        $alls = @{}; $slices = @{}

        foreach ($i in 1..$n) {
            $k = "$($first.goos)-$($first.rid)|$i|$n"
            $result = $null
            if ($latest.ContainsKey($k)) {
                $dir = $latest[$k].dir
                $rj = Join-Path $dir 'result.json'
                if (Test-Path -LiteralPath $rj) { $result = Get-Content -LiteralPath $rj -Raw | ConvertFrom-Json }
                $la = Join-Path $dir 'list-all.txt'; $ls = Join-Path $dir 'list-slice.txt'
                if (Test-Path -LiteralPath $la) { $alls[$i] = @(Read-Lines $la) }
                if (Test-Path -LiteralPath $ls) { $slices[$i] = @(Read-Lines $ls) }
            }
            $conclusion = $null
            if ($Jobs) {
                $jk = "$($first.goos)/$($first.rid)|$i|$n"
                $conclusion = if ($Jobs.ContainsKey($jk)) { $Jobs[$jk] } else { 'not found' }
            }
            $s = Get-ShardLine $k $i $n $result $conclusion
            if ($s.red) { $red = $true }
            if ($s.ContainsKey('known') -and $s.known) { $known++ }
            $tlines.Add($s.line)
        }

        # THE PARTITION, proven from the names, not the counts: identical enumerations, disjoint slices, union == whole.
        $missingLists = @(1..$n | Where-Object { -not $alls.ContainsKey($_) -or -not $slices.ContainsKey($_) })
        if ($missingLists.Count -gt 0) {
            $red = $true
            $tlines.Add("- partition **NOT PROVEN** -- no lists from shard(s) $($missingLists -join ', ')")
        }
        else {
            $ref = $alls[1]
            $disagree = @(2..([math]::Max(2, $n)) | Where-Object { $_ -le $n -and (Compare-Object $ref $alls[$_] -SyncWindow 0) })
            $union = @(foreach ($i in 1..$n) { $slices[$i] })
            $dupes = @($union | Group-Object | Where-Object Count -gt 1 | ForEach-Object Name)
            $missing = @($ref | Where-Object { $_ -notin $union })
            $extra = @($union | Where-Object { $_ -notin $ref } | Sort-Object -Unique)
            $orderOk = ($union.Count -eq $ref.Count) -and -not (Compare-Object $ref $union -SyncWindow 0)
            if ($disagree.Count -gt 0) { $red = $true; $tlines.Add("- partition **RED** -- shard(s) $($disagree -join ', ') enumerated differently from shard 1") }
            if ($dupes.Count -gt 0) { $red = $true; $tlines.Add("- partition **RED** -- in more than one slice: $($dupes -join ', ')") }
            if ($missing.Count -gt 0) { $red = $true; $tlines.Add("- partition **RED** -- in no slice: $($missing -join ', ')") }
            if ($extra.Count -gt 0) { $red = $true; $tlines.Add("- partition **RED** -- in a slice and not the enumeration: $($extra -join ', ')") }
            if ($disagree.Count + $dupes.Count + $missing.Count + $extra.Count -eq 0 -and -not $orderOk) {
                $red = $true; $tlines.Add('- partition **RED** -- the slices, in order, do not reproduce the enumeration row for row')
            }
            if (-not $red -or ($disagree.Count + $dupes.Count + $missing.Count + $extra.Count -eq 0 -and $orderOk)) {
                $tlines.Add("- partition proven -- $n slices ($(@(1..$n | ForEach-Object { $slices[$_].Count }) -join ' + ')) reproduce the $($ref.Count)-project enumeration row for row")
            }
        }

        $state = if ($red) { 'RED' } else { 'green' }
        $lines.Add("### $($first.goos)/$($first.rid): $state")
        $lines.AddRange($tlines)
        $lines.Add('')
        if ($red) { $redTargets.Add("$($first.goos)/$($first.rid)") }
    }

    $head = if ($redTargets.Count -eq 0) {
        # A green run on a host that breaks Go says so here: those rows passed against a rebuilt Go program.
        $rebuilt = @($lines | Where-Object { $_ -match 'COMPARED WITH A REBUILT GO PROGRAM' }).Count
        $r = if ($rebuilt -gt 0) { "; $rebuilt shard(s) ran on a host that breaks Go ($($script:HostFatalIssue))" } else { '' }
        "## behavioral-full verdict: GREEN -- $(@($targets).Count) target(s), every shard green, every partition proven$r"
    } else {
        $k = if ($known -gt 0) { " ($known shard(s) are the known Go-side host fatal: rerun those)" } else { '' }
        "## behavioral-full verdict: RED -- $($redTargets -join ', ')$k"
    }
    $all = @($head, '') + $lines
    return @{ red = ($redTargets.Count -gt 0); lines = $all }
}

# The jobs API's shard jobs, keyed goos/rid|i|n. A called run prefixes the caller's job name, so the match is anchored
# at the end only. The file is either one page ({"jobs": [...]}) or, as the verdict job writes it (gh api --paginate
# --slurp), an array of pages.
function Get-JobConclusions([string] $Path) {
    $map = @{}
    $data = Get-Content -LiteralPath $Path -Raw | ConvertFrom-Json -NoEnumerate
    $jobs = if ($data -is [array]) { @($data | ForEach-Object { $_.jobs }) } else { @($data.jobs) }
    foreach ($j in @($jobs)) {
        if ($j.name -match 'behavioral-full \(([^ /]+) / ([^ )]+)\) shard (\d+)/(\d+)$') {
            $c = if ($j.status -ne 'completed') { $j.status } else { $j.conclusion }
            $map["$($Matches[1])/$($Matches[2])|$($Matches[3])|$($Matches[4])"] = $c
        }
    }
    return $map
}

function Invoke-SelfTest {
    $fails = 0
    function Check([string] $Name, [bool] $Ok) {
        if ($Ok) { Write-Host "ok   $Name" } else { Write-Host "FAIL $Name"; $script:selfFails++ }
    }
    $script:selfFails = 0
    $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("bfv-" + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        # --- parsing: a --list output as the runner prints it ---
        $listOut = @('SKIPPED (platform-exclusive, 1): native to another platform or architecture, so this windows/amd64 host cannot measure them:',
                     '    ScmRightsSeam [linux]', '', 'SLICE 2/4: 2 of 8 measurable projects', '', 'MODE default', '', 'Cc', 'Dd', '(2 projects)')
        Check 'list parse' ((Get-ListedNames $listOut) -join ',' -eq 'Cc,Dd')
        $threw = $false; try { Get-ListedNames ($listOut[0..8]) | Out-Null } catch { $threw = $true }
        Check 'list cut short throws' $threw
        $threw = $false; try { Get-ListedNames ($listOut[0..7] + '(3 projects)') | Out-Null } catch { $threw = $true }
        Check 'list count mismatch throws' $threw

        # --- parsing: the failing roster, as a windows leg printed it ---
        $sb = 'exit code mismatch: C# 0 vs Go 4 -- C# stderr: ""; Go stderr: "fatal error: exception dispatched below goroutine stack bottom"'
        $sb2 = 'exit code mismatch: C# 2 vs Go 4 -- C# stderr: "fatal error: fault"; Go stderr: "fatal error: exception dispatched below goroutine stack bottom"'
        $runHostFatal = @('SLICE 1/4: 2 of 8 measurable projects', '================ summary ================', '',
                          '---- 2 failing project(s) ----', '  Aa [Output]', "      $sb", '  Bb [Output]', "      $sb2", '',
                          'FAIL  (2 projects, 12.0s)')
        $f = Get-FailingProjects $runHostFatal
        Check 'failing parse' ($f.Count -eq 2 -and $f[0].name -eq 'Aa' -and $f[1].messages[0] -eq $sb2)
        $shapeDir = Join-Path $tmp 'shape'
        Write-ShardResult -OutDir $shapeDir -ListAll @() -ListSlice @() -Run $runHostFatal -RunExit 1 -Goos windows -Rid win-x64 -Index 1 -Count 4 | Out-Null
        $shape = Get-Content -LiteralPath (Join-Path $shapeDir 'result.json') -Raw | ConvertFrom-Json
        Check 'result.json: failing is a flat list of programs' (@($shape.failing).Count -eq 2 -and $shape.failing[0].name -is [string] -and $shape.failing[0].name -eq 'Aa')

        # --- a synthetic two-target run: names Aa..Hh, four slices of two ---
        $names = @('Aa', 'Bb', 'Cc', 'Dd', 'Ee', 'Ff', 'Gg', 'Hh')
        $matrix = @(foreach ($t in @(@{ goos = 'linux'; rid = 'linux-x64' }, @{ goos = 'windows'; rid = 'win-x64' })) {
            foreach ($i in 1..4) { [pscustomobject]@{ goos = $t.goos; rid = $t.rid; shard = $i; shards = 4 } } })
        function New-Listing([string[]] $Ns) { @('MODE default', '') + $Ns + "($($Ns.Count) projects)" }
        function New-Run([int] $I, [string[]] $Ns, [string[]] $Tail) { @("SLICE $I/4: $($Ns.Count) of 8 measurable projects") + $Tail }
        function Build-Root([string] $Root, [scriptblock] $Tweak) {
            if (Test-Path $Root) { Remove-Item -Recurse -Force $Root }
            foreach ($t in @(@('linux', 'linux-x64'), @('windows', 'win-x64'))) {
                foreach ($i in 1..4) {
                    $sl = $names[(($i - 1) * 2)..(($i - 1) * 2 + 1)]
                    $spec = @{ goos = $t[0]; rid = $t[1]; i = $i; all = $names; slice = $sl; exit = 0; tail = @('PASS  (2 projects, 1.0s)'); attempt = 1; skip = $false; noResult = $false }
                    & $Tweak $spec
                    if ($spec.skip) { continue }
                    $dir = Join-Path $Root "bf-shard-$($t[0])-$($t[1])-$($i)of4-a$($spec.attempt)"
                    $r = Write-ShardResult -OutDir $dir -ListAll (New-Listing $spec.all) -ListSlice (New-Listing $spec.slice) `
                        -Run (New-Run $i $spec.slice $spec.tail) -RunExit $spec.exit -Goos $t[0] -Rid $t[1] -Index $i -Count 4
                    if ($spec.noResult) { Remove-Item -LiteralPath (Join-Path $dir 'result.json') }
                    if ($spec.ContainsKey('extra')) { & $spec.extra $Root }
                }
            }
        }
        $root = Join-Path $tmp 'bf'

        Build-Root $root { param($s) }
        $v = Get-Verdict $matrix $root $null
        Check 'green: all shards green, partition proven' (-not $v.red -and ($v.lines[0] -match 'GREEN -- .*every partition proven$'))

        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 1) { $s.tail = @('PASS (2 COMPARED WITH A REBUILT GO PROGRAM)  (2 projects, 1.0s)') } }
        $v = Get-Verdict $matrix $root $null
        Check 'rebuilt Go programs: green, counted on the shard line and in the headline' (-not $v.red -and ($v.lines -match 'shard 1/4 green .*\(PASS \(2 COMPARED WITH A REBUILT GO PROGRAM\)') -and ($v.lines[0] -match 'GREEN.*; 1 shard\(s\) ran on a host that breaks Go \(golang/go#81238\)$'))

        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 3) { $s.slice = @('Ee') } }
        $v = Get-Verdict $matrix $root $null
        Check 'dropped name: red, the partition names it' ($v.red -and ($v.lines -match 'partition \*\*RED\*\* -- in no slice: Ff') -and ($v.lines[0] -match 'RED -- windows/win-x64$'))

        Build-Root $root { param($s) if ($s.goos -eq 'linux' -and $s.i -eq 2) { $s.all = $names; $s.slice = @('Cc', 'Dd', 'Ee') } }
        $v = Get-Verdict $matrix $root $null
        Check 'duplicated name: red, names it' ($v.red -and ($v.lines -match 'in more than one slice: Ee'))

        Build-Root $root { param($s) if ($s.goos -eq 'linux' -and $s.i -eq 4) { $s.all = $names[0..6] } }
        $v = Get-Verdict $matrix $root $null
        Check 'enumerations disagree: red' ($v.red -and ($v.lines -match 'shard\(s\) 4 enumerated differently'))

        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 2) { $s.noResult = $true } }
        $v = Get-Verdict $matrix $root @{ 'windows/win-x64|2|4' = 'cancelled' }
        Check 'killed shard: red, no result artifact, job cancelled' ($v.red -and ($v.lines -match 'shard 2/4 \*\*RED\*\* -- no result artifact \(job cancelled\)'))

        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 2) { $s.skip = $true } }
        $v = Get-Verdict $matrix $root $null
        Check 'shard with no artifact at all: red, partition not proven' ($v.red -and ($v.lines -match 'no result artifact') -and ($v.lines -match 'NOT PROVEN\*\* -- no lists from shard\(s\) 2'))

        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 1) { $s.exit = 1; $s.tail = $runHostFatal[1..9] } }
        $v = Get-Verdict $matrix $root $null
        Check 'host fatal: stays red, named as the known signature' ($v.red -and ($v.lines -match 'Go-side host fatal \(known signature, golang/go#81238, 2 programs\): rerun this shard \(1 also exited non-zero on the C# side\)') -and ($v.lines[0] -match 'RED'))

        $withVariant = @('---- 2 failing project(s) ----', '  Aa [Output]', "      $sb", '  PanicWhilePrintingPanic [Output]', '      stdout mismatch C# vs Go', '', 'FAIL  (2 projects, 1.0s)')
        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 1) { $s.exit = 1; $s.tail = $withVariant } }
        $v = Get-Verdict $matrix $root $null
        Check 'stdout variant beside the signature: known, and said to be by name' ($v.red -and ($v.lines -match 'known signature, golang/go#81238, 2 programs.*PanicWhilePrintingPanic matched by name'))

        $variantAlone = @('---- 1 failing project(s) ----', '  PanicWhilePrintingPanic [Output]', '      stdout mismatch C# vs Go', '', 'FAIL  (1 projects, 1.0s)')
        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 1) { $s.exit = 1; $s.tail = $variantAlone } }
        $v = Get-Verdict $matrix $root $null
        Check 'stdout variant ALONE: red, NOT called known' ($v.red -and -not ($v.lines -match 'known signature') -and ($v.lines -match 'failing: PanicWhilePrintingPanic'))

        $otherStdout = @('---- 2 failing project(s) ----', '  Aa [Output]', "      $sb", '  Bb [Output]', '      stdout mismatch C# vs Go', '', 'FAIL  (2 projects, 1.0s)')
        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 1) { $s.exit = 1; $s.tail = $otherStdout } }
        $v = Get-Verdict $matrix $root $null
        Check 'another program''s stdout mismatch beside the signature: NOT called known' ($v.red -and -not ($v.lines -match 'known signature') -and ($v.lines -match 'failing: Aa, Bb'))

        $mixed = @('---- 2 failing project(s) ----', '  Aa [Output]', "      $sb", '  Bb [Target]', '      golden differs', '', 'FAIL  (2 projects, 1.0s)')
        Build-Root $root { param($s) if ($s.goos -eq 'windows' -and $s.i -eq 1) { $s.exit = 1; $s.tail = $mixed } }
        $v = Get-Verdict $matrix $root $null
        Check 'host fatal beside a real failure: red, NOT called known' ($v.red -and -not ($v.lines -match 'known signature') -and ($v.lines -match 'failing: Aa, Bb'))

        Build-Root $root { param($s) if ($s.goos -eq 'linux' -and $s.i -eq 3) { $s.exit = 1; $s.tail = @('---- 1 failing project(s) ----', '  Ee [Target]', '      golden differs', '', 'FAIL  (2 projects, 1.0s)') } }
        $v = Get-Verdict $matrix $root $null
        Check 'red shard: names the shard and the project' ($v.red -and ($v.lines -match 'shard 3/4 \*\*RED\*\* -- FAIL  \(2 projects, 1.0s\); failing: Ee'))

        Build-Root $root { param($s)
            if ($s.goos -eq 'linux' -and $s.i -eq 3) {
                $s.exit = 1; $s.tail = @('FAIL  (2 projects, 1.0s)')
                $s.extra = { param($r) Write-ShardResult -OutDir (Join-Path $r 'bf-shard-linux-linux-x64-3of4-a2') -ListAll (New-Listing $names) `
                        -ListSlice (New-Listing @('Ee', 'Ff')) -Run (New-Run 3 @('Ee', 'Ff') @('PASS  (2 projects, 1.0s)')) -RunExit 0 -Goos linux -Rid linux-x64 -Index 3 -Count 4 | Out-Null }
            } }
        $v = Get-Verdict $matrix $root $null
        Check 'rerun: the latest attempt replaces the red' (-not $v.red)

        Build-Root $root { param($s) }
        $v = Get-Verdict $matrix $root @{ 'linux/linux-x64|1|4' = 'failure' }
        Check 'job concluded failure after a green slice: red' ($v.red -and ($v.lines -match 'the slice passed and its job concluded failure'))

        $jobs = Join-Path $tmp 'jobs.json'
        @{ jobs = @(@{ name = 'behavioral-full (windows, default mode) / behavioral-full (windows / win-x64) shard 2/4'; status = 'completed'; conclusion = 'cancelled' },
                    @{ name = 'behavioral-full (linux / linux-x64) shard 1/4'; status = 'in_progress'; conclusion = $null }) } |
            ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $jobs
        $m = Get-JobConclusions $jobs
        Check 'jobs: called and direct names both map' ($m['windows/win-x64|2|4'] -eq 'cancelled' -and $m['linux/linux-x64|1|4'] -eq 'in_progress')

        # Paged, as gh api --paginate --slurp writes it: an array of page objects, a shard on each page.
        $paged = Join-Path $tmp 'jobs-paged.json'
        ConvertTo-Json -Depth 5 -InputObject @(
            @{ jobs = @(@{ name = 'behavioral-full (linux / linux-x64) shard 1/4'; status = 'completed'; conclusion = 'success' }) },
            @{ jobs = @(@{ name = 'behavioral-full (linux / linux-x64) shard 4/4'; status = 'completed'; conclusion = 'failure' }) }) |
            Set-Content -LiteralPath $paged
        $m = Get-JobConclusions $paged
        Check 'jobs: every page is read' ($m.Count -eq 2 -and $m['linux/linux-x64|1|4'] -eq 'success' -and $m['linux/linux-x64|4|4'] -eq 'failure')
    }
    finally { Remove-Item -Recurse -Force -LiteralPath $tmp -ErrorAction SilentlyContinue }

    if ($script:selfFails -gt 0) { Write-Host "bf-verdict self-test: $($script:selfFails) FAILED"; exit 1 }
    Write-Host 'bf-verdict self-test: all passed'
    exit 0
}

switch ($PSCmdlet.ParameterSetName) {
    'SelfTest' { Invoke-SelfTest }
    'Shard' {
        $r = Write-ShardResult -OutDir $OutDir -ListAll (Read-Lines $ListAllLog) -ListSlice (Read-Lines $ListSliceLog) `
            -Run (Read-Lines $RunLog) -RunExit $RunExit -Goos $Goos -Rid $Rid -Index $Index -Count $Count
        foreach ($p in @($r.problems)) { Write-Host "::error::behavioral-full shard $Index/$($Count): $p" }
        if (@($r.problems).Count -gt 0) { exit 1 }
        exit 0
    }
    'Verdict' {
        $expected = @(($MatrixJson | ConvertFrom-Json) | Where-Object { $_.PSObject.Properties['shard'] })
        if ($expected.Count -eq 0) { Write-Host '::error::the matrix names no behavioral-full shard: nothing to judge'; exit 1 }
        $jobs = if ($JobsJson) { Get-JobConclusions $JobsJson } else { $null }
        $v = Get-Verdict $expected $ShardRoot $jobs
        $v.lines | ForEach-Object { Write-Host $_ }
        if ($SummaryPath) { $v.lines | Out-File -FilePath $SummaryPath -Append -Encoding utf8 }
        if ($v.red) { exit 1 }
        exit 0
    }
}
