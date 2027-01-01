<#
.SYNOPSIS
    Guards the validated-package roster's machine-parsed format and its arithmetic.

.DESCRIPTION
    Three things this checks, all cheap enough to run at any time (pure text, no build, no gate):

      1. THE PARSER'S CONTRACT, against fixture rows -- the columns, the host-conditional
         annotation, and the per-OS annotation ruled on 2026-08-22, including the shapes that must
         NOT parse as one. The parser lives in `_roster.ps1` and is what `run-validated-sweep.ps1`
         reads the roster with, so a defect here moves a gate's verdict; it is guarded where the
         parsing lives rather than where the sweep runs.

      2. THE ROSTER'S OWN ARITHMETIC, derived from the table every time -- the progress header's
         package count, verdict sum and disclosed sum against the columns, the Linux progress
         line against the per-OS annotations, and the implementable-set line against the exclusion
         ledger (excluded count, denominator and percentage all recomputed, every ledger class one
         of the ruled ones). Nothing is hand-listed here: a hand-maintained roster
         mirror is the exact debt the sweep's own drift section records going unpaid twice, so
         every number this asserts is computed from the table it is asserting about.

      3. THE FRONT PAGE AGREES WITH THE ROSTER -- docs/README.md's featured NEWS block restates
         five of the header's figures in prose, and until 2026-09-07 nothing compared them, so it
         sat stale across at least three banks. Section 2e asserts each against the header, which
         stays the authority; the roster is never re-derived from the README.

        ./check-roster-format.ps1            # the guard
        ./check-roster-format.ps1 -List      # also print every per-OS annotation the roster carries

.NOTES
    Requires PowerShell 5.1 (Windows) or PowerShell 7+ (any platform). Exit 0 clean, 1 on any
    violation. No non-ASCII literal: the roster's separator glyphs are spelled by code point.
#>
[CmdletBinding()]
param(
    [switch] $List
)

$ErrorActionPreference = 'Stop'

. (Join-Path $PSScriptRoot '_roster.ps1')

$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$table = Join-Path $repo 'docs/ValidatedTestPackages.md'

$dot = [string][char]0x00B7      # U+00B7 MIDDLE DOT -- the cell-segment separator
$dash = [string][char]0x2014     # U+2014 EM DASH -- the header's clause separator
$minus = [string][char]0x2212    # U+2212 MINUS SIGN -- the implementable line's subtraction sign

$failures = New-Object System.Collections.Generic.List[string]
$checks = 0

function Assert-Equal {
    param([string] $What, $Expected, $Actual)

    $script:checks++
    if ("$Expected" -ne "$Actual") {
        [void]$script:failures.Add("$What -- expected '$Expected', got '$Actual'")
    }
}

function Assert-Throws {
    param([string] $What, [scriptblock] $Body, [string] $Fragment)

    $script:checks++
    try {
        & $Body | Out-Null
        [void]$script:failures.Add("$What -- expected a throw naming '$Fragment', nothing was thrown")
    }
    catch {
        if ("$_" -notmatch [regex]::Escape($Fragment)) {
            [void]$script:failures.Add("$What -- expected a throw naming '$Fragment', got '$_'")
        }
    }
}

# Writes fixture rows to a uniquely-named temp roster and parses it. Unique per call so two
# concurrent runs (a lane and a sibling worktree) cannot collide on one another's fixture.
function Read-FixtureRoster {
    param([string[]] $Rows)

    $header = @(
        '| Package | Tests | Disclosed | What it exercises |'
        '|:--|:--:|:--:|:--|'
    )
    $path = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-roster-fixture-' + [guid]::NewGuid().ToString('n') + '.md')

    try {
        [System.IO.File]::WriteAllText($path, (($header + $Rows) -join "`r`n"), (New-Object System.Text.UTF8Encoding($false)))
        return @(Get-ValidatedRosterRows -Path $path)
    }
    finally {
        if (Test-Path $path) { Remove-Item $path -Force }
    }
}

# The exclusion-ledger sibling of Read-FixtureRoster: same unique temp file, the ledger's header.
# The SECTION HEADING is part of the fixture because it is part of the contract -- the parser is
# scoped to the ledger's own section, so a fixture without one is not a ledger. $Trailing appends
# lines AFTER the table, which is how the out-of-section arms plant a row somewhere else.
function Read-FixtureLedger {
    param([string[]] $Rows, [string[]] $Trailing = @(), [string[]] $Prefix = @('## Excluded packages', ''))

    $header = $Prefix + @(
        '| Package | Verdicts | Class | Mechanism | Rooting |'
        '|:--|:--:|:--:|:--|:--:|'
    )
    $path = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-ledger-fixture-' + [guid]::NewGuid().ToString('n') + '.md')

    try {
        [System.IO.File]::WriteAllText($path, (($header + $Rows + $Trailing) -join "`r`n"), (New-Object System.Text.UTF8Encoding($false)))
        return @(Get-ExclusionLedgerRows -Path $path)
    }
    finally {
        if (Test-Path $path) { Remove-Item $path -Force }
    }
}

Write-Host 'roster format guard' -ForegroundColor Cyan

# ---- 1. the parser's contract, against fixtures --------------------------------------------------
$fixtureRows = @(
    "| [``plain/pkg``](https://x/plain) | 12 |  | Nothing special. $dot [proof](p.md) |"
    "| [``disc/pkg``](https://x/disc) | 12 | 3 | Has disclosures. $dot [proof](p.md) |"
    "| [``cond/pkg``](https://x/cond) | 61 |  | Path algebra $dot host-conditional (privilege $dash colon-free): ``TestA/one``, ``TestB/two`` $dot linux: 54 $dot [proof](p.md) |"
    "| [``ann/pkg``](https://x/ann) | 298 |  | Random ints. $dot linux: 302 $dot [proof](p.md) |"
    "| [``annd/pkg``](https://x/annd) | 17 | 1 | Mime tables. $dot linux: 18 + 1 $dot [proof](p.md) |"
    "| [``hcd/pkg``](https://x/hcd) | 88 | 1 | Processes. $dot host-conditional-disclosure (published-host descriptor count): ``TestExtraFiles`` $dot linux: 87 + 1 $dot [proof](p.md) |"
    "| [``dar/pkg``](https://x/dar) | 5 |  | Mac things. $dot darwin: 7 $dot [proof](p.md) |"
    "| [``prose/pkg``](https://x/prose) | 9 |  | Behavior on linux: 5 subtests skip. $dot [proof](p.md) |"
    "| [``segment/pkg``](https://x/segment) | 9 |  | Counted here $dot linux: 5 subtests skip $dot [proof](p.md) |"
    "| [``tail/pkg``](https://x/tail) | 4 |  | Ends on the annotation $dot linux: 6 |"
    "| [``winonly/pkg``](https://x/winonly) | 21 |  | Registry things. $dot linux: n/a $dot [proof](p.md) |"
    "| [``naprose/pkg``](https://x/naprose) | 3 |  | Not applicable prose here $dot linux: n/a maybe someday $dot [proof](p.md) |"
    "| [``exec/pkg``](https://x/exec) | 4 |  | Weak pointers. $dot execution: release-tc0 $dot [proof](p.md) |"
    "| [``execann/pkg``](https://x/execann) | 4 | 2 | Both annotations. $dot execution: release-tc0 $dot linux: 5 + 1 $dot [proof](p.md) |"
    "| [``execprose/pkg``](https://x/execprose) | 8 |  | Says the word $dot execution: release-tc0 is what it needs $dot [proof](p.md) |"
)

$fixture = Read-FixtureRoster $fixtureRows
$byName = @{}
foreach ($row in $fixture) { $byName[$row.Package] = $row }

Assert-Equal 'fixture: every row parses' 15 $fixture.Count

Assert-Equal 'columns: matched count' 12 $byName['plain/pkg'].Expected
Assert-Equal 'columns: blank disclosed reads 0' 0 $byName['plain/pkg'].Disclosed
Assert-Equal 'columns: disclosed count' 3 $byName['disc/pkg'].Disclosed
Assert-Equal 'columns: a plain row carries no annotation' 0 $byName['plain/pkg'].OS.Count

# The host-conditional annotation must survive an OS annotation following it in the same cell --
# its capture stops at the last backticked name, and the per-OS segment starts after that.
Assert-Equal 'host-conditional: names still parse beside an OS annotation' 'TestA/one,TestB/two' ($byName['cond/pkg'].Conditional -join ',')
Assert-Equal 'host-conditional: the row also carries its OS annotation' 54 $byName['cond/pkg'].OS['linux'].Expected

# The host-conditional DISCLOSURE annotation (Q31) parses into its own list, and the two annotations
# never cross-match: `host-conditional-disclosure` is not a `host-conditional` surplus list and a
# surplus list is not a disclosure list.
Assert-Equal 'host-conditional-disclosure: names parse' 'TestExtraFiles' ($byName['hcd/pkg'].ConditionalDisclosures -join ',')
Assert-Equal 'host-conditional-disclosure: does not read as a surplus annotation' 0 @($byName['hcd/pkg'].Conditional).Count
Assert-Equal 'host-conditional-disclosure: the surplus row carries no disclosure list' 0 @($byName['cond/pkg'].ConditionalDisclosures).Count
Assert-Equal 'host-conditional-disclosure: the OS annotation beside it still parses (floor)' 87 $byName['hcd/pkg'].OS['linux'].Expected
Assert-Equal 'host-conditional-disclosure: the OS annotation beside it still parses (disclosed)' 1 $byName['hcd/pkg'].OS['linux'].Disclosed

Assert-Equal 'annotation: N alone' 302 $byName['ann/pkg'].OS['linux'].Expected
Assert-Equal 'annotation: N alone means zero disclosed' 0 $byName['ann/pkg'].OS['linux'].Disclosed
Assert-Equal 'annotation: N + D matched' 18 $byName['annd/pkg'].OS['linux'].Expected
Assert-Equal 'annotation: N + D disclosed' 1 $byName['annd/pkg'].OS['linux'].Disclosed
Assert-Equal 'annotation: darwin is a valid key' 7 $byName['dar/pkg'].OS['darwin'].Expected
Assert-Equal 'annotation: it is the last segment, terminating pipe included' 6 $byName['tail/pkg'].OS['linux'].Expected

# The two ways prose must NOT read as an annotation: no separator before it, and a segment that
# continues into words after the number.
Assert-Equal 'prose: unseparated "linux: 5" is not an annotation' 0 $byName['prose/pkg'].OS.Count
Assert-Equal 'prose: a segment continuing past the number is not an annotation' 0 $byName['segment/pkg'].OS.Count

# The permanently-inapplicable form (ruled 2026-08-29): `linux: n/a` parses as Applicable=$false
# with null counts, and its prose-immunity mirrors the numeric form's.
Assert-Equal 'n/a: the annotation parses' $true $byName['winonly/pkg'].OS.ContainsKey('linux')
Assert-Equal 'n/a: it is inapplicable, not a count' $false $byName['winonly/pkg'].OS['linux'].Applicable
Assert-Equal 'n/a: expected is null, never a number' $true ($null -eq $byName['winonly/pkg'].OS['linux'].Expected)
Assert-Equal 'n/a: a numeric annotation is applicable' $true $byName['ann/pkg'].OS['linux'].Applicable
Assert-Equal 'n/a prose: a segment continuing past n/a is not an annotation' 0 $byName['naprose/pkg'].OS.Count

# The columns ARE the Windows expectation, so a windows-keyed annotation is a contradiction, and an
# unknown key is a typo the sweep must not silently drop.
Assert-Throws 'annotation: a windows key is refused by name' {
    Read-FixtureRoster @("| [``w/pkg``](https://x/w) | 3 |  | Two Windows answers. $dot windows: 4 $dot [proof](p.md) |")
} "carries a 'windows:' per-OS annotation"
Assert-Throws 'annotation: an unknown key is refused by name' {
    Read-FixtureRoster @("| [``p/pkg``](https://x/p) | 3 |  | Not a corpus flavor. $dot plan9: 4 $dot [proof](p.md) |")
} 'unknown per-OS annotation key'
Assert-Throws 'annotation: a repeated key is refused' {
    Read-FixtureRoster @("| [``r/pkg``](https://x/r) | 3 |  | Twice. $dot linux: 4 $dot linux: 5 $dot [proof](p.md) |")
} 'more than one'
Assert-Throws 'n/a: windows: n/a is refused by name (no back door)' {
    Read-FixtureRoster @("| [``wna/pkg``](https://x/wna) | 3 |  | Contradiction. $dot windows: n/a $dot [proof](p.md) |")
} "carries a 'windows:' per-OS annotation"
Assert-Throws 'n/a: a numeric and an n/a annotation for one key is refused' {
    Read-FixtureRoster @("| [``rna/pkg``](https://x/rna) | 3 |  | Two answers. $dot linux: 4 $dot linux: n/a $dot [proof](p.md) |")
} 'more than one'

# Expectation resolution: the annotation answers on its own OS, the columns everywhere else --
# including on Windows, where an annotation must never displace the banked columns.
$annotated = $byName['annd/pkg']
$plain = $byName['plain/pkg']

Assert-Equal 'expectation: annotated row under its own OS' 18 (Get-RosterRowExpectation -Row $annotated -Goos 'linux').Expected
Assert-Equal 'expectation: annotated row under its own OS, disclosed' 1 (Get-RosterRowExpectation -Row $annotated -Goos 'linux').Disclosed
Assert-Equal 'expectation: annotated row names its source' 'linux' (Get-RosterRowExpectation -Row $annotated -Goos 'linux').Source
Assert-Equal 'expectation: annotated row on Windows still reads the columns' 17 (Get-RosterRowExpectation -Row $annotated -Goos 'windows').Expected
Assert-Equal 'expectation: annotated row on Windows names the columns' 'columns' (Get-RosterRowExpectation -Row $annotated -Goos 'windows').Source
Assert-Equal 'expectation: unannotated row falls back to the columns' 12 (Get-RosterRowExpectation -Row $plain -Goos 'linux').Expected
Assert-Equal 'expectation: unannotated row names the columns' 'columns' (Get-RosterRowExpectation -Row $plain -Goos 'linux').Source
Assert-Equal 'expectation: a different OS does not read another OS annotation' 'columns' (Get-RosterRowExpectation -Row $annotated -Goos 'darwin').Source

# ---- 1-rid. the darwin PER-RID NOTE (COORD ruling (1), 2026-11-06: arch-strict darwin banking) ---------------------
# A darwin segment may carry its banked RID and the OTHER RID's reading: "darwin: 7 + 3 (osx-arm64; osx-x64: 10)". The
# parse, the per-RID expectation the sweep resolves on each mac runner, and the refusals: a note off darwin, a note
# naming one RID twice, and prose that only looks like a note.
$ridRow = (Read-FixtureRoster @("| [``rid/pkg``](https://x/rid) | 10 |  | Constant time. $dot darwin: 7 + 3 (osx-arm64; osx-x64: 10) $dot [proof](p.md) |"))[0]
Assert-Equal 'per-RID note: the banked reading parses (matched)' 7 $ridRow.OS['darwin'].Expected
Assert-Equal 'per-RID note: the banked reading parses (disclosed)' 3 $ridRow.OS['darwin'].Disclosed
Assert-Equal 'per-RID note: the banked RID' 'osx-arm64' $ridRow.OS['darwin'].Rid
Assert-Equal 'per-RID note: the other RID' 'osx-x64' $ridRow.OS['darwin'].Other.Rid
Assert-Equal 'per-RID note: the other RID''s matched count' 10 $ridRow.OS['darwin'].Other.Expected
Assert-Equal 'per-RID note: the other RID''s disclosed count (absent reads 0)' 0 $ridRow.OS['darwin'].Other.Disclosed
$ridRowD = (Read-FixtureRoster @("| [``ridd/pkg``](https://x/ridd) | 10 |  | Both disclosed. $dot darwin: 5 + 4 (osx-x64; osx-arm64: 8 + 1) |"))[0]
Assert-Equal 'per-RID note: an other-RID reading with disclosures, at the end of the cell' '8/1/osx-arm64' ("$($ridRowD.OS['darwin'].Other.Expected)/$($ridRowD.OS['darwin'].Other.Disclosed)/$($ridRowD.OS['darwin'].Other.Rid)")
Assert-Equal 'per-RID note: a plain darwin segment carries no note' $true (($null -eq $byName['dar/pkg'].OS['darwin'].Rid) -and ($null -eq $byName['dar/pkg'].OS['darwin'].Other))
Assert-Equal 'per-RID expectation: the noted RID reads the note' 10 (Get-RosterRowExpectation -Row $ridRow -Goos 'darwin' -Rid 'osx-x64').Expected
Assert-Equal 'per-RID expectation: the noted RID reads the note''s disclosed' 0 (Get-RosterRowExpectation -Row $ridRow -Goos 'darwin' -Rid 'osx-x64').Disclosed
Assert-Equal 'per-RID expectation: the noted RID names itself as the source' 'darwin (osx-x64)' (Get-RosterRowExpectation -Row $ridRow -Goos 'darwin' -Rid 'osx-x64').Source
Assert-Equal 'per-RID expectation: the banked RID reads the segment' '7/3/darwin' ("$((Get-RosterRowExpectation -Row $ridRow -Goos 'darwin' -Rid 'osx-arm64').Expected)/$((Get-RosterRowExpectation -Row $ridRow -Goos 'darwin' -Rid 'osx-arm64').Disclosed)/$((Get-RosterRowExpectation -Row $ridRow -Goos 'darwin' -Rid 'osx-arm64').Source)")
Assert-Equal 'per-RID expectation: no RID given reads the segment, as before' 7 (Get-RosterRowExpectation -Row $ridRow -Goos 'darwin').Expected
Assert-Equal 'per-RID expectation: a plain darwin row ignores the RID' 'darwin' (Get-RosterRowExpectation -Row $byName['dar/pkg'] -Goos 'darwin' -Rid 'osx-x64').Source
Assert-Equal 'per-RID expectation: windows still reads the columns' 'columns' (Get-RosterRowExpectation -Row $ridRow -Goos 'windows' -Rid 'osx-x64').Source
Assert-Throws 'per-RID note: a linux note naming mac RIDs is refused by name' {
    Read-FixtureRoster @("| [``ridl/pkg``](https://x/ridl) | 3 |  | Linux. $dot linux: 3 (osx-arm64; osx-x64: 4) $dot [proof](p.md) |")
} 'linux annotation names osx-arm64 and osx-x64'
Assert-Throws 'per-RID note: a note naming one RID twice is refused' {
    Read-FixtureRoster @("| [``rid2/pkg``](https://x/rid2) | 3 |  | Twice. $dot darwin: 3 (osx-x64; osx-x64: 4) $dot [proof](p.md) |")
} 'twice'
Assert-Throws 'per-RID note: a darwin note naming a linux RID is refused by name (S7-a: no longer read as prose)' {
    Read-FixtureRoster @("| [``ridu/pkg``](https://x/ridu) | 3 |  | Prose. $dot darwin: 3 (osx-arm64; linux-x64: 4) $dot [proof](p.md) |")
} 'darwin annotation names osx-arm64 and linux-x64'
# Was read as prose until G's second read of S7-a (2026-11-11): a note opening on a RID is a note attempt, so a second
# RID no key ships makes it malformed, and it is refused by name.
Assert-Throws 'per-RID note: a RID no key ships is a malformed note, refused by name' {
    Read-FixtureRoster @("| [``ridv/pkg``](https://x/ridv) | 3 |  | Prose. $dot darwin: 3 (osx-arm64; win-arm64: 4) $dot [proof](p.md) |")
} 'cannot read'

# ---- 1-rid-linux. the LINUX per-RID note and `pending` (S7-a; DATA-la64-s7-bank-plan.md 2.4, COORD 2026-11-11) -------
# linux ships two flavours under two RIDs, so a linux segment names both: "linux: 3840 + 2 (linux-x64; linux-arm64:
# 3838 + 2)" once linux-arm64 is read, and "(linux-x64; linux-arm64: pending)" until then. `pending` is linux's only:
# darwin's two RIDs are read in one dispatch, so a darwin note always carries a reading.
$linNote = (Read-FixtureRoster @("| [``lin/pkg``](https://x/lin) | 10 |  | Two flavours. $dot linux: 3840 + 2 (linux-x64; linux-arm64: 3838 + 2) $dot [proof](p.md) |"))[0]
Assert-Equal 'linux note: the banked RID and its reading' '3840/2/linux-x64' "$($linNote.OS['linux'].Expected)/$($linNote.OS['linux'].Disclosed)/$($linNote.OS['linux'].Rid)"
Assert-Equal 'linux note: the other RID and its reading' '3838/2/linux-arm64/False' "$($linNote.OS['linux'].Other.Expected)/$($linNote.OS['linux'].Other.Disclosed)/$($linNote.OS['linux'].Other.Rid)/$($linNote.OS['linux'].Other.Pending)"
$linPending = (Read-FixtureRoster @("| [``linp/pkg``](https://x/linp) | 10 |  | Not read yet. $dot linux: 3840 + 2 (linux-x64; linux-arm64: pending) $dot [proof](p.md) |"))[0]
Assert-Equal 'linux note: pending parses, with no reading' 'linux-arm64/True/' "$($linPending.OS['linux'].Other.Rid)/$($linPending.OS['linux'].Other.Pending)/$($linPending.OS['linux'].Other.Expected)"
Assert-Equal 'linux note: pending keeps the banked RID''s reading as the segment' '3840/2/linux-x64' "$($linPending.OS['linux'].Expected)/$($linPending.OS['linux'].Disclosed)/$($linPending.OS['linux'].Rid)"
Assert-Equal 'linux expectation: the noted RID reads the note' '3838/2/linux (linux-arm64)' ("$((Get-RosterRowExpectation -Row $linNote -Goos 'linux' -Rid 'linux-arm64').Expected)/$((Get-RosterRowExpectation -Row $linNote -Goos 'linux' -Rid 'linux-arm64').Disclosed)/$((Get-RosterRowExpectation -Row $linNote -Goos 'linux' -Rid 'linux-arm64').Source)")
Assert-Equal 'linux expectation: a pending RID reads the banked reading, and says it is pending' '3840/2/linux (linux-arm64 pending)' ("$((Get-RosterRowExpectation -Row $linPending -Goos 'linux' -Rid 'linux-arm64').Expected)/$((Get-RosterRowExpectation -Row $linPending -Goos 'linux' -Rid 'linux-arm64').Disclosed)/$((Get-RosterRowExpectation -Row $linPending -Goos 'linux' -Rid 'linux-arm64').Source)")
Assert-Equal 'linux expectation: the banked RID reads the segment' '3840/linux' ("$((Get-RosterRowExpectation -Row $linPending -Goos 'linux' -Rid 'linux-x64').Expected)/$((Get-RosterRowExpectation -Row $linPending -Goos 'linux' -Rid 'linux-x64').Source)")
Assert-Throws 'linux note: darwin never takes pending' {
    Read-FixtureRoster @("| [``darp/pkg``](https://x/darp) | 3 |  | Mac. $dot darwin: 3 (osx-arm64; osx-x64: pending) $dot [proof](p.md) |")
} 'pending'
Assert-Throws 'linux note: only linux-arm64 is ever pending (linux-x64 is the banked flavour)' {
    Read-FixtureRoster @("| [``linx/pkg``](https://x/linx) | 3 |  | Wrong way round. $dot linux: 9 (linux-arm64; linux-x64: pending) $dot [proof](p.md) |")
} 'only linux-arm64 is pending'
# A MALFORMED note never reads as prose (G's second read): a segment start the parser cannot read is refused by name.
foreach ($case in @(@('a missing colon', 'linux: 5 (linux-x64; linux-arm64 5)'), @('a misspelt pending', 'linux: 5 (linux-x64; linux-arm64: pendng)'), @('a non-numeric reading', 'darwin: 7 (osx-arm64; osx-x64: x)'))) {
    Assert-Throws "per-RID note: $($case[0]) is refused, never read as prose" {
        Read-FixtureRoster @("| [``mal/pkg``](https://x/mal) | 3 |  | Malformed. $dot $($case[1]) $dot [proof](p.md) |")
    } 'cannot read'
}
$savedRid = $env:RID
try {
    $env:RID = 'linux-arm64'
    Assert-Equal 'sweep host RID: a linux leg''s RID names its flavour' 'linux-arm64' (Get-SweepHostRid -Goos 'linux')
    $env:RID = 'linux-x64'
    Assert-Equal 'sweep host RID: the x64 leg' 'linux-x64' (Get-SweepHostRid -Goos 'linux')
    $env:RID = 'osx-x64'
    Assert-Equal 'sweep host RID: a mac RID never answers for linux' $true ((Get-SweepHostRid -Goos 'linux') -cne 'osx-x64')
}
finally { $env:RID = $savedRid }

# The win-arm64 reading: the windows build in an arm64 process, beside the columns and never against them.
$armRow = (Read-FixtureRoster @("| [``wa/pkg``](https://x/wa) | 536 |  | Two chips. $dot win-arm64: 535 + 1 $dot linux: 536 $dot [proof](p.md) |"))[0]
$armPending = (Read-FixtureRoster @("| [``wp/pkg``](https://x/wp) | 9 | 2 | Not read. $dot win-arm64: pending |"))[0]
Assert-Equal 'win-arm64: the reading, and the columns beside it' '535/1/False/536' "$($armRow.WinArm64.Expected)/$($armRow.WinArm64.Disclosed)/$($armRow.WinArm64.Pending)/$($armRow.Expected)"
Assert-Equal 'win-arm64: a row without one has none' $true ($null -eq $plain.WinArm64)
foreach ($case in @(@('an Arm64 PC reads its own reading', $armRow, 'win-arm64', '535/1/windows (win-arm64)'), @('any other Windows host reads the columns', $armRow, '', '536/0/columns'),
        @('pending reads the columns', $armPending, 'win-arm64', '9/2/columns'), @('no reading reads the columns', $plain, 'win-arm64', '12/0/columns'))) {
    $read = Get-RosterRowExpectation -Row $case[1] -Goos 'windows' -Rid $case[2]
    Assert-Equal "win-arm64 expectation: $($case[0])" $case[3] "$($read.Expected)/$($read.Disclosed)/$($read.Source)"
}
Assert-Equal 'win-arm64 expectation: linux never reads it' '536/0/linux' ("$((Get-RosterRowExpectation -Row $armRow -Goos 'linux' -Rid 'linux-x64').Expected)/$((Get-RosterRowExpectation -Row $armRow -Goos 'linux' -Rid 'linux-x64').Disclosed)/$((Get-RosterRowExpectation -Row $armRow -Goos 'linux' -Rid 'linux-x64').Source)")
Assert-Throws 'win-arm64: a misspelt reading is refused by name' {
    Read-FixtureRoster @("| [``wm/pkg``](https://x/wm) | 3 |  | Prose. $dot win-arm64: pendng $dot [proof](p.md) |")
} "'win-arm64:' reading the parser cannot read"
Assert-Throws 'win-arm64: two readings are refused' {
    Read-FixtureRoster @("| [``wt/pkg``](https://x/wt) | 3 |  | Prose. $dot win-arm64: 3 $dot win-arm64: 4 $dot [proof](p.md) |")
} "more than one 'win-arm64' reading"
$savedRid = $env:RID
try {
    $env:RID = 'win-arm64'
    Assert-Equal 'sweep host RID: the win-arm64 leg names itself' 'win-arm64' (Get-SweepHostRid -Goos 'windows')
    $env:RID = 'win-x64'
    Assert-Equal 'sweep host RID: the win-x64 leg reads the columns' '' (Get-SweepHostRid -Goos 'windows')
}
finally { $env:RID = $savedRid }

# ---- 1a. the per-row EXECUTION annotation (owner ruling 2026-08-30, Option A) ---------------------
# The annotation names the local execution CONFIG a row's pipeline leg runs under -- an execution
# property, never a platform one. The load-bearing assertions here are the NEGATIVE ones: an
# unannotated row must carry no config and produce an EMPTY argument list, because "nothing changes
# for a row that did not opt in" is the whole ruling and this is where it is provable without
# running the gate.
Assert-Equal 'execution: the annotation parses' 'release-tc0' $byName['exec/pkg'].Execution
Assert-Equal 'execution: an unannotated row carries none' $true ($null -eq $byName['plain/pkg'].Execution)
Assert-Equal 'execution: it coexists with a per-OS annotation' 'release-tc0' $byName['execann/pkg'].Execution
Assert-Equal 'execution: the per-OS annotation beside it still parses' 5 $byName['execann/pkg'].OS['linux'].Expected
Assert-Equal 'execution: the per-OS disclosed half beside it still parses' 1 $byName['execann/pkg'].OS['linux'].Disclosed
Assert-Equal 'execution: it is not a per-OS annotation and mints no OS key' 0 $byName['exec/pkg'].OS.Count
Assert-Equal 'execution: the columns are untouched by it' 4 $byName['exec/pkg'].Expected

# Prose immunity, the same both-ends anchoring the per-OS forms rely on: a segment that continues
# into words after the config name is a sentence, not an annotation.
Assert-Equal 'execution prose: a segment continuing past the config is not an annotation' $true `
    ($null -eq $byName['execprose/pkg'].Execution)

# A config the mapping does not know is refused BY NAME rather than degraded to the default path --
# a silently-ignored config reads to its author as opted in while running the default, which is the
# exact failure the annotation exists to prevent.
Assert-Throws 'execution: an unknown config is refused by name' {
    Read-FixtureRoster @("| [``x/pkg``](https://x/x) | 3 |  | Typo. $dot execution: release $dot [proof](p.md) |")
} 'unknown execution annotation'
Assert-Throws 'execution: a repeated annotation is refused' {
    Read-FixtureRoster @("| [``y/pkg``](https://x/y) | 3 |  | Twice. $dot execution: release-tc0 $dot execution: release-tc0 $dot [proof](p.md) |")
} 'more than one execution annotation'

# The config -> converter-argument mapping, which is what actually moves a gate's invocation. The
# empty case is asserted first and hardest: it is the "nothing changes" guarantee in one line.
Assert-Equal 'execution args: no config contributes nothing' 0 (@(Get-RosterExecutionArgs $null)).Count
Assert-Equal 'execution args: an empty config contributes nothing' 0 (@(Get-RosterExecutionArgs '')).Count
# These assert the CURRENT converter flags. They were briefly wrong -- asserting the retired
# `-test-release-tc0` while _roster.ps1 already emitted `-test-config Release` -- and were corrected
# in train 12; the lesson kept here is that a mapping guard has to name the flags the converter
# actually parses, or it guards the wrong thing in the one direction that matters.
Assert-Equal 'execution args: release-tc0 maps to the converter flag' '-test-config Release' `
    ((@(Get-RosterExecutionArgs 'release-tc0')) -join ' ')
Assert-Equal 'execution args: release-tc0 contributes exactly two arguments' 2 (@(Get-RosterExecutionArgs 'release-tc0')).Count
# The opt-OUT mirror (2026-09-02, the Release+TC0 default flip). It states its WHOLE configuration --
# -test-config Release AND -test-tiered -- rather than leaning on the converter's default being
# Release, so the annotation cannot change meaning if a default moves again.
Assert-Equal 'execution args: release-tiered maps to the converter flags' '-test-config Release -test-tiered' `
    ((@(Get-RosterExecutionArgs 'release-tiered')) -join ' ')
Assert-Equal 'execution args: release-tiered contributes exactly three arguments' 3 (@(Get-RosterExecutionArgs 'release-tiered')).Count
Assert-Equal 'execution values: both configs are known to the roster vocabulary' 'release-tc0, release-tiered' `
    (($RosterExecutionValues | Sort-Object) -join ', ')
Assert-Throws 'execution args: an unknown config throws rather than running the default path' {
    Get-RosterExecutionArgs 'no-such-config'
} 'Unknown execution config'

# ---- 1b. the sweep's classification rule ---------------------------------------------------------
# The rule the sweep reports from, exercised without running the gate. The WINDOWS rows come first
# and matter most: they are the proof that the reachable classes on Windows are exactly the three
# that existed before the OS dimension did.
$winPlain = Get-RosterRowExpectation -Row $plain -Goos 'windows'          # columns 12 / 0
$winAnnotated = Get-RosterRowExpectation -Row $annotated -Goos 'windows'  # columns 17 / 1
$linAnnotated = Get-RosterRowExpectation -Row $annotated -Goos 'linux'    # annotation 18 / 1
$linPlain = Get-RosterRowExpectation -Row $plain -Goos 'linux'            # columns 12 / 0

Assert-Equal 'windows: a row at its banked count passes' 'pass' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 12 -GotDisclosed 0 -TargetGoos 'windows')
Assert-Equal 'windows: a row off its banked count is a count failure' 'count' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 13 -GotDisclosed 0 -TargetGoos 'windows')
Assert-Equal 'windows: a proven host-conditional surplus passes' 'host-conditional' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 18 -GotDisclosed 0 -TargetGoos 'windows' -HostConditionalAccepted)
Assert-Equal 'windows: the disclosed count is NOT re-enforced on the columns path' 'pass' `
    (Get-SweepRowClassification -Expectation $winAnnotated -Got 17 -GotDisclosed 4 -TargetGoos 'windows')
Assert-Equal 'windows: an annotated row is still judged by its columns' 'count' `
    (Get-SweepRowClassification -Expectation $winAnnotated -Got 18 -GotDisclosed 1 -TargetGoos 'windows')
Assert-Equal 'windows: comparison-validated-at-count is unreachable' 'count' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 99 -GotDisclosed 0 -TargetGoos 'windows')

Assert-Equal 'linux: an annotated row passes at its linux count' 'pass' `
    (Get-SweepRowClassification -Expectation $linAnnotated -Got 18 -GotDisclosed 1 -TargetGoos 'linux')
Assert-Equal 'linux: an annotated row off its linux count is a count failure' 'count' `
    (Get-SweepRowClassification -Expectation $linAnnotated -Got 17 -GotDisclosed 1 -TargetGoos 'linux')
Assert-Equal 'linux: an annotated row whose disclosures moved is named as that' 'disclosed-moved' `
    (Get-SweepRowClassification -Expectation $linAnnotated -Got 18 -GotDisclosed 0 -TargetGoos 'linux')
Assert-Equal 'linux: a moved disclosure is never absorbed as host-conditional' 'disclosed-moved' `
    (Get-SweepRowClassification -Expectation $linAnnotated -Got 19 -GotDisclosed 0 -TargetGoos 'linux' -HostConditionalAccepted)
$linHcd = Get-RosterRowExpectation -Row $byName['hcd/pkg'] -Goos 'linux'          # annotation 87 / 1
Assert-Equal 'linux: the host-conditional-disclosure row passes at its banking-host reading' 'pass' `
    (Get-SweepRowClassification -Expectation $linHcd -Got 87 -GotDisclosed 1 -TargetGoos 'linux')
Assert-Equal 'linux: the fired reading is disclosed-moved until PROVEN' 'disclosed-moved' `
    (Get-SweepRowClassification -Expectation $linHcd -Got 86 -GotDisclosed 2 -TargetGoos 'linux')
Assert-Equal 'linux: the PROVEN fired reading is its own class' 'host-conditional-disclosure' `
    (Get-SweepRowClassification -Expectation $linHcd -Got 86 -GotDisclosed 2 -TargetGoos 'linux' -HostConditionalDisclosureAccepted)
Assert-Equal 'linux: an unannotated row still passes at the windows count' 'pass' `
    (Get-SweepRowClassification -Expectation $linPlain -Got 12 -GotDisclosed 0 -TargetGoos 'linux')
Assert-Equal 'linux: an unannotated row off the windows count is comparison-validated-at-count' 'unbanked-count' `
    (Get-SweepRowClassification -Expectation $linPlain -Got 14 -GotDisclosed 0 -TargetGoos 'linux')
Assert-Equal 'linux: a lost verdict on an unannotated row is also unbanked, never a silent pass' 'unbanked-count' `
    (Get-SweepRowClassification -Expectation $linPlain -Got 1 -GotDisclosed 0 -TargetGoos 'linux')

# The n/a row end to end: inapplicable on its annotated OS at ANY count, columns as ever on Windows.
$linNa = Get-RosterRowExpectation -Row $byName['winonly/pkg'] -Goos 'linux'
Assert-Equal 'n/a expectation: inapplicable and named' $false $linNa.Applicable
Assert-Equal 'n/a expectation: source is the annotation' 'linux' $linNa.Source
Assert-Equal 'n/a classification: not-applicable at any count' 'not-applicable' `
    (Get-SweepRowClassification -Expectation $linNa -Got 0 -GotDisclosed 0 -TargetGoos 'linux')
Assert-Equal 'n/a classification: not-applicable even at a plausible count' 'not-applicable' `
    (Get-SweepRowClassification -Expectation $linNa -Got 21 -GotDisclosed 0 -TargetGoos 'linux')
Assert-Equal 'n/a on Windows: the columns answer exactly as before' 'pass' `
    (Get-SweepRowClassification -Expectation (Get-RosterRowExpectation -Row $byName['winonly/pkg'] -Goos 'windows') -Got 21 -GotDisclosed 0 -TargetGoos 'windows')

Assert-Equal 'windows: a proven capability-absent shortfall passes' 'capability-absent' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 6 -GotDisclosed 0 -TargetGoos 'windows' -CapabilityAbsentAccepted)
Assert-Equal 'linux: a moved disclosure is never absorbed as capability-absent either' 'disclosed-moved' `
    (Get-SweepRowClassification -Expectation $linAnnotated -Got 12 -GotDisclosed 0 -TargetGoos 'linux' -CapabilityAbsentAccepted)

Assert-Equal 'windows: a proven host-limited shortfall passes as its own class' 'host-limit' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 6 -GotDisclosed 0 -TargetGoos 'windows' -HostLimitAccepted)
Assert-Equal 'linux: a moved disclosure is never absorbed as host-limited either' 'disclosed-moved' `
    (Get-SweepRowClassification -Expectation $linAnnotated -Got 12 -GotDisclosed 0 -TargetGoos 'linux' -HostLimitAccepted)
# It is a THIRD bucket, never a re-spelling of the second: a caller that proved neither still gets
# the same hard count failure, and the two switches never collapse into one another.
Assert-Equal 'windows: an unproven shortfall is still a count failure with the new bucket present' 'count' `
    (Get-SweepRowClassification -Expectation $winPlain -Got 6 -GotDisclosed 0 -TargetGoos 'windows')

# ---- 1b2. the capability-absent mirror check, exercised end to end ------------------------------
# Test-CapabilityAbsentDelta/Get-CapabilityAbsentVerdict have no roster-row fixture of their own
# (they read a comparison record and a committed proof page, not a table row), so this proves the
# PURE function directly with a synthetic block and verdict maps -- the same evidence shape a real
# sweep run hands it, built by hand instead of by a pipeline. Six sub-tests spawn under a
# three-verdict block for a small, readable fixture; the real crypto/tls block is 3,243.
$block = [PSCustomObject]@{ Test = 'TestFakeSuite'; BlockSize = 3 }
$fullBankedNames = @('TestOther', 'TestFakeSuite', 'TestFakeSuite/case1', 'TestFakeSuite/case2')
# Fixture verdict maps are built in the shape ConvertFrom-ComparisonRecord actually produces --
# ordinal dictionaries, not PSCustomObjects (a PSObject cannot even hold the case-only verdict-name
# pairs a legal record may carry; see the reader's own fixture below).
function New-VerdictMap([hashtable] $Verdicts) {
    $map = New-Object 'System.Collections.Generic.Dictionary[string,string]' ([System.StringComparer]::Ordinal)
    foreach ($name in $Verdicts.Keys) { $map.Add([string]$name, [string]$Verdicts[$name]) }
    return , $map
}
$fullComparison = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass'; 'TestFakeSuite/case1' = 'pass'; 'TestFakeSuite/case2' = 'skip' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass'; 'TestFakeSuite/case1' = 'pass'; 'TestFakeSuite/case2' = 'skip' }
}
$absentComparison = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip' }
}
# The shape a REAL capability-less host produces, measured 2026-08-28: the block root FAILS on both
# runtimes (Go's own oracle t.Fatal's -- crypto/tls's TestBogoSuite has no capability-absent skip
# branch at all), and the converter accounts a host-conditionally annotated root as DISCLOSED in
# exactly that shape, so the live disclosed count is the banked one PLUS the root.
$absentFailComparison = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
    disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
}

# A SKIP root is an agreed match and STAYS in the matched count, so its collapse loses BlockSize - 1
# verdicts (Got 2 here), where a FAIL root is disclosed and loses the whole block (Got 1). Until
# 2026-09-26 the SKIP fixtures below used Got 1 -- a shape no real run produces (os measured it:
# 1103 = 1105 - 2 against a three-verdict block) -- which is why the rule never fired for os.
Assert-Equal 'capability-absent: the clean SKIP collapse (root stays matched, shortfall BlockSize - 1) is accepted' $true `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 2 -Comparison $absentComparison -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: a SKIP root at the FAIL shortfall (BlockSize) is refused -- keyed, never loosened' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $absentComparison -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: a FAIL root at the SKIP shortfall (BlockSize - 1) is refused -- keyed, never loosened' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 2 -Comparison $absentFailComparison -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: the MEASURED collapse -- agreeing FAIL with the root disclosed -- is accepted' $true `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $absentFailComparison -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: an agreeing FAIL whose extra disclosure is some OTHER row is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        disclosed = @('TestSomethingElse (alloc-profile): unrelated')
    }) -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: an agreeing FAIL that discloses nothing at all is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
    }) -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: an agreeing SKIP that nonetheless discloses the root is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 2 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip' }
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames).Accepted
# THE control that keeps a capable-but-slow host red. Identical shortfall, identical 1 matched,
# identical absent fan-out -- and Go PASSED, so the matrix was established and the loss is the
# converted side's alone. This is the i7-5820K's real crypto/tls shape; absorbing it would convert a
# measured divergence into a green.
Assert-Equal 'capability-absent: Go pass / C# fail (capability PRESENT, converted side missed it) is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames).Accepted
# The control the i7-5820K's real crypto/tls run produced on 2026-08-28, and the one every count
# above fails to tell apart: fail/fail, one collapsed root, the disclosed count exactly where an
# absent capability would put it -- and the capability was PRESENT, Go's flaky handful of failures
# inside a matrix it fully fanned out. The withdrawn rows are the only evidence that says so.
Assert-Equal 'capability-absent: an agreeing FAIL whose Go side DID fan out (rows withdrawn) is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
    }) -BankedNames $fullBankedNames).Accepted
# ...and a withdrawal that belongs to some OTHER disclosed root says nothing about this block.
Assert-Equal 'capability-absent: a withdrawal outside the block does not disqualify the collapse' $true `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
        withdrawn = @('TestSomethingElse/case1')
    }) -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: a shortfall that is not the registered block size is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 3 -Comparison $absentComparison -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: a surplus (the surplus mechanism''s job, not this one''s) is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 5 -Comparison $fullComparison -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: a subtest surviving alongside the collapse is refused, not absorbed' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 2 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip'; 'TestFakeSuite/case1' = 'skip' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip'; 'TestFakeSuite/case1' = 'skip' }
    }) -BankedNames $fullBankedNames).Accepted
Assert-Equal 'capability-absent: the top-level test agreeing on PASS instead of SKIP is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
    }) -BankedNames $fullBankedNames).Accepted
# A disclosed count that moved for an unrelated reason. The banked shape here is 4 matched + 1
# disclosed (TestPinned), the collapse is the clean skip -- so the expected live count is that same
# 1, and a second disclosure means something OTHER than the capability moved.
Assert-Equal 'capability-absent: a moved disclosed count is refused, not a capability shape' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 1 -Block $block -Got 2 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestPinned = 'pass'; TestFakeSuite = 'skip' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestPinned = 'fail'; TestFakeSuite = 'skip' }
        disclosed = @('TestPinned (alloc-profile): x', 'TestOther (alloc-profile): y')
    }) -BankedNames @('TestOther', 'TestPinned', 'TestFakeSuite', 'TestFakeSuite/case1', 'TestFakeSuite/case2')).Accepted
Assert-Equal 'capability-absent: an unaccounted extra live verdict is refused' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 2 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip'; TestRogue = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip'; TestRogue = 'pass' }
    }) -BankedNames $fullBankedNames).Accepted

# os's measured shape in miniature (2026-09-26, the i9, no symlink privilege): the block root SKIPS on
# both runtimes at testenv.MustHaveSymlink, its two subtests are never spawned, and the row's two
# disclosures (both alloc tests) stand unchanged -- banked 4 + 2 (root, InRoot, NoRoot, TestOther),
# read 2 + 2. The privileged host is the second arm: it reads the banked count, which classifies as a
# plain pass BEFORE any absorption is consulted (the sweep calls the rule only when the class is not
# 'pass') -- a scratch stand-in for a privileged run, not one.
$osBlock = [PSCustomObject]@{ Test = 'TestOpenFileCreateExclDanglingSymlink'; BlockSize = 3 }
$osBankedNames = @('TestOther', 'TestUTF16Alloc', 'TestWriteStringAlloc', 'TestOpenFileCreateExclDanglingSymlink',
    'TestOpenFileCreateExclDanglingSymlink/InRoot', 'TestOpenFileCreateExclDanglingSymlink/NoRoot')
$osUnprivileged = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestUTF16Alloc = 'pass'; TestWriteStringAlloc = 'pass'; TestOpenFileCreateExclDanglingSymlink = 'skip' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestUTF16Alloc = 'fail'; TestWriteStringAlloc = 'fail'; TestOpenFileCreateExclDanglingSymlink = 'skip' }
    disclosed = @('TestUTF16Alloc (deferred): x', 'TestWriteStringAlloc (deferred): y')
}
Assert-Equal 'capability-absent: os unprivileged -- SKIP root, InRoot/NoRoot absent -- is accepted at banked - 2' $true `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 2 -Block $osBlock -Got 2 -Comparison $osUnprivileged -BankedNames $osBankedNames).Accepted
Assert-Equal 'capability-absent: os privileged reads the banked count, a plain pass that never consults the rule' 'pass' `
    (Get-SweepRowClassification -Expectation $winPlain -Got $winPlain.Expected -GotDisclosed 0 -TargetGoos 'windows')

# ---- 1b2b. the host-conditional DISCLOSURE arm (Q31), exercised end to end ------------------------
# Test-HostConditionalDisclosureDelta reads the live record alone. The fixture is os/exec's measured
# shape: banked 87 + 1 on the Linux bank host (TestExtraFiles runs there, Go=pass / C#=pass), and
# 86 + 2 on a container whose single-file published host holds 97 descriptors in 3..100, where the
# platform-skip entry fires (Go=pass / C#=skip) -- one verdict changing column, nothing else.
$hcdNames = @('TestExtraFiles')
$hcdFired = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestExtraFiles = 'pass'; TestCredentialNoSetGroups = 'pass' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestExtraFiles = 'skip'; TestCredentialNoSetGroups = 'fail' }
    disclosed = @('TestCredentialNoSetGroups (host-limit): the seam names the field', 'TestExtraFiles (platform-skip): source-defined platform skip')
}
$hcdResult = Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 86 -GotDisclosed 2 -Comparison $hcdFired
Assert-Equal 'host-conditional-disclosure: the fired reading is accepted' $true $hcdResult.Accepted
Assert-Equal 'host-conditional-disclosure: the accepted result names what fired' 'TestExtraFiles' ($hcdResult.Fired -join ',')
Assert-Equal 'host-conditional-disclosure: the banking-host reading has nothing to absorb' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 87 -GotDisclosed 1 -Comparison $hcdFired).Accepted
Assert-Equal 'host-conditional-disclosure: a lost verdict beside the fired one is refused (85 + 2)' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 85 -GotDisclosed 2 -Comparison $hcdFired).Accepted
Assert-Equal 'host-conditional-disclosure: a second, unnamed disclosure is refused (86 + 3)' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 86 -GotDisclosed 3 -Comparison $hcdFired).Accepted
Assert-Equal 'host-conditional-disclosure: the moved verdict being some OTHER name is refused' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 86 -GotDisclosed 2 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestExtraFiles = 'pass'; TestSomethingElse = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestExtraFiles = 'pass'; TestSomethingElse = 'skip' }
        disclosed = @('TestCredentialNoSetGroups (host-limit): the seam names the field', 'TestSomethingElse (platform-skip): unrelated')
    })).Accepted
Assert-Equal 'host-conditional-disclosure: the named entry firing in any other shape is refused (Go=pass / C#=fail)' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 86 -GotDisclosed 2 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestExtraFiles = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestExtraFiles = 'fail' }
        disclosed = @('TestCredentialNoSetGroups (host-limit): the seam names the field', 'TestExtraFiles (platform-skip): source-defined platform skip')
    })).Accepted
# The mirror shape (2026-11-14, internal/trace on darwin): Go=skip / C#=pass, one verdict changing
# column, is absorbed like Go=pass / C#=skip; a Go failure beside a converted pass, or a converted
# failure beside a Go skip, is not.
$hcdMirror = { param($go, $cs) [PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; 'TestTraceCPUProfile/Default' = $go }
        csharp = New-VerdictMap @{ TestOther = 'pass'; 'TestTraceCPUProfile/Default' = $cs }
        disclosed = @('TestTraceCPUProfile/Default (host-identity): both sides run one native Go program')
    } }
Assert-Equal 'host-conditional-disclosure: the mirror shape (Go=skip / C#=pass) is accepted' $true `
    (Test-HostConditionalDisclosureDelta -Expected 187 -Disclosed 0 -Names @('TestTraceCPUProfile/Default') -Got 186 -GotDisclosed 1 -Comparison (& $hcdMirror 'skip' 'pass')).Accepted
Assert-Equal 'host-conditional-disclosure: Go=fail / C#=pass is refused' $false `
    (Test-HostConditionalDisclosureDelta -Expected 187 -Disclosed 0 -Names @('TestTraceCPUProfile/Default') -Got 186 -GotDisclosed 1 -Comparison (& $hcdMirror 'fail' 'pass')).Accepted
Assert-Equal 'host-conditional-disclosure: Go=skip / C#=fail is refused' $false `
    (Test-HostConditionalDisclosureDelta -Expected 187 -Disclosed 0 -Names @('TestTraceCPUProfile/Default') -Got 186 -GotDisclosed 1 -Comparison (& $hcdMirror 'skip' 'fail')).Accepted
Assert-Equal 'host-conditional-disclosure: a row naming nothing absorbs nothing' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names @() -Got 86 -GotDisclosed 2 -Comparison $hcdFired).Accepted
Assert-Equal 'host-conditional-disclosure: a record without verdict maps is refused' $false `
    (Test-HostConditionalDisclosureDelta -Expected 87 -Disclosed 1 -Names $hcdNames -Got 86 -GotDisclosed 2 -Comparison ([PSCustomObject]@{ disclosed = @('TestExtraFiles (platform-skip): x') })).Accepted

# ---- 1b2c. the host-conditional FAMILY form (R1; COORD 20261125T172300Z and 172751Z) ---------------
# A capability-gated test can spawn thousands of subtests (internal/runtime/gc/scan's AVX-512 kernels: 6,166 on a
# hosted AVX-512 runner, none elsewhere), too many to name one by one. A FAMILY names a parent and its subtests:
# `Parent/...` (U+2026) with its exact size `(+N)`, derived from the evidence. The sweep accepts the floor, or the floor
# plus EXACTLY the sizes of the families that ran. Go runs none of a family or all of it, so a family is all or
# nothing, and an in-between count fails. Every extra row agrees on both runtimes. A family's parent may change only
# from skip to pass, on both sides. On an OS-annotated row (no committed proof page for that OS), the floor's name set
# is the live record outside the families, and it must number exactly floor + disclosed.
$ell = [string][char]0x2026      # U+2026 HORIZONTAL ELLIPSIS -- the family marker
$famParsed = Read-FixtureRoster @(
    "| [``fam/pkg``](https://x/fam) | 4 |  | Kernels $dot host-conditional (wide vectors): ``TestE/$ell`` (+3), ``TestS/$ell`` (+2), ``TestX`` $dot linux: 7 $dot [proof](p.md) |"
)
Assert-Equal 'family: the row parses' 1 $famParsed.Count
Assert-Equal 'family: exact names stay in Conditional' 'TestX' ($famParsed[0].Conditional -join ',')
Assert-Equal 'family: parents and sizes parse, in order' 'TestE:3,TestS:2' (($famParsed[0].ConditionalFamilies | ForEach-Object { "$($_.Parent):$($_.Size)" }) -join ',')
Assert-Equal 'family: the OS annotation beside it still parses' 7 $famParsed[0].OS['linux'].Expected
Assert-Equal 'family: a row without families carries none' 0 @($byName['cond/pkg'].ConditionalFamilies).Count
Assert-Throws 'family: a family without its size is refused' {
    Read-FixtureRoster @("| [``famnosize/pkg``](https://x/f) | 4 |  | K $dot host-conditional (w): ``TestE/$ell`` $dot [proof](p.md) |")
} 'family'
Assert-Throws 'family: a size on a plain name is refused' {
    Read-FixtureRoster @("| [``sizenofam/pkg``](https://x/f) | 4 |  | K $dot host-conditional (w): ``TestE`` (+3) $dot [proof](p.md) |")
} 'size'

# The floor: 4 verdicts, both families' parents skipping on both sides. A capable host runs every subtest.
$famFamilies = @([PSCustomObject]@{ Parent = 'TestE'; Size = 3 }, [PSCustomObject]@{ Parent = 'TestS'; Size = 2 })
$famBanked = @('TestOther', 'TestA', 'TestE', 'TestS')
function New-FamilyComparison([hashtable] $Go, [hashtable] $CSharp) {
    return [PSCustomObject]@{ go = New-VerdictMap $Go; csharp = New-VerdictMap $CSharp }
}
$famAllGo = @{ TestOther = 'pass'; TestA = 'pass'; TestE = 'pass'; 'TestE/1' = 'pass'; 'TestE/2' = 'pass'; 'TestE/3' = 'pass'
               TestS = 'pass'; 'TestS/1' = 'pass'; 'TestS/2' = 'pass' }
$famAll = New-FamilyComparison $famAllGo $famAllGo
$famOneGo = @{ TestOther = 'pass'; TestA = 'pass'; TestE = 'pass'; 'TestE/1' = 'pass'; 'TestE/2' = 'pass'; 'TestE/3' = 'pass'; TestS = 'skip' }
$famOne = New-FamilyComparison $famOneGo $famOneGo
$famPartialGo = @{ TestOther = 'pass'; TestA = 'pass'; TestE = 'pass'; 'TestE/1' = 'pass'; 'TestE/2' = 'pass'; TestS = 'skip' }
$famPartial = New-FamilyComparison $famPartialGo $famPartialGo

Assert-Equal 'family: a capable host, both families, floor + 3 + 2, is accepted' $true `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison $famAll -BankedNames $famBanked).Accepted
Assert-Equal 'family: one family ran and the other parent still skips (floor + 3), accepted' $true `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 7 -Comparison $famOne -BankedNames $famBanked).Accepted
Assert-Equal 'family: a family that ran in PART (2 of 3) is refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 6 -Comparison $famPartial -BankedNames $famBanked).Accepted
Assert-Equal 'family: the refusal names the family and its count' $true `
    ((Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 6 -Comparison $famPartial -BankedNames $famBanked).Reason -match 'TestE.*2 of 3')
Assert-Equal 'family: a count that is not floor plus whole families is refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 8 -Comparison $famAll -BankedNames $famBanked).Accepted
$famDisagreeCs = $famAllGo.Clone(); $famDisagreeCs['TestE/2'] = 'skip'
Assert-Equal 'family: a subtest the sides disagree on is refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison (New-FamilyComparison $famAllGo $famDisagreeCs) -BankedNames $famBanked).Accepted
$famParentCs = $famAllGo.Clone(); $famParentCs['TestE'] = 'skip'
Assert-Equal 'family: a parent that ran its family must pass on BOTH sides' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison (New-FamilyComparison $famAllGo $famParentCs) -BankedNames $famBanked).Accepted
$famParentFail = $famAllGo.Clone(); $famParentFail['TestE'] = 'fail'
Assert-Equal 'family: a parent that FAILS on both sides is not skip-to-pass, refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison (New-FamilyComparison $famParentFail $famParentFail) -BankedNames $famBanked).Accepted
$famOutsideGo = $famAllGo.Clone(); $famOutsideGo['TestZ/new'] = 'pass'
Assert-Equal 'family: an extra row outside every family is refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 10 -Comparison (New-FamilyComparison $famOutsideGo $famOutsideGo) -BankedNames $famBanked).Accepted
$famLostGo = $famAllGo.Clone(); [void]$famLostGo.Remove('TestA')
Assert-Equal 'family: a banked verdict missing beside a full family is refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 8 -Comparison (New-FamilyComparison $famLostGo $famLostGo) -BankedNames $famBanked).Accepted
Assert-Equal 'family: exact names and families together (floor + 1 + 3)' $true `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @('TestX') -Families $famFamilies -Got 8 `
        -Comparison (New-FamilyComparison ($famOneGo + @{ TestX = 'pass' }) ($famOneGo + @{ TestX = 'pass' })) -BankedNames $famBanked).Accepted
# A test withdrawn from both sides (host-fatal) stands in the record's disclosed list and in no count: neither the
# roster's disclosed column nor the proof page's table holds it (runtime: 63 banked, 68 in the record, five withdrawn).
$famWithdrawn = New-FamilyComparison $famAllGo $famAllGo
$famWithdrawn | Add-Member -NotePropertyName disclosed -NotePropertyValue @('TestHang (host-fatal): withdrawn from both sides')
Assert-Equal 'family: a withdrawn test does not move the disclosed count' $true `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison $famWithdrawn -BankedNames $famBanked).Accepted
$famDisclosedNew = New-FamilyComparison $famAllGo $famAllGo
$famDisclosedNew | Add-Member -NotePropertyName disclosed -NotePropertyValue @('TestHang (deferred): a disclosure that is not banked')
Assert-Equal 'family: a disclosure of another class is still a moved count' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison $famDisclosedNew -BankedNames $famBanked).Accepted
$famFatalRan = New-FamilyComparison $famAllGo $famAllGo
$famFatalRan | Add-Member -NotePropertyName disclosed -NotePropertyValue @('TestA (host-fatal): it has a verdict, so it was not withdrawn')
Assert-Equal 'family: a host-fatal entry whose test ran is still a moved count' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison $famFatalRan -BankedNames $famBanked).Accepted
# The OS-annotated path: no committed page for this OS, so the floor's name set is the live record outside the families.
Assert-Equal 'family: an OS-annotated row derives its floor from the live record, accepted' $true `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 9 -Comparison $famAll -BankedNames $null).Accepted
Assert-Equal 'family: an OS-annotated row whose live floor is short of the annotation is refused' $false `
    (Test-HostConditionalDelta -Expected 4 -Disclosed 0 -Conditional @() -Families $famFamilies -Got 8 -Comparison (New-FamilyComparison $famLostGo $famLostGo) -BankedNames $null).Accepted
Assert-Equal 'family: with no family, a live-derived floor is never used' $false `
    (Test-HostConditionalDelta -Expected 2 -Disclosed 0 -Conditional @('TestA') -Families @() -Got 3 `
        -Comparison (New-FamilyComparison @{ TestOther = 'pass'; TestB = 'pass'; TestA = 'pass' } @{ TestOther = 'pass'; TestB = 'pass'; TestA = 'pass' }) -BankedNames $null).Accepted
# The exact-name form keeps its contract: floor + k named rows, each agreeing.
Assert-Equal 'exact names: the existing form still accepts floor + k named rows' $true `
    (Test-HostConditionalDelta -Expected 2 -Disclosed 0 -Conditional @('TestA/one', 'TestA/two') -Got 4 `
        -Comparison (New-FamilyComparison @{ TestOther = 'pass'; TestA = 'pass'; 'TestA/one' = 'pass'; 'TestA/two' = 'pass' } @{ TestOther = 'pass'; TestA = 'pass'; 'TestA/one' = 'pass'; 'TestA/two' = 'pass' }) -BankedNames @('TestOther', 'TestA')).Accepted

# ---- 1b2a. the host-limited mirror -- the THIRD host state, exercised end to end ------------------
# The shape the capability-absent rule refuses on its LAST check, and must go on refusing: the
# capability was PRESENT, Go fanned the whole matrix out, and the converted side could not produce it
# inside the deadline the test itself carries. What makes it absorbable is not a weaker check, it is
# a THIRD evidence artifact the other rule never reads -- the package's COMMITTED disclosure manifest
# pinning the block root as `host-limit` -- plus the strongest identity evidence available anywhere
# in this family: the converter WITHDRAWS every Go-side row beneath a signature-matched disclosed
# root and publishes the list, so the record enumerates the lost verdicts by name and this rule
# requires that enumeration to BE the block's banked sub-verdicts, both directions, nothing else.
#
# ⚠ THE DISCRIMINATOR IS THE FAN-OUT, NOT THE ROOT PAIR, and both arms below are real. The tempting
# reading -- state 3 is Go-pass/C#-fail, state 2 is the agreeing non-pass -- is WRONG and would build
# a rule that refuses the very host it exists for: the i7 coordinator's measured crypto/tls run
# (2026-09-01) reports `TestBogoSuite` go='fail' C#='fail' with 3,242 rows withdrawn, because Go's
# oracle fans out every case in under a minute and its root still fails on a handful of them. Both
# arms are pinned here so neither can be lost to the other.
#
# Same three-verdict miniature as the block above: root + two cases, banked 4 matched + 0 disclosed,
# of which 3 are the block, so a host-limited run scores 1 matched + 1 disclosed (the root).
$hostLimitPin = [PSCustomObject]@{ Class = 'host-limit'; Signature = 'runner failed: exit status 1' }
$hostLimitComparison = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
    withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
    disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
}
# The MEASURED arm: the same run with Go's own root red too, which is what the sweep host produces.
$hostLimitFailComparison = [PSCustomObject]@{
    go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
    csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
    withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
    disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
}

Assert-Equal 'host-limit: the pinned arm -- Go pass, C# fail, block withdrawn, root disclosed -- is accepted' $true `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: the MEASURED arm -- Go fail, C# fail, block withdrawn, root disclosed -- is accepted' $true `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitFailComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted

# THE ADMISSION GATE, in both of its failure directions. Without a committed pin this rule would be
# a general "accept a block-sized shortfall", which is the change it exists not to be.
Assert-Equal 'host-limit: no committed pin refuses the identical evidence' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames -Pin $null).Accepted
Assert-Equal 'host-limit: a pin of some OTHER class refuses the identical evidence' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames -Pin ([PSCustomObject]@{ Class = 'alloc-profile'; Signature = 'x' })).Accepted

# THE BINDING PROPERTY: the shortfall must BE the block's own sub-verdicts. A right-SIZED loss whose
# withdrawn names are not the banked ones is exactly the cancellation this refuses to be fooled by --
# asserted in both directions, since a rogue loss and a rogue withdrawal cancel in the count.
Assert-Equal 'host-limit: a banked sub-verdict that was NOT withdrawn is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a withdrawn name the proof page does not bank is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case3')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: no fan-out at all is refused -- nothing proves WHICH verdicts were lost' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted

# THE PARTITION, asserted in BOTH directions on the two evidence shapes that differ ONLY in whether
# the Go side fanned out. $absentFailComparison is byte-identical to $hostLimitFailComparison but for
# the missing `withdrawn` rows -- same roots, same verdicts, same disclosure -- and the two rules
# answer oppositely on the pair. That is the whole design: neither rule is a relaxation of the other,
# and no run can be read both ways.
Assert-Equal 'partition: a fail/fail collapse with NO fan-out is capability-absent, refused here' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $absentFailComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'partition: ...and the capability-absent rule ACCEPTS that same no-fan-out evidence' $true `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $absentFailComparison `
        -BankedNames $fullBankedNames).Accepted
Assert-Equal 'partition: a fail/fail collapse WITH the fan-out is host-limited, accepted here' $true `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitFailComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'partition: ...and the capability-absent rule REFUSES that same fanned-out evidence' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitFailComparison `
        -BankedNames $fullBankedNames).Accepted
Assert-Equal 'partition: the capability-absent rule also refuses the Go-pass arm this rule accepts' $false `
    (Test-CapabilityAbsentDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames).Accepted

# The verdict pair. The CONVERTED side must be the half that failed, and a SKIPPED Go root is refused
# even with a full fan-out -- Go has no capability-absent skip branch here, and a skipping root
# cannot have fanned anything out, so such a record is incoherent rather than absorbable.
Assert-Equal 'host-limit: an agreeing SKIP root is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison $absentComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a SKIPPED Go root is refused even WITH the full fan-out' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'skip' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a C# side that did NOT fail is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted

# The remaining shapes, each closing one way a real change could pass for this one.
Assert-Equal 'host-limit: a shortfall that is not the registered block size is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 2 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a surplus is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 5 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a subtest surviving in the compared set is refused, not absorbed' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass'; 'TestFakeSuite/case1' = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail'; 'TestFakeSuite/case1' = 'pass' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a banked verdict OUTSIDE the block going missing is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: an unaccounted extra live verdict is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass'; TestRogue = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail'; TestRogue = 'pass' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (host-limit): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: a disclosed count that moved beyond the root is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (host-limit): x', 'TestOther (alloc-profile): y')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
Assert-Equal 'host-limit: an extra disclosure that is some OTHER row is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestSomethingElse (host-limit): unrelated')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
# The record's own class must agree with the pin: the compare oracle spells the class it actually
# applied into the entry, so pin and record describing different divergences is caught here.
Assert-Equal 'host-limit: a root disclosed under a class other than the pinned one is refused' $false `
    (Test-HostLimitDelta -Expected 4 -Disclosed 0 -Block $block -Got 1 -Comparison ([PSCustomObject]@{
        go = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'pass' }
        csharp = New-VerdictMap @{ TestOther = 'pass'; TestFakeSuite = 'fail' }
        withdrawn = @('TestFakeSuite/case1', 'TestFakeSuite/case2')
        disclosed = @('TestFakeSuite (performance-margin): the runner outruns its own deadline')
    }) -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted
# A row whose proof page and roster columns disagree carries inconsistent banked evidence -- absorb
# nothing, exactly as the sibling rule refuses there.
Assert-Equal 'host-limit: a proof page that disagrees with the roster columns is refused' $false `
    (Test-HostLimitDelta -Expected 5 -Disclosed 0 -Block $block -Got 2 -Comparison $hostLimitComparison `
        -BankedNames $fullBankedNames -Pin $hostLimitPin).Accepted

# ---- 1b3. the comparison-record reader's contract ------------------------------------------------
# The trap this pins (measured 2026-08-29, G's net/http pre-staging): a Go suite may legally hold
# verdict names differing ONLY by case (net/http's .../GZIP and .../gzip pairs), which 5.1's
# ConvertFrom-Json throws on and a PSObject cannot represent at all. The reader must carry the pair
# DISTINCTLY -- two keys, two different values -- because a folding parser can at best keep one, so
# distinct values are the fold-detector, not just the count.
$readerFixturePath = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-comparison-fixture-' + [guid]::NewGuid().ToString('n') + '.json')
try {
    [System.IO.File]::WriteAllText($readerFixturePath,
        '{"package":"fake","go":{"TestCase/GZIP":"pass","TestCase/gzip":"fail"},"csharp":{"TestCase/GZIP":"pass"},"withdrawn":["TestW"],"disclosed":["TestD (alloc-profile): x"]}',
        (New-Object System.Text.UTF8Encoding($false)))
    $readerRecord = ConvertFrom-ComparisonRecord -Path $readerFixturePath
    Assert-Equal 'reader: case-only verdict-name pair carried as TWO keys' 2 $readerRecord.go.Count
    Assert-Equal 'reader: upper-cased member keeps its own verdict' 'pass' $readerRecord.go['TestCase/GZIP']
    Assert-Equal 'reader: lower-cased member keeps its own verdict' 'fail' $readerRecord.go['TestCase/gzip']
    Assert-Equal 'reader: lookup is case-sensitive (absent case-variant is absent)' $false $readerRecord.csharp.ContainsKey('TestCase/gzip')
    Assert-Equal 'reader: withdrawn survives as an array' 'TestW' (@($readerRecord.withdrawn) -join ',')
    Assert-Equal 'reader: disclosed survives as an array' 1 (@($readerRecord.disclosed).Count)
}
finally {
    if (Test-Path $readerFixturePath) { Remove-Item $readerFixturePath -Force }
}
$readerAbsentPath = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-comparison-fixture-' + [guid]::NewGuid().ToString('n') + '.json')
try {
    [System.IO.File]::WriteAllText($readerAbsentPath, '{"package":"fake"}', (New-Object System.Text.UTF8Encoding($false)))
    $readerAbsent = ConvertFrom-ComparisonRecord -Path $readerAbsentPath
    Assert-Equal 'reader: an absent go map is null (the delta rules'' no-maps rejection still fires)' $true ($null -eq $readerAbsent.go)
    Assert-Equal 'reader: absent withdrawn/disclosed are null' $true (($null -eq $readerAbsent.withdrawn) -and ($null -eq $readerAbsent.disclosed))
}
finally {
    if (Test-Path $readerAbsentPath) { Remove-Item $readerAbsentPath -Force }
}

# ---- 1c. the exclusion-ledger parser's contract --------------------------------------------------
# The ledger row's first cell is a PLAIN code span and the roster row's is a LINKED one -- the shape
# difference is the only thing keeping two tables in one document apart, so it is pinned in BOTH
# directions: a roster-shaped row must not read as a ledger row, and a ledger row must not read as
# a roster row.
$ledgerFixture = Read-FixtureLedger @(
    "| ``ex/one`` | 0 | E1 | Nothing eligible on this target. | [ruling][r] |"
    "| ``ex/two`` | $dash | E2 | The oracle fails. | [ruling][r] |"
    "| ``ex/three`` | 6 | E3 | The subject is the replaced representation. | [ruling][r] |"
    "| [``ros/row``](https://x/ros) | 12 |  | A roster-shaped row. $dot [proof](p.md) |"
)

Assert-Equal 'ledger fixture: plain-code-span rows parse, the roster-shaped row does not' 3 $ledgerFixture.Count
Assert-Equal 'ledger columns: package' 'ex/one' $ledgerFixture[0].Package
Assert-Equal 'ledger columns: verdicts is the raw cell text' '0' $ledgerFixture[0].Verdicts
Assert-Equal 'ledger columns: class' 'E1' $ledgerFixture[0].Class
Assert-Equal 'ledger columns: a dashed verdicts cell still carries its class' 'E2' $ledgerFixture[1].Class
Assert-Equal 'ledger row does not read as a roster row' 0 `
    (@(Read-FixtureRoster @("| ``ex/one`` | 0 | E1 | Nothing eligible on this target. | [ruling][r] |")).Count)

# The ledger's ADDRESS, which is the half the shape above could never supply. Added 2026-09-22 after
# the H10 relocation seat put six more plain-code-span tables in this one document and 51 of this
# guard's 70 failures at master 3b48e0c8e0 were the ledger parser reading them. Each arm below is
# written so that REMOVING the scoping makes it fail:
#
#   out-of-section  a ledger-shaped row under a LATER sibling heading is not a ledger row, however
#                   perfectly it matches -- this is the relocation tables' exact position.
#   subsection      a row under the ledger's OWN deeper heading IS one; the section runs to the next
#                   heading of equal or higher level, so `### The 215, derived` belongs to it.
#   no heading      refuses, rather than reverting to the whole-document scan being removed here.
#   two headings    refuses; two addresses is an ambiguity, not a choice to make silently.
$ledgerScopeFixture = Read-FixtureLedger -Rows @(
    "| ``ex/one`` | 0 | E1 | Nothing eligible on this target. | [ruling][r] |"
) -Trailing @(
    ''
    '## The relocation map'
    ''
    '| banked row | decls | successor |'
    '|:--|--:|:--|'
    "| ``ex/moved`` | 7 | ``ex/successor`` 7 |"
)

# @() because ONE row comes back from the function as a bare [pscustomobject], and Windows PowerShell
# 5.1 gives that no .Count (pwsh 6.1+ does): the arm read '' under powershell.exe (1.24.13.2 battery).
Assert-Equal 'ledger scope: a ledger-shaped row under a LATER sibling heading is not a ledger row' 1 `
    @($ledgerScopeFixture).Count
Assert-Equal 'ledger scope: the row that parsed is the in-section one' 'ex/one' $ledgerScopeFixture[0].Package

$ledgerSubsectionFixture = Read-FixtureLedger -Rows @(
    "| ``ex/one`` | 0 | E1 | Nothing eligible on this target. | [ruling][r] |"
) -Trailing @(
    ''
    '### The derivation, dated'
    ''
    "| ``ex/two`` | 6 | E3 | Still the ledger's own section. | [ruling][r] |"
)

Assert-Equal 'ledger scope: the section runs through its OWN subsections' 2 $ledgerSubsectionFixture.Count

Assert-Throws 'ledger scope: no heading REFUSES rather than scanning the whole document' {
    Read-FixtureLedger -Rows @("| ``ex/one`` | 0 | E1 | Nothing. | [ruling][r] |") -Prefix @('# Some other page', '')
} 'no markdown heading reads'

Assert-Throws 'ledger scope: a DUPLICATED heading REFUSES rather than picking one' {
    Read-FixtureLedger -Rows @("| ``ex/one`` | 0 | E1 | Nothing. | [ruling][r] |") `
        -Trailing @('', '## Excluded packages', '')
} 'appears 2 times'

# ---- 1d. the -Hop rows carry their roster execution pins (NOTES-next-hop A3) -----------------------
# A sweep under -Hop runs the rows Get-HopPopulationRows builds, so a pin that row construction drops
# runs the package under the default config with nothing to say so. Each arm fails if the pin carry
# is removed: a banked row keeps its own pin, a relocated row takes its predecessor's, and two sources
# that disagree refuse rather than run under a config nobody chose.
function Read-FixtureHop {
    param([string[]] $RosterRows, [string[]] $Population, [string[]] $Relocations)

    $dir = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-hop-fixture-' + [guid]::NewGuid().ToString('n'))
    New-Item -ItemType Directory -Path $dir | Out-Null

    try {
        $roster = @(
            '| Package | Tests | Disclosed | What it exercises |'
            '|:--|:--:|:--:|:--|'
        ) + $RosterRows + @(
            ''
            '## Excluded packages'
            ''
            '| Package | Verdicts | Class | Mechanism | Rooting |'
            '|:--|:--:|:--:|:--|:--:|'
        )
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $dir 'roster.md'), ($roster -join "`r`n"), $utf8)
        [System.IO.File]::WriteAllText((Join-Path $dir 'population.txt'), (($Population -join "`n") + "`n"), $utf8)
        [System.IO.File]::WriteAllText((Join-Path $dir 'relocations.tsv'), ((@("source`ttarget") + $Relocations) -join "`n") + "`n", $utf8)
        return @(Get-HopPopulationRows -PopulationPath (Join-Path $dir 'population.txt') `
            -RosterPath (Join-Path $dir 'roster.md') -RelocationsPath (Join-Path $dir 'relocations.tsv'))
    }
    finally {
        if (Test-Path $dir) { Remove-Item $dir -Recurse -Force }
    }
}

$hopRosterRows = @(
    "| [``hop/pinned``](https://x/a) | 5 |  | Pinned. $dot execution: release-tiered $dot [proof](p.md) |"
    "| [``hop/plain``](https://x/b) | 3 |  | Unpinned. $dot [proof](p.md) |"
    "| [``hop/old``](https://x/c) | 4 |  | Relocated away, pinned. $dot execution: release-tc0 $dot [proof](p.md) |"
)
$hopFixture = Read-FixtureHop -RosterRows $hopRosterRows -Population @('hop/pinned', 'hop/plain', 'hop/new') `
    -Relocations @("hop/old`thop/new")
$hopByName = @{}
foreach ($row in $hopFixture) { $hopByName[$row.Package] = $row }

Assert-Equal 'hop pins: a banked row keeps its own execution pin' 'release-tiered' $hopByName['hop/pinned'].Execution
Assert-Equal 'hop pins: the pin reaches the dotnet test arguments' '-test-config Release -test-tiered' `
    ((Get-RosterExecutionArgs $hopByName['hop/pinned'].Execution) -join ' ')
Assert-Equal 'hop pins: an unpinned banked row stays unpinned' $true ($null -eq $hopByName['hop/plain'].Execution)
Assert-Equal "hop pins: a relocated row takes its predecessor's pin" 'release-tc0' $hopByName['hop/new'].Execution

Assert-Throws 'hop pins: relocation sources with DISAGREEING pins REFUSE rather than picking one' {
    Read-FixtureHop -RosterRows $hopRosterRows -Population @('hop/pinned', 'hop/new') `
        -Relocations @("hop/old`thop/new", "hop/plain`thop/new")
} "Hop row 'hop/new' inherits disagreeing execution pins"

# ---- 2. the roster's own arithmetic --------------------------------------------------------------
$rows = @(Get-ValidatedRosterRows -Path $table)
$lines = [System.IO.File]::ReadAllLines($table)

function Get-HeaderNumber {
    param([string[]] $Lines, [string] $Select, [string] $Pattern, [int] $Group = 1)

    foreach ($line in $Lines) {
        if ($line -match [regex]::Escape($Select) -and $line -match $Pattern) {
            return [int](($Matches[$Group]) -replace ',', '')
        }
    }

    return -1
}

$columnTotal = ($rows | Measure-Object -Property Expected -Sum).Sum
$columnDisclosed = ($rows | Measure-Object -Property Disclosed -Sum).Sum

Assert-Equal 'header: validated package count equals the table row count' $rows.Count `
    (Get-HeaderNumber $lines 'Phase 4 progress' '(\d+)\s*/\s*(\d+)\s+testable packages validated')
Assert-Equal 'header: matching verdicts equal the Tests column sum' $columnTotal `
    (Get-HeaderNumber $lines 'matching test verdicts' '([\d,]+)\s+matching test verdicts')
Assert-Equal 'header: disclosed equals the Disclosed column sum' $columnDisclosed `
    (Get-HeaderNumber $lines 'matching test verdicts' '([\d,]+)\s+disclosed')

$testable = Get-HeaderNumber $lines 'Phase 4 progress' '(\d+)\s*/\s*(\d+)\s+testable packages validated' 2
$percentText = ''
foreach ($line in $lines) {
    if ($line -match 'Phase 4 progress' -and $line -match '([\d.]+)%') { $percentText = $Matches[1]; break }
}
if ($testable -gt 0) {
    $expectedPercent = [math]::Round(($rows.Count / [double]$testable) * 100, 1, [MidpointRounding]::AwayFromZero)
    Assert-Equal 'header: the percentage follows from the two counts' ('{0:0.0}' -f $expectedPercent) $percentText
}

# The implementable-set line, derived the same way as everything above it: the excluded count from
# the ledger table, the denominator as the subtraction it states, the percentage recomputed. This
# line was the header's one hand-computed exception when it landed; now it can go stale as silently
# as its siblings can -- which is to say, not at all.
$ledger = @(Get-ExclusionLedgerRows -Path $table)

# Every ledger row's class must be one of the ruled exclusion classes -- an unruled class name is a
# row admitted outside the admission bar, not a new class this guard should learn silently.
foreach ($row in $ledger) {
    Assert-Equal "ledger: $($row.Package) carries a ruled class ($($ExclusionLedgerClasses -join '/'), got '$($row.Class)')" `
        $true ($ExclusionLedgerClasses -contains $row.Class)
}

# Excluded and validated are disjoint by construction: a package that validates has rejoined the
# denominator, and a row counted on both sides of the subtraction counts itself twice.
$rosterPackages = @($rows | ForEach-Object { $_.Package })
$excludedAndValidated = @($ledger | Where-Object { $rosterPackages -contains $_.Package } | ForEach-Object { $_.Package })
Assert-Equal 'ledger: no excluded package is also a roster row' '' ($excludedAndValidated -join ', ')

# The subtraction sign admits an ASCII hyphen beside U+2212 -- the arithmetic, not the glyph, is
# what this guards.
$minusClass = '[\-' + $minus + ']'
$honestSetPattern = '\((\d+)\s*' + $minusClass + '\s*(\d+)\s+excluded\s*=\s*(\d+)\)'
$honestRatioPattern = ':\s*(\d+)\s*/\s*(\d+)'
$implementable = $testable - $ledger.Count

Assert-Equal 'honest header: restates the naive denominator' $testable `
    (Get-HeaderNumber $lines 'Against the implementable set' $honestSetPattern)
Assert-Equal 'honest header: excluded count equals the ledger row count' $ledger.Count `
    (Get-HeaderNumber $lines 'Against the implementable set' $honestSetPattern 2)
Assert-Equal 'honest header: stated difference equals naive minus excluded' $implementable `
    (Get-HeaderNumber $lines 'Against the implementable set' $honestSetPattern 3)
Assert-Equal 'honest header: numerator equals the table row count' $rows.Count `
    (Get-HeaderNumber $lines 'Against the implementable set' $honestRatioPattern)
Assert-Equal 'honest header: denominator equals the implementable set' $implementable `
    (Get-HeaderNumber $lines 'Against the implementable set' $honestRatioPattern 2)

$honestPercentText = ''
foreach ($line in $lines) {
    if ($line -match 'Against the implementable set' -and $line -match '([\d.]+)%') { $honestPercentText = $Matches[1]; break }
}
if ($implementable -gt 0) {
    $expectedHonestPercent = [math]::Round(($rows.Count / [double]$implementable) * 100, 1, [MidpointRounding]::AwayFromZero)
    Assert-Equal 'honest header: the percentage follows from the two counts' ('{0:0.0}' -f $expectedHonestPercent) $honestPercentText
}

# ---- 2b. the header's N is a POPULATION FILE, not a sentence (ruled 2026-09-22) ------------------
# Everything above this point derives the header from the TABLE, which is the right authority for
# the numerator and for both column sums -- and is structurally incapable of saying anything about
# the DENOMINATOR. `$testable` is parsed from the header and compared to nothing: the table cannot
# know how many testable packages exist, so until now that one number was the header's unguarded
# exception, asserted by prose and reproducible only by whoever last re-derived it. That is the same
# shape as the phantom ledger row the 2026-09-02 ruling struck -- an arithmetic that "comes out
# right" over a membership nobody can check.
#
# It is checkable now because the population is ENUMERATED:
# docs/phase4/data/population-go<pinned release>.txt holds all N import paths. Four
# assertions follow from having it, and none of them can be satisfied by editing the header alone:
#   1. |population| == the header's N.
#   2. every BANKED row is a population member -- a row validated outside the denominator it is
#      counted in is a numerator that cannot be reached from the denominator.
#   3. every EXCLUSION row is a population member -- this is the struck-phantom rule, in code. Four
#      more rows were struck on 2026-09-22 for exactly this reason.
#   4. implementable == N - (exclusion rows), which 2's and 3's memberships make exact.
# The two percentages are asserted above and follow from these.
#
# READ ENDING-INSENSITIVELY, deliberately. The sibling instrument (shardmap.py) REFUSES on a CR byte
# in this file, because a CR there rides into a package name and every figure derived from it. This
# one trims instead: it is the roster's guard and runs on any checkout, and a lane whose clone
# predates the .gitattributes pin should get the arithmetic it asked for, not a line-endings lecture
# from the wrong instrument. Two guards, two questions.
#
# The file is the PINNED release's (version.props <GoStdLibVersion>, the release the roster's counts are
# banked at), generated into docs/phase4/data/ by src/go2cs/internal/genpopulation, and REFUSED BY NAME
# when absent -- never another release's (S4 follow-up, 2026-09-29). The pin, not the running Go tree,
# because this guard reads no Go sources and runs on any checkout; the sweep's own pin guard is what
# holds the running tree equal to it. hopA-inputs/recon-lists keeps hop A's dated copy, no longer read.
$rosterPinText = [System.IO.File]::ReadAllText((Join-Path $repo 'src/version.props'))
if ($rosterPinText -notmatch '<GoStdLibVersion>([^<]+)</GoStdLibVersion>') {
    throw 'check-roster-format: src/version.props carries no <GoStdLibVersion>, so the population of record cannot be chosen'
}
$populationPath = Join-Path $repo "docs/phase4/data/population-go$($Matches[1].Trim()).txt"
if (-not (Test-Path $populationPath)) {
    throw "check-roster-format: no population of record for the pinned release -- expected $populationPath (generate it with src/go2cs/internal/genpopulation)"
}

# Get-PopulationRows, the reader, lives in _roster.ps1 (2026-09-23): push-nuget.ps1's release census
# reads the rowless-candidate class through it too, and one reader is what keeps the two agreeing.

# The arithmetic itself, as a function over its four inputs rather than inline against the real
# ones. That is what lets the fixture arms below drive it with a POPULATION THAT DISAGREES -- an
# inline version could only ever be red-tested by editing the committed file, which is the exact
# "regress the tree and hope you restore it" shape the floor forbids relying on. Returns one string
# per violation, each NAMING what it found; an empty array is a clean reading.
function Test-PopulationArithmetic {
    param(
        [Parameter(Mandatory)][AllowEmptyCollection()][string[]] $Population,
        [Parameter(Mandatory)][AllowEmptyCollection()][string[]] $BankedPackages,
        [Parameter(Mandatory)][AllowEmptyCollection()][string[]] $ExcludedPackages,
        [Parameter(Mandatory)][int] $Testable,
        [Parameter(Mandatory)][int] $Implementable
    )

    $violations = New-Object System.Collections.Generic.List[string]
    $member = @{}
    foreach ($name in $Population) { $member[$name] = $true }

    if ($Population.Count -ne $Testable) {
        [void]$violations.Add("the header's N ($Testable) is not the population's size ($($Population.Count))")
    }

    $strayBanked = @($BankedPackages | Where-Object { -not $member.ContainsKey($_) })
    if ($strayBanked.Count -gt 0) {
        [void]$violations.Add("$($strayBanked.Count) banked row(s) outside the population: $($strayBanked -join ', ')")
    }

    $strayExcluded = @($ExcludedPackages | Where-Object { -not $member.ContainsKey($_) })
    if ($strayExcluded.Count -gt 0) {
        [void]$violations.Add("$($strayExcluded.Count) exclusion row(s) outside the population: $($strayExcluded -join ', ')")
    }

    $expectedImplementable = $Testable - $ExcludedPackages.Count
    if ($Implementable -ne $expectedImplementable) {
        [void]$violations.Add("implementable ($Implementable) is not N minus the exclusion rows ($Testable - $($ExcludedPackages.Count) = $expectedImplementable)")
    }

    return @($violations)
}

# RED FIRST. Each arm below was run BEFORE the live reading and each one FAILED BY NAME on the defect
# it plants; the whole set was then re-run green against a fixture that closes. The fixture universe
# is four names so the arms are readable, and every arm changes exactly ONE axis away from it.
$popFixture = @('ex/one', 'ex/two', 'ex/three', 'ex/four')

Assert-Equal 'population fixture: a closing arithmetic reports nothing' '' `
    ((Test-PopulationArithmetic -Population $popFixture -BankedPackages @('ex/one', 'ex/two') `
        -ExcludedPackages @('ex/three') -Testable 4 -Implementable 3) -join '; ')

Assert-Equal 'population arm: a header N that is not the population size fails, naming both counts' `
    "the header's N (5) is not the population's size (4)" `
    ((Test-PopulationArithmetic -Population $popFixture -BankedPackages @('ex/one', 'ex/two') `
        -ExcludedPackages @('ex/three') -Testable 5 -Implementable 4) -join '; ')

Assert-Equal 'population arm: an EXCLUSION row outside the population fails, by name' `
    '1 exclusion row(s) outside the population: ex/phantom' `
    ((Test-PopulationArithmetic -Population $popFixture -BankedPackages @('ex/one', 'ex/two') `
        -ExcludedPackages @('ex/phantom') -Testable 4 -Implementable 3) -join '; ')

Assert-Equal 'population arm: a BANKED row outside the population fails, by name' `
    '1 banked row(s) outside the population: ex/stray' `
    ((Test-PopulationArithmetic -Population $popFixture -BankedPackages @('ex/one', 'ex/stray') `
        -ExcludedPackages @('ex/three') -Testable 4 -Implementable 3) -join '; ')

# The subtraction's own arm. Every arm here is written so it fires ALONE -- each fixture moves ONE
# axis and the expectation is the WHOLE joined violation list, so an arm that dragged a sibling in
# would fail on the extra text rather than pass on a superset. That is not theory: the N arm above
# was first written expecting TWO violations, and it failed by name showing it had produced one,
# which is how its fixture (N=5 against implementable=4, where 5-1=4 still closes) was found to move
# a single axis after all. An arm that can only be seen firing beside another is not an arm.
Assert-Equal 'population arm: an implementable that is not N minus the exclusions fails alone' `
    'implementable (2) is not N minus the exclusion rows (4 - 1 = 3)' `
    ((Test-PopulationArithmetic -Population $popFixture -BankedPackages @('ex/one', 'ex/two') `
        -ExcludedPackages @('ex/three') -Testable 4 -Implementable 2) -join '; ')

# Vacuity controls on the READER, which the arms above cannot reach: a file of comments and a file
# with a repeat both read as a perfectly closed arithmetic over the wrong universe.
Assert-Throws 'population reader: a comment-only file REFUSES rather than reading zero' {
    $p = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-pop-fixture-' + [guid]::NewGuid().ToString('n') + '.txt')
    try {
        [System.IO.File]::WriteAllText($p, "# only a header`n`n", (New-Object System.Text.UTF8Encoding($false)))
        Get-PopulationRows -Path $p
    }
    finally { if (Test-Path $p) { Remove-Item $p -Force } }
} 'parsed to ZERO rows'

Assert-Throws 'population reader: a repeated name REFUSES rather than double-booking' {
    $p = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-pop-fixture-' + [guid]::NewGuid().ToString('n') + '.txt')
    try {
        [System.IO.File]::WriteAllText($p, "ex/one`nex/two`nex/one`n", (New-Object System.Text.UTF8Encoding($false)))
        Get-PopulationRows -Path $p
    }
    finally { if (Test-Path $p) { Remove-Item $p -Force } }
} 'repeats 1 name(s): ex/one'

# ...and now the live reading, through the same function the arms just exercised.
$population = @(Get-PopulationRows -Path $populationPath)
$ledgerPackages = @($ledger | ForEach-Object { $_.Package })
$populationViolations = @(Test-PopulationArithmetic -Population $population `
    -BankedPackages $rosterPackages -ExcludedPackages $ledgerPackages `
    -Testable $testable -Implementable $implementable)

Write-Host ''
Write-Host 'population of record vs the roster header:' -ForegroundColor Cyan
Write-Host ('  {0,-32} {1}' -f 'file', (Resolve-Path $populationPath).Path.Substring($repo.Length + 1))
Write-Host ('  {0,-32} population {1,-6} header N {2}' -f 'testable packages', $population.Count, $testable)
Write-Host ('  {0,-32} banked {1,-10} excluded {2}' -f 'members accounted for', $rosterPackages.Count, $ledgerPackages.Count)
Write-Host ('  {0,-32} {1} - {2} = {3}' -f 'implementable', $testable, $ledgerPackages.Count, $implementable)

Assert-Equal 'population of record: the header closes against the enumeration' '' ($populationViolations -join '; ')

# ---- 2b2. every tracked TEST PROJECT is accounted for BY NAME (ruled 2026-09-22) -----------------
# The runbook's cross-check, restated as an IDENTITY a reader can re-add: the tracked *.tests.csproj
# set is exactly the banked rows, plus the exclusion rows that kept their artifacts, plus the
# population's rowless CANDIDATES that have them. At the batch-7 stamp that is 225 = 219 + 4 + 2
# (the two candidates reflect and runtime). It was arithmetic in prose until now, and "225 vs 219"
# was read as "the nine rowless" on the day a row banked -- a count that happens to close can hide a
# stray and a missing project that cancel.
#
# The candidate side is NOT derived from the project files, which would make the identity circular:
# a candidate is a POPULATION member that is neither a banked row nor an exclusion row, read from the
# population of record section 2b already loads. So the two ways this can fail are both real:
#   - a banked row with no tracked test project (a row whose artifacts are gone);
#   - a tracked test project for a package that is none of row, exclusion row or candidate (a stray,
#     e.g. a package outside N, or one whose row was struck without its artifacts).
# The TRACKED set comes from git, never the working tree: a build or an unfinished -tests run leaves
# untracked projects behind, and a guard that counted them would red on the lane's own debris.
#
# Get-TestProjectIdentityViolations lives in _roster.ps1 (2026-09-23), shared with push-nuget.ps1's
# release census, which holds the same identity before a publish; the fixtures below still drive it.

# The function's contract, both directions, against fixtures.
$idPop = @('ex/row', 'ex/gone', 'ex/cand', 'ex/quiet')
Assert-Equal 'test-project identity: a closed set reports nothing' 0 `
    @(Get-TestProjectIdentityViolations -Projects @('ex/row', 'ex/gone', 'ex/cand') -Banked @('ex/row') -Excluded @('ex/gone') -Population $idPop).Count
Assert-Equal 'test-project identity: a candidate WITHOUT artifacts is legal' 0 `
    @(Get-TestProjectIdentityViolations -Projects @('ex/row') -Banked @('ex/row') -Excluded @('ex/gone') -Population $idPop).Count
Assert-Equal 'test-project identity: a banked row with no project is named' 'banked row has no tracked tests.csproj: ex/row' `
    (@(Get-TestProjectIdentityViolations -Projects @('ex/cand') -Banked @('ex/row') -Excluded @() -Population $idPop) -join '; ')
Assert-Equal 'test-project identity: a stray project is named' 'tracked tests.csproj belongs to no row, exclusion row or population candidate: ex/stray' `
    (@(Get-TestProjectIdentityViolations -Projects @('ex/row', 'ex/stray') -Banked @('ex/row') -Excluded @() -Population $idPop) -join '; ')

$trackedCore = @(& git -C $repo ls-files -- 'src/core')
$gitExit = $LASTEXITCODE
Assert-Equal 'test-project identity: git ls-files read the tracked tree (exit 0)' 0 $gitExit
$testProjects = @($trackedCore |
    Where-Object { $_ -like 'src/core/*.tests.csproj' } |
    ForEach-Object { $_.Substring('src/core/'.Length, $_.LastIndexOf('/') - 'src/core/'.Length) } |
    Sort-Object -Unique)
$projectViolations = @(Get-TestProjectIdentityViolations -Projects $testProjects -Banked $rosterPackages `
    -Excluded $ledgerPackages -Population $population)

$excludedWithArtifacts = @($ledgerPackages | Where-Object { $testProjects -contains $_ } | Sort-Object)
$candidatesWithArtifacts = @($population | Where-Object {
        ($rosterPackages -notcontains $_) -and ($ledgerPackages -notcontains $_) -and ($testProjects -contains $_) } | Sort-Object)

# Printed UNCONDITIONALLY, both named sides, so the identity is re-addable from the output alone.
Write-Host ''
Write-Host 'tracked test projects vs the roster:' -ForegroundColor Cyan
Write-Host ('  {0} = {1} banked + {2} exclusion rows with artifacts + {3} rowless candidates' -f `
    $testProjects.Count, $rosterPackages.Count, $excludedWithArtifacts.Count, $candidatesWithArtifacts.Count)
Write-Host ('  exclusion rows with artifacts: {0}' -f ($excludedWithArtifacts -join ', '))
Write-Host ('  rowless candidates:            {0}' -f ($candidatesWithArtifacts -join ', '))

Assert-Equal 'test-project identity: the vacuity guard (a zero means git or the pathspec read nothing)' $true ($testProjects.Count -gt 0)
Assert-Equal 'test-project identity: every tracked tests.csproj is accounted for by name' '' ($projectViolations -join '; ')
Assert-Equal 'test-project identity: the named sides add up' $testProjects.Count `
    ($rosterPackages.Count + $excludedWithArtifacts.Count + $candidatesWithArtifacts.Count)

# ---- 2b3. a validated Tests badge sits on EXACTLY the roster rows that have a README (ruled 2026-09-22)
# A package's converted README is the page a reader lands on, so its Tests badge is a claim about the
# roster, and it must agree with the roster in BOTH directions:
#   - a banked row whose README carries no validated badge understates a validation (at the batch-7
#     stamp crypto/internal/fips140/aes, /ecdsa and /nistec were banked and still showed orange
#     not_yet_validated -- a badge that did not regenerate with its row);
#   - a validated badge on a package that is NOT a roster row claims a validation the roster does not
#     hold (crypto/internal/fips140deps, an EXCLUSION row, showed a green 1/1 linking a 1.23.12.3
#     snapshot that same day).
# The badge vocabulary measured over every README that day: `N/N_validated` (brightgreen),
# `not_yet_validated` (orange), `none_to_validate` (lightgrey) -- only the first claims validation.
# RE-WORDED 2026-10-10 (owner-approved, COORD): the green badge reads `M matched / D disclosed`, the nugetgo
# badge's wording, because `69/73 validated` read as four FAILING tests. The retired `N/T_validated` form
# claims nothing any more, and no tracked README may still carry it (asserted below the census).
#
# OUTSIDE THE CHECK BY CONSTRUCTION, named rather than failed: a banked row with no README at all has
# no badge to disagree with. At the stamp those were four test-only packages:
# crypto/internal/fips140test, embed/internal/embedtest, go/ast/internal/tests,
# internal/coverage/test. The README set is the TRACKED one (from git, like 2b2), so a lane's
# untracked scratch README cannot red it.
#
# Test-ReadmeAdvertisesValidated and Get-BadgeRosterViolations live in _roster.ps1 (2026-09-23),
# shared with push-nuget.ps1's release census; the fixtures below still drive them.

Assert-Equal 'badge: a validated Tests badge is recognised' $true `
    (Test-ReadmeAdvertisesValidated '[![Tests](https://img.shields.io/badge/Tests-1_matched_%2F_0_disclosed-brightgreen?logo=go)](x)')
Assert-Equal 'badge: a validated Tests badge with disclosures is recognised' $true `
    (Test-ReadmeAdvertisesValidated '[![Tests](https://img.shields.io/badge/Tests-69_matched_%2F_4_disclosed-brightgreen?logo=go)](x)')
Assert-Equal 'badge: the retired N/T_validated form is not a claim (a README still carrying it reds the census below)' $false `
    (Test-ReadmeAdvertisesValidated '[![Tests](https://img.shields.io/badge/Tests-1%2F1_validated-brightgreen?logo=go)](x)')
Assert-Equal 'badge: not_yet_validated is not a validation claim' $false `
    (Test-ReadmeAdvertisesValidated '[![Tests](https://img.shields.io/badge/Tests-not_yet_validated-orange?logo=go)](x)')
Assert-Equal 'badge: none_to_validate is not a validation claim' $false `
    (Test-ReadmeAdvertisesValidated '[![Tests](https://img.shields.io/badge/Tests-none_to_validate-lightgrey?logo=go)](x)')

# The set rule's contract, both directions, against fixtures.
Assert-Equal 'badge vs roster: agreement reports nothing' 0 `
    @(Get-BadgeRosterViolations -WithReadme @('ex/row', 'ex/cand') -Validated @('ex/row') -Banked @('ex/row', 'ex/noreadme') -Excluded @()).Count
Assert-Equal 'badge vs roster: a banked row without the badge is named' "banked row's README carries no validated Tests badge: ex/row" `
    (@(Get-BadgeRosterViolations -WithReadme @('ex/row') -Validated @() -Banked @('ex/row') -Excluded @()) -join '; ')
Assert-Equal 'badge vs roster: an exclusion row with the badge is named as one' 'validated Tests badge on an EXCLUSION row: ex/gone' `
    (@(Get-BadgeRosterViolations -WithReadme @('ex/gone') -Validated @('ex/gone') -Banked @() -Excluded @('ex/gone')) -join '; ')
Assert-Equal 'badge vs roster: a non-row with the badge is named' 'validated Tests badge on a non-row: ex/cand' `
    (@(Get-BadgeRosterViolations -WithReadme @('ex/cand') -Validated @('ex/cand') -Banked @() -Excluded @()) -join '; ')

$readmePackages = @($trackedCore |
    Where-Object { $_ -like 'src/core/*/README.md' } |
    ForEach-Object { $_.Substring('src/core/'.Length, $_.LastIndexOf('/') - 'src/core/'.Length) } |
    Sort-Object -Unique)
$validatedPackages = @($readmePackages | Where-Object {
        Test-ReadmeAdvertisesValidated ([System.IO.File]::ReadAllText((Join-Path (Join-Path $PSScriptRoot 'core') ($_ + '/README.md')))) })
$badgeViolations = @(Get-BadgeRosterViolations -WithReadme $readmePackages -Validated $validatedPackages `
    -Banked $rosterPackages -Excluded $ledgerPackages)
$rowsWithoutReadme = @($rosterPackages | Where-Object { $readmePackages -notcontains $_ } | Sort-Object)

Write-Host ''
Write-Host 'README Tests badges vs the roster:' -ForegroundColor Cyan
Write-Host ('  {0} tracked READMEs, {1} validated badges, {2} banked rows with a README' -f `
    $readmePackages.Count, $validatedPackages.Count, ($rosterPackages.Count - $rowsWithoutReadme.Count))
Write-Host ('  banked rows with NO README (outside the check): {0}' -f ($rowsWithoutReadme -join ', '))

Assert-Equal 'badge vs roster: the vacuity guard (a zero means the README walk read nothing)' $true ($readmePackages.Count -gt 0)
Assert-Equal 'badge vs roster: every README Tests badge agrees with the roster' '' ($badgeViolations -join '; ')
$retiredBadge = @($readmePackages | Where-Object {
        [regex]::IsMatch([System.IO.File]::ReadAllText((Join-Path (Join-Path $PSScriptRoot 'core') ($_ + '/README.md'))), 'img\.shields\.io/badge/Tests-\d+%2F\d+_validated-') })
Assert-Equal 'badge: no tracked README carries the retired N/T_validated Tests badge (2026-10-10)' '' ($retiredBadge -join ', ')

# ---- 2b4. the PROOF-PAGE identity's contract, against fixtures (2026-09-23, COORD ruling RN-6) ----
# current proof pages = rows by name + relocation anchors by link + exclusion rows by exclusion (the
# runbook's H10 close amendment, "THE RELEASE CENSUS, CORRECTED"). push-nuget.ps1's release
# pre-flight HOLDS it over docs/validation/current, and its fifth-number check holds it over the
# snapshot the freeze writes; the functions live in _roster.ps1, and this file is where _roster.ps1's
# contracts are pinned, so the arms are here. No live reading is taken HERE on purpose: the living
# pages already have two readers (the index tool and the release), and a third reader of one set is
# the drift the shared functions exist to remove.
$pageFixture = Get-ProofPageIdentity -Pages @('ex.row', 'ex.gone', 'ex.old') -Banked @('ex.row') `
    -Linked @('ex.row', 'ex.old') -Excluded @('ex.gone')
Assert-Equal 'page identity: a closed set reports nothing' '' ($pageFixture.Violations -join '; ')
Assert-Equal 'page identity: each page in ONE class, name before exclusion before link' 'ex.row|ex.gone|ex.old' `
    (($pageFixture.ByName -join ',') + '|' + ($pageFixture.ByExclusion -join ',') + '|' + ($pageFixture.ByLink -join ','))
Assert-Equal 'page identity: an ORPHAN page is named' `
    "proof page backed by nothing (no roster row by name, no exclusion row, no row's [proof] link): ex.stray" `
    ((Get-ProofPageIdentity -Pages @('ex.row', 'ex.stray') -Banked @('ex.row') -Linked @('ex.row') -Excluded @()).Violations -join '; ')
Assert-Equal 'page identity: an anchor never excuses a banked row with no page of its own' `
    'banked row has no proof page of its own: ex.row' `
    ((Get-ProofPageIdentity -Pages @('ex.old') -Banked @('ex.row') -Linked @('ex.old') -Excluded @()).Violations -join '; ')
Assert-Equal "page identity: a row's [proof] link that resolves to no page is named" `
    "a roster row's [proof] link resolves to no page: ex.gone" `
    ((Get-ProofPageIdentity -Pages @('ex.row') -Banked @('ex.row') -Linked @('ex.row', 'ex.gone') -Excluded @()).Violations -join '; ')

# The "by link" reader, in both spellings, and ROW lines only: prose and a placeholder admit nothing.
$ellipsis = [string][char]0x2026
$linkFixturePath = Join-Path ([System.IO.Path]::GetTempPath()) ('go2cs-link-fixture-' + [guid]::NewGuid().ToString('n') + '.md')
try {
    [System.IO.File]::WriteAllText($linkFixturePath, (@(
        '| Package | Tests | Disclosed | What it exercises |'
        '|:--|:--:|:--:|:--|'
        "| [``ex/row``](https://x/row) | 3 |  | Own page first. $dot [proof](validation/current/ex.row.md) $dot [proof](validation/current/ex.old.md) |"
        "| [``ex/two``](https://x/two) | 1 |  | Frozen spelling. $dot [proof](ex.two.md) $dot [proof]($ellipsis) |"
        ''
        'Prose is not a row: [proof](validation/current/ex.prose.md) and [proof](ex.prose.md).'
    ) -join "`r`n"), (New-Object System.Text.UTF8Encoding($false)))

    Assert-Equal 'row proof links: the LIVING spelling, from row lines only' 'ex.old,ex.row' `
        ((Get-RosterRowProofLinks -Path $linkFixturePath) -join ',')
    Assert-Equal 'row proof links: the FROZEN sibling spelling, from row lines only' 'ex.two' `
        ((Get-RosterRowProofLinks -Path $linkFixturePath -Frozen) -join ',')
}
finally {
    if (Test-Path $linkFixturePath) { Remove-Item $linkFixturePath -Force }
}

# ---- 2b5. the FROZEN roster's relative links, against fixtures (2026-09-24, COORD at the census seat's accept)
# ConvertTo-FrozenRosterText relocates EVERY relative, path-shaped link by '../../' -- any file type or
# a directory, where it used to relocate .md and .ps1 only and three 1.24.13 links (a directory, a .txt
# and a .py) would have published dangling in 1.24.13.1 behind a warning. Get-UnresolvedRelativeLinks
# names a relocated link that resolves to no tracked path; push-nuget.ps1 REFUSES both by name, in its
# pre-flight and again before it writes the frozen roster. Both functions are _roster.ps1's.
function Get-OrdinalJoin([string[]] $Items) {
    $list = New-Object System.Collections.Generic.List[string]
    foreach ($i in @($Items)) { if ($null -ne $i) { $list.Add($i) } }
    $list.Sort([System.StringComparer]::Ordinal)
    return ($list -join ',')
}

$relocFixture = ConvertTo-FrozenRosterText -Version '1.24.13.1' -Commit 'abc1234' -FrozenOn '2026-01-01' -RosterText ((@(
    '# Fixture roster'
    ''
    'A directory [d](phase4/evidence/), a text file [t](phase4/list.txt), a script [s](../src/tool.ps1), a page [p](validation/current/ex.row.md),'
    'a placeholder [x](url), an in-page anchor [a](#here), a site link [w](https://example.invalid/x.py).'
    ''
    '[ref]: phase4/data.py'
) -join "`n"))
Assert-Equal 'frozen roster: every relative path-shaped link relocates -- any file type, or a directory' `
    '../src/tool.ps1,phase4/data.py,phase4/evidence/,phase4/list.txt' (Get-OrdinalJoin $relocFixture.Relocated)
Assert-Equal 'frozen roster: a DIRECTORY link is relocated two levels up' $true ($relocFixture.Text.Contains('[d](../../phase4/evidence/)'))
Assert-Equal 'frozen roster: a .txt link is relocated two levels up' $true ($relocFixture.Text.Contains('[t](../../phase4/list.txt)'))
Assert-Equal 'frozen roster: a reference definition of any type is relocated' $true ($relocFixture.Text.Contains('[ref]: ../../phase4/data.py'))
Assert-Equal 'frozen roster: a placeholder, an in-page anchor and a URL are left exactly as written' $true (
    $relocFixture.Text.Contains('[x](url)') -and $relocFixture.Text.Contains('[a](#here)') -and
    $relocFixture.Text.Contains('[w](https://example.invalid/x.py)'))
Assert-Equal 'frozen roster: the proof link becomes its sibling page' $true ($relocFixture.Text.Contains('[p](ex.row.md)'))
Assert-Equal 'frozen roster: nothing path-shaped is left unrelocated' '' (Get-OrdinalJoin $relocFixture.Unrelocated)

# The live roster's first line is its H1 and the Jekyll raw guard follows it (a guard on line 1
# costs the published page its title). The frozen-snapshot note must land INSIDE that guard.
$guardFixture = ConvertTo-FrozenRosterText -Version '1.24.13.1' -Commit 'abc1234' -FrozenOn '2026-01-01' -RosterText ((@(
    '# Fixture roster'
    '<!-- {% raw %} -->'
    ''
    'Body.'
    '<!-- {% endraw %} -->'
) -join "`n"))
$guardLines = @($guardFixture.Text -split "`n")
Assert-Equal 'frozen roster: the H1 stays the first line and the raw guard the second' '# Fixture roster|<!-- {% raw %} -->' ($guardLines[0] + '|' + $guardLines[1])
Assert-Equal 'frozen roster: the note lands inside the raw guard' $true ($guardFixture.Text.IndexOf('Frozen snapshot') -gt $guardFixture.Text.IndexOf('{% raw %}'))

$trackedFixture = @('docs/phase4/evidence/a.json', 'docs/phase4/list.txt', 'docs/README.md', 'src/tool.ps1')
Assert-Equal 'link resolution: a tracked file, a tracked directory either spelling, a fragment and an ../ walk resolve' '' `
    (@(Get-UnresolvedRelativeLinks -Targets @('phase4/evidence/', 'phase4/evidence', 'phase4/list.txt', '../src/tool.ps1', 'README.md#try') `
        -TrackedPaths $trackedFixture) -join '; ')
Assert-Equal 'link resolution: a missing path, a file spelled as a directory and a walk above the root are each NAMED' `
    '../../x.md (resolves to above the repository root); phase4/gone.txt (resolves to docs/phase4/gone.txt); phase4/list.txt/ (resolves to docs/phase4/list.txt)' `
    (@(Get-UnresolvedRelativeLinks -Targets @('phase4/gone.txt', 'phase4/list.txt/', '../../x.md') -TrackedPaths $trackedFixture) -join '; ')
Assert-Equal 'link resolution: an EMPTY tracked list resolves nothing (the check fails closed)' 1 `
    @(Get-UnresolvedRelativeLinks -Targets @('phase4/list.txt') -TrackedPaths @()).Count

# The roster's linux-x64 reading in a linux segment: the headline when the headline is linux-x64's (or the segment has no
# note), else the note's. $null when the segment names no linux-x64 reading.
function Get-LinuxX64Reading {
    param($Segment)

    $other = if ($Segment.PSObject.Properties['Other']) { $Segment.Other } else { $null }
    $rid = if ($Segment.PSObject.Properties['Rid']) { $Segment.Rid } else { $null }
    if ((-not $rid) -or ($rid -ceq 'linux-x64')) { return [PSCustomObject]@{ Expected = [int]$Segment.Expected; Disclosed = [int]$Segment.Disclosed } }
    if (($null -ne $other) -and ($other.Rid -ceq 'linux-x64') -and -not $other.Pending) { return [PSCustomObject]@{ Expected = [int]$other.Expected; Disclosed = [int]$other.Disclosed } }
    return $null
}

# The Linux line's two populations (ONE POPULATION PER RID, below): the linux-x64 counts summed from each applicable
# segment's linux-x64 reading, and how many applicable rows carry a linux-arm64 reading (banked) or do not (pending: a
# pending note, or no note yet). NoX64 names a segment with no linux-x64 reading, which the parser never yields.
function Get-LinuxHeaderPopulation {
    param($Rows)

    $population = [PSCustomObject]@{ X64Matched = 0; X64Disclosed = 0; ArmBanked = 0; ArmPending = 0; Applicable = 0; NoX64 = @() }
    foreach ($row in $Rows) {
        if (-not $row.OS.ContainsKey('linux') -or -not $row.OS['linux'].Applicable) { continue }
        $segment = $row.OS['linux']
        $population.Applicable++
        $x64 = Get-LinuxX64Reading $segment
        if ($null -eq $x64) { $population.NoX64 += $row.Package } else { $population.X64Matched += $x64.Expected; $population.X64Disclosed += $x64.Disclosed }
        $other = if ($segment.PSObject.Properties['Other']) { $segment.Other } else { $null }
        $armRead = ($null -ne $other) -and (-not $other.Pending) -and (@($segment.Rid, $other.Rid) -ccontains 'linux-arm64')
        if ($armRead) { $population.ArmBanked++ } else { $population.ArmPending++ }
    }
    return $population
}

# The Linux progress line is summed from the annotations exactly as the header above it is summed
# from the columns -- derived on both sides, so neither can drift from the table it describes.
# Three populations since the 2026-08-29 n/a ruling: validated-at-count (numeric annotation),
# permanently inapplicable (`linux: n/a` -- the package cannot exist there), and pending (no
# annotation). The header's honest denominator is the APPLICABLE rows -- the whole table minus the
# n/a set -- because a denominator silently containing rows no Linux can ever measure makes 100%
# unreachable and the line quietly dishonest against the parity goal.
#
# ONE POPULATION PER RID (S7-a, COORD 2026-11-11; DATA-la64-s7-bank-plan.md 2.4). linux ships two flavours under two
# RIDs, so the line states each: the linux-x64 population is the banked counts (summed from each segment's linux-x64
# reading, which is the note's where linux-arm64 headlines an arch-strict row), and the linux-arm64 population is how
# many applicable rows carry a linux-arm64 reading and how many are pending (a pending note, or no note yet). Proposed
# with the plan and accepted: "Linux: 236 of 236 applicable rows validated at their linux-x64 counts -- 77,507
# matching verdicts · 404 disclosed · linux-arm64: 0 of 236 banked, 236 pending · 2 rows platform-exclusive".
$linuxRows = @($rows | Where-Object { $_.OS.ContainsKey('linux') -and $_.OS['linux'].Applicable })
$linuxNaRows = @($rows | Where-Object { $_.OS.ContainsKey('linux') -and -not $_.OS['linux'].Applicable })
$linuxPopulation = Get-LinuxHeaderPopulation -Rows $rows
$linuxTotal = $linuxPopulation.X64Matched
$linuxDisclosed = $linuxPopulation.X64Disclosed

$linFixturePopulation = Get-LinuxHeaderPopulation -Rows (Read-FixtureRoster @(
        "| [``lha/pkg``](https://x/lha) | 1 |  | Pending. $dot linux: 10 + 1 (linux-x64; linux-arm64: pending) $dot [proof](p.md) |"
        "| [``lhb/pkg``](https://x/lhb) | 1 |  | Arch-strict, linux-arm64 headlines. $dot linux: 8 + 3 (linux-arm64; linux-x64: 11) $dot [proof](p.md) |"
        "| [``lhc/pkg``](https://x/lhc) | 1 |  | Equal. $dot linux: 5 (linux-x64; linux-arm64: 5) $dot [proof](p.md) |"
        "| [``lhd/pkg``](https://x/lhd) | 1 |  | No note yet. $dot linux: 7 $dot [proof](p.md) |"
        "| [``lhe/pkg``](https://x/lhe) | 1 |  | Windows only. $dot linux: n/a $dot [proof](p.md) |"))
Assert-Equal 'linux header population: linux-x64 matched sums each row''s linux-x64 reading (the note''s where linux-arm64 headlines)' 33 $linFixturePopulation.X64Matched
Assert-Equal 'linux header population: linux-x64 disclosed likewise' 1 $linFixturePopulation.X64Disclosed
Assert-Equal 'linux header population: linux-arm64 banked counts the rows carrying a linux-arm64 reading' 2 $linFixturePopulation.ArmBanked
Assert-Equal 'linux header population: linux-arm64 pending counts a pending note and a bare segment' 2 $linFixturePopulation.ArmPending
Assert-Equal 'linux header population: n/a rows are outside both populations' 4 $linFixturePopulation.Applicable
# The parser never yields a segment without a linux-x64 reading (only linux-arm64 is ever pending), so this row is built.
$linBadPopulation = Get-LinuxHeaderPopulation -Rows @([PSCustomObject]@{ Package = 'lhx/pkg'; OS = @{ linux = [PSCustomObject]@{
                Applicable = $true; Expected = 9; Disclosed = 0; Rid = 'linux-arm64'
                Other = [PSCustomObject]@{ Rid = 'linux-x64'; Expected = $null; Disclosed = $null; Pending = $true } } } })
Assert-Equal 'linux header population: a segment with no linux-x64 reading is named' 'lhx/pkg' ($linBadPopulation.NoX64 -join ', ')

Assert-Equal 'linux header: annotated row count' $linuxRows.Count `
    (Get-HeaderNumber $lines 'Linux:' 'Linux:\s*\*{0,2}(\d+)\s+of\s+(\d+)\s+applicable rows')
Assert-Equal 'linux header: denominator is the applicable table (whole minus n/a)' ($rows.Count - $linuxNaRows.Count) `
    (Get-HeaderNumber $lines 'Linux:' 'Linux:\s*\*{0,2}(\d+)\s+of\s+(\d+)\s+applicable rows' 2)
Assert-Equal 'linux header: the counts it validates at are named as linux-x64''s' $true `
    (@($lines | Where-Object { $_ -match 'Linux:\s*\*{0,2}\d+\s+of\s+\d+\s+applicable rows validated at their linux-x64 counts' }).Count -eq 1)
Assert-Equal 'linux header: no linux segment lacks a linux-x64 reading' '' ($linuxPopulation.NoX64 -join ', ')
Assert-Equal 'linux header: matching verdicts equal the linux-x64 annotation sum' $linuxTotal `
    (Get-HeaderNumber $lines 'Linux:' '([\d,]+)\s+matching verdicts')
Assert-Equal 'linux header: disclosed equals the linux-x64 annotation sum' $linuxDisclosed `
    (Get-HeaderNumber $lines 'Linux:' '([\d,]+)\s+disclosed')
Assert-Equal 'linux header: linux-arm64 banked rows, derived from the notes' $linuxPopulation.ArmBanked `
    (Get-HeaderNumber $lines 'Linux:' 'linux-arm64:\s*(\d+)\s+of\s+(\d+)\s+banked,\s*(\d+)\s+pending')
Assert-Equal 'linux header: linux-arm64''s denominator is the applicable linux rows' $linuxPopulation.Applicable `
    (Get-HeaderNumber $lines 'Linux:' 'linux-arm64:\s*(\d+)\s+of\s+(\d+)\s+banked,\s*(\d+)\s+pending' 2)
Assert-Equal 'linux header: linux-arm64 pending rows, derived from the notes' $linuxPopulation.ArmPending `
    (Get-HeaderNumber $lines 'Linux:' 'linux-arm64:\s*(\d+)\s+of\s+(\d+)\s+banked,\s*(\d+)\s+pending' 3)
if ($linuxNaRows.Count -gt 0) {
    Assert-Equal 'linux header: the n/a count is stated, derived from the annotations' $linuxNaRows.Count `
        (Get-HeaderNumber $lines 'Linux:' '(\d+)\s+row(?:s)?\s+platform-exclusive')
}

# The roster's osx-x64 reading in a darwin segment: the headline when the headline is osx-x64's (or the segment has no
# note), else the note's. darwin never takes pending, so a noted segment always yields one.
function Get-DarwinX64Reading {
    param($Segment)

    $other = if ($Segment.PSObject.Properties['Other']) { $Segment.Other } else { $null }
    $rid = if ($Segment.PSObject.Properties['Rid']) { $Segment.Rid } else { $null }
    if ((-not $rid) -or ($rid -ceq 'osx-x64')) { return [PSCustomObject]@{ Expected = [int]$Segment.Expected; Disclosed = [int]$Segment.Disclosed } }
    if (($null -ne $other) -and ($other.Rid -ceq 'osx-x64')) { return [PSCustomObject]@{ Expected = [int]$other.Expected; Disclosed = [int]$other.Disclosed } }
    return $null
}

# The macOS line's population. A darwin segment is banked only when BOTH chips read it (osx-x64 and osx-arm64, each
# against Go built for that chip), so one count serves both RIDs: Validated is the applicable rows carrying a darwin
# segment, and the verdict sums are each segment's osx-x64 reading, as the Linux line sums linux-x64's. Applicable is
# the table minus the Windows-only rows, which are the `linux: n/a` rows (a package that cannot exist on Linux is
# Windows-exclusive by the n/a ruling, so it cannot exist on macOS either). WindowsOnlyWithDarwin names a Windows-only
# row that carries a darwin count (a contradiction); NoX64 a segment with no osx-x64 reading (the parser never yields
# one).
function Get-DarwinHeaderPopulation {
    param($Rows)

    $population = [PSCustomObject]@{ Applicable = 0; Validated = 0; WindowsOnly = 0; X64Matched = 0; X64Disclosed = 0; NoX64 = @(); WindowsOnlyWithDarwin = @() }
    foreach ($row in $Rows) {
        $windowsOnly = $row.OS.ContainsKey('linux') -and -not $row.OS['linux'].Applicable
        $hasDarwin = $row.OS.ContainsKey('darwin') -and $row.OS['darwin'].Applicable
        if ($windowsOnly) {
            $population.WindowsOnly++
            if ($hasDarwin) { $population.WindowsOnlyWithDarwin += $row.Package }
            continue
        }
        $population.Applicable++
        if (-not $hasDarwin) { continue }
        $population.Validated++
        $x64 = Get-DarwinX64Reading $row.OS['darwin']
        if ($null -eq $x64) { $population.NoX64 += $row.Package } else { $population.X64Matched += $x64.Expected; $population.X64Disclosed += $x64.Disclosed }
    }
    return $population
}

# The macOS progress line and the three-OS parity sentence (user-facing docs audit, section 3 (a) and (b); COORD
# 2026-11-16). Both are summed from the darwin segments exactly as the Linux line is summed from its annotations, so a
# roster change that moves a darwin count, adds a row or drops a segment moves the stated numbers or reds here.
$darFixturePopulation = Get-DarwinHeaderPopulation -Rows (Read-FixtureRoster @(
        "| [``dha/pkg``](https://x/dha) | 1 |  | Plain. $dot linux: 10 $dot darwin: 10 + 1 $dot [proof](p.md) |"
        "| [``dhb/pkg``](https://x/dhb) | 1 |  | Arm headlines. $dot linux: 8 $dot darwin: 7 + 3 (osx-arm64; osx-x64: 10) $dot [proof](p.md) |"
        "| [``dhc/pkg``](https://x/dhc) | 1 |  | X64 headlines. $dot linux: 5 $dot darwin: 6 (osx-x64; osx-arm64: 4) $dot [proof](p.md) |"
        "| [``dhd/pkg``](https://x/dhd) | 1 |  | Not read on macOS yet. $dot linux: 7 $dot [proof](p.md) |"
        "| [``dhe/pkg``](https://x/dhe) | 1 |  | Windows only. $dot linux: n/a $dot [proof](p.md) |"))
Assert-Equal 'darwin header population: osx-x64 matched sums each row''s osx-x64 reading (the note''s where osx-arm64 headlines)' 26 $darFixturePopulation.X64Matched
Assert-Equal 'darwin header population: osx-x64 disclosed likewise' 1 $darFixturePopulation.X64Disclosed
Assert-Equal 'darwin header population: validated counts the applicable rows carrying a darwin segment' 3 $darFixturePopulation.Validated
Assert-Equal 'darwin header population: applicable is the table minus the Windows-only (linux: n/a) rows' 4 $darFixturePopulation.Applicable
Assert-Equal 'darwin header population: the Windows-only rows are counted' 1 $darFixturePopulation.WindowsOnly
$darBadPopulation = Get-DarwinHeaderPopulation -Rows (Read-FixtureRoster @(
        "| [``dhx/pkg``](https://x/dhx) | 1 |  | Windows only, yet a darwin count. $dot linux: n/a $dot darwin: 3 $dot [proof](p.md) |"))
Assert-Equal 'darwin header population: a Windows-only row carrying a darwin count is named' 'dhx/pkg' ($darBadPopulation.WindowsOnlyWithDarwin -join ', ')

$darwinPopulation = Get-DarwinHeaderPopulation -Rows $rows
$macPattern = 'macOS:\s*\*{0,2}(\d+)\s+of\s+(\d+)\s+applicable rows validated on Intel \(`osx-x64`\) and on Apple silicon \(`osx-arm64`\)'
Assert-Equal 'macOS header: no Windows-only row carries a darwin count' '' ($darwinPopulation.WindowsOnlyWithDarwin -join ', ')
Assert-Equal 'macOS header: no darwin segment lacks an osx-x64 reading' '' ($darwinPopulation.NoX64 -join ', ')
Assert-Equal 'macOS header: validated rows, derived from the darwin segments' $darwinPopulation.Validated (Get-HeaderNumber $lines 'macOS:' $macPattern)
Assert-Equal 'macOS header: denominator is the applicable table (whole minus Windows-only)' $darwinPopulation.Applicable (Get-HeaderNumber $lines 'macOS:' $macPattern 2)
Assert-Equal 'macOS header: matching verdicts equal the osx-x64 darwin sum' $darwinPopulation.X64Matched `
    (Get-HeaderNumber $lines 'macOS:' 'osx-x64 counts,\s*([\d,]+)\s+matching verdicts')
Assert-Equal 'macOS header: disclosed equals the osx-x64 darwin sum' $darwinPopulation.X64Disclosed `
    (Get-HeaderNumber $lines 'macOS:' '([\d,]+)\s+disclosed')
Assert-Equal 'macOS header: the Windows-only count is stated, derived from the n/a annotations' $darwinPopulation.WindowsOnly `
    (Get-HeaderNumber $lines 'macOS:' '(\d+)\s+row(?:s)?\s+Windows-only')

# The Windows on Arm64 line: every row carries a win-arm64 reading or says pending, and the line's numbers are theirs.
$winArmMissing = @($rows | Where-Object { $null -eq $_.WinArm64 } | ForEach-Object { $_.Package })
$winArmRead = @($rows | Where-Object { $null -ne $_.WinArm64 -and -not $_.WinArm64.Pending })
$winArmPattern = 'Windows on Arm64:\s*\*{0,2}(\d+)\s+of\s+(\d+)\s+rows read,\s*(\d+)\s+at their win-x64 counts'
Assert-Equal 'win-arm64 header: every row carries a win-arm64 reading, or says pending' '' ($winArmMissing -join ', ')
Assert-Equal 'win-arm64 header: rows read' $winArmRead.Count (Get-HeaderNumber $lines 'Windows on Arm64:' $winArmPattern)
Assert-Equal 'win-arm64 header: denominator is the table' $rows.Count (Get-HeaderNumber $lines 'Windows on Arm64:' $winArmPattern 2)
Assert-Equal 'win-arm64 header: rows at their win-x64 counts' `
    @($winArmRead | Where-Object { $_.WinArm64.Expected -eq $_.Expected -and $_.WinArm64.Disclosed -eq $_.Disclosed }).Count `
    (Get-HeaderNumber $lines 'Windows on Arm64:' $winArmPattern 3)

# The parity sentence: every number in it is one this guard already derives, so it cannot drift from the lines above.
$parityPattern = 'Windows,\s*(\d+)\s+of\s+(\d+);\s*Linux,\s*(\d+)\s+of\s+(\d+)\s+on x64 and\s+(\d+)\s+of\s+(\d+)\s+on arm64;\s*macOS,\s*(\d+)\s+of\s+(\d+)\s+on Intel and on Apple silicon'
$paritySelect = 'Every package that applies to a platform is validated on it'
$parityExpected = @($rows.Count, $implementable, $linuxRows.Count, ($rows.Count - $linuxNaRows.Count), $linuxPopulation.ArmBanked, $linuxPopulation.Applicable, $darwinPopulation.Validated, $darwinPopulation.Applicable)
$parityNames = @('Windows validated (the table rows)', 'Windows denominator (the implementable set)', 'Linux x64 validated', 'Linux x64 denominator', 'Linux arm64 banked', 'Linux arm64 denominator', 'macOS validated', 'macOS denominator')
for ($i = 0; $i -lt $parityExpected.Count; $i++) {
    Assert-Equal "parity sentence: $($parityNames[$i])" $parityExpected[$i] (Get-HeaderNumber $lines $paritySelect $parityPattern ($i + 1))
}

# Every applicable annotation must be a real expectation, not a placeholder: a zero-count row would
# read as "validated at nothing" in the header's numerator. (The n/a form is the ONLY legal
# non-count annotation, and it is excluded above by construction.)
foreach ($row in $linuxRows) {
    Assert-Equal "annotation is a real count: $($row.Package)" $true ($row.OS['linux'].Expected -gt 0)
}

# ---- 2b. a disclosed count is backed by a COMMITTED manifest ----------------------------------------
# A row that banks `+ D` on any platform is making a claim about a file: the sweep can only absorb a
# pinned divergence through the package's go2cs_test_disclosures.json, read from the tree at run
# time. The hole this closes was measured 2026-09-03: debug/gosym banked `linux: 9 + 1` on 2026-08-29
# with its signature captured from the run and NO manifest committed beside the package (the bank
# commit changed this table alone), so the +1 could not reproduce on any host -- the Linux leveling
# re-sweep at 22d2bd9dc read the row 9 matched + 1 unabsorbed. Guard-as-calculator: the roster
# declares the count, the tree must hold the artifact the count rests on, and this line is where the
# two are compared. The Windows Disclosed column and every applicable per-OS `+ D` are checked alike,
# because the manifest is per package, not per platform.
#
# ⚠⚠ AND EXISTENCE WAS THE WHOLE OF IT UNTIL 2026-09-22, WHICH IS A GUARD-AS-CALCULATOR THAT NEVER
# READ THE CALCULATION. MEASURED on `database/sql` (Disclosed 2, two pins committed): DELETING ONE
# PIN from the manifest left this gate SILENT -- byte-identical output, still `2 of 638` -- and only
# REMOVING THE FILE fired it. A row may therefore claim any number it likes as long as some file
# exists beside the package, which is the shape of the hole debug/gosym opened, one level in.
#
# ⚠⚠ THE RELATION IS A CEILING, NOT AN EQUALITY, AND THE TREE IS WHAT SAYS SO. An equality check
# was the obvious form and it is FALSIFIED BY 15 OF THE 42 CLAIMING ROWS -- measured before it was
# written, which is the only reason it is not in this file. Both directions are legitimate:
#
#   pins < Disclosed   a PARENT of pinned SUBTESTS is itself a diverging verdict and is not pinned
#                      separately. `sync` pins TestOnceXGC/{OnceFunc,OnceValue,OnceValues} -- three
#                      pins, four disclosed. `testing` 14/15, `strconv` 10/11, `encoding/binary`
#                      8/9, `log/slog` 18/19, `net/netip` 54/57 (nine unpinned parents).
#   pins > Disclosed   a pin absorbs NOTHING on the platform the column describes -- `crypto/tls`
#                      commits 2 and banks 1, `os/signal` 3 and 2, `runtime/debug` 6 and 5. Whether
#                      such a pin is stale is the ORPHAN check's question, not this one's.
#
# So what binds is: the manifest must be able to ACCOUNT FOR the claim. The ceiling is the distinct
# pinned names plus the ancestors those names imply and do not themselves pin, and the roster's
# largest per-platform claim may not exceed it. Measured over the tree the day this landed: 40 rows
# with a manifest, ZERO over the ceiling, and the ceiling EXACTLY EQUAL on 34 of them -- so deleting
# a single pin from any of those 34 reds this guard by name, which is what the measurement above
# asked for. The two rows with no manifest at all are the fips140 relocation orphans, which this
# guard already named before this change and still names.
#
# ⚠⚠ PER PLATFORM, AND ONLY THE PINS IN SCOPE THERE (2026-10-05). A pin's `platforms` list (absent or
# empty = every platform) says where it can absorb, so a claim on a platform is held to the pins in
# scope on THAT platform. Until this date every claim was held to the whole file's ceiling, the
# maximum across platforms, and a pin scoped off a platform still counted toward that platform's
# claim: crypto/tls's TestCertCache scoped to darwin left the windows claim green.
#
# ⚠ THE LIMIT, STATED: a COUNT cannot tell one pin from another. crypto/tls carries TestBogoSuite
# (host-limit, every platform) beside TestCertCache, so with TestCertCache scoped off windows OR
# deleted the windows claim still reads 1 against an in-scope ceiling of 1 -- measured, both pass this
# arm. On windows the gate is therefore the NAME check of section 2b-names below, which reads the
# disclosed rows of the row's own proof page. linux and darwin have no per-name proof page, so for
# them this count is all there is: a claim padded by an unrelated in-scope pin passes, exactly as
# crypto/tls's windows claim does here.
function Test-DisclosureInScope {
    param($Entry, [string] $Platform)

    if (-not $Platform -or $null -eq $Entry.platforms) { return $true }
    $platforms = @($Entry.platforms)
    return ($platforms.Count -eq 0 -or $platforms -ccontains $Platform)
}

function Get-DisclosureCeiling {
    param([string] $Path, [string] $Platform)

    $names = @(([System.IO.File]::ReadAllText($Path) | ConvertFrom-Json).disclosures |
               Where-Object { $null -ne $_ } |
               Where-Object { Test-DisclosureInScope -Entry $_ -Platform $Platform } |
               ForEach-Object { [string]$_.name } |
               Where-Object { -not [string]::IsNullOrWhiteSpace($_) })

    # ORDINAL, for the reason section 2c states about `platforms`: Go test names differ only by case
    # legally, and a case-folding set would merge two distinct pins into one and UNDERSTATE the
    # ceiling -- a guard failing in the direction that accuses a correct roster.
    $pinned = New-Object 'System.Collections.Generic.HashSet[string]' ([System.StringComparer]::Ordinal)
    foreach ($name in $names) { [void]$pinned.Add($name) }

    $implied = New-Object 'System.Collections.Generic.HashSet[string]' ([System.StringComparer]::Ordinal)
    foreach ($name in $names) {
        $parts = $name.Split([char]47)
        for ($i = 1; $i -lt $parts.Count; $i++) {
            $ancestor = ($parts[0..($i - 1)] -join '/')
            if (-not $pinned.Contains($ancestor)) { [void]$implied.Add($ancestor) }
        }
    }

    return @{ Pins = $pinned.Count; Implied = $implied.Count; Ceiling = ($pinned.Count + $implied.Count) }
}

foreach ($row in $rows) {
    $claims = @()
    if ($row.Disclosed -gt 0) { $claims += @{ Platform = 'windows'; Count = $row.Disclosed } }

    foreach ($key in $row.OS.Keys) {
        if ($row.OS[$key].Applicable -and $row.OS[$key].Disclosed -gt 0) {
            $claims += @{ Platform = $key; Count = $row.OS[$key].Disclosed }
        }
    }

    if ($claims.Count -eq 0) { continue }

    $manifest = Join-Path (Join-Path $PSScriptRoot 'core') ($row.Package + '/go2cs_test_disclosures.json')
    $present = Test-Path -LiteralPath $manifest
    Assert-Equal "disclosed count is backed by a committed go2cs_test_disclosures.json: $($row.Package)" $true $present

    # A ceiling cannot be read out of a file that is not there, and the assertion above has already
    # said so. Asserting a second time on the same absence would double-count one fault.
    if (-not $present) { continue }

    foreach ($claim in $claims) {
        $ceiling = $null
        try { $ceiling = Get-DisclosureCeiling -Path $manifest -Platform $claim.Platform }
        catch {
            Assert-Equal "go2cs_test_disclosures.json is readable for the ceiling: $($row.Package) ($($_.Exception.Message))" $true $false
            break
        }

        Assert-Equal ("the manifest can account for the disclosed claim: $($row.Package) claims $($claim.Count) on $($claim.Platform), " +
                      "the pins in scope there are $($ceiling.Pins) + $($ceiling.Implied) implied parent(s) = $($ceiling.Ceiling)") `
            $true ($claim.Count -le $ceiling.Ceiling)
    }
}

# ---- 2b-names. every test a windows proof page discloses has a pin in scope on windows ---------------
# The count above cannot tell one pin from another (its header says how that was measured), so on
# windows, the one platform whose proof pages name each verdict, the gate reads NAMES: every row the
# package's own page marks `[disclosed]` must be pinned by an entry in scope on windows, or be the
# PARENT of one (a parent of pinned subtests is a disclosed verdict that is not pinned itself; see
# `pins < Disclosed` above). Row-driven, as the ceiling is: a page with no roster row is not read.
function Get-ProofPageDisclosedNames {
    param([string] $Path)

    $names = New-Object System.Collections.Generic.List[string]
    foreach ($line in [System.IO.File]::ReadAllLines($Path)) {
        if ($line -cmatch '^\| `([^`]+)` \| [^|]+ \| [^|]*\[disclosed\]') { $names.Add($Matches[1]) }
    }
    return $names.ToArray()
}

function Get-UncoveredDisclosedNames {
    param([string[]] $Disclosed, [string[]] $Pins)

    return @(@($Disclosed) | Where-Object {
        $name = $_
        -not (@($Pins) -ccontains $name) -and
            @(@($Pins) | Where-Object { $_.StartsWith($name + '/', [System.StringComparison]::Ordinal) }).Count -eq 0
    })
}

$proofPageDir = Join-Path (Join-Path (Split-Path $PSScriptRoot -Parent) 'docs') 'validation/current'
$namedDisclosures = 0

foreach ($row in $rows) {
    $page = Join-Path $proofPageDir (($row.Package -replace '/', '.') + '.md')
    if (-not (Test-Path -LiteralPath $page)) { continue }

    $disclosed = @(Get-ProofPageDisclosedNames -Path $page)
    if ($disclosed.Count -eq 0) { continue }
    $namedDisclosures += $disclosed.Count

    $manifest = Join-Path (Join-Path $PSScriptRoot 'core') ($row.Package + '/go2cs_test_disclosures.json')
    $pins = @()
    if (Test-Path -LiteralPath $manifest) {
        $pins = @(([System.IO.File]::ReadAllText($manifest) | ConvertFrom-Json).disclosures |
                  Where-Object { $null -ne $_ -and (Test-DisclosureInScope -Entry $_ -Platform 'windows') } |
                  ForEach-Object { [string]$_.name })
    }

    $uncovered = @(Get-UncoveredDisclosedNames -Disclosed $disclosed -Pins $pins)
    Assert-Equal "every test the windows proof page discloses is pinned in scope on windows: $($row.Package) (uncovered: $($uncovered -join ', '))" 0 $uncovered.Count
}

# The pages this row-driven arm does NOT read, pinned by name: a proof page that discloses and has no
# roster row. Today that is exactly the fips140 relocation pair, the 1.23.12-era pages for the old
# package paths (their rows now live under crypto/internal/fips140/ and disclose nothing). A new page
# of this shape is unread by every check above, so it fails here until it is either given a row or
# added to this list deliberately.
$rowPages = New-Object 'System.Collections.Generic.HashSet[string]' ([System.StringComparer]::Ordinal)
foreach ($row in $rows) { [void]$rowPages.Add(($row.Package -replace '/', '.')) }
$unreadDisclosingPages = @(Get-ChildItem -LiteralPath $proofPageDir -Filter '*.md' |
    Where-Object { -not $rowPages.Contains($_.BaseName) -and @(Get-ProofPageDisclosedNames -Path $_.FullName).Count -gt 0 } |
    ForEach-Object { $_.BaseName } | Sort-Object)
Assert-Equal 'the proof pages that disclose but have no roster row are exactly the fips140 relocation pair' `
    'crypto.internal.edwards25519,crypto.internal.nistec' ($unreadDisclosingPages -join ',')

# Synthetic arms: what the two checks above must refuse, independent of today's tree.
Assert-Equal 'scope: an entry with no platforms is in scope everywhere' $true (Test-DisclosureInScope -Entry ([pscustomobject]@{ name = 'T' }) -Platform 'windows')
Assert-Equal 'scope: an entry scoped to darwin is out of scope on windows' $false (Test-DisclosureInScope -Entry ([pscustomobject]@{ name = 'T'; platforms = @('darwin') }) -Platform 'windows')
Assert-Equal 'scope: platform names compare exactly' $false (Test-DisclosureInScope -Entry ([pscustomobject]@{ name = 'T'; platforms = @('Windows') }) -Platform 'windows')
Assert-Equal 'names: a disclosed test with no pin is uncovered' 'TestA' ((Get-UncoveredDisclosedNames -Disclosed @('TestA') -Pins @('TestB')) -join ',')
Assert-Equal 'names: a pinned test is covered' 0 @(Get-UncoveredDisclosedNames -Disclosed @('TestA') -Pins @('TestA')).Count
Assert-Equal 'names: a parent of a pinned subtest is covered' 0 @(Get-UncoveredDisclosedNames -Disclosed @('TestA') -Pins @('TestA/one')).Count
Assert-Equal 'names: a sibling prefix is not a parent' 'TestA' ((Get-UncoveredDisclosedNames -Disclosed @('TestA') -Pins @('TestAB/one')) -join ',')
Assert-Equal 'names: names compare exactly' 'TestA' ((Get-UncoveredDisclosedNames -Disclosed @('TestA') -Pins @('testa')) -join ',')
$syntheticPage = [System.IO.Path]::GetTempFileName()
[System.IO.File]::WriteAllLines($syntheticPage, @('| Test | `go test` | go2cs |', '|:--|:--:|:--:|', '| `TestKeep` | pass | pass |',
    '| `TestCertCache` | pass | fail ([disclosed](#disclosed-divergences)) |', '| `TestBogoSuite` | pass | fail ([disclosed](#disclosed-divergences)) |'))
Assert-Equal 'names: a proof page''s disclosed rows are read by name' 'TestCertCache,TestBogoSuite' ((Get-ProofPageDisclosedNames -Path $syntheticPage) -join ',')
Remove-Item -LiteralPath $syntheticPage -ErrorAction SilentlyContinue


# ---- 2c. every committed manifest's ENTRIES obey the deferred/structural contract ------------------
# The checks above ask whether the FILE exists and whether it holds ENOUGH pins to account for the
# row's claim; this asks whether what is in it is legal, which is a third question and the one the
# deferred class needs (coordinator ruling 2026-09-05, owner-ratified). The converter's loader enforces the same contract at compare time, so a broken
# entry fails a sweep -- but only for the row being swept, and only once someone sweeps it. This is
# the arm that reads all 168-odd committed entries across every row at once, so a mislabelled entry
# is caught the day it lands rather than at that row's next rebank.
#
# Read with ConvertFrom-Json rather than the ordinal readers _roster.ps1 uses for a COMPARISON
# record: those exist because a comparison record keys maps by TEST NAME, where two names differing
# only in case are distinct and a case-folding reader silently merges them. A manifest has no such
# map -- its entries are an array and the field names are fixed -- so the plain reader is correct on
# both editions here, and this comment is why the two differ rather than one having drifted.
$deferredClass = 'deferred'
$structuralClass = 'structural'
$manifestsChecked = 0
$entriesChecked = 0
$manifestParseFailures = 0
$classEntryCounts = @{}

# Enumerated from the FILESYSTEM rather than from $rows, and that is the whole of this change.
# Reading the roster made this arm blind to a package that has no row -- which is the state EVERY
# package is in at the moment its manifest is first written, and therefore the moment that manifest
# is most likely to be wrong. Measured when this landed: 45 committed manifests, 3 of them
# (reflect, runtime, runtime/pprof) belonging to packages with no roster row. `os` was a fourth
# until it banked hours earlier, and its manifest went in unread by this arm in both directions --
# caught at the bank rather than after it, which is the only reason this is a fix and not a defect.
#
# The package name comes from the PATH by Split-Path and Substring rather than by regex: a package
# name is a path fragment, and deriving it with a pattern invites exactly the escaping mistakes that
# a guard file cannot afford.
# The PLATFORM SCOPE (increment 2 of the orphan-disclosure check). An entry may carry an optional
# `platforms` list scoping it to the targets it describes, so a per-platform retirement is
# expressible without touching another platform's absorption -- the durable fix doctrine rule (1)
# names. Absent or empty means every platform, which is why all 46 committed manifests are unaffected.
#
# Mirrored here from the Go loader for the same reason the floor rules are: the loader refuses a bad
# entry when its package is SWEPT, which is days after the merge and presents as a conversion error
# on a row rather than as a manifest defect. This walks the whole tree on every roster change.
#
# ORDINAL COMPARISON, deliberately. PowerShell's -contains and its hashtables are case-INSENSITIVE
# by default while the Go loader compares exactly, so a `platforms: ["Windows"]` entry would pass
# here and be refused there -- two guards disagreeing about one manifest, which is worse than either
# one being absent. -cnotcontains and an ordinal HashSet are what keep the two readings identical.
$disclosurePlatformTargets = @('windows', 'linux', 'darwin')

function Get-DisclosurePlatformViolations {
    param([string] $Name, $Platforms)

    if ($null -eq $Platforms) { return @() }

    $violations = New-Object System.Collections.Generic.List[string]
    $seen = New-Object 'System.Collections.Generic.HashSet[string]' ([System.StringComparer]::Ordinal)

    foreach ($platform in @($Platforms)) {
        $text = [string]$platform

        if ($disclosurePlatformTargets -cnotcontains $text) {
            [void]$violations.Add("$Name names platform '$text', which is not one of $($disclosurePlatformTargets -join ', ')")
            continue
        }
        if (-not $seen.Add($text)) {
            [void]$violations.Add("$Name names platform '$text' twice")
        }
    }

    return $violations.ToArray()
}

# Controlled BOTH ways against fixtures, because the tree cannot control it: no committed manifest
# carries a scope today, so the loop below fires zero assertions and a broken predicate would read
# exactly like a clean one. These arms are the only thing standing between that and a decoration.
Assert-Equal 'platforms: absent is legal, and is what every committed manifest carries' 0 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms $null).Count
Assert-Equal 'platforms: an empty list means every platform, not no platform' 0 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @()).Count
Assert-Equal 'platforms: one corpus target is accepted' 0 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('linux')).Count
Assert-Equal 'platforms: all three corpus targets are accepted' 0 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('windows', 'linux', 'darwin')).Count
Assert-Equal 'platforms: a misspelled GOOS is refused (the likely mistake)' 1 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('windwos')).Count
Assert-Equal 'platforms: a real GOOS this corpus does not build is refused' 1 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('freebsd')).Count
Assert-Equal 'platforms: a duplicate is refused (evidence the list was edited unread)' 1 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('linux', 'linux')).Count
Assert-Equal 'platforms: case matters, because the Go loader compares ordinally' 1 `
    @(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('Linux')).Count
Assert-Equal 'platforms: the refusal names the offending value, not merely that the entry is invalid' $true `
    ((@(Get-DisclosurePlatformViolations -Name 'T' -Platforms @('windwos')))[0] -like "*windwos*")

$coreRoot = Join-Path $PSScriptRoot 'core'
$manifestFiles = @(Get-ChildItem -LiteralPath $coreRoot -Recurse -File -Filter 'go2cs_test_disclosures.json' -ErrorAction SilentlyContinue | Sort-Object FullName)

foreach ($manifestFile in $manifestFiles) {
    $manifest = $manifestFile.FullName
    $pkg = (Split-Path $manifest -Parent).Substring($coreRoot.Length).TrimStart([char]92, [char]47).Replace([char]92, [char]47)

    $parsed = $null
    try { $parsed = [System.IO.File]::ReadAllText($manifest) | ConvertFrom-Json }
    catch { $manifestParseFailures++; Assert-Equal "go2cs_test_disclosures.json parses: $pkg" $true $false; continue }

    $manifestsChecked++

    foreach ($entry in @($parsed.disclosures)) {
        if ($null -eq $entry) { continue }
        $entriesChecked++
        $name = [string]$entry.name

        # A TWO-HALF entry (testDisclosure.Halves in the Go loader, ruled 2026-09-28 09:47) carries its
        # class-bound fields per half, so each half is checked under the rules a plain entry is, and
        # labelled by its position. The halves REPLACE the entry's class and signature, and there are
        # at least two. The entry's own platforms, if any, are checked as a plain entry's are.
        $reasons = @($entry)
        $labels = @($name)
        if ($null -ne $entry.halves) {
            $halves = @($entry.halves)
            Assert-Equal "a two-half entry carries at least two halves and no class or signature of its own: $pkg/$name" $true `
                ($halves.Count -ge 2 -and [string]::IsNullOrWhiteSpace([string]$entry.class) -and [string]::IsNullOrWhiteSpace([string]$entry.signature))
            if ($null -ne $entry.platforms) {
                $platformViolations = @(Get-DisclosurePlatformViolations -Name "$pkg/$name" -Platforms $entry.platforms)
                Assert-Equal "platforms names only corpus targets, without duplicates: $pkg/$name ($($platformViolations -join '; '))" 0 $platformViolations.Count
            }
            $reasons = $halves
            $labels = @(for ($h = 1; $h -le $halves.Count; $h++) { "$name half $h" })
        }

        for ($r = 0; $r -lt $reasons.Count; $r++) {
            $reason = $reasons[$r]
            $label = $labels[$r]
            $class = [string]$reason.class
            if (-not [string]::IsNullOrWhiteSpace($class)) { $classEntryCounts[$class] = 1 + [int]$classEntryCounts[$class] }

            if ($class -eq $deferredClass) {
                # Each field separately, so the failure NAMES the missing one.
                foreach ($field in 'want', 'reading', 'plan') {
                    $value = [string]$reason.$field
                    Assert-Equal "deferred entry names its $($field): $pkg/$label" $true (-not [string]::IsNullOrWhiteSpace($value))
                }
            }


            # The FLOOR (ruling 2026-09-05): a deferred entry may carry an object count GREATER than its
            # want, with its own proof sketch, naming the part of the reading no plan can remove. Same
            # three refusals as the loader, mirrored here so the whole tree is checked in one pass.
            $floor = 0
            if ($null -ne $reason.floor) { $floor = [int]$reason.floor }

            if ($floor -ne 0) {
                Assert-Equal "a floor belongs to a deferred entry, never a structural one: $pkg/$label" $false ($class -eq $structuralClass)
                Assert-Equal "floor is a positive object count: $pkg/$label" $true ($floor -gt 0)
                Assert-Equal "a floor names its proof (a claim the census can falsify): $pkg/$label" $true (-not [string]::IsNullOrWhiteSpace([string]$reason.proof))

                # The want must LEAD with the number the floor is compared against; refusing an
                # uncheckable pairing is the difference between a guard and a decoration.
                $wantText = ([string]$reason.want).Trim()
                $wantMatch = [regex]::Match($wantText, '^\d+')
                Assert-Equal "a floored entry's want leads with its number: $pkg/$label" $true $wantMatch.Success
                if ($wantMatch.Success) {
                    Assert-Equal "floor exceeds the want (else nothing is deferred and the entry is structural): $pkg/$label" $true ($floor -gt [int]$wantMatch.Value)
                }
            }
            if ($class -eq $structuralClass) {
                Assert-Equal "structural entry names NO retirement plan (its claim is the assertion cannot be met): $pkg/$label" $true ([string]::IsNullOrWhiteSpace([string]$reason.plan))
            }

            # The PLATFORM SCOPE, conditional like the arms above: an entry with no `platforms` key fires
            # nothing, which is every entry in the tree today. That is why the fixture arms exist -- this
            # loop currently adds coverage without adding checks, exactly as the plain alloc-profile
            # entries do, and a scope arriving tomorrow is validated the day it lands.
            if ($null -ne $reason.platforms) {
                $platformViolations = @(Get-DisclosurePlatformViolations -Name "$pkg/$label" -Platforms $reason.platforms)
                Assert-Equal "platforms names only corpus targets, without duplicates: $pkg/$label ($($platformViolations -join '; '))" 0 $platformViolations.Count
            }
        }
    }
}

# COVERAGE, and this is the assertion the row-enumerated form could not make. The vacuity guard below
# only asks whether the arm read SOMETHING; this asks whether it read EVERYTHING committed. They are
# different questions and the old form passed the first while failing the second silently, because a
# manifest belonging to an unbanked package produced no assertion and no absence anyone could see.
#
# It is also why the check count did not move when this landed: a plain `alloc-profile` entry fires
# no assertion at all, so reaching three more manifests adds coverage without adding checks. Without
# this line there would be no evidence in the output that the arm's reach had changed.
#
# ⚠ The reference count is enumerated INDEPENDENTLY, and the first version of this line was not.
# Comparing $manifestsChecked against $manifestFiles.Count compares the loop against its own input:
# it holds under ANY enumeration, including the row-based one this change replaces, so it passed a
# neutering control that should have reddened it. An assertion whose reference is derived from the
# thing under test measures nothing -- the corrective is a second derivation, and here that is a
# separate walk of the same tree.
$manifestsOnDisk = @(Get-ChildItem -LiteralPath $coreRoot -Recurse -File -Filter 'go2cs_test_disclosures.json' -ErrorAction SilentlyContinue).Count

# The roster's disclosure-class table (its "Entries" column) is derived here from the same walk: each class's entries
# in the committed manifests, a two-half entry counting once in each half's class (user-facing docs audit seat 5,
# COORD 2026-11-16: "derive it or drop the figures"). Every class with an entry must have a row, every row must name a
# class with entries, and each row's count must equal the manifests' count. Get-ClassTableRows reads the table: the
# rows after the `| Class | Entries |` header, a class in backticks and a number.
function Get-ClassTableRows {
    param([string[]] $Lines)

    $table = [ordered]@{}
    $inTable = $false
    foreach ($line in $Lines) {
        if ($line -match '^\|\s*Class\s*\|\s*Entries\s*\|') { $inTable = $true; continue }
        if (-not $inTable) { continue }
        if ($line -match '^\|\s*:?-') { continue }
        if ($line -match '^\|\s*`([^`]+)`\s*\|\s*(\d+)\s*\|') { $table[$Matches[1]] = [int]$Matches[2]; continue }
        break
    }
    return $table
}

function Get-ClassTableMismatches {
    param($Table, $Counts)

    $problems = @()
    foreach ($class in @($Counts.Keys | Sort-Object)) {
        if (-not $Table.Contains($class)) { $problems += "$class has $($Counts[$class]) entries and no row" }
        elseif ($Table[$class] -ne $Counts[$class]) { $problems += "$class row says $($Table[$class]), the manifests hold $($Counts[$class])" }
    }
    foreach ($class in @($Table.Keys)) {
        if (-not $Counts.ContainsKey($class)) { $problems += "$class has a row and no entries" }
    }
    return $problems
}

$classFixtureTable = Get-ClassTableRows -Lines @('intro', '| Class | Entries | What |', '|:--|:--:|:--|', '| `a` | 2 | x |', '| `b` | 1 | y |', '', '| `c` | 9 | after the table |')
Assert-Equal 'class table: the reader takes the rows after the header and stops at the first non-row' 'a=2; b=1' `
    ((@($classFixtureTable.Keys | ForEach-Object { "$_=$($classFixtureTable[$_])" })) -join '; ')
Assert-Equal 'class table: a matching table reads clean' '' ((Get-ClassTableMismatches -Table $classFixtureTable -Counts @{ a = 2; b = 1 }) -join '; ')
Assert-Equal 'class table: a wrong count, a missing row and a row with no entries are each named' `
    'a row says 2, the manifests hold 3; z has 4 entries and no row; b has a row and no entries' `
    ((Get-ClassTableMismatches -Table $classFixtureTable -Counts @{ a = 3; z = 4 }) -join '; ')

$classTable = Get-ClassTableRows -Lines $lines
Assert-Equal 'class table: the roster carries the disclosure-class table' $true ($classTable.Count -gt 0)
Assert-Equal 'class table: each row''s Entries equals the committed manifests'' count for its class' '' `
    ((Get-ClassTableMismatches -Table $classTable -Counts $classEntryCounts) -join '; ')
Assert-Equal 'the manifest arm reaches every committed manifest, not just the banked rows' $manifestsOnDisk ($manifestsChecked + $manifestParseFailures)

# Vacuity guard: this arm is worthless if it silently checks nothing, which is exactly what a wrong
# path or a changed schema would produce. The corpus has committed manifests today, so a zero here is
# an instrument fault rather than a clean bill.
Assert-Equal "the manifest-entry arm actually read manifests (a zero would mean it checked nothing)" $true ($manifestsChecked -gt 0)
Assert-Equal "the manifest-entry arm actually read entries" $true ($entriesChecked -gt 0)
# ---- 2d. a prose figure never silently claims to be the live one --------------------------------
# COORD ruling 2026-09-06, made from its own misreading. This roster carried BOTH 202 and 203 in
# different voices -- the guard-recomputed header, and a dated derivation that was correct on the
# day it was written -- and nothing on the page said which was which. The stale one was quoted twice
# in rulings, and it is easy to see why: the sentence carrying it ended "recomputed by the format
# guard ... not hand-set", which is the most authoritative-sounding claim in the file, and it was
# false.
#
# The rule COORD asked for is a CHECK rather than a label, because a rule that lives in a mailbox
# post is one the next reader has to find first. A line stating a RATIO -- `N / M` with a percentage
# on the same line -- must EITHER match one of the two live figures computed above, OR carry an
# explicit `as of YYYY-MM-DD` on that same line. Nothing else about the line matters. A dated record
# therefore keeps its numbers at their own date, which is the whole point of a record: rewriting
# them to agree with today would destroy it rather than repair it. A figure that means to be live is
# recomputed like every other figure in the header, and cannot go stale in silence.
#
# Why the marker sits on the RATIO'S OWN LINE and not on its section heading: COORD reached the
# stale figure by SEARCH, not by reading downward, so a heading three paragraphs above it was never
# in the frame. A reader who lands on the number reads its date in the same sentence, or it is live.
#
# The escape is deliberately cheap -- four words -- because the alternative to a cheap escape is a
# guard that gets routed around. What it will not let you do is state a stale figure with no date.
$naiveLivePct = if ($testable -gt 0) { '{0:0.0}' -f [math]::Round(($rows.Count / [double]$testable) * 100, 1, [MidpointRounding]::AwayFromZero) } else { '' }
$honestLivePct = if ($implementable -gt 0) { '{0:0.0}' -f [math]::Round(($rows.Count / [double]$implementable) * 100, 1, [MidpointRounding]::AwayFromZero) } else { '' }
$liveRatios = @(
    @{ Num = $rows.Count; Den = $testable;      Pct = $naiveLivePct }
    @{ Num = $rows.Count; Den = $implementable; Pct = $honestLivePct }
)

$undatedStaleRatios = New-Object System.Collections.Generic.List[string]
$liveRatioLines = 0
foreach ($line in $lines) {
    if ($line -notmatch '(\d+)\s*/\s*(\d+)') { continue }
    $rNum = [int]$Matches[1]
    $rDen = [int]$Matches[2]
    if ($line -notmatch '([\d.]+)\s*%') { continue }
    $rPct = $Matches[1]

    $isLive = $false
    foreach ($live in $liveRatios) {
        if ($rNum -eq $live.Num -and $rDen -eq $live.Den -and $rPct -eq $live.Pct) { $isLive = $true; break }
    }
    if ($isLive) { $liveRatioLines++; continue }

    # The dated-record escape. A real ISO date is required rather than any prose carrying the words,
    # so "as of the last bank" buys no exemption.
    if ($line -match 'as of \d{4}-\d{2}-\d{2}') { continue }

    [void]$undatedStaleRatios.Add("$rNum / $rDen -- $($rPct)% :: $($line.Trim())")
}

Assert-Equal 'every prose ratio is either the live figure or carries `as of YYYY-MM-DD`' '' ($undatedStaleRatios -join '  |  ')

# Vacuity control, and it is the load-bearing half. A scan whose pattern stopped matching would
# report a clean sweep over a file it never read -- the false-empty census this project keeps paying
# for. The header states BOTH denominators, on two separate lines, so two live hits is the floor: if
# this ever reads under two, the check above proved nothing regardless of what it printed.
Assert-Equal 'ratio scan reached the header (vacuity control: both live figures found)' $true ($liveRatioLines -ge 2)

# ---- 2e. the README's featured NEWS block against the roster header ------------------------------
# 2d's rule stops a STALE figure inside this file. The same figures also live on the front page, in
# docs/README.md's featured NEWS block, and nothing compared the two: that block sat at 201/215,
# 27,734 matching and 154 disclosed across at least three banks, because it is hand-written prose in
# a file no arithmetic guard read. It is the first thing a visitor sees, so it is the worst place in
# the project for a stale number, and it is exactly the class 2d was minted for -- one document over.
#
# The roster header is the authority and this arm never re-derives it: every roster-side value below
# is the one section 2 already computed from the table (row count, column sums, the implementable
# subtraction, the Linux annotation sums) or parsed from the header ($testable, which the table
# cannot know). Section 2 has already asserted the header equals those, so a wrong header fails
# there, by its own name, rather than being propagated into this comparison.
#
# WHY THE BLOCK IS JOINED BEFORE IT IS PARSED, and it is the whole reason a per-line scan was not
# written: the block is hard-wrapped, and the wraps fall INSIDE the figures. At this tree "28,459"
# ends one line while "matching verdicts" begins the next, and "167 divergences" is split from
# "disclosed" the same way -- so a line-anchored pattern reads a well-formed ZERO on a file that
# plainly contains both. The lines are joined and their whitespace collapsed first; the patterns
# then match prose, not layout, and survive a re-wrap.
$readmeLines = [System.IO.File]::ReadAllLines((Join-Path $repo 'docs/README.md'))

$newsStart = -1
$newsEnd = -1
for ($i = 0; $i -lt $readmeLines.Count; $i++) {
    if ($newsStart -lt 0) {
        if ($readmeLines[$i] -match '^##\s' -and $readmeLines[$i] -match 'NEWS') { $newsStart = $i }
        continue
    }
    if ($readmeLines[$i] -match 'All announcements can be found') { $newsEnd = $i; break }
}

# Vacuity control, same shape as 2d's and for the same reason: if the heading is renamed or the
# archive line moves, the required headline below reads '(not found)' and fails by name (and every
# optional figure reads absent) -- but this states it in one line, so the report names the CAUSE
# rather than a symptom of it. Kept unchanged by the 2026-09-24 short-block change: an unlocated block
# must still fail, or every figure would read absent and pass.
Assert-Equal 'README featured NEWS block located (vacuity control: heading through archive line)' $true `
    (($newsStart -ge 0) -and ($newsEnd -gt $newsStart))

$newsText = ''
if ($newsStart -ge 0 -and $newsEnd -gt $newsStart) {
    $newsText = (($readmeLines[$newsStart..$newsEnd]) -join ' ') -replace '\s+', ' '
}

# ONE FIGURE REQUIRED, THE REST CHECKED IF PRESENT (owner order 2026-09-24). The featured block becomes
# a SHORT high-level summary with fewer statistics, and the full detail lives in docs/NEWS.md. Until
# then this arm REQUIRED all five figures, so an absent one read '(not found)' and failed, and a short
# block could not pass. What the guard still promises is unchanged: NO STALE FIGURE ON THE FRONT PAGE.
#   - the headline `N of the M testable` is REQUIRED: it is the one figure the owner keeps on the
#     front page, and an absent one fails as '(not found)', exactly as before;
#   - every OTHER figure is checked IF ITS PHRASING APPEARS: stated, it must equal the roster, whole
#     and by name, as before; unstated, the arm prints `(absent -- not stated in the block)` and
#     passes, because a figure the block does not state cannot be stale there.
# A figure with two parts (the implementable denominator and its percentage) is compared on the
# parts the block states; a part it does not state reads `(absent)` in the printout.
# The price is stated rather than hidden: a figure whose PHRASING drifts reads as absent, not stale.
# The phrasings below are the block's own; a re-worded figure needs its pattern re-worded with it,
# and the unconditional printout below is where a reader sees an expected figure reading absent.
#
# NO FIGURE REQUIRED (COORD ruling 2026-10-09). The face-lift release text (1ae1026a56) took the counts
# out of the block on purpose: durable prose carries no exact counts unless a process re-measures them,
# and the roster header carries the current figures. The headline therefore joins the others as
# checked-IF-QUOTED: quoted, it must still equal the roster header, whole and by name, so a stale count
# still fails; unquoted, it reads absent and passes. A block that quotes NO figure at all passes by
# name below, on a block the vacuity control above has already located, so an unread README cannot
# pass this way.
function Get-NewsFigurePart {
    param([string] $Text, [string] $Pattern, [int] $Group = 1)

    # $null for a phrasing the block does not contain -- which the caller turns into '(not found)'
    # for the REQUIRED figure (a token that can never equal a roster figure, so it fails loudly) and
    # into an absent reading for the others.
    if ($Text -match $Pattern) { return (($Matches[$Group]) -replace ',', '') }
    return $null
}

$bankedPattern = '(\d+)\s+of\s+the\s+(\d+)\s+testable'
$linuxPattern = '(\d+)\s+of\s+the\s+(\d+)\s+applicable\s+rows'

# THE HEADLINE'S OWN PERCENTAGE (owner, 2026-09-24, ledger 1f226c6912). The block may state it in
# parentheses right after the headline counts -- "218 of the 230 testable standard-library packages
# (94.8%) pass ..." -- and no pattern read that position, so a stale one would have sat on the front
# page unwatched. Only a few words (letters, hyphens, spaces and bold asterisks; nothing that ends a
# clause) may sit between `testable` and the parenthesis, so a percentage later in the block is never
# read as this one. Its roster side is the HEADER's own figure (`N / M testable packages validated --
# X%`, parsed as $percentText in section 2, which asserts it follows from the counts); it is never
# recomputed here. Checked if present, like every figure but the headline counts.
$bankedPctPattern = '(\d+)\s+of\s+the\s+(\d+)\s+testable[A-Za-z\s*-]{0,60}?\(\s*([\d.]+)\s*%\s*\)'

$newsFigures = @(
    @{ Name = 'banked / testable packages'; Required = $false
       Parts = @(@{ Pattern = $bankedPattern; Group = 1; Roster = "$($rows.Count)" }
                 @{ Pattern = $bankedPattern; Group = 2; Roster = "$testable" }) }
    @{ Name = 'headline testable percentage'; Required = $false
       Parts = @(@{ Pattern = $bankedPctPattern; Group = 3; Roster = "$percentText" }) }
    @{ Name = 'matching verdicts'; Required = $false
       Parts = @(@{ Pattern = '([\d,]+)\s+matching\s+verdicts'; Group = 1; Roster = "$columnTotal" }) }
    @{ Name = 'disclosed divergences'; Required = $false
       Parts = @(@{ Pattern = '([\d,]+)\s+divergences\s+disclosed'; Group = 1; Roster = "$columnDisclosed" }) }
    @{ Name = 'implementable denominator / pct'; Required = $false
       Parts = @(@{ Pattern = 'denominator\s+is\s+\*{0,2}(\d+)\b'; Group = 1; Roster = "$implementable" }
                 @{ Pattern = 'roster\s+at\s+\*{0,2}([\d.]+)\s*%'; Group = 1; Roster = "$honestLivePct" }) }
    @{ Name = 'linux rows'; Required = $false
       Parts = @(@{ Pattern = $linuxPattern; Group = 1; Roster = "$($linuxRows.Count)" }
                 @{ Pattern = $linuxPattern; Group = 2; Roster = "$($rows.Count - $linuxNaRows.Count)" }) }
)

# Printed UNCONDITIONALLY, pass or fail, every figure including the absent ones. A comparison whose
# inputs are never shown is one nobody can tell apart from a comparison that did not happen.
Write-Host ''
Write-Host 'README featured NEWS block vs the roster header:' -ForegroundColor Cyan
$newsFiguresQuoted = 0
foreach ($figure in $newsFigures) {
    # A List, not a pipeline: a pipeline drops the $null that marks an absent part and shifts the rest.
    $readings = New-Object System.Collections.Generic.List[object]
    foreach ($part in $figure.Parts) { $readings.Add((Get-NewsFigurePart $newsText $part.Pattern $part.Group)) }
    $rosterShown = (@($figure.Parts | ForEach-Object { $_.Roster }) -join '/')
    $stated = @($readings | Where-Object { $null -ne $_ }).Count
    if ($stated -gt 0) { $newsFiguresQuoted++ }

    if ($stated -eq 0 -and -not $figure.Required) {
        Write-Host ('  {0,-32} README {1,-14} roster {2}' -f $figure.Name, '(absent -- not stated in the block)', $rosterShown)
        continue
    }

    $readmeShown = (@(for ($p = 0; $p -lt $readings.Count; $p++) {
                if ($null -ne $readings[$p]) { $readings[$p] } elseif ($figure.Required) { '(not found)' } else { '(absent)' } }) -join '/')
    Write-Host ('  {0,-32} README {1,-14} roster {2}' -f $figure.Name, $readmeShown, $rosterShown)

    # Compared on the parts that bind: every part of the required figure, the stated parts of the rest.
    $expected = @()
    $actual = @()
    for ($p = 0; $p -lt $readings.Count; $p++) {
        if ($null -eq $readings[$p] -and -not $figure.Required) { continue }
        $expected += $figure.Parts[$p].Roster
        $actual += $(if ($null -ne $readings[$p]) { $readings[$p] } else { '(not found)' })
    }
    Assert-Equal "README featured NEWS block: $($figure.Name) matches the roster header" ($expected -join '/') ($actual -join '/')
}

# The no-count form passes BY NAME, so the report says why nothing above was compared. It binds on the
# located block's text being non-empty: a block the vacuity control could not find has failed there,
# and this line cannot turn that into a pass.
if ($newsFiguresQuoted -eq 0) {
    if ($newsText.Length -gt 0) { Write-Host '  (the block quotes no roster figure: durable prose carries no counts, so none can be stale)' }
    Assert-Equal 'README featured NEWS block: quotes no roster figure, so none is stale (ruled 2026-10-09)' $true ($newsText.Length -gt 0)
}

# ---- 2f. a row's cells agree with its OWN page at the pin (ruled 2026-09-22) ----------------------
# The Tests column is the page's MATCHED count and the Disclosed column is the page's disclosed
# count -- the same pair the per-OS annotation spells "N + D". Nothing compared a row's cells with the
# page its [proof] link names, and at the 1.24.13 batch-7 stamp seven rows disagreed with their own
# pages in two ways:
#   - three rows put matched + disclosed in Tests (crypto/internal/fips140test 2267 for 2260,
#     crypto/sha3 23 for 18, internal/runtime/maps 111 for 3), so the header's "matching test
#     verdicts" silently counted 120 DISCLOSED verdicts as matching -- and section 2's header
#     assertion could not see it, because it sums the same wrong cells it is compared against;
#   - four rows carried a Disclosed count the re-banked page no longer reports (encoding/binary 8
#     for 6, net/netip 54 for 57, runtime/debug 6 for 5, strconv 10 for 11).
#
# WHICH PAGE: the row's FIRST [proof] link, which is the row's own evidence at the hop (an
# inheritance row keeps its retired anchor links AFTER its own page, as provenance). WHICH ROWS: only
# those whose first page was generated at the Go pin, read from src/version.props' GoStdLibVersion --
# the pin's source of truth -- so the arm moves with the next hop instead of naming this one. A row
# whose first page is older is COUNTED and printed, never silently skipped: it is a row the hop has not
# yet re-measured, and a gate cannot compare it against a page from a different Go.
#
# The headline parser returns NOTHING for a malformed headline, never zero: a page whose shape moved
# must fail by name here, not read as "0 matched" and fail as a count mismatch that points at the row.
function Get-ProofPageHeadline {
    param([string] $Text)

    $pattern = '(?m)^\*\*([\d,]+) matched ' + $dot + ' ([\d,]+) disclosed\*\* ' + $dash + ' Go (\S+?), '
    $m = [regex]::Match($Text, $pattern)
    if (-not $m.Success) { return $null }

    return [PSCustomObject]@{
        Matched   = [int]($m.Groups[1].Value -replace ',', '')
        Disclosed = [int]($m.Groups[2].Value -replace ',', '')
        GoVersion = $m.Groups[3].Value
    }
}

# The parser's contract, against fixture text, both ways -- the page shape is generated, so the one
# place it can be pinned down independently of today's pages is here.
$headlineFixture = "*Validated 2026-09-22*`n`n**2,260 matched $dot 7 disclosed** $dash Go 1.24.13, ``windows/amd64``, converted package"
$parsedHeadline = Get-ProofPageHeadline $headlineFixture
Assert-Equal 'page headline: matched, read through its thousands separator' 2260 $parsedHeadline.Matched
Assert-Equal 'page headline: disclosed' 7 $parsedHeadline.Disclosed
Assert-Equal 'page headline: the Go version the page was generated at' '1.24.13' $parsedHeadline.GoVersion
Assert-Equal 'page headline: a malformed headline reads as NOTHING, never as zero' $true `
    ($null -eq (Get-ProofPageHeadline "**7 matched** $dash Go 1.24.13, ``windows/amd64``"))

$versionProps = Join-Path $PSScriptRoot 'version.props'
$pinMatch = [regex]::Match([System.IO.File]::ReadAllText($versionProps), '<GoStdLibVersion>\s*([^<\s]+)\s*</GoStdLibVersion>')
Assert-Equal 'the Go pin reads from version.props (GoStdLibVersion)' $true $pinMatch.Success
$goPin = $pinMatch.Groups[1].Value

$pagesRoot = Join-Path $repo 'docs/validation'
$ownPageChecked = 0
$ownPageOlder = 0
$ownPageUnread = 0

foreach ($line in $lines) {
    if ($line -notmatch $RosterRowPattern) { continue }

    # Row fields FIRST, read by the parser's own pattern so the cells are the ones section 2 sums.
    $ownPkg = $Matches[1]
    $ownTests = [int]$Matches[2]
    $ownDisclosed = if ($Matches[3]) { [int]$Matches[3] } else { 0 }

    $link = [regex]::Match($line, '\[proof\]\((?:validation/)?(current/[^)\s]+)\)')
    if (-not $link.Success) {
        $ownPageUnread++
        Assert-Equal "own page: $ownPkg carries a [proof] link" $true $false
        continue
    }

    $rel = $link.Groups[1].Value
    $pagePath = Join-Path $pagesRoot $rel
    if (-not (Test-Path -LiteralPath $pagePath)) {
        $ownPageUnread++
        Assert-Equal "own page: the first [proof] page of $ownPkg exists ($rel)" $true $false
        continue
    }

    $headline = Get-ProofPageHeadline ([System.IO.File]::ReadAllText($pagePath))
    if ($null -eq $headline) {
        $ownPageUnread++
        Assert-Equal "own page: the first [proof] page of $ownPkg has a parseable headline ($rel)" $true $false
        continue
    }

    if ($headline.GoVersion -ne $goPin) { $ownPageOlder++; continue }

    $ownPageChecked++
    Assert-Equal "own page: $ownPkg Tests equals its page's MATCHED count ($rel)" $headline.Matched $ownTests
    Assert-Equal "own page: $ownPkg Disclosed equals its page's disclosed count ($rel)" $headline.Disclosed $ownDisclosed
}

# Printed UNCONDITIONALLY, like the README comparison: a gate whose reach is never shown cannot be
# told apart from one that reached nothing.
Write-Host ''
Write-Host ('rows against their own page at go{0}: {1} checked, {2} still link an older page first (not gated), {3} unread' -f $goPin, $ownPageChecked, $ownPageOlder, $ownPageUnread) -ForegroundColor Cyan

# Two derivations of one population: the rows section 2 parsed, and the rows this loop classified.
Assert-Equal 'own-page arm: every roster row is classified (checked + older + unread)' $rows.Count ($ownPageChecked + $ownPageOlder + $ownPageUnread)
Assert-Equal 'own-page arm: at least one row links a page generated at the pin (a zero means it checked nothing)' $true ($ownPageChecked -gt 0)

# ---- 2g. no LEGACY alloc-profile label survives in a row banked at the pin (ruled 2026-09-23) -----
# The H10 relabel (ledger 2026-09-23 03:37, X(1)-X(8) and O1-O5) retires the bare `alloc-profile`
# label: every allocation disclosure resolves to `deferred`, `structural` or `alloc-count-semantics`
# (docs/ConversionStrategies-Reference.md, "deferred and structural"). The loader still ACCEPTS the
# legacy label, so a row that has not re-swept keeps comparing; this arm is what makes the retirement
# hold for the rows that HAVE re-banked at the hop.
#
# WHICH ROWS: 2f's predicate -- a roster row whose FIRST [proof] page was generated at the Go pin read
# from src/version.props' GoStdLibVersion -- so the arm moves with the next hop instead of naming this
# one. A row whose own page is older than the pin is not gated here and is counted, as in 2f.
# WHICH ENTRIES: those IN SCOPE on the platform that page was banked on (the headline's `goos/arch`).
# An entry scoped away from that platform describes another leg's absorption -- encoding/binary's
# three value subtests and math/big TestNewIntAllocs are [linux, darwin] and are labelled or retired
# from the Linux leg (X(6)) -- and a Windows page cannot have re-measured it.
#
# Authored UNEXECUTED by C1 (a lane with no PowerShell), 2026-09-23. The i7 makes it red-first in
# batch 8d by plant: flip one in-scope entry of a pin-banked row back to alloc-profile, confirm this
# arm names that row and entry, then restore byte-identical. PREDICTED at the relabel's manifests
# (claude/c1-alloc-relabel): refused 0, unless `net` has banked at the pin before its two entries are
# labelled -- then it names exactly those two, which is X(6)'s close condition, not a defect here.
# reflect's 42 alloc-profile entries are not gated while reflect has no roster row; they will be
# refused here the day reflect banks at the pin, which is when they relabel (ledger 16:39). And while
# every row's headline page is a Windows page, the [linux, darwin]-scoped entries are never in scope
# here, so the Linux leg's obligation to label or retire them needs a gate of its own.
# CLOSED 2026-09-23 (G, on COORD's ruling of the Linux leg): all four RETIRED from the Linux reading at
# bb54ff0920 (claude/g-linux-leg-evidence b84e5d5bfa) -- the three TestSizeAllocs value subtests read
# pass/pass and TestNewIntAllocs fail/fail (Go fails it too), so none absorbed anything on any platform.
# They were the corpus's whole [linux, darwin]-scoped alloc-profile population, so no such gate is owed.
function Test-EntryInPlatformScope {
    param($Platforms, [string] $Goos)

    # Absent or empty means every platform: the loader's rule, which 2c's fixture arms pin.
    if ($null -eq $Platforms) { return $true }
    $list = @($Platforms)
    if ($list.Count -eq 0) { return $true }

    # Ordinal, like 2c, because the Go loader compares exactly.
    return ($list -ccontains $Goos)
}

function Get-LegacyAllocLabels {
    param($Entries, [string] $Goos)

    $names = New-Object System.Collections.Generic.List[string]
    foreach ($entry in @($Entries)) {
        if ($null -eq $entry) { continue }
        if ([string]$entry.class -cne 'alloc-profile') { continue }
        if (-not (Test-EntryInPlatformScope -Platforms $entry.platforms -Goos $Goos)) { continue }
        [void]$names.Add([string]$entry.name)
    }

    return $names.ToArray()
}

# The predicate's contract, against fixtures, both ways: at the relabel's manifests the tree refuses
# nothing, so the loop below fires no refusal and a broken predicate would read exactly like a clean one.
$legacyFixture = @(
    [PSCustomObject]@{ name = 'TestUnscoped'; class = 'alloc-profile' },
    [PSCustomObject]@{ name = 'TestEmptyScope'; class = 'alloc-profile'; platforms = @() },
    [PSCustomObject]@{ name = 'TestWindowsOnly'; class = 'alloc-profile'; platforms = @('windows') },
    [PSCustomObject]@{ name = 'TestLinuxDarwin'; class = 'alloc-profile'; platforms = @('linux', 'darwin') },
    [PSCustomObject]@{ name = 'TestDeferred'; class = 'deferred' },
    [PSCustomObject]@{ name = 'TestCountSemantics'; class = 'alloc-count-semantics' }
)
$legacyOnWindows = @(Get-LegacyAllocLabels -Entries $legacyFixture -Goos 'windows')
Assert-Equal 'legacy label: unscoped, empty-scoped and windows-scoped alloc-profile entries are refused on a windows page' 3 $legacyOnWindows.Count
Assert-Equal 'legacy label: the refusal NAMES the entry' $true ($legacyOnWindows -ccontains 'TestUnscoped')
Assert-Equal 'legacy label: an entry scoped away from the page platform is not refused' $false ($legacyOnWindows -ccontains 'TestLinuxDarwin')
Assert-Equal 'legacy label: a live label is never refused' $false (($legacyOnWindows -ccontains 'TestDeferred') -or ($legacyOnWindows -ccontains 'TestCountSemantics'))
$legacyOnLinux = @(Get-LegacyAllocLabels -Entries $legacyFixture -Goos 'linux')
Assert-Equal 'legacy label: on a linux page the linux-scoped entry IS refused and the windows-only one is not' $true `
    (($legacyOnLinux.Count -eq 3) -and ($legacyOnLinux -ccontains 'TestLinuxDarwin') -and -not ($legacyOnLinux -ccontains 'TestWindowsOnly'))

$legacyRowsRead = 0
$legacyRowsOlder = 0
$legacyEntriesRead = 0
$legacyRefused = 0

foreach ($line in $lines) {
    if ($line -notmatch $RosterRowPattern) { continue }
    $legacyPkg = $Matches[1]

    # A row with no [proof] link, a missing page or an unparseable headline is failed by name in 2f;
    # it is skipped here rather than failed twice.
    $link = [regex]::Match($line, '\[proof\]\((?:validation/)?(current/[^)\s]+)\)')
    if (-not $link.Success) { continue }
    $pagePath = Join-Path $pagesRoot $link.Groups[1].Value
    if (-not (Test-Path -LiteralPath $pagePath)) { continue }
    $pageText = [System.IO.File]::ReadAllText($pagePath)
    $headline = Get-ProofPageHeadline $pageText
    if ($null -eq $headline) { continue }
    if ($headline.GoVersion -ne $goPin) { $legacyRowsOlder++; continue }

    $goosMatch = [regex]::Match($pageText, '(?m)^\*\*[\d,]+ matched .*? Go \S+?, `([a-z0-9]+)/')
    Assert-Equal "legacy label: the pin-banked page of $legacyPkg names its platform" $true $goosMatch.Success
    if (-not $goosMatch.Success) { continue }
    $pageGoos = $goosMatch.Groups[1].Value
    $legacyRowsRead++

    # A row with no manifest carries no label to refuse; 2b owns whether it should have one.
    $manifest = Join-Path $coreRoot ($legacyPkg + '/go2cs_test_disclosures.json')
    if (-not (Test-Path -LiteralPath $manifest)) { continue }
    $parsed = $null
    try { $parsed = [System.IO.File]::ReadAllText($manifest) | ConvertFrom-Json }
    catch { continue }   # 2c fails an unparseable manifest by name

    $legacyEntries = @($parsed.disclosures)
    $legacyEntriesRead += $legacyEntries.Count
    foreach ($legacyName in @(Get-LegacyAllocLabels -Entries $legacyEntries -Goos $pageGoos)) {
        $legacyRefused++
        Assert-Equal "legacy label: $legacyPkg/$legacyName is banked at go$goPin on $pageGoos and still carries alloc-profile (relabel it deferred, structural or alloc-count-semantics)" $true $false
    }
}

# Printed UNCONDITIONALLY, like 2f: a gate whose reach is never shown cannot be told apart from one
# that reached nothing.
Write-Host ('legacy alloc-profile in rows banked at go{0}: {1} rows read ({2} entries), {3} rows older than the pin (not gated), {4} refused' -f $goPin, $legacyRowsRead, $legacyEntriesRead, $legacyRowsOlder, $legacyRefused) -ForegroundColor Cyan
Assert-Equal 'legacy-label arm: it read at least one row banked at the pin (a zero means it checked nothing)' $true ($legacyRowsRead -gt 0)
Assert-Equal 'legacy-label arm: it read at least one manifest entry (a zero means the manifests were never opened)' $true ($legacyEntriesRead -gt 0)

# ---- 2h. a darwin segment never predates the hop for a row the hop's darwin leg READ (COORD, 2026-10-25)
# The darwin annotation leg writes a row's `darwin:` segment from the hop's per-shard evidence TSVs
# (docs/phase4/h10-evidence/go<pin>/darwin/, its top and its DECLARED wave subdirectories, one line per row per
# RID per wave; a row's reading of record is its latest wave, below): a row banks a segment only
# when osx-arm64 and osx-x64 both read `validated` and agree, and the value is the agreed matched count
# plus " + <disclosed>". A row the leg READ but did not bank keeps whatever segment it carried, and
# that segment is the previous hop's -- a claim at an older Go release surviving under this bank. COORD's
# honesty ruling: each such row gets a reading of record at the pin or its segment is REMOVED before
# the publish.
#
# So, for every roster row the pin's darwin evidence names: banked on both RIDs => the segment exists
# and equals the evidence; otherwise => NO segment. A row the evidence does not name is not gated (its
# wave has not run, or it is not in the darwin population) and is counted. The evidence directory moves
# with the pin, so this arm names no hop; before a hop's darwin leg has run it reads nothing and says so.
#
# Red at birth on 4ad0b70077 by design: sync/atomic (arm64 failing, x64 validated) and internal/synctest
# (both failing) still carry their go1.24.13 `darwin: 108` / `darwin: 28`. It goes green when each is
# re-read at the pin or loses its segment (PLAN-rebank-go126.md 8, the close).
# AGREEMENT RULINGS (COORD, 2026-10-26, C1-R r3b). The leg's "arm64 and x64 agree verdict for verdict" is about
# the CONVERTED code behaving the same RELATIVE TO GO on both arches. An ORACLE-side environment difference that the
# converted code mirrors on each RID meets it, though the TSV's agree column (raw verdicts compared across the RIDs)
# reads NO. The TSV carries no per-key outcome, so each such row is named here with its ruling, and it applies ONLY
# where both RIDs read `validated` (or a ruled count, below) with equal matched and disclosed counts.
# annotate_darwin.py reads this table.
$DarwinAgreementRulings = @{
    'net' = 'COORD 2026-10-26 (r3b, run 40279373649): 10 TestLookupNoSuchHost NXDOMAIN keys differ across the RIDs (the runners'' resolvers: arm64 pass/pass, x64 fail/fail), Go == C# on every key within each RID'
}

# RULED COUNTS (COORD, 2026-11-03, the darwin ruled-count seat). The sweep reads a row COUNT, not validated, when its
# count differs from the roster's expectation. A count that moved for a PREDICTED, ROOTED reason is still the row's
# reading of record, so it is named here with its ruled value and its rulings, and it banks ONLY at that exact value:
# both RIDs read status COUNT, agree (the column, or an agreement ruling above), and read exactly the ruled matched
# count and the ruled disclosed-divergent count. Anything else is refused as before: a different count, one RID, a
# disagreement, another status, or no entry. The value is "<matched>/<disclosed-divergent> -- <citations>".
# annotate_darwin.py reads this table, so the annotation and the guard bank by one rule.
# Both entries: seat #8(a) 4f245d9f4b leaves a test file that no shipped darwin architecture builds out of BOTH sides
# (targetArchExcluded); BOARD d780a56fbc predicted the two counts; C1 rooted them at 0915beab8f. C1's per-name probe
# at the tip d9dd8f5499 (relay run 41705475766 at 0d791a57e2, mailbox 910b0994ed) read the exclusions EXACTLY on both
# RIDs: internal/cpu (run 41686970694) TestDataCacheSizes, TestDisableSSE3, TestSSE3DebugOption, TestX86ifAVX2hasAVX,
# TestX86ifAVX512BWhasAVX512F, TestX86ifAVX512FhasAVX2, TestX86ifAVX512VLhasAVX512F, leaving 2; gc/scan (run
# 41688965804) TestExpandAVX512, TestFilterNilAVX512, TestScanSpanPackedAVX512, leaving 3092.
$DarwinRuledCounts = @{
    'internal/cpu' = '2/0 -- seat #8(a) 4f245d9f4b (7 x86-file tests targetArchExcluded), BOARD d780a56fbc, C1 0915beab8f; per-name at d9dd8f5499: run 41686970694, relay 41705475766, mailbox 910b0994ed'
    'internal/runtime/gc/scan' = '3092/0 -- seat #8(a) 4f245d9f4b (3 AVX-512 tests targetArchExcluded), BOARD d780a56fbc, C1 0915beab8f; per-name at d9dd8f5499: run 41688965804, relay 41705475766, mailbox 910b0994ed'
}

# The two tables never share a row (H's review of the seat, 2026-11-03). The bank predicate ORs an agreement ruling into
# "agreed", so a row in BOTH would bank a COUNT whose agree column reads no; the ruled-count rule says the RIDs agree.
# The guard refuses an overlap by name, and annotate_darwin.py fails on one at parse time.
function Get-DarwinTableOverlap {
    param($AgreementRulings, $RuledCounts)
    return @($RuledCounts.Keys | Where-Object { $AgreementRulings.ContainsKey($_) } | Sort-Object)
}

# The DISCLOSED-DIVERGENT count of one evidence line (COORD 2026-10-26, R's finding). The TSV's `disclosed` column is
# len(comparison.disclosed), the disclosure LIST, which the converter builds as the divergent set PLUS every host-fatal
# name in scope (testConversion.go, hostFatalNames: tests run on neither side, with no verdict). The roster banks the
# summary's "K disclosed-divergent", which is `divergent - new`, the disclosed share of the non-matching verdicts.
# A line without those columns (a fixture) answers its `disclosed`.
function Get-DarwinDisclosedDivergent {
    param($Record)

    $d = 0; $n = 0
    if ($Record.PSObject.Properties['divergent'] -and [int]::TryParse([string]$Record.divergent, [ref]$d) -and
        $Record.PSObject.Properties['new'] -and [int]::TryParse([string]$Record.new, [ref]$n)) {
        return $d - $n
    }
    return [int]$Record.disclosed
}

# ARCH-STRICT READINGS (COORD ruling (1), 2026-11-06). Since the oracle runs at each RID's own arch (-test-oracle-goarch,
# batch 208), the two mac RIDs can legitimately read different counts: crypto/subtle's three DIT tests are Go pass /
# C# skip, disclosed, on osx-arm64, where Go has DIT, and skip/skip on osx-x64. Such a row banks the ARCH-STRICT
# reading only when the whole difference is DISCLOSED on one RID, which the evidence's counts decide on their own:
#   - both RIDs' comparisons validated: status validated, COUNT or DISC (the sweep's class against the expectation in
#     force when it read, all three reached "Validated N"), and `new` = 0 on both, so nothing is undisclosed;
#   - equal verdicts;
#   - matched + disclosed-divergent equal across the RIDs, so one RID's matched shortfall is exactly its extra
#     disclosures; and the counts differ (equal counts bank on the path above, as before).
# The `agree` column is NOT consulted: it compares raw verdicts across the RIDs, and on such a row they differ in
# exactly the disclosed tests. The segment is the RID with more disclosed-divergent, with the other RID's reading as
# its note: "darwin: 7 + 3 (osx-arm64; osx-x64: 10)". An unequal pair with anything undisclosed, unequal verdicts or an
# unbalanced count still refuses. A line without the verdicts / divergent / new columns (a fixture) never qualifies.
# annotate_darwin.py applies the same rule.
function Get-DarwinArchStrictReading {
    param($A, $X)

    $int = { param($record, $name) $v = 0; if ($record.PSObject.Properties[$name] -and [int]::TryParse([string]$record.$name, [ref]$v)) { $v } else { $null } }
    $statuses = @('validated', 'COUNT', 'DISC')
    if (($statuses -cnotcontains $A.status) -or ($statuses -cnotcontains $X.status)) { return $null }

    $va = & $int $A 'verdicts'; $vx = & $int $X 'verdicts'
    $na = & $int $A 'new'; $nx = & $int $X 'new'
    $ma = & $int $A 'matched'; $mx = & $int $X 'matched'
    if ((& $int $A 'divergent') -eq $null -or (& $int $X 'divergent') -eq $null) { return $null }
    if (($null -eq $va) -or ($null -eq $vx) -or ($null -eq $na) -or ($null -eq $nx) -or ($null -eq $ma) -or ($null -eq $mx)) { return $null }
    if (($na -ne 0) -or ($nx -ne 0) -or ($va -ne $vx)) { return $null }

    $da = Get-DarwinDisclosedDivergent $A
    $dx = Get-DarwinDisclosedDivergent $X
    if ((($ma + $da) -ne ($mx + $dx)) -or (($ma -eq $mx) -and ($da -eq $dx))) { return $null }

    # The banked RID is the one carrying the extra disclosures; the sum identity makes the two orders exclusive.
    $bank, $other, $bm, $bd, $om, $od = if ($da -gt $dx) { $A, $X, $ma, $da, $mx, $dx } else { $X, $A, $mx, $dx, $ma, $da }
    return [PSCustomObject]@{
        Rid = $bank.RID; Matched = $bm; Disclosed = $bd
        OtherRid = $other.RID; OtherMatched = $om; OtherDisclosed = $od
        Text = "$bm" + $(if ($bd -ne 0) { " + $bd" } else { '' }) + " ($($bank.RID); $($other.RID): $om" + $(if ($od -ne 0) { " + $od" } else { '' }) + ')'
    }
}

# ARCH-COUNT (COORD ruling 2026-11-10, go/internal/gcimporter). Two RIDs whose verdict COUNTS differ because a test
# exists on only one architecture (gcimporter's TestImportStdLib subtests over the two amd64-only std packages), with
# nothing divergent beyond an equal disclosed share. The shape: both lines validated (or COUNT), `new` 0 on both,
# UNEQUAL verdicts, equal disclosed-divergent, and matched + divergent = verdicts on each. It banks the LONGER RID with
# the shorter as its note, "636 (osx-x64; osx-arm64: 634)", and ONLY when the shorter RID's `absent` column names every
# verdict it lacks: exactly (longer - shorter) distinct names, ';'-separated, and the longer RID names none. A shape
# that names fewer, more or twice, or names on the longer RID, returns a Refusal, which the guard reports BY NAME with
# or without a segment: a count difference is never banked without its cause written down. The predicate reads the
# RIDs from the lines, so it is not darwin-only (S7's linux-x64 / linux-arm64 pair is the same shape).
# annotate_darwin.py's arch_count is this function, rule for rule.
function Get-ArchCountReading {
    param($A, $X)

    $int = { param($record, $name) $v = 0; if ($record.PSObject.Properties[$name] -and [int]::TryParse([string]$record.$name, [ref]$v)) { $v } else { $null } }
    $statuses = @('validated', 'COUNT')
    if (($statuses -cnotcontains $A.status) -or ($statuses -cnotcontains $X.status)) { return $null }
    $va = & $int $A 'verdicts'; $vx = & $int $X 'verdicts'
    $ma = & $int $A 'matched'; $mx = & $int $X 'matched'
    $ga = & $int $A 'divergent'; $gx = & $int $X 'divergent'
    $na = & $int $A 'new'; $nx = & $int $X 'new'
    if (@($va, $vx, $ma, $mx, $ga, $gx, $na, $nx) -contains $null) { return $null }
    if (($na -ne 0) -or ($nx -ne 0) -or ($va -eq $vx) -or ($ga -ne $gx) -or (($ma + $ga) -ne $va) -or (($mx + $gx) -ne $vx)) { return $null }

    $long, $short = if ($va -gt $vx) { $A, $X } else { $X, $A }
    $names = { param($record) if ($record.PSObject.Properties['absent']) { @(([string]$record.absent).Split(';') | ForEach-Object { $_.Trim() } | Where-Object { $_ -and ($_ -cne '-') }) } else { @() } }
    $shortNames = @(& $names $short); $longNames = @(& $names $long)
    $gap = [Math]::Abs($va - $vx)
    $distinct = @($shortNames | Sort-Object -Unique -CaseSensitive).Count
    $lm = & $int $long 'matched'; $sm = & $int $short 'matched'
    $text = "$lm" + $(if ($ga -ne 0) { " + $ga" } else { '' }) + " ($($long.RID); $($short.RID): $sm" + $(if ($ga -ne 0) { " + $ga" } else { '' }) + ')'
    $refusal = $null
    if ($longNames.Count -ne 0) {
        $refusal = "its verdict counts differ by RID ($($long.RID) $(& $int $long 'verdicts'), $($short.RID) $(& $int $short 'verdicts')) with nothing divergent, but the evidence names absent verdicts on $($long.RID), the LONGER RID"
    } elseif (($distinct -ne $gap) -or ($shortNames.Count -ne $gap)) {
        $refusal = "its verdict counts differ by RID ($($long.RID) $(& $int $long 'verdicts'), $($short.RID) $(& $int $short 'verdicts')) with nothing divergent, but the evidence names $distinct of the $gap missing verdict(s) on $($short.RID) (column ``absent``) -- an arch-count reading banks only with every missing verdict named once"
    }
    return [PSCustomObject]@{ Text = $text; Disclosed = $ga; Refusal = $refusal }
}

# A segment as the roster spells it, its per-RID note included (a linux note may read `pending`), for comparison with
# what the evidence produces.
function Format-DarwinSegment {
    param($Segment)

    $text = "$($Segment.Expected)" + $(if ($Segment.Disclosed) { " + $($Segment.Disclosed)" } else { '' })
    $other = if ($Segment.PSObject.Properties['Other']) { $Segment.Other } else { $null }
    if ($null -ne $other) {
        $reading = if ($other.PSObject.Properties['Pending'] -and $other.Pending) { 'pending' } else { "$($other.Expected)" + $(if ($other.Disclosed) { " + $($other.Disclosed)" } else { '' }) }
        $text += " ($($Segment.Rid); $($other.Rid): $reading)"
    }
    return $text
}

function Get-DarwinSegmentRefusal {
    param($Records, $Segment, [string] $AgreementRuling, $Ceiling = $null, $Superseded = $null, [string] $RuledCount = '')

    # $Records: the evidence lines for ONE row; $Segment: the row's OS['darwin'] entry or $null; $AgreementRuling:
    # the row's $DarwinAgreementRulings entry, or empty; $Ceiling: how many darwin disclosures the row's committed
    # manifest can account for at this tree (Get-DisclosureCeiling; 0 with no manifest; $null when not supplied, which
    # exempts nothing); $Superseded: a list that receives the banked value of an exempted superseded reading;
    # $RuledCount: the row's $DarwinRuledCounts entry, or empty (an entry that does not parse rules nothing).
    $arm = @($Records | Where-Object { $_.RID -ceq 'osx-arm64' })
    $x64 = @($Records | Where-Object { $_.RID -ceq 'osx-x64' })
    if (($arm.Count -ne 1) -or ($x64.Count -ne 1)) {
        return "the darwin evidence holds $($arm.Count) osx-arm64 and $($x64.Count) osx-x64 line(s) for it, not one of each"
    }
    $a = $arm[0]; $x = $x64[0]
    $agreed = (($a.agree -ceq 'yes') -and ($x.agree -ceq 'yes')) -or ([bool]$AgreementRuling)
    # A COUNT reading banks only at its ruled value, on both RIDs; validated banks as before. One predicate decides.
    $ruled = [regex]::Match($RuledCount, '^(\d+)/(\d+) -- ')
    $atRuledCount = $ruled.Success -and ($a.status -ceq 'COUNT') -and ($x.status -ceq 'COUNT') -and
        ("$($a.matched)" -ceq $ruled.Groups[1].Value) -and ("$($x.matched)" -ceq $ruled.Groups[1].Value) -and
        ((Get-DarwinDisclosedDivergent $a) -eq [int]$ruled.Groups[2].Value) -and ((Get-DarwinDisclosedDivergent $x) -eq [int]$ruled.Groups[2].Value)
    $banked = ((($a.status -ceq 'validated') -and ($x.status -ceq 'validated')) -or $atRuledCount) -and $agreed -and
        ($a.matched -eq $x.matched) -and ((Get-DarwinDisclosedDivergent $a) -eq (Get-DarwinDisclosedDivergent $x))
    $archStrict = if ($banked) { $null } else { Get-DarwinArchStrictReading $a $x }
    $archCount = if ($banked -or ($null -ne $archStrict)) { $null } else { Get-ArchCountReading $a $x }
    if (($null -ne $archCount) -and $archCount.Refusal) { return $archCount.Refusal }
    if ($null -ne $archCount) { $archStrict = $archCount }

    if (-not $banked -and ($null -eq $archStrict)) {
        if ($null -eq $Segment) { return $null }
        if ($ruled.Success -and (($a.status -ceq 'COUNT') -or ($x.status -ceq 'COUNT'))) {
            return "it read COUNT at the pin (osx-arm64 $($a.status) $($a.matched)/$(Get-DarwinDisclosedDivergent $a), osx-x64 $($x.status) $($x.matched)/$(Get-DarwinDisclosedDivergent $x), agree $($a.agree)/$($x.agree)), not its ruled count $($ruled.Groups[1].Value)/$($ruled.Groups[2].Value) on both RIDs, so it does not bank, but it carries a darwin: segment -- correct the ruling or remove the segment"
        }
        return "it was read at the pin and did not bank (osx-arm64 $($a.status), osx-x64 $($x.status), agree $($a.agree)/$($x.agree)), but still carries a darwin: segment from an earlier hop -- re-read it at the pin or remove the segment"
    }

    $divergent = if ($null -ne $archStrict) { $archStrict.Disclosed } else { Get-DarwinDisclosedDivergent $a }
    $want = if ($null -ne $archStrict) { $archStrict.Text } else { "$($a.matched)" + $(if ($divergent -ne 0) { " + $divergent" } else { '' }) }
    # SUPERSEDED (COORD, 2026-11-03, bank seats 1 and 2): a reading that banked K > 0 disclosures cannot hold where the
    # row's manifest can account for fewer than K in scope on darwin, so the row owes no segment until the re-pass
    # re-reads it, and must not carry one. No manifest is ceiling 0, the same rule. A K = 0 reading is never
    # superseded this way.
    if (($divergent -gt 0) -and ($null -ne $Ceiling) -and ($Ceiling -lt $divergent)) {
        if ($null -ne $Segment) { return "it banked at the pin with disclosures (darwin: $want), but its manifest can account for only $Ceiling in scope on darwin at this tree, so that reading is superseded and it must carry no darwin: segment until the re-pass re-reads it" }
        if ($null -ne $Superseded) { [void]$Superseded.Add("darwin: $want (K $divergent, ceiling $Ceiling)") }
        return $null
    }
    if ($null -eq $Segment) { return "it banked at the pin on both RIDs (darwin: $want) and carries no darwin: segment" }
    if (-not $Segment.Applicable) { return "it banked at the pin on both RIDs (darwin: $want) and carries darwin: n/a" }
    $have = Format-DarwinSegment $Segment
    if ($have -cne $want) { return "its darwin: $have is not the pin's reading, darwin: $want" }
    return $null
}

# THE WAVES (COORD's ruling, 2026-10-25, PLAN-rebank-go126.md 13.3). A hop's darwin leg reads in waves, and a row
# can be read in more than one: D-W1's shard TSVs sit at the evidence directory's top, D-W2's under dw2/, E1's
# sync/atomic reading of record under e1/ (run 40237155540 at 6217c00c85, after D-W2), the final re-read's under
# reread/. The reading of record is the row's LATEST wave, by this DECLARED order and never by file time; within
# that wave it must still be one line per RID. A subdirectory not declared here is refused by name, so a new wave
# cannot be read in an undeclared order.
# 'native-oracle' (C1, 2026-11-07, arch-strict banking, COORD ruling (1)): readings taken after batch 208 moved the
# osx-arm64 oracle to native arm64 (-test-oracle-goarch), so a row's two RIDs can legitimately differ. Its first file,
# C1-NO1.tsv, is crypto/subtle from run 42261290086 (headSha 8fba1e6e7, over the AES seat's DIT disclosure).
# 'h10-go1.26.11' (R, 2026-11-14, the 1.26.11 patch hop's H10, COORD ruling (a) 20261114T110007Z): the three rows whose
# counts moved with go1.26.11's own tests (crypto/internal/fips140test, net, net/http), re-read on both mac RIDs in one
# dispatch after their segments were set (run 43591880062, net with ;dns=1.1.1.1,8.8.8.8). The TSV is collected from the
# run's artifacts by docs/phase4/la64-s7/collect_darwin.py (collect.py's darwin twin), controlled first against run
# 43588192951, whose log it reproduced on every row and RID.
# 'h10-go1.26.12' (the go1.26.12 patch hop's H10, COORD 2026-12-09): the seven rows whose darwin segments 4418a5b0c5 set
# from the COUNT read at 3c47b1b885 (run 48239769132), re-read on both mac RIDs at 4418a5b0c5 and every row PASS
# (run 48278092142): crypto/sha1, crypto/subtle, crypto/tls, mime, net/http, crypto/cipher and internal/mediatype, new at
# go1.26.12. Collected from the run's artifacts by docs/phase4/la64-s7/collect_darwin.py, as the 'h10-go1.26.11' wave was.
$DarwinEvidenceWaves = @('', 'dw2', 'e1', 'reread', 'native-oracle', 'h10-go1.26.11', 'h10-go1.26.12')

# THE EVIDENCE DIRECTORY (COORD, 2026-10-27, PLAN-release-1-26-10-2.md, Rulings 1). The ONE place the darwin evidence
# is named: relative to the repository root, with `{pin}` standing for the corpus pin (src/version.props'
# GoStdLibVersion). By default it is the hop's own evidence. A re-bank at an unchanged pin writes its own directory
# (1.26.10.2's darwin leg writes docs/phase4/rebank-1.26.10.2/darwin/), and the annotation seat that banks those
# readings points this line at it in the same commit, so the roster and its guard read the same evidence.
# annotate_darwin.py reads its default from this line. A declared directory that does not exist is refused, except the
# hop default before its darwin leg has run.
$DarwinEvidenceDirectory = 'docs/phase4/rebank-1.26.10.3/darwin'
$DarwinEvidenceHopDefault = 'docs/phase4/h10-evidence/go{pin}/darwin'

function Resolve-DarwinEvidenceDirectory {
    param([string] $Repo, [string] $Declared, [string] $Pin)

    $relative = $Declared.Replace('{pin}', $Pin)
    return [PSCustomObject]@{ Relative = $relative; Path = (Join-Path $Repo $relative) }
}

function Read-DarwinEvidence {
    param([string] $Directory, [string[]] $Waves = $DarwinEvidenceWaves)

    # row -> list of records, each tagged with its wave's index. Every TSV's header names its columns, so a column
    # added later never shifts one.
    $byRow = @{}
    $undeclared = New-Object System.Collections.Generic.List[string]
    $root = (Resolve-Path -LiteralPath $Directory).Path
    foreach ($file in @(Get-ChildItem -LiteralPath $Directory -Filter '*.tsv' -Recurse -File | Sort-Object FullName)) {
        $relative = [System.IO.Path]::GetRelativePath($root, $file.DirectoryName).Replace('\', '/')
        if ($relative -eq '.') { $relative = '' }
        $wave = [array]::IndexOf($Waves, $relative)
        if ($wave -lt 0) {
            if (-not $undeclared.Contains($relative)) { [void]$undeclared.Add($relative) }
            continue
        }
        foreach ($record in @([System.IO.File]::ReadAllText($file.FullName) | ConvertFrom-Csv -Delimiter "`t")) {
            $record | Add-Member -NotePropertyName Wave -NotePropertyValue $wave -Force
            $record | Add-Member -NotePropertyName Stem -NotePropertyValue $file.BaseName -Force
            if (-not $byRow.ContainsKey($record.row)) { $byRow[$record.row] = New-Object System.Collections.Generic.List[object] }
            $byRow[$record.row].Add($record)
        }
    }
    return [PSCustomObject]@{ ByRow = $byRow; Undeclared = $undeclared.ToArray() }
}

# The row's reading of record: the records of its latest declared wave. Within that wave a RE-DISPATCH supersedes its
# original only when its file names it as one: the later stem EXTENDS the earlier (C1-R's r3 -> r3b, COORD's net
# re-dispatch, 2026-10-26). Any other row read in two files of one wave keeps both, and the one-line-per-RID refusal
# names it.
function Select-LatestDarwinWave {
    param($Records)

    $latest = ($Records | Measure-Object -Property Wave -Maximum).Maximum
    $inWave = @($Records | Where-Object { $_.Wave -eq $latest })
    $stems = @($inWave | ForEach-Object { $_.Stem } | Sort-Object -Unique -CaseSensitive)
    if ($stems.Count -le 1) { return $inWave }
    $chain = $true
    for ($k = 1; $k -lt $stems.Count; $k++) {
        if (-not $stems[$k].StartsWith($stems[$k - 1], [System.StringComparison]::Ordinal)) { $chain = $false }
    }
    if (-not $chain) { return $inWave }
    return @($inWave | Where-Object { $_.Stem -ceq $stems[-1] })
}

# The refusal's contract, against fixtures, every way: on a roster the evidence agrees with, the loop
# below refuses nothing, and a broken predicate would read exactly like a clean one.
function New-DarwinFixtureRecord([string] $rid, [string] $status, [string] $agree, [int] $matched, [int] $disclosed) {
    [PSCustomObject]@{ RID = $rid; status = $status; agree = $agree; matched = "$matched"; disclosed = "$disclosed" }
}
$darwinBanked = @((New-DarwinFixtureRecord 'osx-arm64' 'validated' 'yes' 98 2), (New-DarwinFixtureRecord 'osx-x64' 'validated' 'yes' 98 2))
$darwinSplit = @((New-DarwinFixtureRecord 'osx-arm64' 'failing' 'NO' 107 0), (New-DarwinFixtureRecord 'osx-x64' 'validated' 'NO' 108 0))
$darwinSeg = { param($n, $d) [PSCustomObject]@{ Applicable = $true; Expected = $n; Disclosed = $d } }

# ARCH-STRICT, against fixtures (COORD ruling (1)). Evidence lines here carry the verdicts / divergent / new columns the
# rule reads, as the real TSVs do. The shape is crypto/subtle's after the native-arm64 oracle: osx-arm64 7 matched + 3
# disclosed (DISC against the banked 10), osx-x64 10 matched, agree no on both.
function New-DarwinStrictRecord([string] $rid, [string] $status, [int] $verdicts, [int] $matched, [int] $divergent, [int] $new, [string] $agree = 'no') {
    [PSCustomObject]@{ RID = $rid; status = $status; agree = $agree; verdicts = "$verdicts"; matched = "$matched"; disclosed = "$($divergent - $new)"; divergent = "$divergent"; new = "$new" }
}
$strictSeg = { param($n, $d, $rid, $orid, $on, $od) [PSCustomObject]@{ Applicable = $true; Expected = $n; Disclosed = $d; Rid = $rid; Other = $(if ($orid) { [PSCustomObject]@{ Rid = $orid; Expected = $on; Disclosed = $od } } else { $null }) } }
$strictPair = @((New-DarwinStrictRecord 'osx-arm64' 'DISC' 10 7 3 0), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0))
Assert-Equal 'arch-strict: the reading and its note are derived from the counts' '7 + 3 (osx-arm64; osx-x64: 10)' (Get-DarwinArchStrictReading $strictPair[0] $strictPair[1]).Text
Assert-Equal 'arch-strict: a segment with the derived reading and note banks (not refused)' $null (Get-DarwinSegmentRefusal -Records $strictPair -Segment (& $strictSeg 7 3 'osx-arm64' 'osx-x64' 10 0))
Assert-Equal 'arch-strict: the old symmetric segment (darwin: 10) is refused' $true ((Get-DarwinSegmentRefusal -Records $strictPair -Segment (& $strictSeg 10 0 $null $null 0 0)) -match 'darwin: 7 \+ 3 \(osx-arm64; osx-x64: 10\)')
Assert-Equal 'arch-strict: the reading WITHOUT its note is refused (the note is derived, never optional)' $true ($null -ne (Get-DarwinSegmentRefusal -Records $strictPair -Segment (& $strictSeg 7 3 $null $null 0 0)))
Assert-Equal 'arch-strict: a hand-set note that the evidence does not produce is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $strictPair -Segment (& $strictSeg 7 3 'osx-arm64' 'osx-x64' 9 1)))
Assert-Equal 'arch-strict: banked with no segment is refused' $true ((Get-DarwinSegmentRefusal -Records $strictPair -Segment $null) -match 'carries no darwin: segment')
$strictOrder = @((New-DarwinStrictRecord 'osx-arm64' 'validated' 12 12 0 0), (New-DarwinStrictRecord 'osx-x64' 'DISC' 12 10 2 0))
Assert-Equal 'arch-strict: the banked RID is the one carrying the disclosures, whichever it is' '10 + 2 (osx-x64; osx-arm64: 12)' (Get-DarwinArchStrictReading $strictOrder[0] $strictOrder[1]).Text
$strictBoth = @((New-DarwinStrictRecord 'osx-arm64' 'DISC' 12 7 5 0), (New-DarwinStrictRecord 'osx-x64' 'DISC' 12 9 3 0))
Assert-Equal 'arch-strict: a note reading with its own disclosures' '7 + 5 (osx-arm64; osx-x64: 9 + 3)' (Get-DarwinArchStrictReading $strictBoth[0] $strictBoth[1]).Text
# The refusals: each must leave the row unbanked, so a segment it carries is refused and no segment is not.
$strictUndisclosed = @((New-DarwinStrictRecord 'osx-arm64' 'FAIL' 10 7 3 1), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0))
$strictNewOnly = @((New-DarwinStrictRecord 'osx-arm64' 'DISC' 10 7 3 1), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0))
$strictVerdicts = @((New-DarwinStrictRecord 'osx-arm64' 'DISC' 11 7 3 0), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0))
$strictUnbalanced = @((New-DarwinStrictRecord 'osx-arm64' 'DISC' 10 6 3 0), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0))
# The case only the new = 0 check decides: an undisclosed divergence on BOTH RIDs keeps the sums balanced (7 + 2 = 8 + 1),
# so neither the status nor the count identity refuses it. Statuses are planted as DISC to isolate that check (a real
# sweep reads such a row FAIL as well). Found by the red control: without this case, dropping the check kept every
# fixture green.
$strictNewBoth = @((New-DarwinStrictRecord 'osx-arm64' 'DISC' 10 7 3 1), (New-DarwinStrictRecord 'osx-x64' 'DISC' 10 8 2 1))
foreach ($case in @(
        @('an undisclosed divergence (FAIL, new 1) on one RID', $strictUndisclosed),
        @('new 1 under a DISC status', $strictNewOnly),
        @('unequal verdicts', $strictVerdicts),
        @('an unbalanced count (the shortfall is not wholly disclosed)', $strictUnbalanced),
        @('an undisclosed divergence on BOTH RIDs with the counts still balanced', $strictNewBoth))) {
    Assert-Equal "arch-strict refuses $($case[0]): no reading" $true ($null -eq (Get-DarwinArchStrictReading $case[1][0] $case[1][1]))
    Assert-Equal "arch-strict refuses $($case[0]): a segment it carries is refused" $true ($null -ne (Get-DarwinSegmentRefusal -Records $case[1] -Segment (& $strictSeg 7 3 'osx-arm64' 'osx-x64' 10 0)))
    Assert-Equal "arch-strict refuses $($case[0]): no segment is not refused" $null (Get-DarwinSegmentRefusal -Records $case[1] -Segment $null)
}
Assert-Equal 'arch-strict: a line without the verdicts/divergent/new columns never qualifies' $true ($null -eq (Get-DarwinArchStrictReading (New-DarwinFixtureRecord 'osx-arm64' 'validated' 'no' 7 3) (New-DarwinFixtureRecord 'osx-x64' 'validated' 'no' 10 0)))
$strictEqual = @((New-DarwinStrictRecord 'osx-arm64' 'validated' 10 10 0 0 'yes'), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0 'yes'))
Assert-Equal 'arch-strict: equal counts bank on the plain path, as before' $null (Get-DarwinSegmentRefusal -Records $strictEqual -Segment (& $strictSeg 10 0 $null $null 0 0))
Assert-Equal 'arch-strict: equal counts carrying a note are refused (no note without a difference)' $true ($null -ne (Get-DarwinSegmentRefusal -Records $strictEqual -Segment (& $strictSeg 10 0 'osx-arm64' 'osx-x64' 10 0)))
Assert-Equal 'arch-strict: equal counts that DISAGREE still refuse (the arch-strict path never waives agree for equal counts)' $true ($null -ne (Get-DarwinSegmentRefusal -Records @((New-DarwinStrictRecord 'osx-arm64' 'validated' 10 10 0 0), (New-DarwinStrictRecord 'osx-x64' 'validated' 10 10 0 0)) -Segment (& $strictSeg 10 0 $null $null 0 0)))
Assert-Equal 'arch-strict: a ceiling below the banked disclosures supersedes it, as for any + K reading' $null (Get-DarwinSegmentRefusal -Records $strictPair -Segment $null -Ceiling 2)
# ARCH-COUNT, against fixtures (COORD ruling 2026-11-10, go/internal/gcimporter). RIDs whose verdict COUNTS differ with
# the same disclosed share on each: osx-arm64 lacks two subtests over amd64-only std packages, nothing diverges. It banks
# only with every missing verdict NAMED in the shorter RID's `absent` column, and a shape that names fewer is REFUSED by
# name, segment or not. RID-generic: S7's linux-x64 / linux-arm64 pair is the same shape.
function New-ArchCountRecord($rid, [int] $verdicts, [int] $matched, [int] $divergent, $absent, [string] $status = 'validated', [int] $new = 0) {
    $record = [PSCustomObject]@{ RID = $rid; status = $status; agree = 'no'; verdicts = "$verdicts"; matched = "$matched"; disclosed = "$divergent"; divergent = "$divergent"; new = "$new" }
    if ($null -ne $absent) { $record | Add-Member -NotePropertyName absent -NotePropertyValue $absent }
    return $record
}
$countPair = @((New-ArchCountRecord 'osx-arm64' 634 634 0 'TestImportStdLib/a;TestImportStdLib/b'), (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))
Assert-Equal 'arch-count: the reading headlines the larger RID, the other as its note' '636 (osx-x64; osx-arm64: 634)' (Get-ArchCountReading $countPair[0] $countPair[1]).Text
Assert-Equal 'arch-count: the order of the two lines does not matter' '636 (osx-x64; osx-arm64: 634)' (Get-ArchCountReading $countPair[1] $countPair[0]).Text
Assert-Equal 'arch-count: a segment with the derived reading and note banks' $null (Get-DarwinSegmentRefusal -Records $countPair -Segment (& $strictSeg 636 0 'osx-x64' 'osx-arm64' 634 0))
Assert-Equal 'arch-count: banked with no segment is refused' $true ((Get-DarwinSegmentRefusal -Records $countPair -Segment $null) -match 'darwin: 636 \(osx-x64; osx-arm64: 634\)')
Assert-Equal 'arch-count: the plain segment without its note is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $countPair -Segment (& $strictSeg 636 0 $null $null 0 0)))
$countDisclosed = @((New-ArchCountRecord 'osx-arm64' 634 630 4 'a;b'), (New-ArchCountRecord 'osx-x64' 636 632 4 ''))
Assert-Equal 'arch-count: equal disclosed shares ride on both readings' '632 + 4 (osx-x64; osx-arm64: 630 + 4)' (Get-ArchCountReading $countDisclosed[0] $countDisclosed[1]).Text
Assert-Equal 'arch-count: RID-generic (linux-x64 / linux-arm64, S7)' '636 (linux-x64; linux-arm64: 634)' (Get-ArchCountReading (New-ArchCountRecord 'linux-arm64' 634 634 0 'a;b') (New-ArchCountRecord 'linux-x64' 636 636 0 '-')).Text
foreach ($case in @(
        @('names one of the two missing verdicts', 'names 1 of the 2', @((New-ArchCountRecord 'osx-arm64' 634 634 0 'a'), (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))),
        @('names none (no absent column)', 'names 0 of the 2', @((New-ArchCountRecord 'osx-arm64' 634 634 0 $null), (New-ArchCountRecord 'osx-x64' 636 636 0 $null))),
        @('names one verdict twice', 'names 1 of the 2', @((New-ArchCountRecord 'osx-arm64' 634 634 0 'a;a'), (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))),
        @('names more than the difference', 'names 3 of the 2', @((New-ArchCountRecord 'osx-arm64' 634 634 0 'a;b;c'), (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))),
        @('names a verdict on the LONGER RID', 'names absent verdicts on osx-x64', @((New-ArchCountRecord 'osx-arm64' 634 634 0 'a;b'), (New-ArchCountRecord 'osx-x64' 636 636 0 'z'))))) {
    $reading = Get-ArchCountReading $case[2][0] $case[2][1]
    Assert-Equal "arch-count refuses a row that $($case[0]): refused by name" $true (($null -ne $reading) -and ($reading.Refusal -match [regex]::Escape($case[1])))
    Assert-Equal "arch-count refuses a row that $($case[0]): refused with no segment too" $true ($null -ne (Get-DarwinSegmentRefusal -Records $case[2] -Segment $null))
    Assert-Equal "arch-count refuses a row that $($case[0]): refused with the would-be segment" $true ($null -ne (Get-DarwinSegmentRefusal -Records $case[2] -Segment (& $strictSeg 636 0 'osx-x64' 'osx-arm64' 634 0)))
}
foreach ($case in @(
        @('unequal disclosed shares', @((New-ArchCountRecord 'osx-arm64' 634 634 0 'a;b'), (New-ArchCountRecord 'osx-x64' 636 635 1 '-'))),
        @('an undisclosed divergence (new 1)', @((New-ArchCountRecord 'osx-arm64' 634 633 1 'a;b' 'validated' 1), (New-ArchCountRecord 'osx-x64' 636 635 1 '-' 'validated' 1))),
        @('a FAIL status', @((New-ArchCountRecord 'osx-arm64' 634 634 0 'a;b' 'FAIL'), (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))),
        @('a count that is not wholly matched or disclosed', @((New-ArchCountRecord 'osx-arm64' 634 633 0 'a;b'), (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))))) {
    Assert-Equal "arch-count is not $($case[0]): no reading" $null (Get-ArchCountReading $case[1][0] $case[1][1])
    Assert-Equal "arch-count is not $($case[0]): no segment is not refused" $null (Get-DarwinSegmentRefusal -Records $case[1] -Segment $null)
}
Assert-Equal 'arch-count: equal verdicts are never this shape (arch-strict or the plain path decides)' $null (Get-ArchCountReading (New-ArchCountRecord 'osx-arm64' 636 636 0 '-') (New-ArchCountRecord 'osx-x64' 636 636 0 '-'))

Assert-Equal 'darwin segment age: a banked row whose segment equals the reading is not refused' $null (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment (& $darwinSeg 98 2))
Assert-Equal 'darwin segment age: a banked row whose segment differs is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment (& $darwinSeg 98 0)))
Assert-Equal 'darwin segment age: a banked row with no segment is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment $null))
Assert-Equal 'darwin segment age: a row read and NOT banked that still carries a segment is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinSplit -Segment (& $darwinSeg 108 0)))
Assert-Equal 'darwin segment age: a row read and not banked with no segment is not refused' $null (Get-DarwinSegmentRefusal -Records $darwinSplit -Segment $null)
Assert-Equal 'darwin segment age: one RID alone is refused, never read as banked' $true ($null -ne (Get-DarwinSegmentRefusal -Records @($darwinBanked[0]) -Segment (& $darwinSeg 98 2)))

# A SUPERSEDED reading (COORD, 2026-11-03, the 1.26.10.2 bank seats 1 and 2): a reading that banked `+ K`, K > 0, cannot
# hold at a tree where the row's manifest can account for fewer than K disclosures in scope on darwin (its ceiling, by
# Get-DisclosureCeiling, the ceiling arm's own count). The row owes no segment until the re-pass re-reads it, and the
# exemption is reported by name. A row with no manifest is the ceiling-0 case of the same rule. Nothing else is
# exempted. The banked fixture reads 98 + 2, so K = 2.
$darwinBankedClean = @((New-DarwinFixtureRecord 'osx-arm64' 'validated' 'yes' 98 0), (New-DarwinFixtureRecord 'osx-x64' 'validated' 'yes' 98 0))
$supersededFixture = New-Object System.Collections.Generic.List[string]
Assert-Equal 'darwin segment age: a banked + K reading whose manifest ceiling is below K, with no segment, is superseded, not refused' $null (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment $null -Ceiling 1 -Superseded $supersededFixture)
Assert-Equal 'darwin segment age: the superseded reading is reported by its banked value, K and ceiling' 'darwin: 98 + 2 (K 2, ceiling 1)' ($supersededFixture -join '; ')
Assert-Equal 'darwin segment age: a superseded reading that still carries a segment is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment (& $darwinSeg 98 2) -Ceiling 1))
Assert-Equal 'darwin segment age: a banked + K reading whose manifest ceiling reaches K, with no segment, is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment $null -Ceiling 2))
Assert-Equal 'darwin segment age: a banked K = 0 reading with no segment is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinBankedClean -Segment $null -Ceiling 0))
# Seat 1's case, kept as a regression fixture: no manifest is ceiling 0. It passes both spellings, so it reads the same
# at the seat-1 guard (-ManifestPresent) and at this one (-Ceiling); a plain function ignores the one it does not declare.
Assert-Equal 'darwin segment age: a banked + K reading with no manifest (ceiling 0) and no segment is still superseded' $null (Get-DarwinSegmentRefusal -Records $darwinBanked -Segment $null -ManifestPresent $false -Ceiling 0)

# RULED COUNTS (COORD, 2026-11-03): a COUNT reading banks only at its ruled value, on both RIDs, agreed; every other
# shape is refused as before. The fixture rows read COUNT 2/0 on both RIDs, and each refusal varies exactly one thing.
$ruled = '2/0 -- fixture ruling'
$darwinCount = @((New-DarwinFixtureRecord 'osx-arm64' 'COUNT' 'yes' 2 0), (New-DarwinFixtureRecord 'osx-x64' 'COUNT' 'yes' 2 0))
Assert-Equal 'darwin ruled count: both RIDs at the ruled count, agreed, with the segment, banks (not refused)' $null (Get-DarwinSegmentRefusal -Records $darwinCount -Segment (& $darwinSeg 2 0) -RuledCount $ruled)
Assert-Equal 'darwin ruled count: banked at the ruled count but carrying no segment is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinCount -Segment $null -RuledCount $ruled))
Assert-Equal 'darwin ruled count: a WRONG ruled matched count is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinCount -Segment (& $darwinSeg 2 0) -RuledCount '3/0 -- fixture ruling'))
Assert-Equal 'darwin ruled count: a WRONG ruled disclosed-divergent count is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinCount -Segment (& $darwinSeg 2 0) -RuledCount '2/1 -- fixture ruling'))
Assert-Equal 'darwin ruled count: ONE RID alone is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records @($darwinCount[0]) -Segment (& $darwinSeg 2 0) -RuledCount $ruled))
Assert-Equal 'darwin ruled count: RIDs that DISAGREE are refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records @((New-DarwinFixtureRecord 'osx-arm64' 'COUNT' 'NO' 2 0), (New-DarwinFixtureRecord 'osx-x64' 'COUNT' 'NO' 2 0)) -Segment (& $darwinSeg 2 0) -RuledCount $ruled))
Assert-Equal 'darwin ruled count: one RID OFF the ruled count is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records @($darwinCount[0], (New-DarwinFixtureRecord 'osx-x64' 'COUNT' 'yes' 3 0)) -Segment (& $darwinSeg 2 0) -RuledCount $ruled))
Assert-Equal 'darwin ruled count: a status other than COUNT or validated is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records @((New-DarwinFixtureRecord 'osx-arm64' 'failing' 'yes' 2 0), $darwinCount[1]) -Segment (& $darwinSeg 2 0) -RuledCount $ruled))
Assert-Equal 'darwin ruled count: a COUNT reading with NO entry is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinCount -Segment (& $darwinSeg 2 0)))
Assert-Equal 'darwin ruled count: an entry that does not parse rules nothing (refused)' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinCount -Segment (& $darwinSeg 2 0) -RuledCount '2 -- no slash'))
Assert-Equal 'darwin ruled count: a validated row still banks as before, the entry aside' $null (Get-DarwinSegmentRefusal -Records $darwinBankedClean -Segment (& $darwinSeg 98 0) -RuledCount $ruled)
# H's review, 2026-11-03: the near-miss between the two bank paths, a reading at the ruled count beside a different
# carried segment, and the two tables sharing a row.
Assert-Equal 'darwin ruled count: a MIXED pair (osx-arm64 validated 2, osx-x64 COUNT 2) banks on neither path (refused)' $true ($null -ne (Get-DarwinSegmentRefusal -Records @((New-DarwinFixtureRecord 'osx-arm64' 'validated' 'yes' 2 0), $darwinCount[1]) -Segment (& $darwinSeg 2 0) -RuledCount $ruled))
Assert-Equal 'darwin ruled count: at the ruled count but carrying a DIFFERENT segment (darwin: 9 kept) is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $darwinCount -Segment (& $darwinSeg 9 0) -RuledCount $ruled))
Assert-Equal 'darwin ruled count: a row in BOTH tables is named as an overlap' 'w/both' ((Get-DarwinTableOverlap @{ 'w/both' = 'r'; 'w/agree' = 'r' } @{ 'w/both' = '2/0 -- x'; 'w/ruled' = '2/0 -- x' }) -join ', ')
Assert-Equal 'darwin ruled count: disjoint tables name no overlap' '' ((Get-DarwinTableOverlap @{ 'w/agree' = 'r' } @{ 'w/ruled' = '2/0 -- x' }) -join ', ')

# The waves' contract, against a fixture TREE (the reader is part of the contract): a row failing in D-W1 and
# validated in a later wave reads as the later wave, in either file order; a row read only in D-W1 keeps it; and
# an undeclared subdirectory is named, never read.
$waveFixture = Join-Path ([System.IO.Path]::GetTempPath()) ('g2cs-darwin-waves-' + [Guid]::NewGuid().ToString('N'))
try {
    $header = "shard`trow`tRID`tverdicts`tmatched`tdisclosed`tdivergent`tnew`tstatus`tagree"
    [void](New-Item -ItemType Directory -Force -Path (Join-Path $waveFixture 'dw2'), (Join-Path $waveFixture 'reread'), (Join-Path $waveFixture 'stray'))
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'C1-1.tsv'), ($header, "C1-1`tw/late`tosx-arm64`t9`t8`t0`t1`t1`tfailing`tNO", "C1-1`tw/late`tosx-x64`t9`t9`t0`t0`t0`tvalidated`tNO",
        "C1-1`tw/only`tosx-arm64`t5`t5`t0`t0`t0`tvalidated`tyes", "C1-1`tw/only`tosx-x64`t5`t5`t0`t0`t0`tvalidated`tyes") -join "`n")
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'reread/a.tsv'), ($header, "R`tw/late`tosx-arm64`t9`t9`t0`t0`t0`tvalidated`tyes", "R`tw/late`tosx-x64`t9`t9`t0`t0`t0`tvalidated`tyes") -join "`n")
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'dw2/z.tsv'), ($header, "f`tw/late`tosx-arm64`t9`t7`t0`t2`t2`tfailing`tyes", "f`tw/late`tosx-x64`t9`t7`t0`t2`t2`tfailing`tyes") -join "`n")
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'stray/s.tsv'), ($header, "s`tw/stray`tosx-arm64`t1`t1`t0`t0`t0`tvalidated`tyes") -join "`n")
    $waveRead = Read-DarwinEvidence -Directory $waveFixture
    $late = Select-LatestDarwinWave $waveRead.ByRow['w/late']
    Assert-Equal 'darwin waves: a row read in three waves reads as its LATEST declared wave (reread over dw2 over D-W1)' 'reread' $DarwinEvidenceWaves[$late[0].Wave]
    Assert-Equal 'darwin waves: the latest wave is one line per RID, so the earlier waves never trip the duplicate refusal' $null (Get-DarwinSegmentRefusal -Records $late -Segment (& $darwinSeg 9 0))
    Assert-Equal 'darwin waves: a row read only in D-W1 keeps D-W1' $null (Get-DarwinSegmentRefusal -Records (Select-LatestDarwinWave $waveRead.ByRow['w/only']) -Segment (& $darwinSeg 5 0))
    Assert-Equal 'darwin waves: an undeclared subdirectory is named' 'stray' ($waveRead.Undeclared -join ',')
    Assert-Equal 'darwin waves: an undeclared subdirectory is never read' $false $waveRead.ByRow.ContainsKey('w/stray')

    # A re-dispatch within one wave (its stem extends the original's) supersedes it; an unrelated second file does not.
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'reread/r3.tsv'), ($header, "r3`tw/redo`tosx-arm64`t9`t7`t0`t2`t2`tfailing`tNO", "r3`tw/redo`tosx-x64`t9`t7`t0`t2`t2`tfailing`tNO",
        "r3`tw/twice`tosx-arm64`t4`t4`t0`t0`t0`tvalidated`tyes", "r3`tw/twice`tosx-x64`t4`t4`t0`t0`t0`tvalidated`tyes") -join "`n")
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'reread/r3b.tsv'), ($header, "r3b`tw/redo`tosx-arm64`t9`t9`t0`t0`t0`tvalidated`tyes", "r3b`tw/redo`tosx-x64`t9`t9`t0`t0`t0`tvalidated`tyes") -join "`n")
    [System.IO.File]::WriteAllText((Join-Path $waveFixture 'reread/q.tsv'), ($header, "q`tw/twice`tosx-arm64`t4`t4`t0`t0`t0`tvalidated`tyes", "q`tw/twice`tosx-x64`t4`t4`t0`t0`t0`tvalidated`tyes") -join "`n")
    $redoRead = Read-DarwinEvidence -Directory $waveFixture
    Assert-Equal 'darwin waves: a re-dispatch (r3 -> r3b) supersedes its original within the wave' $null (Get-DarwinSegmentRefusal -Records (Select-LatestDarwinWave $redoRead.ByRow['w/redo']) -Segment (& $darwinSeg 9 0))
    Assert-Equal 'darwin waves: two unrelated files reading one row in one wave are still refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records (Select-LatestDarwinWave $redoRead.ByRow['w/twice']) -Segment (& $darwinSeg 4 0)))
}
finally {
    Remove-Item -LiteralPath $waveFixture -Recurse -Force -ErrorAction SilentlyContinue
}

# The evidence directory's contract, against a fixture REPO holding two readings of one row at one pin: the hop's
# (h10-evidence) and a later re-bank's. The declared directory is the one read, so the re-bank's newer reading wins
# when it is declared, and the hop's is read by default. Red at 43d71ecdca, whose path is built at its one use from
# the pin alone: the old reading wins there.
$evidenceFixture = Join-Path ([System.IO.Path]::GetTempPath()) ('g2cs-darwin-evidence-dir-' + [Guid]::NewGuid().ToString('N'))
try {
    $header = "shard`trow`tRID`tverdicts`tmatched`tdisclosed`tdivergent`tnew`tstatus`tagree"
    $oldDir = Join-Path $evidenceFixture 'docs/phase4/h10-evidence/go9.9.9/darwin'
    $newDir = Join-Path $evidenceFixture 'docs/phase4/rebank-9.9.9.2/darwin'
    [void](New-Item -ItemType Directory -Force -Path $oldDir, $newDir)
    [System.IO.File]::WriteAllText((Join-Path $oldDir 'C1-1.tsv'), ($header, "C1-1`tf/pkg`tosx-arm64`t5`t5`t0`t0`t0`tvalidated`tyes", "C1-1`tf/pkg`tosx-x64`t5`t5`t0`t0`t0`tvalidated`tyes") -join "`n")
    [System.IO.File]::WriteAllText((Join-Path $newDir 'C1-1.tsv'), ($header, "C1-1`tf/pkg`tosx-arm64`t6`t6`t0`t0`t0`tvalidated`tyes", "C1-1`tf/pkg`tosx-x64`t6`t6`t0`t0`t0`tvalidated`tyes") -join "`n")
    $declaredNew = Resolve-DarwinEvidenceDirectory -Repo $evidenceFixture -Declared 'docs/phase4/rebank-{pin}.2/darwin' -Pin '9.9.9'
    $fixtureNew = Select-LatestDarwinWave (Read-DarwinEvidence -Directory $declaredNew.Path).ByRow['f/pkg']
    Assert-Equal 'darwin evidence directory: the declared directory is read, so a re-bank''s newer reading banks (6)' $null (Get-DarwinSegmentRefusal -Records $fixtureNew -Segment (& $darwinSeg 6 0))
    Assert-Equal 'darwin evidence directory: with the re-bank declared, the hop''s older reading (5) is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $fixtureNew -Segment (& $darwinSeg 5 0)))
    Assert-Equal 'darwin evidence directory: the declared directory is reported as read' 'docs/phase4/rebank-9.9.9.2/darwin' $declaredNew.Relative
    $declaredHop = Resolve-DarwinEvidenceDirectory -Repo $evidenceFixture -Declared $DarwinEvidenceHopDefault -Pin '9.9.9'
    $fixtureOld = Select-LatestDarwinWave (Read-DarwinEvidence -Directory $declaredHop.Path).ByRow['f/pkg']
    Assert-Equal 'darwin evidence directory: the hop default still reads the hop''s evidence (5)' $null (Get-DarwinSegmentRefusal -Records $fixtureOld -Segment (& $darwinSeg 5 0))
}
finally {
    Remove-Item -LiteralPath $evidenceFixture -Recurse -Force -ErrorAction SilentlyContinue
}

# The agreement ruling's contract: it banks a row whose RIDs both validate with equal counts though agree reads NO,
# and NOTHING else -- not a failing RID, not unequal counts, and not a row without a ruling.
$ruledSplit = @((New-DarwinFixtureRecord 'osx-arm64' 'validated' 'NO' 552 3), (New-DarwinFixtureRecord 'osx-x64' 'validated' 'NO' 552 3))
$ruledFailing = @((New-DarwinFixtureRecord 'osx-arm64' 'validated' 'NO' 552 3), (New-DarwinFixtureRecord 'osx-x64' 'failing' 'NO' 550 3))
Assert-Equal 'darwin agreement ruling: a named row validated on both RIDs with equal counts banks' $null (Get-DarwinSegmentRefusal -Records $ruledSplit -Segment (& $darwinSeg 552 3) -AgreementRuling 'fixture')
Assert-Equal 'darwin agreement ruling: without a ruling the same row does not bank' $true ($null -ne (Get-DarwinSegmentRefusal -Records $ruledSplit -Segment (& $darwinSeg 552 3)))
Assert-Equal 'darwin agreement ruling: a ruling never banks a failing RID' $true ($null -ne (Get-DarwinSegmentRefusal -Records $ruledFailing -Segment (& $darwinSeg 552 3) -AgreementRuling 'fixture'))

# The disclosed-divergent count, not the list (runtime/debug's shape: one host-fatal name in the list, no verdict).
$hostFatalShape = @('osx-arm64', 'osx-x64') | ForEach-Object {
    [PSCustomObject]@{ RID = $_; status = 'validated'; agree = 'yes'; matched = '8'; disclosed = '2'; divergent = '1'; new = '0' }
}
Assert-Equal 'darwin disclosed: a host-fatal name in the list does not count -- the row banks at its divergent 8 + 1' $null (Get-DarwinSegmentRefusal -Records $hostFatalShape -Segment (& $darwinSeg 8 1))
Assert-Equal 'darwin disclosed: the list length (8 + 2) is refused' $true ($null -ne (Get-DarwinSegmentRefusal -Records $hostFatalShape -Segment (& $darwinSeg 8 2)))

$darwinEvidenceAt = Resolve-DarwinEvidenceDirectory -Repo $repo -Declared $DarwinEvidenceDirectory -Pin $goPin
$darwinEvidenceDir = $darwinEvidenceAt.Path
if ((-not (Test-Path -LiteralPath $darwinEvidenceDir)) -and ($DarwinEvidenceDirectory -cne $DarwinEvidenceHopDefault)) {
    Assert-Equal "darwin segment age: the declared evidence directory $($darwinEvidenceAt.Relative) (`$DarwinEvidenceDirectory) does not exist" $true $false
}
$darwinRowsGated = 0
$darwinRowsUnread = 0
$darwinRefused = 0
$darwinSuperseded = 0
$darwinRuledBanked = 0
$darwinTableOverlap = (Get-DarwinTableOverlap $DarwinAgreementRulings $DarwinRuledCounts) -join ', '
Assert-Equal "darwin ruled count: no row sits in both `$DarwinAgreementRulings and `$DarwinRuledCounts (found: $darwinTableOverlap)" '' $darwinTableOverlap
# Every ruled count must parse: an entry that does not rules nothing, and would sit in the table looking like a ruling.
foreach ($ruledRow in $DarwinRuledCounts.Keys) {
    Assert-Equal "darwin ruled count: $ruledRow's entry reads '<matched>/<disclosed-divergent> -- <citations>'" $true ($DarwinRuledCounts[$ruledRow] -cmatch '^\d+/\d+ -- \S')
}
if (Test-Path -LiteralPath $darwinEvidenceDir) {
    $darwinRead = Read-DarwinEvidence -Directory $darwinEvidenceDir
    foreach ($stray in $darwinRead.Undeclared) {
        Assert-Equal "darwin segment age: evidence subdirectory '$stray' is not a declared wave (`$DarwinEvidenceWaves: declare it in its order, or move it)" $true $false
    }
    $darwinEvidence = $darwinRead.ByRow
    foreach ($row in $rows) {
        if (-not $darwinEvidence.ContainsKey($row.Package)) { $darwinRowsUnread++; continue }
        $darwinRowsGated++
        $segment = if ($row.OS.ContainsKey('darwin')) { $row.OS['darwin'] } else { $null }
        # The darwin ceiling, by the ceiling arm's own function: 0 with no manifest. An unreadable manifest gives $null,
        # which exempts nothing; the ceiling arm already names it.
        $rowManifest = Join-Path (Join-Path $PSScriptRoot 'core') ($row.Package + '/go2cs_test_disclosures.json')
        $darwinCeiling = 0
        if (Test-Path -LiteralPath $rowManifest) {
            try { $darwinCeiling = (Get-DisclosureCeiling -Path $rowManifest -Platform 'darwin').Ceiling } catch { $darwinCeiling = $null }
        }
        $superseded = New-Object System.Collections.Generic.List[string]
        $refusal = Get-DarwinSegmentRefusal -Records (Select-LatestDarwinWave $darwinEvidence[$row.Package]) -Segment $segment `
            -AgreementRuling $(if ($DarwinAgreementRulings.ContainsKey($row.Package)) { $DarwinAgreementRulings[$row.Package] } else { '' }) `
            -Ceiling $darwinCeiling -Superseded $superseded `
            -RuledCount $(if ($DarwinRuledCounts.ContainsKey($row.Package)) { $DarwinRuledCounts[$row.Package] } else { '' })
        if ($null -ne $refusal) {
            $darwinRefused++
            Assert-Equal "darwin segment age: $($row.Package): $refusal (evidence $($darwinEvidenceAt.Relative))" $true $false
        } elseif ($DarwinRuledCounts.ContainsKey($row.Package) -and ($null -ne $segment) -and
                  (@(Select-LatestDarwinWave $darwinEvidence[$row.Package] | Where-Object { $_.status -ceq 'COUNT' }).Count -eq 2)) {
            $darwinRuledBanked++
        }
        foreach ($reading in $superseded) {
            $darwinSuperseded++
            Write-Host ("darwin segment age (info): $($row.Package): superseded -- the evidence banked it at $reading, but its manifest at this tree can account for fewer, so it owes no segment until the re-pass re-reads it (evidence $($darwinEvidenceAt.Relative))") -ForegroundColor Yellow
        }
    }
    Assert-Equal 'darwin segment age: the evidence named at least one roster row (a zero means the rows were never matched)' $true ($darwinRowsGated -gt 0)
}

# Printed UNCONDITIONALLY: a gate whose reach is never shown cannot be told apart from one that reached nothing.
Write-Host ('darwin segments against {0} (pin go{1}): {2} rows read at the pin, {3} not yet read (not gated), {4} refused, {6} superseded (manifest ceiling below the reading; the re-pass owes them), {7} of {8} ruled count(s) banked{5}' -f $darwinEvidenceAt.Relative, $goPin, $darwinRowsGated, $darwinRowsUnread, $darwinRefused, $(if (Test-Path -LiteralPath $darwinEvidenceDir) { '' } else { ' -- no darwin evidence there yet, so nothing is gated' }), $darwinSuperseded, $darwinRuledBanked, $DarwinRuledCounts.Count) -ForegroundColor Cyan

# ---- 2i. a linux segment names both RIDs, DERIVED from the two-RID evidence (S7-a; COORD 2026-11-10/11) ----------
# DATA-la64-s7-bank-plan.md 2.4: the bank reads every linux row on linux-x64 AND linux-arm64, and each row's segment is
# derived from its two evidence lines, never typed: EQUAL (both RIDs written out), ARCH-STRICT, ARCH-COUNT, or the
# COMBINED form (verdicts and disclosed-divergent both differ, both deltas named), else (linux-x64; linux-arm64:
# pending). annotate_linux.py --rids applies the same rules.
# The names one evidence column lists: ';'-separated, '-' or empty for none. $null when the line has no such column.
function Get-EvidenceNames {
    param($Record, [string] $Column)

    if (-not $Record.PSObject.Properties[$Column]) { return $null }
    return @(([string]$Record.$Column).Split(';') | ForEach-Object { $_.Trim() } | Where-Object { $_ -and ($_ -cne '-') })
}

# COMBINED (COORD 2026-11-10, G's Q1 RULED; DATA-la64-s7-bank-plan.md 4.3 P4, runtime). Two RIDs whose verdict counts
# AND disclosed-divergent counts both differ: a test that exists on one architecture only, and a disclosure that applies
# on one only. Neither arch-strict (equal verdicts) nor arch-count (equal disclosed share) covers it. The shape: both
# lines validated, COUNT or DISC, `new` 0 on both, UNEQUAL verdicts, UNEQUAL disclosed-divergent, and matched +
# divergent = verdicts on each. It banks the LONGER RID, each RID with its own disclosed share, "17 + 3 (linux-x64;
# linux-arm64: 15 + 2)", and ONLY when both deltas are named in full:
#   - the verdict delta: the shorter RID's `absent` names exactly (longer - shorter) distinct verdicts, the longer none
#     (arch-count's rule);
#   - the disclosed delta: each RID's `divergent_names` names exactly its divergent - new distinct verdicts, so the two
#     lists, compared, name every disclosure that applies on one RID only; and no verdict the shorter RID lacks is also
#     one it discloses.
# A shape that names less returns a Refusal, reported by name: the row stays pending and nothing is edited to pass it.
# annotate_linux.py's arch_combined is this function, rule for rule.
function Get-ArchCombinedReading {
    param($A, $X)

    $int = { param($record, $name) $v = 0; if ($record.PSObject.Properties[$name] -and [int]::TryParse([string]$record.$name, [ref]$v)) { $v } else { $null } }
    $statuses = @('validated', 'COUNT', 'DISC')
    if (($statuses -cnotcontains $A.status) -or ($statuses -cnotcontains $X.status)) { return $null }
    $va = & $int $A 'verdicts'; $vx = & $int $X 'verdicts'
    $ma = & $int $A 'matched'; $mx = & $int $X 'matched'
    $ga = & $int $A 'divergent'; $gx = & $int $X 'divergent'
    $na = & $int $A 'new'; $nx = & $int $X 'new'
    if (@($va, $vx, $ma, $mx, $ga, $gx, $na, $nx) -contains $null) { return $null }
    if (($na -ne 0) -or ($nx -ne 0) -or ($va -eq $vx) -or ($ga -eq $gx) -or (($ma + $ga) -ne $va) -or (($mx + $gx) -ne $vx)) { return $null }

    $long, $short = if ($va -gt $vx) { $A, $X } else { $X, $A }
    $lv = & $int $long 'verdicts'; $sv = & $int $short 'verdicts'
    $lm = & $int $long 'matched'; $sm = & $int $short 'matched'
    $lg = & $int $long 'divergent'; $sg = & $int $short 'divergent'
    $text = "$lm" + $(if ($lg -ne 0) { " + $lg" } else { '' }) + " ($($long.RID); $($short.RID): $sm" + $(if ($sg -ne 0) { " + $sg" } else { '' }) + ')'
    $counts = "$($long.RID) $lv verdicts + $lg disclosed, $($short.RID) $sv + $sg"

    # Column PRESENCE is read from the line, never from Get-EvidenceNames' value: PowerShell unrolls the empty list a
    # '-' cell gives into $null at the caller, which is how a RID disclosing nothing once read as "no such column"
    # (G's second read of S7-a, 2026-11-11).
    $shortAbsent = @(Get-EvidenceNames $short 'absent')
    $longAbsent = @(Get-EvidenceNames $long 'absent')
    $gap = $lv - $sv
    $distinct = @($shortAbsent | Sort-Object -Unique -CaseSensitive).Count
    $refusal = $null
    if (-not $short.PSObject.Properties['absent']) {
        $refusal = "its verdicts and disclosed-divergent both differ by RID ($counts), but the evidence for $($short.RID), the shorter RID, has no absent column, so its $gap missing verdict(s) are not named"
    } elseif ($longAbsent.Count -ne 0) {
        $refusal = "its verdicts and disclosed-divergent both differ by RID ($counts), but the evidence names absent verdicts on $($long.RID), the LONGER RID"
    } elseif (($distinct -ne $gap) -or ($shortAbsent.Count -ne $gap)) {
        $refusal = "its verdicts and disclosed-divergent both differ by RID ($counts), but the evidence names $distinct of the $gap missing verdict(s) on $($short.RID) (column ``absent``) -- a combined reading banks only with every missing verdict named once"
    } else {
        foreach ($side in @($short, $long)) {
            $names = @(Get-EvidenceNames $side 'divergent_names')
            $want = (& $int $side 'divergent') - (& $int $side 'new')
            if (-not $side.PSObject.Properties['divergent_names']) {
                $refusal = "its verdicts and disclosed-divergent both differ by RID ($counts), but the evidence names no disclosed-divergent verdicts on $($side.RID) (column ``divergent_names``) -- a combined reading banks only with both RIDs' disclosed verdicts named in full"
                break
            }
            $named = @($names | Sort-Object -Unique -CaseSensitive).Count
            if (($named -ne $want) -or (@($names).Count -ne $want)) {
                $refusal = "its verdicts and disclosed-divergent both differ by RID ($counts), but the evidence names $named of the $want disclosed-divergent verdict(s) on $($side.RID) (column ``divergent_names``) -- a combined reading banks only with each disclosed verdict named once"
                break
            }
        }
        if ($null -eq $refusal) {
            $both = @(@(Get-EvidenceNames $short 'divergent_names') | Where-Object { $shortAbsent -ccontains $_ })
            if ($both.Count -ne 0) {
                $refusal = "its verdicts and disclosed-divergent both differ by RID ($counts), but the evidence names $($both -join ', ') as both absent and disclosed on $($short.RID)"
            }
        }
    }
    return [PSCustomObject]@{ Text = $text; Disclosed = $lg; Refusal = $refusal }
}

# ARCH-NAMES (COORD R1, 2026-11-12, on wave 1's runtime row: DATA-la64-s7-bank-plan.md section 12). Each RID reports
# names the other does not: runtime's TestVDSOHash subtests are named for the arch's vDSO symbols (__vdso_* on x64,
# __kernel_* on arm64), beside the x64-only TestHasAVX and asm tests. Combined and arch-count need the LONGER RID to name
# no absent verdict, so neither fits. R1 admits the difference when every name on one leg only is a name GO reports on
# that leg only, and C# equals Go there; each RID then banks against Go on its own leg. The shape: both lines validated,
# COUNT or DISC, `new` 0 on both, matched + divergent = verdicts on each, BOTH RIDs naming absent verdicts, and:
#   - same_names yes on both lines (the collector's column: this leg's Go and C# report the same names), so every
#     one-leg name is Go's own and none is C#'s alone (evidence without the column is not this form's: combined or
#     arch-count refuses it, as before R1);
#   - each RID's `absent` names its missing verdicts once, and the two lists account for the verdict counts exactly;
#   - each RID's `divergent_names` names its divergent - new verdicts once, and none of them is one it lacks.
# The segment keeps the roster's order, linux-x64 first: "11094 + 67 (linux-x64; linux-arm64: 11093 + 64)". A shape that
# names less returns a Refusal. annotate_linux.py's arch_names is this function, rule for rule.
function Get-ArchNamesReading {
    param($A, $X)

    $int = { param($record, $name) $v = 0; if ($record.PSObject.Properties[$name] -and [int]::TryParse([string]$record.$name, [ref]$v)) { $v } else { $null } }
    $statuses = @('validated', 'COUNT', 'DISC')
    if (($statuses -cnotcontains $A.status) -or ($statuses -cnotcontains $X.status)) { return $null }
    $va = & $int $A 'verdicts'; $vx = & $int $X 'verdicts'
    $ma = & $int $A 'matched'; $mx = & $int $X 'matched'
    $ga = & $int $A 'divergent'; $gx = & $int $X 'divergent'
    $na = & $int $A 'new'; $nx = & $int $X 'new'
    if (@($va, $vx, $ma, $mx, $ga, $gx, $na, $nx) -contains $null) { return $null }
    if (($na -ne 0) -or ($nx -ne 0) -or (($ma + $ga) -ne $va) -or (($mx + $gx) -ne $vx)) { return $null }
    $aAbsent = @(Get-EvidenceNames $A 'absent'); $xAbsent = @(Get-EvidenceNames $X 'absent')
    if (($aAbsent.Count -eq 0) -or ($xAbsent.Count -eq 0)) { return $null }
    # Evidence without the same_names column predates R1 and cannot show a one-leg name is Go's: the form does not apply,
    # and combined or arch-count refuses the shape as before.
    if (-not $A.PSObject.Properties['same_names'] -or -not $X.PSObject.Properties['same_names']) { return $null }

    $x64, $arm = if ($X.RID -ceq 'linux-x64') { $X, $A } else { $A, $X }
    $text = "$(& $int $x64 'matched')" + $(if ((& $int $x64 'divergent') -ne 0) { " + $(& $int $x64 'divergent')" } else { '' }) +
        " ($($x64.RID); $($arm.RID): $(& $int $arm 'matched')" + $(if ((& $int $arm 'divergent') -ne 0) { " + $(& $int $arm 'divergent')" } else { '' }) + ')'
    $counts = "$($X.RID) $vx verdicts + $gx disclosed, $($A.RID) $va + $ga"
    $head = "each RID names verdicts the other lacks ($counts), but"
    $refusal = $null
    foreach ($side in @($A, $X)) {
        if ("$($side.same_names)" -cne 'yes') { $refusal = "$head on $($side.RID) Go and C# do not report the same verdict names (same_names $($side.same_names)), so a one-leg name may be C#'s alone (R1 covers Go's own names only)"; break }
    }
    if ($null -eq $refusal) {
        foreach ($list in @(@($A, $aAbsent), @($X, $xAbsent))) {
            if (@($list[1] | Sort-Object -Unique -CaseSensitive).Count -ne $list[1].Count) { $refusal = "$head the evidence names an absent verdict twice on $($list[0].RID)"; break }
        }
    }
    if (($null -eq $refusal) -and (($va - $vx) -ne ($xAbsent.Count - $aAbsent.Count))) {
        $refusal = "$head the absent lists ($($A.RID) $($aAbsent.Count), $($X.RID) $($xAbsent.Count)) do not account for the verdict counts"
    }
    if ($null -eq $refusal) {
        foreach ($side in @($A, $X)) {
            if (-not $side.PSObject.Properties['divergent_names']) { $refusal = "$head the evidence names no disclosed-divergent verdicts on $($side.RID) (column ``divergent_names``)"; break }
            $named = @(Get-EvidenceNames $side 'divergent_names')
            $want = (& $int $side 'divergent') - (& $int $side 'new')
            if ((@($named | Sort-Object -Unique -CaseSensitive).Count -ne $want) -or ($named.Count -ne $want)) {
                $refusal = "$head the evidence names $(@($named | Sort-Object -Unique -CaseSensitive).Count) of the $want disclosed-divergent verdict(s) on $($side.RID) (column ``divergent_names``)"; break
            }
            $own = if ($side -eq $A) { $aAbsent } else { $xAbsent }
            $both = @($named | Where-Object { $own -ccontains $_ })
            if ($both.Count -ne 0) { $refusal = "$head the evidence names $($both -join ', ') as both absent and disclosed on $($side.RID)"; break }
        }
    }
    return [PSCustomObject]@{ Text = $text; Refusal = $refusal }
}

# HOST-EQUAL (COORD R3, 2026-11-12, on wave 1's syscall row). The same dispatch's linux-x64 line is a host difference
# (not the roster's reading), but the two legs read alike on that host: the same status, agree yes, `new` 0, the same
# verdicts, matched and disclosed-divergent, and the same disclosed names. linux-arm64 then banks at its OWN reading, and
# the roster's linux-x64 reading is kept, never re-banked from the hosted line: "42 + 17 (linux-x64; linux-arm64: 50 + 9)".
# KEYED (COORD F2, 2026-11-12, on P5's review): only a row with a $LinuxRidHostEqual entry ('<class> -- <citations>')
# takes the form, so a row whose hosted legs merely happen to agree stays a host difference until COORD rules on it.
# $null when the row has no entry or the pair is not that shape (the row stays a host difference); a refusal when the
# entry is malformed.
function Get-LinuxHostEqualReading {
    param($X, $A, $Roster, [string] $Ruling)

    if (-not $Ruling) { return $null }
    if ($Ruling -cnotmatch '^\S+ -- \S') { return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = "its `$LinuxRidHostEqual entry does not read '<class> -- <citations>'" } }
    $statuses = @('validated', 'COUNT', 'DISC')
    if (($statuses -cnotcontains $X.status) -or ($X.status -cne $A.status)) { return $null }
    if (("$($X.new)" -cne '0') -or ("$($A.new)" -cne '0') -or ($X.agree -cne 'yes') -or ($A.agree -cne 'yes')) { return $null }
    if (("$($X.verdicts)" -cne "$($A.verdicts)") -or ([int]$X.matched -ne [int]$A.matched) -or (([int]$X.matched + [int]$X.divergent) -ne [int]$X.verdicts)) { return $null }
    $xd = Get-DarwinDisclosedDivergent $X; $ad = Get-DarwinDisclosedDivergent $A
    if ($xd -ne $ad) { return $null }
    if (-not $X.PSObject.Properties['divergent_names'] -or -not $A.PSObject.Properties['divergent_names']) { return $null }
    $xn = @(Get-EvidenceNames $X 'divergent_names'); $an = @(Get-EvidenceNames $A 'divergent_names')
    if (($xn.Count -ne $xd) -or ($an.Count -ne $ad)) { return $null }
    if ((@($xn | Sort-Object -Unique -CaseSensitive) -join ';') -cne (@($an | Sort-Object -Unique -CaseSensitive) -join ';')) { return $null }
    $fmt = { param($m, $d) "$m" + $(if ($d -ne 0) { " + $d" } else { '' }) }
    return [PSCustomObject]@{ Form = 'host-equal'; Text = "$(& $fmt $Roster.Expected $Roster.Disclosed) (linux-x64; linux-arm64: $(& $fmt $A.matched $ad))"; Reason = $null }
}

# RULED ARCH-COUNT (COORD R2, 2026-11-12, on wave 1's internal/runtime/gc/scan row). A row whose hosted linux-x64 line
# is a host difference, but whose linux-arm64 reading is the roster's linux-x64 reading less a RULED list of verdicts
# (the $LinuxRidRuledArchCount entry: '<names, ;-separated> -- <citations>'): linux-arm64 validated or COUNT, `new` 0,
# matched + the ruled count = the roster's matched, the same disclosed share, and every ruled name absent on linux-arm64,
# and (COORD F1, 2026-11-12, on P5's review) every absent name a ruled name or a subtest of one ('<ruled>/...').
# $null when the row has no entry or its linux-arm64 line is not that shape; a refusal when the entry is malformed or the
# line does not name what the entry rules.
function Get-LinuxRuledArchCountReading {
    param($A, $Roster, [string] $Ruling)

    if (-not $Ruling) { return $null }
    $ruled = [regex]::Match($Ruling, '^(\S+) -- \S')
    if (-not $ruled.Success) { return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = "its `$LinuxRidRuledArchCount entry does not read '<names> -- <citations>'" } }
    $names = @($ruled.Groups[1].Value.Split(';') | Where-Object { $_ })
    if (@($names | Sort-Object -Unique -CaseSensitive).Count -ne $names.Count) { return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = 'its $LinuxRidRuledArchCount entry names a verdict twice' } }
    if ((@('validated', 'COUNT') -cnotcontains $A.status) -or ("$($A.new)" -cne '0') -or (([int]$A.matched + [int]$A.divergent) -ne [int]$A.verdicts)) { return $null }
    $ad = Get-DarwinDisclosedDivergent $A
    $absent = @(Get-EvidenceNames $A 'absent')
    $unnamed = @($names | Where-Object { $absent -cnotcontains $_ })
    $stray = [System.Collections.Generic.List[string]]::new()
    foreach ($n in $absent) {
        $ruledOrSub = $false
        foreach ($r in $names) { if (($n -ceq $r) -or $n.StartsWith("$r/", [StringComparison]::Ordinal)) { $ruledOrSub = $true; break } }
        if (-not $ruledOrSub) { $stray.Add($n) }
    }
    $fmt = { param($m, $d) "$m" + $(if ($d -ne 0) { " + $d" } else { '' }) }
    if ((([int]$A.matched + $names.Count) -ne $Roster.Expected) -or ($ad -ne $Roster.Disclosed) -or ($unnamed.Count -ne 0) -or ($stray.Count -ne 0)) {
        return [PSCustomObject]@{ Form = 'refused'; Text = $null
            Reason = "its linux-arm64 line ($($A.status) $(& $fmt $A.matched $ad)) is not the roster's linux-x64 reading ($(& $fmt $Roster.Expected $Roster.Disclosed)) less the $($names.Count) ruled verdict(s)" +
                $(if ($unnamed.Count) { ", and it does not name $($unnamed -join ', ') absent" } else { '' }) +
                $(if ($stray.Count) { ", and it names $(@($stray | Select-Object -First 5) -join ', ')$(if ($stray.Count -gt 5) { " ($($stray.Count) in all)" }) absent, neither a ruled verdict nor a subtest of one" } else { '' }) }
    }
    return [PSCustomObject]@{ Form = 'ruled-arch-count'; Text = "$(& $fmt $Roster.Expected $Roster.Disclosed) (linux-x64; linux-arm64: $(& $fmt $A.matched $ad))"; Reason = $null }
}

# One row's two-RID linux reading: Form equal / arch-strict / arch-names / arch-count / combined / host-equal /
# ruled-arch-count (Text is the derived segment), pending (no form fits) or host-difference (Reason says why), or refused
# (Reason: a guard's Refusal, or malformed evidence). $Segment is the row's roster linux segment, which supplies the
# linux-x64 reading of record; $RuledArchCount is the row's $LinuxRidRuledArchCount entry, or empty; $HostEqual is the
# row's $LinuxRidHostEqual entry, or empty.
function Get-LinuxPairReading {
    param($Records, $Segment, [string] $RuledArchCount = '', [string] $HostEqual = '')

    $x64 = @($Records | Where-Object { $_.RID -ceq 'linux-x64' })
    $arm = @($Records | Where-Object { $_.RID -ceq 'linux-arm64' })
    if (($x64.Count -ne 1) -or ($arm.Count -ne 1)) {
        return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = "the linux evidence holds $($x64.Count) linux-x64 and $($arm.Count) linux-arm64 line(s) for it, not one of each" }
    }
    $x = $x64[0]; $a = $arm[0]
    # Every count cell the forms read must be a number: a malformed line is refused by name, never a crash.
    foreach ($line in @($x, $a)) {
        foreach ($column in @('verdicts', 'matched', 'divergent', 'new')) {
            $cell = if ($line.PSObject.Properties[$column]) { [string]$line.$column } else { $null }
            if ($cell -notmatch '^\d+$') {
                return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = "the linux evidence's $($line.RID) line has $column '$cell', not a number" }
            }
        }
    }
    $roster = if (($null -ne $Segment) -and $Segment.Applicable) { Get-LinuxX64Reading $Segment } else { $null }
    if ($null -eq $roster) {
        return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = 'the linux evidence names it, but it carries no numeric linux: segment with a linux-x64 reading' }
    }
    $fmt = { param($m, $d) "$m" + $(if ($d -ne 0) { " + $d" } else { '' }) }
    $xd = Get-DarwinDisclosedDivergent $x; $ad = Get-DarwinDisclosedDivergent $a
    # THE HOST DIFFERENCE (COORD 2026-11-10: differing x64 readings are recorded, not written). The pair is read in one
    # dispatch on hosted runners; where its linux-x64 line is not the roster's linux-x64 reading, the comparison is
    # against a different host, so nothing is derived and linux-arm64 stays pending.
    if (($x.status -cne 'validated') -or ("$($x.new)" -cne '0') -or ([int]$x.matched -ne $roster.Expected) -or ($xd -ne $roster.Disclosed)) {
        # Two ruled exceptions (COORD R2 and R3, 2026-11-12) bank linux-arm64 beside a host difference; the roster's
        # linux-x64 reading is kept either way.
        # (Not $hostEqual: PowerShell names are case-blind, and that is the [string] parameter $HostEqual.)
        $hostEqualReading = Get-LinuxHostEqualReading $x $a $roster $HostEqual
        if ($null -ne $hostEqualReading) { return $hostEqualReading }
        $ruledCount = Get-LinuxRuledArchCountReading $a $roster $RuledArchCount
        if ($null -ne $ruledCount) { return $ruledCount }
        return [PSCustomObject]@{ Form = 'host-difference'; Text = $null
            Reason = "the same dispatch's linux-x64 line ($($x.status) $(& $fmt $x.matched $xd), new $($x.new)) is not the roster's linux-x64 reading ($(& $fmt $roster.Expected $roster.Disclosed)): a host difference, recorded and not written, so linux-arm64 stays pending" }
    }
    if (($x.status -ceq 'validated') -and ($a.status -ceq 'validated') -and ($x.agree -ceq 'yes') -and ($a.agree -ceq 'yes') -and ("$($a.new)" -ceq '0') -and
        ("$($x.verdicts)" -ceq "$($a.verdicts)") -and ([int]$x.matched -eq [int]$a.matched) -and ($xd -eq $ad)) {
        $one = & $fmt $x.matched $xd
        return [PSCustomObject]@{ Form = 'equal'; Text = "$one (linux-x64; linux-arm64: $one)"; Reason = $null }
    }
    $strict = Get-DarwinArchStrictReading $x $a
    if ($null -ne $strict) { return [PSCustomObject]@{ Form = 'arch-strict'; Text = $strict.Text; Reason = $null } }
    foreach ($form in @(@('arch-names', (Get-ArchNamesReading $a $x)), @('arch-count', (Get-ArchCountReading $x $a)), @('combined', (Get-ArchCombinedReading $x $a)))) {
        if ($null -eq $form[1]) { continue }
        if ($form[1].Refusal) { return [PSCustomObject]@{ Form = 'refused'; Text = $null; Reason = $form[1].Refusal } }
        return [PSCustomObject]@{ Form = $form[0]; Text = $form[1].Text; Reason = $null }
    }
    return [PSCustomObject]@{ Form = 'pending'; Text = $null
        Reason = "no bank form fits (linux-x64 $($x.status) $($x.verdicts) verdicts $(& $fmt $x.matched $xd); linux-arm64 $($a.status) $($a.verdicts) verdicts $(& $fmt $a.matched $ad), new $($a.new), agree $($x.agree)/$($a.agree))" }
}

# The guard's verdict on one row the linux evidence names: $null, or why its segment is not the evidence's.
# -Ledgered: the row has a line in the UNMEASURED ledger, which accepts a guard's Refusal on a row that stays pending.
function Get-LinuxSegmentRefusal {
    param($Records, $Segment, [switch] $Ledgered, [string] $RuledArchCount = '', [string] $HostEqual = '')

    $reading = Get-LinuxPairReading -Records $Records -Segment $Segment -RuledArchCount $RuledArchCount -HostEqual $HostEqual
    $other = if (($null -ne $Segment) -and $Segment.PSObject.Properties['Other']) { $Segment.Other } else { $null }
    $pending = ($null -ne $other) -and $other.Pending
    if ($reading.Form -ceq 'refused') {
        if ($pending -and $Ledgered) { return $null }
        return $reading.Reason + $(if ($pending) { ' -- it stays pending, and needs a line in the UNMEASURED ledger naming why' } else { '' })
    }
    $have = Format-DarwinSegment $Segment
    if ($null -eq $reading.Text) {
        if ($pending) { return $null }
        return "it does not bank on both RIDs ($($reading.Reason)), but carries linux: $have -- it stays (linux-x64; linux-arm64: pending)"
    }
    if ($have -cne $reading.Text) { return "its linux: $have is not the two-RID reading, linux: $($reading.Text) ($($reading.Form))" }
    return $null
}

# A row no declared linux evidence names: a linux-arm64 READING there cannot have been derived. A pending note, and a
# bare segment (the format rule's, piece 6), are not this check's.
function Get-LinuxUnreadRefusal {
    param($Segment)

    if (($null -eq $Segment) -or -not $Segment.PSObject.Properties['Other'] -or ($null -eq $Segment.Other) -or $Segment.Other.Pending) { return $null }
    if (@($Segment.Rid, $Segment.Other.Rid) -cnotcontains 'linux-arm64') { return $null }
    return "it carries linux: $(Format-DarwinSegment $Segment), a linux-arm64 reading, but no declared linux evidence names it, so the reading was not derived"
}

# The two-RID linux segment's contract, against fixtures. Evidence lines carry the mac form's columns (verdicts, matched,
# divergent, new, status, agree, absent) plus divergent_names (S7-a Q2: the disclosed-divergent verdict names, ';'-
# separated, '-' for none). Each fixture's roster linux-x64 reading is the same dispatch's linux-x64 line unless the
# case is a host difference.
function New-LinuxPairRecord([string] $rid, [string] $status, [int] $verdicts, [int] $matched, [int] $divergent, [int] $new = 0, [string] $agree = 'no', $absent = '-', $names = $null) {
    $record = [PSCustomObject]@{ RID = $rid; status = $status; agree = $agree; verdicts = "$verdicts"; matched = "$matched"; disclosed = "$divergent"; divergent = "$divergent"; new = "$new" }
    if ($null -ne $absent) { $record | Add-Member -NotePropertyName absent -NotePropertyValue $absent }
    if ($null -ne $names) { $record | Add-Member -NotePropertyName divergent_names -NotePropertyValue $names }
    return $record
}
$linSeg = { param($n, $d, $rid, $orid, $on, $od)
    [PSCustomObject]@{ Applicable = $true; Expected = $n; Disclosed = $d; Rid = $rid
        Other = $(if ($orid) { [PSCustomObject]@{ Rid = $orid; Expected = $on; Disclosed = $od; Pending = $false } } else { $null }) } }
$linPendingSeg = { param($n, $d)
    [PSCustomObject]@{ Applicable = $true; Expected = $n; Disclosed = $d; Rid = 'linux-x64'
        Other = [PSCustomObject]@{ Rid = 'linux-arm64'; Expected = $null; Disclosed = $null; Pending = $true } } }

# EQUAL: both RIDs validated and agreeing, the same counts. The segment writes both RIDs out, because once the bank is
# open a bare segment is refused.
$linEqual = @((New-LinuxPairRecord 'linux-x64' 'validated' 3842 3840 2 0 'yes' '-' 'a;b'), (New-LinuxPairRecord 'linux-arm64' 'validated' 3842 3840 2 0 'yes' '-' 'a;b'))
$r = Get-LinuxPairReading -Records $linEqual -Segment (& $linPendingSeg 3840 2)
Assert-Equal 'linux pair: equal readings write both RIDs out' 'equal/3840 + 2 (linux-x64; linux-arm64: 3840 + 2)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the equal segment banks (not refused)' $null (Get-LinuxSegmentRefusal -Records $linEqual -Segment (& $linSeg 3840 2 'linux-x64' 'linux-arm64' 3840 2))
Assert-Equal 'linux pair: banked on both RIDs but still pending is refused' $true ((Get-LinuxSegmentRefusal -Records $linEqual -Segment (& $linPendingSeg 3840 2)) -match [regex]::Escape('linux: 3840 + 2 (linux-x64; linux-arm64: 3840 + 2)'))
Assert-Equal 'linux pair: banked on both RIDs with a BARE segment is refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linEqual -Segment (& $linSeg 3840 2 $null $null 0 0)))
Assert-Equal 'linux pair: a hand-set note the evidence does not produce is refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linEqual -Segment (& $linSeg 3840 2 'linux-x64' 'linux-arm64' 3839 3)))
Assert-Equal 'linux pair: equal counts that DISAGREE (agree no) do not bank equal' $true ((Get-LinuxPairReading -Records @((New-LinuxPairRecord 'linux-x64' 'validated' 3842 3840 2), (New-LinuxPairRecord 'linux-arm64' 'validated' 3842 3840 2)) -Segment (& $linPendingSeg 3840 2)).Form -cne 'equal')
$r = Get-LinuxPairReading -Records @((New-LinuxPairRecord 'linux-x64' 'validated' 16 16 0 0 'yes'), (New-LinuxPairRecord 'linux-arm64' 'validated' 16 16 0 0 'yes')) -Segment (& $linPendingSeg 16 0)
Assert-Equal 'linux pair: an equal reading with nothing disclosed' '16 (linux-x64; linux-arm64: 16)' $r.Text

# ARCH-STRICT (Get-DarwinArchStrictReading, RID-generic): equal verdicts, the difference wholly disclosed on one RID.
$linStrict = @((New-LinuxPairRecord 'linux-x64' 'validated' 11 11 0), (New-LinuxPairRecord 'linux-arm64' 'DISC' 11 8 3))
$r = Get-LinuxPairReading -Records $linStrict -Segment (& $linPendingSeg 11 0)
Assert-Equal 'linux pair: arch-strict headlines the RID carrying the disclosures' 'arch-strict/8 + 3 (linux-arm64; linux-x64: 11)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the arch-strict segment banks' $null (Get-LinuxSegmentRefusal -Records $linStrict -Segment (& $linSeg 8 3 'linux-arm64' 'linux-x64' 11 0))

# ARCH-COUNT (C1's Get-ArchCountReading): unequal verdicts, equal disclosed share, every missing verdict named.
$linCount = @((New-LinuxPairRecord 'linux-x64' 'validated' 9 9 0 0 'no' '-'), (New-LinuxPairRecord 'linux-arm64' 'validated' 2 2 0 0 'no' 'a;b;c;d;e;f;g'))
$r = Get-LinuxPairReading -Records $linCount -Segment (& $linPendingSeg 9 0)
Assert-Equal 'linux pair: arch-count headlines the longer RID' 'arch-count/9 (linux-x64; linux-arm64: 2)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the arch-count segment banks' $null (Get-LinuxSegmentRefusal -Records $linCount -Segment (& $linSeg 9 0 'linux-x64' 'linux-arm64' 2 0))
$linCountShort = @((New-LinuxPairRecord 'linux-x64' 'validated' 9 9 0 0 'no' '-'), (New-LinuxPairRecord 'linux-arm64' 'validated' 2 2 0 0 'no' 'a;b'))
$r = Get-LinuxPairReading -Records $linCountShort -Segment (& $linPendingSeg 9 0)
Assert-Equal 'linux pair: an arch-count shape naming 2 of the 7 missing verdicts is refused by name' $true (($r.Form -ceq 'refused') -and ($r.Reason -match 'names 2 of the 7'))
Assert-Equal 'linux pair: that refusal is reported while the row is pending' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linCountShort -Segment (& $linPendingSeg 9 0)))

# COMBINED (COORD 2026-11-10, G's Q1 for runtime): verdicts AND disclosed-divergent both differ. new 0 on both, matched +
# divergent = verdicts on each, the shorter RID names exactly the missing verdicts and the longer none, and each RID
# names its disclosed-divergent verdicts in full, so both deltas are named. The longer RID headlines.
$linCombined = @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))
$r = Get-ArchCombinedReading $linCombined[0] $linCombined[1]
Assert-Equal 'combined: the reading headlines the longer RID, each RID with its own disclosed share' '17 + 3 (linux-x64; linux-arm64: 15 + 2)' "$($r.Text)"
Assert-Equal 'combined: no refusal when both deltas are named in full' $null "$($r.Refusal)".Trim()
Assert-Equal 'combined: the order of the two lines does not matter' '17 + 3 (linux-x64; linux-arm64: 15 + 2)' "$((Get-ArchCombinedReading $linCombined[1] $linCombined[0]).Text)"
$r = Get-LinuxPairReading -Records $linCombined -Segment (& $linPendingSeg 17 3)
Assert-Equal 'linux pair: the combined form is the fourth form' 'combined/17 + 3 (linux-x64; linux-arm64: 15 + 2)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the combined segment banks' $null (Get-LinuxSegmentRefusal -Records $linCombined -Segment (& $linSeg 17 3 'linux-x64' 'linux-arm64' 15 2))
$r = Get-ArchCombinedReading (New-LinuxPairRecord 'linux-arm64' 'validated' 9 9 0 0 'no' '-' '-') (New-LinuxPairRecord 'linux-x64' 'DISC' 8 7 1 0 'no' 'z' 'q')
Assert-Equal 'combined: either RID can be the longer, and a RID with nothing disclosed reads bare' '9 (linux-arm64; linux-x64: 7 + 1)' "$($r.Text)"
Assert-Equal 'combined: a RID that discloses nothing (divergent_names -) is fully named, so no refusal (G''s second read, follow-up 1)' '' "$($r.Refusal)"
$linZero = @((New-LinuxPairRecord 'linux-x64' 'validated' 9 9 0 0 'no' '-' '-'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 8 7 1 0 'no' 'z' 'q'))
$r = Get-LinuxPairReading -Records $linZero -Segment (& $linPendingSeg 9 0)
Assert-Equal 'linux pair: a combined pair where linux-x64 discloses nothing banks (the annotator''s reading)' 'combined/9 (linux-x64; linux-arm64: 7 + 1)/' "$($r.Form)/$($r.Text)/$($r.Reason)"
$r = Get-ArchCombinedReading (New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' $null 'd1;d2;d3') (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' $null 'd1;d2')
Assert-Equal 'combined: a pair with no absent column is refused for the missing column, by name' $true ("$($r.Refusal)" -match 'has no absent column')
foreach ($case in @(
        @('names 2 of the 3 missing verdicts', 'names 2 of the 3', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2' 'd1;d2'))),
        @('names a missing verdict twice', 'names 2 of the 3', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a1;a2' 'd1;d2'))),
        @('names absent verdicts on the LONGER RID', 'the LONGER RID', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' 'z' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))),
        @('has no divergent_names column on one RID', 'names no disclosed-divergent verdicts on linux-arm64', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3'))),
        @('names 1 of the 2 disclosed-divergent verdicts', 'names 1 of the 2 disclosed-divergent', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1'))),
        @('names a disclosed verdict twice', 'names 1 of the 2 disclosed-divergent', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d1'))),
        @('names more disclosed verdicts than it diverges', 'names 4 of the 3 disclosed-divergent', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3;d4'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))),
        @('names one verdict as both absent and disclosed', 'both absent and disclosed', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;d2' 'd1;d2'))))) {
    $reading = Get-ArchCombinedReading $case[2][0] $case[2][1]
    Assert-Equal "combined refuses a row that $($case[0]): refused by name" $true (($null -ne $reading) -and ("$($reading.Refusal)" -match [regex]::Escape($case[1])))
    Assert-Equal "combined refuses a row that $($case[0]): the pair reading says refused" 'refused' (Get-LinuxPairReading -Records $case[2] -Segment (& $linPendingSeg 17 3)).Form
    Assert-Equal "combined refuses a row that $($case[0]): refused while pending" $true ($null -ne (Get-LinuxSegmentRefusal -Records $case[2] -Segment (& $linPendingSeg 17 3)))
    Assert-Equal "combined refuses a row that $($case[0]): refused with the would-be segment" $true ($null -ne (Get-LinuxSegmentRefusal -Records $case[2] -Segment (& $linSeg 17 3 'linux-x64' 'linux-arm64' 15 2)))
}
foreach ($case in @(
        @('an undisclosed divergence (new 1)', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 1 'no' '-' 'd1;d2'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))),
        @('equal disclosed shares (arch-count decides)', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 18 2 0 'no' '-' 'd1;d2'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))),
        @('equal verdicts (arch-strict decides)', @((New-LinuxPairRecord 'linux-x64' 'validated' 17 14 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' '-' 'd1;d2'))),
        @('a FAIL status', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 17 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'FAIL' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))),
        @('a count not wholly matched or divergent', @((New-LinuxPairRecord 'linux-x64' 'validated' 20 16 3 0 'no' '-' 'd1;d2;d3'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 17 15 2 0 'no' 'a1;a2;a3' 'd1;d2'))))) {
    Assert-Equal "combined is not $($case[0]): no combined reading" $null (Get-ArchCombinedReading $case[1][0] $case[1][1])
}

# NOT BANKED: no form fits, so the row stays (linux-x64; linux-arm64: pending) and any reading it carries is refused.
$linNoForm = @((New-LinuxPairRecord 'linux-x64' 'validated' 10 10 0), (New-LinuxPairRecord 'linux-arm64' 'FAIL' 10 9 1 1))
Assert-Equal 'linux pair: no form fits, so pending' 'pending' (Get-LinuxPairReading -Records $linNoForm -Segment (& $linPendingSeg 10 0)).Form
Assert-Equal 'linux pair: a pending row that does not bank is not refused' $null (Get-LinuxSegmentRefusal -Records $linNoForm -Segment (& $linPendingSeg 10 0))
Assert-Equal 'linux pair: a row that does not bank but carries a linux-arm64 reading is refused' $true ((Get-LinuxSegmentRefusal -Records $linNoForm -Segment (& $linSeg 10 0 'linux-x64' 'linux-arm64' 10 0)) -match 'pending')

# A HOST DIFFERENCE (COORD 2026-11-10: differing x64 readings are recorded, not written): the same dispatch's linux-x64
# line is not the roster's linux-x64 reading, so no form is derived and linux-arm64 stays pending.
$linHost = @((New-LinuxPairRecord 'linux-x64' 'COUNT' 52 51 1 0 'yes' '-' 'x'), (New-LinuxPairRecord 'linux-arm64' 'COUNT' 52 50 2 0 'yes' '-' 'x;y'))
Assert-Equal 'linux pair: a hosted linux-x64 reading that is not the roster''s is a host difference' 'host-difference' (Get-LinuxPairReading -Records $linHost -Segment (& $linPendingSeg 52 0)).Form
Assert-Equal 'linux pair: a host-difference row that stays pending is not refused' $null (Get-LinuxSegmentRefusal -Records $linHost -Segment (& $linPendingSeg 52 0))
Assert-Equal 'linux pair: a host difference never writes the hosted linux-x64 reading' $true ((Get-LinuxSegmentRefusal -Records $linHost -Segment (& $linSeg 52 0 'linux-x64' 'linux-arm64' 51 1)) -match 'host difference')
# Each clause of the host-difference test, alone (G's second read, follow-up 3: none was pinned). The pair is otherwise
# EQUAL (10 of 10 on both, agree yes) against a roster linux-x64 reading of 10, so a missing clause reads it as equal.
Assert-Equal 'linux pair: the host-difference control (every clause holds) reads equal' 'equal' (Get-LinuxPairReading -Records @((New-LinuxPairRecord 'linux-x64' 'validated' 10 10 0 0 'yes'), (New-LinuxPairRecord 'linux-arm64' 'validated' 10 10 0 0 'yes')) -Segment (& $linPendingSeg 10 0)).Form
foreach ($case in @(
        @('a linux-x64 status other than validated', (New-LinuxPairRecord 'linux-x64' 'COUNT' 10 10 0 0 'yes')),
        @('a linux-x64 undisclosed divergence (new 1), counts otherwise equal', (New-LinuxPairRecord 'linux-x64' 'validated' 10 10 1 1 'yes')),
        @('a linux-x64 matched count off the roster''s', (New-LinuxPairRecord 'linux-x64' 'validated' 9 9 0 0 'yes')),
        @('a linux-x64 disclosed count off the roster''s', (New-LinuxPairRecord 'linux-x64' 'validated' 11 10 1 0 'yes')))) {
    Assert-Equal "linux pair: $($case[0]) is a host difference" 'host-difference' (Get-LinuxPairReading -Records @($case[1], (New-LinuxPairRecord 'linux-arm64' 'validated' 10 10 0 0 'yes')) -Segment (& $linPendingSeg 10 0)).Form
}
# HOST-EQUAL (COORD R3, 2026-11-12, syscall): the hosted legs read alike, off the roster's linux-x64 reading. linux-arm64
# banks its own reading and the roster's linux-x64 reading is kept. Each clause, broken alone, leaves a host difference.
$linHostEqual = @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'))
$linHostRule = 'host-privilege -- R3 fixture'
$r = Get-LinuxPairReading -Records $linHostEqual -Segment (& $linPendingSeg 42 17) -HostEqual $linHostRule
Assert-Equal 'linux pair: host-equal banks linux-arm64 at its own reading, the roster''s linux-x64 reading kept' 'host-equal/42 + 17 (linux-x64; linux-arm64: 50 + 9)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the host-equal segment banks' $null (Get-LinuxSegmentRefusal -Records $linHostEqual -Segment (& $linSeg 42 17 'linux-x64' 'linux-arm64' 50 9) -HostEqual $linHostRule)
Assert-Equal 'linux pair: a host-equal row whose linux-arm64 note copies the roster''s linux-x64 reading is refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linHostEqual -Segment (& $linSeg 42 17 'linux-x64' 'linux-arm64' 42 17) -HostEqual $linHostRule))
# KEYED (COORD F2): with no $LinuxRidHostEqual entry the same pair is a host difference, and the would-be segment is refused;
# a malformed entry is refused by name.
Assert-Equal 'linux pair: with no host-equal ruling the same pair is a host difference' 'host-difference' (Get-LinuxPairReading -Records $linHostEqual -Segment (& $linPendingSeg 42 17)).Form
Assert-Equal 'linux pair: with no host-equal ruling the would-be segment is refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linHostEqual -Segment (& $linSeg 42 17 'linux-x64' 'linux-arm64' 50 9)))
$r = Get-LinuxPairReading -Records $linHostEqual -Segment (& $linPendingSeg 42 17) -HostEqual 'host-privilege'
Assert-Equal 'linux pair: a host-equal entry with no citation is refused by name' $true (($r.Form -ceq 'refused') -and ("$($r.Reason)" -match 'LinuxRidHostEqual entry does not read'))
foreach ($case in @(
        @('the two legs'' statuses differ', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'COUNT' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'))),
        @('linux-arm64 diverges undisclosed (new 1)', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 1 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8'))),
        @('linux-x64 diverges undisclosed (new 1)', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 1 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 1 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8'))),
        @('the legs do not agree', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'no' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 0 'no' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'))),
        @('the matched counts differ', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 51 8 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8'))),
        @('the disclosed names differ', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;m9'))),
        @('a leg names fewer disclosed verdicts than it diverges', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8'))),
        @('a leg has no divergent_names column', @((New-LinuxPairRecord 'linux-x64' 'DISC' 59 50 9 0 'yes' '-' 'n1;n2;n3;n4;n5;n6;n7;n8;n9'), (New-LinuxPairRecord 'linux-arm64' 'DISC' 59 50 9 0 'yes' '-'))))) {
    Assert-Equal "linux pair: host-equal is not banked when $($case[0])" $true (@('host-difference', 'pending') -ccontains (Get-LinuxPairReading -Records $case[1] -Segment (& $linPendingSeg 42 17) -HostEqual $linHostRule).Form)
}

# RULED ARCH-COUNT (COORD R2, 2026-11-12, gc/scan): the hosted linux-x64 line is a host difference (it runs tests the
# roster's host could not), and linux-arm64 is the roster's reading less exactly the ruled verdicts.
$linRuledRule = 'r1;r2;r3 -- R2 fixture'
$linRuled = @((New-LinuxPairRecord 'linux-x64' 'FAIL' 9261 3092 6169 6169 'no' '-' '-'), (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3092 3092 0 0 'no' 'r1;r2;r3;r1/sub' '-'))
$r = Get-LinuxPairReading -Records $linRuled -Segment (& $linPendingSeg 3095 0) -RuledArchCount $linRuledRule
Assert-Equal 'linux pair: a ruled arch-count banks linux-arm64 less the ruled verdicts' 'ruled-arch-count/3095 (linux-x64; linux-arm64: 3092)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the ruled arch-count segment banks' $null (Get-LinuxSegmentRefusal -Records $linRuled -Segment (& $linSeg 3095 0 'linux-x64' 'linux-arm64' 3092 0) -RuledArchCount $linRuledRule)
Assert-Equal 'linux pair: with no ruling the same pair is a host difference' 'host-difference' (Get-LinuxPairReading -Records $linRuled -Segment (& $linPendingSeg 3095 0)).Form
Assert-Equal 'linux pair: with no ruling the would-be segment is refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linRuled -Segment (& $linSeg 3095 0 'linux-x64' 'linux-arm64' 3092 0)))
foreach ($case in @(
        @('linux-arm64 does not name a ruled verdict absent', 'does not name r3', 'r1;r2;r3 -- R2 fixture', (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3092 3092 0 0 'no' 'r1;r2' '-')),
        @('linux-arm64 is one verdict short of the ruled count', 'less the 3 ruled', 'r1;r2;r3 -- R2 fixture', (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3091 3091 0 0 'no' 'r1;r2;r3' '-')),
        @('the entry has no citation', 'does not read', 'r1;r2;r3', (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3092 3092 0 0 'no' 'r1;r2;r3' '-')),
        @('the entry names a verdict twice', 'names a verdict twice', 'r1;r1;r3 -- R2 fixture', (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3092 3092 0 0 'no' 'r1;r3' '-')),
        @('linux-arm64 names an absent verdict that is neither ruled nor a ruled subtest (COORD F1)', 'names s1 absent, neither a ruled verdict nor a subtest', 'r1;r2;r3 -- R2 fixture', (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3092 3092 0 0 'no' 'r1;r2;r3;r1/sub;s1' '-')),
        @('a stray absent name only shares a ruled name''s prefix (COORD F1)', 'names r1x absent, neither', 'r1;r2;r3 -- R2 fixture', (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3092 3092 0 0 'no' 'r1;r2;r3;r1x' '-')))) {
    $r = Get-LinuxPairReading -Records @($linRuled[0], $case[3]) -Segment (& $linPendingSeg 3095 0) -RuledArchCount $case[2]
    Assert-Equal "linux pair: a ruled arch-count where $($case[0]) is refused by name" $true (($r.Form -ceq 'refused') -and ("$($r.Reason)" -match [regex]::Escape($case[1])))
}
Assert-Equal 'linux pair: a ruled arch-count never banks a linux-arm64 undisclosed divergence' 'host-difference' (Get-LinuxPairReading -Records @($linRuled[0], (New-LinuxPairRecord 'linux-arm64' 'COUNT' 3093 3092 1 1 'no' 'r1;r2;r3' '-')) -Segment (& $linPendingSeg 3095 0) -RuledArchCount $linRuledRule).Form

# ARCH-NAMES (COORD R1, 2026-11-12, runtime): each RID names verdicts the other lacks, every one Go's own on its leg.
function New-LinuxNamesRecord([string] $rid, [string] $status, [int] $verdicts, [int] $matched, [int] $divergent, [string] $absent, [string] $names, [string] $same = 'yes') {
    $record = New-LinuxPairRecord $rid $status $verdicts $matched $divergent 0 'no' $absent $names
    if ($same) { $record | Add-Member -NotePropertyName same_names -NotePropertyValue $same }
    return $record
}
$linNames = @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1'))
$r = Get-LinuxPairReading -Records $linNames -Segment (& $linPendingSeg 10 2)
Assert-Equal 'linux pair: arch-names writes linux-x64 first, each RID with its own reading' 'arch-names/10 + 2 (linux-x64; linux-arm64: 10 + 1)' "$($r.Form)/$($r.Text)"
Assert-Equal 'linux pair: the arch-names segment banks' $null (Get-LinuxSegmentRefusal -Records $linNames -Segment (& $linSeg 10 2 'linux-x64' 'linux-arm64' 10 1))
Assert-Equal 'arch-names: the order of the two lines does not matter' '10 + 2 (linux-x64; linux-arm64: 10 + 1)' "$((Get-ArchNamesReading $linNames[1] $linNames[0]).Text)"
foreach ($case in @(
        @('C# reports a name Go does not on one leg', 'do not report the same verdict names', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1' 'no'))),
        @('the absent lists do not account for the counts', 'do not account for the verdict counts', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1' 'd1'))),
        @('a leg names an absent verdict twice', 'an absent verdict twice', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v1' 'd1'))),
        @('a leg names 1 of its 2 disclosed verdicts', 'names 1 of the 2 disclosed-divergent', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1'))),
        @('a leg discloses a verdict it lacks', 'both absent and disclosed', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;k1'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1'))))) {
    $reading = Get-ArchNamesReading $case[2][1] $case[2][0]
    Assert-Equal "arch-names refuses a row where $($case[0]): refused by name" $true (($null -ne $reading) -and ("$($reading.Refusal)" -match [regex]::Escape($case[1])))
    Assert-Equal "arch-names refuses a row where $($case[0]): the pair reading says refused" 'refused' (Get-LinuxPairReading -Records $case[2] -Segment (& $linPendingSeg 10 2)).Form
    Assert-Equal "arch-names refuses a row where $($case[0]): refused with the would-be segment" $true ($null -ne (Get-LinuxSegmentRefusal -Records $case[2] -Segment (& $linSeg 10 2 'linux-x64' 'linux-arm64' 10 1)))
}
foreach ($case in @(
        @('only one RID names absent verdicts (combined or arch-count decides)', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 '-' 'd1;d2'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1' 'd1'))),
        @('an undisclosed divergence (new 1)', @((New-LinuxPairRecord 'linux-x64' 'validated' 12 10 2 1 'no' 'k1' 'd1'), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1'))),
        @('a FAIL status', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2'), (New-LinuxNamesRecord 'linux-arm64' 'FAIL' 11 10 1 'v1;v2' 'd1'))),
        @('evidence without the same_names column (it predates R1)', @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2' ''), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1'))))) {
    Assert-Equal "arch-names is not $($case[0]): no arch-names reading" $null (Get-ArchNamesReading $case[1][1] $case[1][0])
}
$r = Get-LinuxPairReading -Records @((New-LinuxNamesRecord 'linux-x64' 'validated' 12 10 2 'k1' 'd1;d2' ''), (New-LinuxNamesRecord 'linux-arm64' 'DISC' 11 10 1 'v1;v2' 'd1' '')) -Segment (& $linPendingSeg 10 2)
Assert-Equal 'linux pair: names absent both ways with no same_names column are still refused (combined, the LONGER RID)' $true (($r.Form -ceq 'refused') -and ("$($r.Reason)" -match 'LONGER'))

Assert-Equal 'linux pair: two linux-x64 lines are refused, never read' $true ((Get-LinuxSegmentRefusal -Records @($linEqual[0], $linEqual[0], $linEqual[1]) -Segment (& $linPendingSeg 3840 2)) -match '2 linux-x64 and 1 linux-arm64')
$linBadCell = [PSCustomObject]@{ RID = 'linux-arm64'; status = 'validated'; agree = 'yes'; verdicts = '3842'; matched = 'x'; disclosed = '2'; divergent = '2'; new = '0' }
$r = try { Get-LinuxPairReading -Records @($linEqual[0], $linBadCell) -Segment (& $linPendingSeg 3840 2) } catch { [PSCustomObject]@{ Form = 'crashed'; Reason = "$_" } }
Assert-Equal 'linux pair: a count cell that is not a number is refused by name, not a crash' 'refused/True' "$($r.Form)/$("$($r.Reason)" -match 'matched')"
Assert-Equal 'linux pair: equal never banks a linux-arm64 undisclosed divergence (new 1)' $true ((Get-LinuxPairReading -Records @((New-LinuxPairRecord 'linux-x64' 'validated' 10 10 0 0 'yes'), (New-LinuxPairRecord 'linux-arm64' 'validated' 10 10 1 1 'yes')) -Segment (& $linPendingSeg 10 0)).Form -cne 'equal')

# THE RECORDS: one line per RID, and a numeric segment to compare against.
Assert-Equal 'linux pair: one RID alone is refused, never read as pending' $true ((Get-LinuxSegmentRefusal -Records @($linEqual[0]) -Segment (& $linPendingSeg 3840 2)) -match 'not one of each')
Assert-Equal 'linux pair: a row the evidence names with no linux segment is refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linEqual -Segment $null))

# UNREAD: a linux-arm64 reading on a row no declared evidence names cannot have been derived.
Assert-Equal 'linux unread: a linux-arm64 reading with no evidence behind it is refused' $true ($null -ne (Get-LinuxUnreadRefusal -Segment (& $linSeg 3840 2 'linux-x64' 'linux-arm64' 3840 2)))
Assert-Equal 'linux unread: a pending row needs no evidence' $null (Get-LinuxUnreadRefusal -Segment (& $linPendingSeg 3840 2))
Assert-Equal 'linux unread: a bare segment is not this check''s (the format rule owns it)' $null (Get-LinuxUnreadRefusal -Segment (& $linSeg 3840 2 $null $null 0 0))
Assert-Equal 'linux format: a pending segment spells its note' '3840 + 2 (linux-x64; linux-arm64: pending)' (Format-DarwinSegment (& $linPendingSeg 3840 2))

# THE NOTE IS MANDATORY (S7-a piece 6): from the commit that writes "(linux-x64; linux-arm64: pending)" on every numeric
# linux segment, a numeric linux segment with no per-RID note is refused: it would read as banked on a RID it never ran
# on. n/a is not numeric, and is not this check's.
function Get-LinuxNoteRefusal {
    param($Segment)

    if (($null -eq $Segment) -or -not $Segment.Applicable) { return $null }
    if ($Segment.PSObject.Properties['Other'] -and ($null -ne $Segment.Other)) { return $null }
    return "its linux: $(Format-DarwinSegment $Segment) has no per-RID note -- a numeric linux segment names both RIDs, '(linux-x64; linux-arm64: pending)' until linux-arm64 is read (annotate_linux.py --rids writes it)"
}
$noteBare = [PSCustomObject]@{ Applicable = $true; Expected = 7; Disclosed = 0; Rid = $null; Other = $null }
Assert-Equal 'linux note mandatory: a bare numeric segment is refused by name' $true ("$(Get-LinuxNoteRefusal -Segment $noteBare)" -match 'no per-RID note')
Assert-Equal 'linux note mandatory: a bare segment with disclosures is refused too' $true ($null -ne (Get-LinuxNoteRefusal -Segment ([PSCustomObject]@{ Applicable = $true; Expected = 7; Disclosed = 2 })))
Assert-Equal 'linux note mandatory: a pending note is accepted' $null (Get-LinuxNoteRefusal -Segment (& $linPendingSeg 7 0))
Assert-Equal 'linux note mandatory: a two-RID reading is accepted' $null (Get-LinuxNoteRefusal -Segment (& $linSeg 7 0 'linux-x64' 'linux-arm64' 7 0))
Assert-Equal 'linux note mandatory: n/a is not this check''s' $null (Get-LinuxNoteRefusal -Segment ([PSCustomObject]@{ Applicable = $false; Expected = 0; Disclosed = 0 }))
Assert-Equal 'linux note mandatory: no linux segment is not this check''s' $null (Get-LinuxNoteRefusal -Segment $null)


# The UNMEASURED ledger's reader: its records, each with its line number, and HeaderError when the header is not exactly
# row / reason / shard / run.
function Read-LinuxArm64Ledger {
    param([string] $Path)

    $text = [System.IO.File]::ReadAllText($Path).Replace("`r`n", "`n")
    $header = ($text -split "`n", 2)[0]
    if ($header -cne "row`treason`tshard`trun") {
        return [PSCustomObject]@{ Records = @(); HeaderError = "its header is '$($header.Replace("`t", '\t'))', not row\treason\tshard\trun" }
    }
    $records = New-Object System.Collections.Generic.List[object]
    $n = 1
    foreach ($line in @($text.Split("`n") | Select-Object -Skip 1)) {
        $n++
        if ($line -ceq '') { continue }
        $cells = $line.Split("`t")
        $records.Add([PSCustomObject]@{ Line = $n; row = $cells[0]; reason = $(if ($cells.Count -gt 1) { $cells[1] } else { '' })
            shard = $(if ($cells.Count -gt 2) { $cells[2] } else { '' }); run = $(if ($cells.Count -gt 3) { $cells[3] } else { '' }) })
    }
    return [PSCustomObject]@{ Records = $records.ToArray(); HeaderError = $null }
}

# The ledger's refusals against the roster: each names its line or row. A row is "banked" on linux-arm64 when its
# segment carries a linux-arm64 reading, and pending otherwise (Get-LinuxHeaderPopulation's split).
function Get-LinuxArm64LedgerRefusals {
    param($Records, $Rows, [bool] $BankClosed)

    $refusals = New-Object System.Collections.Generic.List[string]
    $applicable = @{}
    foreach ($row in $Rows) {
        if (-not $row.OS.ContainsKey('linux') -or -not $row.OS['linux'].Applicable) { continue }
        $segment = $row.OS['linux']
        $other = if ($segment.PSObject.Properties['Other']) { $segment.Other } else { $null }
        $applicable[$row.Package] = [PSCustomObject]@{ Segment = $segment
            Banked = ($null -ne $other) -and (-not $other.Pending) -and (@($segment.Rid, $other.Rid) -ccontains 'linux-arm64') }
    }
    $seen = @{}
    foreach ($record in @($Records)) {
        $where = "line $($record.Line) ($($record.row))"
        if (-not "$($record.reason)".Trim()) { [void]$refusals.Add("${where}: blank reason -- an UNMEASURED line names why the row did not bank") }
        foreach ($field in @('shard', 'run')) {
            if (-not "$($record.$field)".Trim()) { [void]$refusals.Add("${where}: blank $field -- '-' where it was never dispatched") }
        }
        if (-not $applicable.ContainsKey($record.row)) {
            [void]$refusals.Add("${where}: names no applicable linux roster row")
        } elseif ($applicable[$record.row].Banked) {
            [void]$refusals.Add("${where}: the row carries linux: $(Format-DarwinSegment $applicable[$record.row].Segment), a linux-arm64 reading, so it is not UNMEASURED")
        }
        $seen[$record.row] = 1 + $(if ($seen.ContainsKey($record.row)) { $seen[$record.row] } else { 0 })
    }
    foreach ($row in @($seen.Keys | Sort-Object)) {
        if ($seen[$row] -gt 1) { [void]$refusals.Add("$row is listed $($seen[$row]) times") }
    }
    if ($BankClosed) {
        foreach ($row in @($applicable.Keys | Sort-Object)) {
            if (-not $applicable[$row].Banked -and -not $seen.ContainsKey($row)) {
                [void]$refusals.Add("$row is pending on linux-arm64 and the bank is closed (`$LinuxArm64BankClosed), but the ledger has no line for it")
            }
        }
    }
    return $refusals.ToArray()
}

# THE UNMEASURED LEDGER (S7-a; COORD 2026-11-10, P2's S6 rule; DATA-la64-s7-bank-plan.md 5.3), against fixtures. One TSV,
# row / reason / shard / run, names each linux row that does not bank on linux-arm64 in the release and why. A blank
# reason is refused, as an UNMEASURED package row's is; so is a line for a banked row, a line naming no applicable
# linux row, and a row listed twice. Once the bank closes ($LinuxArm64BankClosed), a pending row with no line is refused.
# A row a guard REFUSES stays pending, and its ledger line is what accepts it.
$luRows = Read-FixtureRoster @(
    "| [``lu/banked``](https://x/lub) | 5 |  | Banked. $dot linux: 5 (linux-x64; linux-arm64: 5) $dot [proof](p.md) |"
    "| [``lu/pend``](https://x/lup) | 5 |  | Pending. $dot linux: 5 (linux-x64; linux-arm64: pending) $dot [proof](p.md) |"
    "| [``lu/pend2``](https://x/lup2) | 5 |  | Pending. $dot linux: 6 (linux-x64; linux-arm64: pending) $dot [proof](p.md) |"
    "| [``lu/na``](https://x/lun) | 5 |  | Windows only. $dot linux: n/a $dot [proof](p.md) |")
$luLine = { param($n, $row, $reason, $shard = 'W1-3', $run = '1') [PSCustomObject]@{ Line = $n; row = $row; reason = $reason; shard = $shard; run = $run } }
$luRefusals = { param($records, [bool] $closed) @(Get-LinuxArm64LedgerRefusals -Records $records -Rows $luRows -BankClosed $closed) }
Assert-Equal 'ledger: a pending row with a reasoned line, bank open, refuses nothing' '' ((& $luRefusals @((& $luLine 2 'lu/pend' 'arch-count Refusal: names 1 of the 2 missing verdicts')) $false) -join '; ')
Assert-Equal 'ledger: bank open, a pending row needs no line' '' ((& $luRefusals @() $false) -join '; ')
foreach ($case in @(
        @('a blank reason', @((& $luLine 2 'lu/pend' '  ')), 'blank reason'),
        @('a blank shard', @((& $luLine 2 'lu/pend' 'host difference' '')), 'blank shard'),
        @('a line for a banked row', @((& $luLine 2 'lu/banked' 'stale')), 'a linux-arm64 reading'),
        @('a line naming no roster row', @((& $luLine 2 'lu/nowhere' 'x')), 'no applicable linux roster row'),
        @('a line naming an n/a row', @((& $luLine 2 'lu/na' 'x')), 'no applicable linux roster row'),
        @('a row listed twice', @((& $luLine 2 'lu/pend' 'a'), (& $luLine 3 'lu/pend' 'b')), 'listed 2 times'))) {
    $got = (& $luRefusals $case[1] $false) -join '; '
    Assert-Equal "ledger refuses $($case[0]), by name" $true ($got -match [regex]::Escape($case[2]))
}
$closedGot = (& $luRefusals @((& $luLine 2 'lu/pend' 'host difference')) $true) -join '; '
Assert-Equal 'ledger: bank closed, a pending row with no line is refused by name' $true (($closedGot -match 'lu/pend2') -and ($closedGot -notmatch 'lu/pend[^2]'))
Assert-Equal 'ledger: bank closed, every pending row with a line refuses nothing' '' ((& $luRefusals @((& $luLine 2 'lu/pend' 'a'), (& $luLine 3 'lu/pend2' 'b')) $true) -join '; ')
$luFile = Join-Path ([System.IO.Path]::GetTempPath()) ('g2cs-la64-ledger-' + [Guid]::NewGuid().ToString('N') + '.tsv')
try {
    [System.IO.File]::WriteAllText($luFile, "row`treason`tshard`trun`nlu/pend`tthe arm leg died at a throwing stub (load_g)`tW1-3`t42`n")
    $luRead = Read-LinuxArm64Ledger -Path $luFile
    Assert-Equal 'ledger file: a line reads as row / reason / shard / run with its line number' 'lu/pend|the arm leg died at a throwing stub (load_g)|W1-3|42|2' ("$($luRead.Records[0].row)|$($luRead.Records[0].reason)|$($luRead.Records[0].shard)|$($luRead.Records[0].run)|$($luRead.Records[0].Line)")
    [System.IO.File]::WriteAllText($luFile, "row`treason`tshard`n")
    Assert-Equal 'ledger file: a header that is not row / reason / shard / run is named' $true ("$((Read-LinuxArm64Ledger -Path $luFile).HeaderError)" -match 'row\\treason\\tshard\\trun')
    foreach ($case in @(@('an empty reason cell', "lu/pend`t`tW1-3`t1"), @('a line with the row alone', 'lu/pend'))) {
        [System.IO.File]::WriteAllText($luFile, "row`treason`tshard`trun`n$($case[1])`n")
        $emptyGot = (@(Get-LinuxArm64LedgerRefusals -Records (Read-LinuxArm64Ledger -Path $luFile).Records -Rows $luRows -BankClosed $false)) -join '; '
        Assert-Equal "ledger file: $($case[0]) is refused as a blank reason" $true ($emptyGot -match 'blank reason')
    }
}
finally { Remove-Item -LiteralPath $luFile -Force -ErrorAction SilentlyContinue }
# A REFUSED row (a guard's Refusal) is accepted pending only with its ledger line; never with a reading.
Assert-Equal 'ledger: a refused row that is pending and ledgered is accepted' $null (Get-LinuxSegmentRefusal -Records $linCountShort -Segment (& $linPendingSeg 9 0) -Ledgered)
Assert-Equal 'ledger: a refused row that is pending and NOT ledgered is still refused' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linCountShort -Segment (& $linPendingSeg 9 0)))
Assert-Equal 'ledger: a refused row carrying a reading is refused, ledger or not' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linCountShort -Segment (& $linSeg 9 0 'linux-x64' 'linux-arm64' 2 0) -Ledgered))
Assert-Equal 'ledger: a ledgered row that banks is refused (banked with pending), ledger or not' $true ($null -ne (Get-LinuxSegmentRefusal -Records $linEqual -Segment (& $linPendingSeg 3840 2) -Ledgered))

# THE LINUX EVIDENCE DIRECTORY (S7-a; S7-c fills it). The ONE place the two-RID linux evidence is named, relative to
# the repository root, `{pin}` standing for the corpus pin: one TSV per shard in the mac form (shard, row, RID,
# verdicts, matched, disclosed, divergent, new, status, agree, absent, divergent_names), a line per row per RID.
# EMPTY until the arm leg's first shard is read: then no linux evidence is declared, so no linux-arm64 reading can have
# been derived and every linux note must read pending. annotate_linux.py --rids reads the same directory.
# $LinuxRidEvidenceWaves declares its wave subdirectories in order, as $DarwinEvidenceWaves does.
# DECLARED 2026-11-12 with wave 1's bank (P2; COORD's evidence-folder answer, Q2): the folder sits BELOW the ledger's,
# because Read-DarwinEvidence reads every *.tsv under it and UNMEASURED.tsv is not evidence. One file per dispatch,
# W<wave>-<shard>.tsv; a re-dispatch (W1-A7R) extends its original's stem and supersedes it, as for darwin.
# The collector (docs/phase4/la64-s7/collect.py) adds same_names, which the arch-names form reads.
$LinuxRidEvidenceDirectory = 'docs/phase4/rebank-1.26.10.4/linux-arm64/evidence'
# The 1.26.11 patch hop's H10 (2026-11-14) is its own wave: the three rows whose counts moved with go1.26.11's own tests
# (crypto/internal/fips140test, net, net/http) were re-read in ONE arch-both dispatch (43588190175), collected by
# collect.py into h10-go1.26.11/H10-L1.tsv. Their originals sit in three different W2 files, so a stem extension cannot
# supersede them; a later declared wave is the row's reading of record, as for darwin's waves.
# The go1.26.12 patch hop's H10 (2026-12-09) is its own wave: the twelve rows whose tests changed at go1.26.12 (crypto/tls,
# crypto/cipher, net/http, crypto/sha1, mime, net, the cryptotest importers crypto/hmac, md5, sha256, sha3 and sha512, and
# internal/mediatype, new) were re-read in ONE arch-both dispatch at 40e1022b87 (48297473413), every row validated on both
# RIDs, collected by collect.py into h10-go1.26.12/H10-L1.tsv. An earlier linux-arm64-only read (48278078083) could not
# bank: a linux-arm64 reading banks only beside the same dispatch's linux-x64 line.
$LinuxRidEvidenceWaves = @('', 'h10-go1.26.11', 'h10-go1.26.12')

# RULED ARCH-COUNTS (Get-LinuxRuledArchCountReading): row -> '<verdict names, ;-separated> -- <citations>'. A row here
# banks linux-arm64 at the roster's linux-x64 reading less exactly these verdicts, beside a hosted linux-x64 line that is
# a host difference. annotate_linux.py --rids reads this table from here.
$LinuxRidRuledArchCount = @{
    'internal/runtime/gc/scan' = 'TestExpandAVX512;TestFilterNilAVX512;TestScanSpanPackedAVX512 -- COORD R2 2026-11-12 (wave 1 read, run 43151882036: the hosted x64 runs the AVX-512 tests the roster''s host skipped); DATA-la64-s7-bank-plan.md 4.2 and section 12'
}
# A @{} table matches its keys case-INSENSITIVELY while annotate_linux.py's dicts are case-sensitive, so a 'Syscall' key
# would be read by one tool and not the other. Every key must therefore be its row's lower-case Go import path (P5's
# minor finding on the F1/F2 fix, COORD 2026-11-12); both tools refuse any other key by name.
foreach ($ruledRow in $LinuxRidRuledArchCount.Keys) {
    Assert-Equal "linux ruled arch-count: $ruledRow's entry reads '<names> -- <citations>'" $true ($LinuxRidRuledArchCount[$ruledRow] -cmatch '^\S+ -- \S')
    Assert-Equal "linux ruled arch-count: the key '$ruledRow' is its lower-case Go import path" $true ($ruledRow -ceq $ruledRow.ToLowerInvariant())
}

# HOST-EQUAL ROWS (Get-LinuxHostEqualReading): row -> '<class> -- <citations>'. KEYED by COORD F2 (2026-11-12, on P5's
# review of the wave 1 bank): a row takes the host-equal form only with a COORD ruling and a line here. annotate_linux.py
# --rids reads this table from here. The CLASS names why the hosted legs differ from the roster's host: host-privilege
# (the hosted runner's privileges change which tests run or how they read; syscall) or host-tool (a test runs only where
# a tool the roster's host lacks is on PATH; internal/zstd's TestAlloc needs a zstd binary, COORD 2026-11-12).
$LinuxRidHostEqual = @{
    'internal/zstd' = 'host-tool -- COORD 2026-11-12 (Z01-Z10, ten reads per RID, runs 43161391741 to 43161429556: DISC 535 + 1 on 20/20 legs, TestAlloc printing got 274495 allocs, want 0, 2,744,950 over its 10 runs); TestAlloc runs only where a zstd binary is on PATH; deferred pin darwin+linux (a31cb64783); DATA-la64-s7-bank-plan.md 12.8'
    'syscall' = 'host-privilege -- COORD R3 2026-11-12 (wave 1 read, run 43151896336: both hosted legs read 50 + 9 with the same 9 disclosed names); the host-privilege class of the G-WSL 40 + 19 ruling (2026-11-10); DATA-la64-s7-bank-plan.md section 12'
}
foreach ($hostEqualRow in $LinuxRidHostEqual.Keys) {
    Assert-Equal "linux host-equal: $hostEqualRow's entry reads '<class> -- <citations>'" $true ($LinuxRidHostEqual[$hostEqualRow] -cmatch '^\S+ -- \S')
    Assert-Equal "linux host-equal: the key '$hostEqualRow' is its lower-case Go import path" $true ($hostEqualRow -ceq $hostEqualRow.ToLowerInvariant())
}

# THE UNMEASURED LEDGER (S7-a; DATA-la64-s7-bank-plan.md 5.3): the release's linux-arm64 rows that do not bank, each
# with its reason, shard and run. Its own refusals hold from the start; while the file is absent it holds no lines.
# $LinuxArm64BankClosed is flipped by S7-d when the release's bank closes: from then a pending row with no line is
# refused.
$LinuxArm64LedgerPath = 'docs/phase4/rebank-1.26.10.4/linux-arm64/UNMEASURED.tsv'
$LinuxArm64BankClosed = $false
$linuxLedgerFile = Join-Path $repo $LinuxArm64LedgerPath
$linuxLedgerRecords = @()
if (Test-Path -LiteralPath $linuxLedgerFile) {
    $linuxLedgerRead = Read-LinuxArm64Ledger -Path $linuxLedgerFile
    if ($linuxLedgerRead.HeaderError) { Assert-Equal "linux-arm64 ledger ${LinuxArm64LedgerPath}: $($linuxLedgerRead.HeaderError)" $true $false }
    $linuxLedgerRecords = @($linuxLedgerRead.Records)
}
$linuxLedgerRefusals = @(Get-LinuxArm64LedgerRefusals -Records $linuxLedgerRecords -Rows $rows -BankClosed $LinuxArm64BankClosed)
foreach ($refusal in $linuxLedgerRefusals) { Assert-Equal "linux-arm64 ledger ${LinuxArm64LedgerPath}: $refusal" $true $false }
$linuxLedgered = @{}
foreach ($record in $linuxLedgerRecords) { if ("$($record.reason)".Trim()) { $linuxLedgered[$record.row] = $true } }
Write-Host ('linux-arm64 UNMEASURED ledger {0}: {1} line(s){2}, bank {3}, {4} refused' -f $LinuxArm64LedgerPath, $linuxLedgerRecords.Count, $(if (Test-Path -LiteralPath $linuxLedgerFile) { '' } else { ' (no file yet)' }), $(if ($LinuxArm64BankClosed) { 'CLOSED' } else { 'open' }), $linuxLedgerRefusals.Count) -ForegroundColor Cyan

$linuxPairBanked = 0
$linuxPairPending = 0
$linuxPairRefused = 0
$linuxPairUnread = 0
$linuxEvidenceAt = if ($LinuxRidEvidenceDirectory) { Resolve-DarwinEvidenceDirectory -Repo $repo -Declared $LinuxRidEvidenceDirectory -Pin $goPin } else { $null }
$linuxEvidence = @{}
if ($null -ne $linuxEvidenceAt) {
    if (-not (Test-Path -LiteralPath $linuxEvidenceAt.Path)) {
        Assert-Equal "linux segments: the declared evidence directory $($linuxEvidenceAt.Relative) (`$LinuxRidEvidenceDirectory) does not exist" $true $false
    } else {
        $linuxRead = Read-DarwinEvidence -Directory $linuxEvidenceAt.Path -Waves $LinuxRidEvidenceWaves
        foreach ($stray in $linuxRead.Undeclared) {
            Assert-Equal "linux segments: evidence subdirectory '$stray' is not a declared wave (`$LinuxRidEvidenceWaves)" $true $false
        }
        $linuxEvidence = $linuxRead.ByRow
    }
}
$linuxBare = 0
foreach ($row in $rows) {
    $segment = if ($row.OS.ContainsKey('linux')) { $row.OS['linux'] } else { $null }
    $noteRefusal = Get-LinuxNoteRefusal -Segment $segment
    if ($null -ne $noteRefusal) {
        $linuxBare++
        Assert-Equal "linux segments: $($row.Package): $noteRefusal" $true $false
        continue
    }
    if (-not $linuxEvidence.ContainsKey($row.Package)) {
        if (($null -eq $segment) -or -not $segment.Applicable) { continue }
        $linuxPairUnread++
        $refusal = Get-LinuxUnreadRefusal -Segment $segment
    } else {
        $refusal = Get-LinuxSegmentRefusal -Records (Select-LatestDarwinWave $linuxEvidence[$row.Package]) -Segment $segment -Ledgered:($linuxLedgered.ContainsKey($row.Package)) `
            -RuledArchCount $(if ($LinuxRidRuledArchCount.ContainsKey($row.Package)) { $LinuxRidRuledArchCount[$row.Package] } else { '' }) `
            -HostEqual $(if ($LinuxRidHostEqual.ContainsKey($row.Package)) { $LinuxRidHostEqual[$row.Package] } else { '' })
        if ($null -eq $refusal) {
            if ($segment.PSObject.Properties['Other'] -and ($null -ne $segment.Other) -and $segment.Other.Pending) { $linuxPairPending++ } else { $linuxPairBanked++ }
        }
    }
    if ($null -ne $refusal) {
        $linuxPairRefused++
        Assert-Equal "linux segments: $($row.Package): $refusal" $true $false
    }
}
if ($linuxEvidence.Count -gt 0) {
    Assert-Equal 'linux segments: the evidence named at least one roster row (a zero means the rows were never matched)' $true (($linuxPairBanked + $linuxPairPending + $linuxPairRefused) -gt 0)
}
# Printed UNCONDITIONALLY, as the darwin line is.
Write-Host ('linux segments (linux-x64; linux-arm64) against {0}: {1} rows banked on both RIDs, {2} read and pending, {3} not read (not gated), {4} refused, {5} with no per-RID note' -f $(if ($null -ne $linuxEvidenceAt) { $linuxEvidenceAt.Relative } else { 'no declared evidence ($LinuxRidEvidenceDirectory is empty), so every linux-arm64 reading is refused' }), $linuxPairBanked, $linuxPairPending, $linuxPairUnread, $linuxPairRefused, $linuxBare) -ForegroundColor Cyan

# ---- 3. the RENDERED table's column integrity -----------------------------------------------------
# Everything above guards what the roster MEANS to the parser. This guards what it LOOKS LIKE to a
# reader, which nothing else does -- and the two can disagree silently.
#
# A literal '|' inside a cell ends that cell early: GFM splits a table row on '|' BEFORE inline code
# spans are resolved, so backticks do not protect it. The `log` row carried (`63`|`65`) -- two
# alternative line numbers -- and spilled its description into a phantom fifth column on the
# published page (owner-reported 2026-08-25, escaped in the same change that added this check).
#
# Why no existing gate could catch it: `_roster.ps1` anchors on the LEADING cells, so the broken row
# parses correctly, every arithmetic assertion above it passes, and the sweep's verdicts are right.
# The damage is confined to the rendered page, which is why it survived until a human looked at one.
# A well-formed four-column row has exactly five UNESCAPED pipes; the lookbehind keeps a deliberate
# \| in prose legal, which is also the fix.
foreach ($line in $lines) {
    if ($line -notmatch $RosterRowPattern) { continue }

    $rowPackage = $Matches[1]
    $pipes = [regex]::Matches($line, '(?<!\\)\|').Count

    Assert-Equal "row renders four columns: $rowPackage" 5 $pipes
}

# The exclusion ledger is the same kind of visitor-facing table with the same hazard, five columns
# wide -- its Mechanism cells are exactly the prose an unescaped '|' would one day land in.
#
# Scoped through Get-ExclusionLedgerSectionLines exactly as the parse above it is, and for the same
# reason: unscoped, this loop asserted a FIVE-column shape on the H10 relocation map's three- and
# four-column tables and reported 14 failures that were all one defect in this loop's own address.
foreach ($line in (Get-ExclusionLedgerSectionLines -Lines $lines)) {
    if ($line -notmatch $ExclusionLedgerRowPattern) { continue }

    $rowPackage = $Matches[1]
    $pipes = [regex]::Matches($line, '(?<!\\)\|').Count

    Assert-Equal "ledger row renders five columns: $rowPackage" 6 $pipes
}

# ---- 4. every capability-conditional block is banked at its ceiling, at its registered size ---------
# The two shortfall rules (1b2, 1b2a) read $capabilityConditionalBlocks (_roster.ps1) and the committed
# proof page together, but only once a host has lost the block, so nothing held the size to the page in
# between. go1.26.10 grew crypto/tls's TestBogoSuite from 3,419 to 3,527 verdicts, the table kept 3,419,
# and the go1.26.10.2 windows bank was taken with the block collapsed (1393 + 2). The first host to
# complete the matrix (G-LAPTOP, 2026-11-07) read 4920 matched and failed as "shortfall -3527". This
# section holds every registration to its page on every run.
#
# The fixtures are crypto/tls at go1.26.10's real size, synthetic names and real counts: 1,394 verdicts
# outside the block and 3,527 under it (the root plus 3,526 cases). Banked at the ceiling that is 4920
# matched + 1 disclosed (TestWeakCertCache); the third host state reads 1393 matched + 2 disclosed.
$ceilingBlock = [PSCustomObject]@{ Test = 'TestBogoSuite'; BlockSize = 3527 }
$staleBlock = [PSCustomObject]@{ Test = 'TestBogoSuite'; BlockSize = 3419 }
$ceilingOutside = @('TestWeakCertCache') + @(1..1393 | ForEach-Object { 'TestOutside{0:D4}' -f $_ })
$ceilingCases = @(1..3526 | ForEach-Object { 'TestBogoSuite/Case{0:D4}' -f $_ })
$ceilingPage = @($ceilingOutside) + @('TestBogoSuite') + @($ceilingCases)
$collapsedPage = @($ceilingOutside) + @('TestBogoSuite')

Assert-Equal 'ceiling fixture: 4921 page names, the go1.26.10 full-matrix page' 4921 $ceilingPage.Count
Assert-Equal 'ceiling: the full-matrix page at the registered 3527 is accepted' $true `
    (Test-CapabilityBlockAtCeiling -Block $ceilingBlock -PageNames $ceilingPage).Accepted
$staleResult = Test-CapabilityBlockAtCeiling -Block $staleBlock -PageNames $ceilingPage
Assert-Equal 'ceiling: the OLD 3419 against the go1.26.10 full-matrix page is refused' $false $staleResult.Accepted
Assert-Equal 'ceiling: the stale-size refusal says to re-derive, naming the page count' $true `
    ("$($staleResult.Reason)" -match 'names 3527 verdicts under TestBogoSuite, not the registered 3419 -- the case matrix moved')
$collapsedResult = Test-CapabilityBlockAtCeiling -Block $ceilingBlock -PageNames $collapsedPage
Assert-Equal 'ceiling: a page holding the block collapsed to its root (the go1.26.10.2 bank) is refused' $false $collapsedResult.Accepted
Assert-Equal 'ceiling: the collapsed-bank refusal names the state, not a size' $true ("$($collapsedResult.Reason)" -match 'COLLAPSED to its root')
Assert-Equal 'ceiling: a page with no verdict under the block is refused' $false `
    (Test-CapabilityBlockAtCeiling -Block $ceilingBlock -PageNames $ceilingOutside).Accepted
Assert-Equal 'ceiling: a sibling sharing the prefix without the slash is not in the block' $false `
    (Test-CapabilityBlockAtCeiling -Block $ceilingBlock -PageNames (@($ceilingPage | Where-Object { $_ -ne 'TestBogoSuite/Case0001' }) + @('TestBogoSuiteX'))).Accepted

# The parse the check is fed, against page-shaped text: only the Verdicts section's backticked names.
$pageFixture = @('# crypto/tls', '', '## Verdicts', '', '| Test | Go | go2cs |', '|---|---|---|',
    '| `TestA` | pass | pass |', '| `TestBogoSuite/Case1` | skip | skip |', '', '## Disclosed divergences', '',
    '| `TestB` | `host-limit` | reason |')
Assert-Equal 'page parse: the Verdicts names and nothing from the disclosure table' 'TestA,TestBogoSuite/Case1' `
    ((Get-ProofPageVerdictNames -Lines $pageFixture) -join ',')

# The sweep's side at the same real size. With the ceiling banked, every host's reading is judged by
# the rules that already exist, each under its own negative control. A host that completes the block
# reads the bank exactly ('pass', no rule consulted). A slower host's third-state shortfall is the
# block, accepted at 3527 and refused at the old 3419. A capability-less host's collapse is likewise
# refused at 3419. And a loss of one case, or a surplus over a collapsed bank, is refused by both rules.
$ceilingPin = [PSCustomObject]@{ Class = 'host-limit'; Signature = 'bogo failed: exit status 1' }
$thirdStateGo = @{}; $thirdStateCs = @{}
foreach ($name in $ceilingOutside) { $thirdStateGo[$name] = 'pass'; $thirdStateCs[$name] = 'pass' }
$thirdStateCs['TestWeakCertCache'] = 'fail'
$thirdStateGo['TestBogoSuite'] = 'pass'; $thirdStateCs['TestBogoSuite'] = 'fail'
$thirdState = [PSCustomObject]@{
    go = New-VerdictMap $thirdStateGo
    csharp = New-VerdictMap $thirdStateCs
    withdrawn = $ceilingCases
    disclosed = @('TestWeakCertCache (codegen-liveness): x', 'TestBogoSuite (host-limit): the converted shims miss the 600 s wall')
}
Assert-Equal 'ceiling, sweep side: the go1.26.10 third state (1393 + 2 against 4920 + 1) is host-limit at 3527' $true `
    (Test-HostLimitDelta -Expected 4920 -Disclosed 1 -Block $ceilingBlock -Got 1393 -Comparison $thirdState `
        -BankedNames $ceilingPage -Pin $ceilingPin).Accepted
Assert-Equal 'ceiling, sweep side: the same run is refused at the OLD 3419' $false `
    (Test-HostLimitDelta -Expected 4920 -Disclosed 1 -Block $staleBlock -Got 1393 -Comparison $thirdState `
        -BankedNames $ceilingPage -Pin $ceilingPin).Accepted
Assert-Equal 'ceiling, sweep side: a capability-less collapse at go1.26.10 is refused at the OLD 3419' $false `
    (Test-CapabilityAbsentDelta -Expected 4920 -Disclosed 1 -Block $staleBlock -Got 1393 -Comparison $thirdState `
        -BankedNames $ceilingPage).Accepted
Assert-Equal 'ceiling, sweep side (negative control, fast host): one lost case under the ceiling bank is refused as host-limit' $false `
    (Test-HostLimitDelta -Expected 4920 -Disclosed 1 -Block $ceilingBlock -Got 4919 -Comparison $thirdState `
        -BankedNames $ceilingPage -Pin $ceilingPin).Accepted
Assert-Equal 'ceiling, sweep side (negative control, fast host): one lost case under the ceiling bank is refused as capability-absent' $false `
    (Test-CapabilityAbsentDelta -Expected 4920 -Disclosed 1 -Block $ceilingBlock -Got 4919 -Comparison $thirdState `
        -BankedNames $ceilingPage).Accepted
Assert-Equal 'ceiling, sweep side (negative control, collapsed bank): the completed block surplus is never absorbed as host-limit' $false `
    (Test-HostLimitDelta -Expected 1393 -Disclosed 2 -Block $ceilingBlock -Got 4920 -Comparison $thirdState `
        -BankedNames $collapsedPage -Pin $ceilingPin).Accepted
Assert-Equal 'ceiling, sweep side (negative control, collapsed bank): the completed block surplus is never absorbed as capability-absent' $false `
    (Test-CapabilityAbsentDelta -Expected 1393 -Disclosed 2 -Block $ceilingBlock -Got 4920 -Comparison $thirdState `
        -BankedNames $collapsedPage).Accepted
Assert-Equal 'ceiling, sweep side: a completed block reads the ceiling bank exactly, a plain pass' 'pass' `
    (Get-SweepRowClassification -Expectation ([PSCustomObject]@{ Source = 'columns'; Expected = 4920; Disclosed = 1 }) -Got 4920 -GotDisclosed 1 -TargetGoos 'windows')

# The live half: every registration against its committed page, as the working tree has it.
foreach ($blockPackage in ($capabilityConditionalBlocks.Keys | Sort-Object)) {
    $registered = [PSCustomObject]$capabilityConditionalBlocks[$blockPackage]
    $blockPage = Join-Path $repo ('docs/validation/current/' + ($blockPackage -replace '/', '.') + '.md')
    if (-not (Test-Path -LiteralPath $blockPage)) {
        Assert-Equal "ceiling: $blockPackage's registered block has a committed proof page" $true $false
        continue
    }

    $atCeiling = Test-CapabilityBlockAtCeiling -Block $registered -PageNames (Get-ProofPageVerdictNames -Lines (Get-Content -LiteralPath $blockPage))
    $script:checks++
    if (-not $atCeiling.Accepted) {
        [void]$failures.Add("ceiling: $blockPackage $($registered.Test) (registered $($registered.BlockSize)) -- $($atCeiling.Reason)")
    }
}

if ($List) {
    Write-Host ''
    Write-Host 'per-OS annotations in the roster:' -ForegroundColor Cyan
    foreach ($row in ($rows | Where-Object { $_.OS.Count -gt 0 } | Sort-Object Package)) {
        foreach ($key in ($row.OS.Keys | Sort-Object)) {
            $windows = "windows $($row.Expected)" + $(if ($row.Disclosed) { " + $($row.Disclosed)" } else { '' })
            $osText = "$key $($row.OS[$key].Expected)" + $(if ($row.OS[$key].Disclosed) { " + $($row.OS[$key].Disclosed)" } else { '' })
            Write-Host ('  {0,-34} {1,-16} {2}' -f $row.Package, $windows, $osText)
        }
    }

    Write-Host ''
    Write-Host 'per-row execution configs in the roster:' -ForegroundColor Cyan
    foreach ($row in ($rows | Where-Object { $_.Execution } | Sort-Object Package)) {
        Write-Host ('  {0,-34} {1,-16} {2}' -f $row.Package, $row.Execution, ((@(Get-RosterExecutionArgs $row.Execution)) -join ' '))
    }
}

Write-Host ''
if ($failures.Count -gt 0) {
    Write-Host "roster format guard: $($failures.Count) of $checks checks FAILED" -ForegroundColor Red
    $failures | ForEach-Object { Write-Host "  $_" -ForegroundColor Red }
    exit 1
}

$executionRows = @($rows | Where-Object { $_.Execution })
Write-Host "roster format guard: $checks checks pass ($($rows.Count) rows, $($linuxRows.Count) with a linux annotation, $($executionRows.Count) with an execution config, $($ledger.Count) excluded)" -ForegroundColor Green
exit 0
