<#
.SYNOPSIS
    Table-driven arms for NugetgoValidationBinding.psm1: the proof a module pack ships as VALIDATION.md must be a proof of
    the packed bytes (the nugetgo rehearsal, 2026-10-09, gap 4). The rehearsal packed a -recurse=nuget root beside a
    MODULE.md from a separate -recurse -tests root, and nothing compared them. Each converted module package's project now
    records GoInputDigest; MODULE.md records the same value per package; the pack refuses a proof whose digest is not the
    packed tree's. A case that should refuse names a fragment of its reason. Exit code = the number of failed cases.
#>
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoValidationBinding.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoReadme.psm1') -Force
$failed = 0
$ran = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}

$a = 'sha256-' + ('a' * 64)
$b = 'sha256-' + ('b' * 64)
$c = 'sha256-' + ('c' * 64)

Write-Host 'MODULE.md is read'
$summary = @"
# ``example.com/mod`` -- module validation summary

| Package | Matched | Disclosed | Input digest | Proof |
|:--|--:|--:|:--|:--|
| ``example.com/mod`` | 37 | 0 | ``$a`` | [index.md](index.md) |
| ``example.com/mod/sub`` | 3 | 1 | ``$b`` | [sub.md](sub.md) |

**Total: 40 matched, 1 disclosed** across 2 package(s).
"@
$proof = Get-NugetgoProofInputDigests -ModuleSummary $summary
Check 'each row''s import path and digest' ($proof.Count -eq 2 -and $proof['example.com/mod'] -eq $a -and $proof['example.com/mod/sub'] -eq $b) "read [$(($proof.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" }) -join ', ')]"
$old = "| Package | Matched | Disclosed | Proof |`n|:--|--:|--:|:--|`n| ``example.com/mod`` | 37 | 0 | [index.md](index.md) |`n"
$proofOld = Get-NugetgoProofInputDigests -ModuleSummary $old
Check 'a summary written before the binding reads as a row with no digest' ($proofOld.Count -eq 1 -and $proofOld['example.com/mod'] -eq '') "read [$(($proofOld.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" }) -join ', ')]"

Write-Host 'the packed project is read'
$dir = Join-Path ([System.IO.Path]::GetTempPath()) ("nugetgo-binding-$PID-" + [DateTime]::UtcNow.Ticks)
New-Item -ItemType Directory -Force $dir | Out-Null
try {
    $withDigest = Join-Path $dir 'with.csproj'
    [System.IO.File]::WriteAllText($withDigest, "<Project Sdk=`"Microsoft.NET.Sdk`">`r`n  <PropertyGroup>`r`n    <OutputType>Library</OutputType>`r`n    <GoInputDigest>$a</GoInputDigest>`r`n  </PropertyGroup>`r`n</Project>`r`n")
    $without = Join-Path $dir 'without.csproj'
    [System.IO.File]::WriteAllText($without, "<Project Sdk=`"Microsoft.NET.Sdk`">`r`n  <PropertyGroup>`r`n    <OutputType>Library</OutputType>`r`n  </PropertyGroup>`r`n</Project>`r`n")
    Check 'a project''s GoInputDigest' ((Get-NugetgoProjectInputDigest -ProjectFile $withDigest) -eq $a) "read '$(Get-NugetgoProjectInputDigest -ProjectFile $withDigest)'"
    Check 'a project with none reads empty' ((Get-NugetgoProjectInputDigest -ProjectFile $without) -eq '') "read '$(Get-NugetgoProjectInputDigest -ProjectFile $without)'"
}
finally { Remove-Item -Recurse -Force $dir }

Write-Host 'the proof is bound to the packed tree'
$cases = @(
    # name, proof, packed, expected reason fragment (or $null)
    @('a proof of exactly the packed inputs', @{ 'example.com/mod' = $a; 'example.com/mod/sub' = $b }, @{ 'example.com/mod' = $a; 'example.com/mod/sub' = $b }, $null),
    @('a packed package with no Go tests has no proof row', @{ 'example.com/mod' = $a }, @{ 'example.com/mod' = $a; 'example.com/mod/notests' = $c }, $null),
    @('a proof made from other inputs', @{ 'example.com/mod' = $a; 'example.com/mod/sub' = $c }, @{ 'example.com/mod' = $a; 'example.com/mod/sub' = $b }, "example.com/mod/sub: the proof was made from inputs $c, the packed tree from $b"),
    @('a proof with no digest', @{ 'example.com/mod' = '' }, @{ 'example.com/mod' = $a }, 'the proof records no input digest for example.com/mod'),
    @('a packed tree with no digest', @{ 'example.com/mod' = $a }, @{ 'example.com/mod' = '' }, 'example.com/mod is packed from a conversion that records no input digest'),
    @('a proof row for a package not packed', @{ 'example.com/mod' = $a; 'example.com/mod/gone' = $b }, @{ 'example.com/mod' = $a }, 'example.com/mod/gone has a proof row and is not packed'),
    @('an empty proof', @{}, @{ 'example.com/mod' = $a }, 'the proof lists no package')
)
foreach ($case in $cases) {
    $reasons = @(Test-NugetgoValidationBinding -Proof $case[1] -Packed $case[2])
    if ($case[3]) { Check $case[0] (@($reasons | Where-Object { $_.Contains($case[3]) }).Count -eq 1) "reasons [$($reasons -join ' | ')], want one naming '$($case[3])'" }
    else { Check $case[0] ($reasons.Count -eq 0) "reasons [$($reasons -join ' | ')], want none" }
}

Write-Host 'a packed package with Go tests and no proof row is refused (COORD ruling 2026-10-13, the go-cmp dry run)'
# The two real MODULE.md files of go-cmp v0.7.0 at r6 39b58d0d8d: at the default -test-timeout 2m the root package cmp
# lost its comparison to the package deadline and the summary simply has no row for it; at 6m every tested package has
# one. The packed digests are that run's -recurse=nuget root's, for the same G.
$gcmpPacked = @{
    'github.com/google/go-cmp/cmp' = 'sha256-11c6f392ca735ab58a82483770d01ef027887075817f6a1f380456c1d7975200'
    'github.com/google/go-cmp/cmp/cmpopts' = 'sha256-a9c1290c92729b05c3b750d02d38dd48b66b25a45062c30590ad68108823e0d9'
    'github.com/google/go-cmp/cmp/internal/diff' = 'sha256-5ac44f8574c52f432d82d26c8cf023f05ab9095e557026b3bd0e2f930460f08f'
    'github.com/google/go-cmp/cmp/internal/function' = 'sha256-6688f052f93b9c56451ab0044f607fdae7cf24c774a4a598f80385ecc9ffd2f0'
    'github.com/google/go-cmp/cmp/internal/value' = 'sha256-29abf7c2a9cbae38c7c47cbcb82329e269a27796989571858339142757d28a7c'
    'github.com/google/go-cmp/cmp/internal/flags' = 'sha256-c0ab592d010ce33d9707946ddb58fc615d21219209c9b98269aa918ad5faa44d'
}
$gcmpTested = @('github.com/google/go-cmp/cmp', 'github.com/google/go-cmp/cmp/cmpopts', 'github.com/google/go-cmp/cmp/internal/diff',
    'github.com/google/go-cmp/cmp/internal/function', 'github.com/google/go-cmp/cmp/internal/value')
$fixtures = Join-Path $PSScriptRoot 'testdata/binding'
$at2m = Get-NugetgoProofInputDigests -ModuleSummary ([System.IO.File]::ReadAllText((Join-Path $fixtures 'go-cmp-v0.7.0-timeout-2m.MODULE.md')))
$at6m = Get-NugetgoProofInputDigests -ModuleSummary ([System.IO.File]::ReadAllText((Join-Path $fixtures 'go-cmp-v0.7.0-timeout-6m.MODULE.md')))
Check 'the 2m fixture has no row for cmp; the 6m fixture has all five' (-not $at2m.ContainsKey('github.com/google/go-cmp/cmp') -and $at2m.Count -eq 4 -and $at6m.Count -eq 5) "2m rows [$(@($at2m.Keys | Sort-Object) -join ', ')], 6m rows [$(@($at6m.Keys | Sort-Object) -join ', ')]"
$reasons = @(Test-NugetgoValidationBinding -Proof $at2m -Packed $gcmpPacked -Tested $gcmpTested)
Check 'the 2m proof does not bind a packed cmp, which has Go tests' (@($reasons | Where-Object { $_.Contains('github.com/google/go-cmp/cmp has Go tests and no proof row') -and $_.Contains('step 1.2') }).Count -eq 1 -and $reasons.Count -eq 1) "reasons [$($reasons -join ' | ')], want exactly one naming cmp and step 1.2"
$reasons = @(Test-NugetgoValidationBinding -Proof $at6m -Packed $gcmpPacked -Tested $gcmpTested)
Check 'the 6m proof binds the same packed tree (flags has no tests and no row)' ($reasons.Count -eq 0) "reasons [$($reasons -join ' | ')], want none"
$reasons = @(Test-NugetgoValidationBinding -Proof $at2m -Packed @{ 'github.com/google/go-cmp/cmp/cmpopts' = $gcmpPacked['github.com/google/go-cmp/cmp/cmpopts']; 'github.com/google/go-cmp/cmp/internal/diff' = $gcmpPacked['github.com/google/go-cmp/cmp/internal/diff']; 'github.com/google/go-cmp/cmp/internal/function' = $gcmpPacked['github.com/google/go-cmp/cmp/internal/function']; 'github.com/google/go-cmp/cmp/internal/value' = $gcmpPacked['github.com/google/go-cmp/cmp/internal/value'] } -Tested $gcmpTested)
Check 'a tested package left out of the pack is not a reason' ($reasons.Count -eq 0) "reasons [$($reasons -join ' | ')], want none"

Write-Host 'which packed packages have Go tests is read from the module source'
$mod = Join-Path ([System.IO.Path]::GetTempPath()) ("nugetgo-tested-$PID-" + [DateTime]::UtcNow.Ticks)
try {
    foreach ($f in @('root.go', 'root_test.go', 'sub/sub.go', 'sub/sub_test.go', 'notests/n.go', 'deep/d.go', 'deep/inner/i_test.go', 'testdata/x_test.go', 'examples/e.go', 'examples/e_test.go')) {
        $path = Join-Path $mod $f
        New-Item -ItemType Directory -Force (Split-Path $path) | Out-Null
        [System.IO.File]::WriteAllText($path, $(if ($f -ceq 'examples/e_test.go') { "package x`n`nfunc ExampleA() {}`n" } elseif ($f -clike '*_test.go') { "package x`n`nfunc TestA(t *testing.T) {}`n" } else { "package x`n" }))
    }
    $tested = @(Get-NugetgoTestedImportPaths -ModuleDir $mod -ModulePath 'example.com/mod' -ImportPaths @('example.com/mod', 'example.com/mod/sub', 'example.com/mod/notests', 'example.com/mod/deep', 'example.com/mod/examples') | Sort-Object)
    Check 'a package whose own directory holds a test, and only those: examples are not run' (($tested -join ',') -ceq 'example.com/mod,example.com/mod/sub') "read [$($tested -join ', ')], want example.com/mod and example.com/mod/sub (deep's tests are in a subdirectory)"
}
finally { if (Test-Path $mod) { Remove-Item -Recurse -Force $mod } }

# An -ExcludePackage'd package that has a proof row (COORD ruling 2026-10-26: cobra/doc, 19 + 0, left out because its
# imports go-md2man and yaml.v3 are not nugetgo packages). Its row binds nothing the package carries, so the binding
# accepts it, and VALIDATION.md counts the packed packages only, with one line naming the validated, unpacked package.
Write-Host 'a proven package left out by -ExcludePackage'
$cobraSummary = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'testdata/binding/cobra-v1.10.2.MODULE.md'))
$cobraProof = Get-NugetgoProofInputDigests -ModuleSummary $cobraSummary
$cobraPacked = @{ 'github.com/spf13/cobra' = $cobraProof['github.com/spf13/cobra'] }
$reasons = @(Test-NugetgoValidationBinding -Proof $cobraProof -Packed $cobraPacked)
Check 'without -Excluded, the unpacked row is refused (the control)' (($reasons -join '; ') -like '*github.com/spf13/cobra/doc has a proof row and is not packed*') "got [$($reasons -join '; ')]"
$reasons = @(Test-NugetgoValidationBinding -Proof $cobraProof -Packed $cobraPacked -Excluded @('github.com/spf13/cobra/doc'))
Check 'with -Excluded naming it, the binding holds' ($reasons.Count -eq 0) "got [$($reasons -join '; ')]"
$reasons = @(Test-NugetgoValidationBinding -Proof $cobraProof -Packed @{} -Excluded @('github.com/spf13/cobra/doc'))
Check '-Excluded never excuses a packed package''s own missing binding' (($reasons -join '; ') -like '*github.com/spf13/cobra has a proof row and is not packed*') "got [$($reasons -join '; ')]"
$sel = Select-NugetgoPackedProof -ModuleSummary $cobraSummary -Excluded @('github.com/spf13/cobra/doc')
$selLines = @($sel.Text -split "`r?`n")
Check 'the excluded row is gone and the packed one stays' (-not $sel.Text.Contains('| `github.com/spf13/cobra/doc` |') -and $sel.Text.Contains('| `github.com/spf13/cobra` | 405 | 0 |')) $sel.Text
$dot = [char]0x00B7
Check 'the total counts the packed packages only' ($selLines -ccontains "**Total: 405 matched $dot 0 disclosed** across 1 package(s).") $sel.Text
Check 'one line names the validated, unpacked package with its counts' (@($selLines | Where-Object { $_.StartsWith("``github.com/spf13/cobra/doc`` was validated (19 matched $dot 0 disclosed) and is not packed", [StringComparison]::Ordinal) }).Count -eq 1) $sel.Text
Check 'its excluded declarations go with it, the section too when none remain' (-not $sel.Text.Contains('## Excluded declarations') -and -not $sel.Text.Contains('BenchmarkGenManToFile')) $sel.Text
Check 'its proof page is named for the pack to leave out' (($sel.DroppedPages -join ',') -ceq 'doc.md') "got [$($sel.DroppedPages -join ', ')]"
$totals = Get-NugetgoProofTotals -ModuleSummary $sel.Text
Check 'the README''s totals read from it are the packed ones' ($totals.Matched -eq 405 -and $totals.Disclosed -eq 0 -and $totals.Packages -eq 1) "got $($totals.Matched) / $($totals.Disclosed) / $($totals.Packages)"
$same = Select-NugetgoPackedProof -ModuleSummary $cobraSummary -Excluded @()
Check 'with nothing excluded, the summary is unchanged byte for byte' ($same.Text -ceq $cobraSummary -and $same.DroppedPages.Count -eq 0) 'changed'
$jwtLike = Select-NugetgoPackedProof -ModuleSummary $cobraSummary -Excluded @('github.com/spf13/cobra/nosuch')
Check 'an excluded package with no proof row (jwt/v5''s test) changes nothing' ($jwtLike.Text -ceq $cobraSummary) 'changed'

# A timing-sensitive disclosed test (COORD ruling 2026-10-26: uuid's TestVersion6). A disclosure counts only when the
# converted side fails with its signature; when it passes, the row reads one more matched and the record lists the
# entry as orphaned. The prediction accepts exactly those two shapes for the named entry, and nothing else.
Write-Host 'a prediction with an orphan-shaped alternative'
$alt = @{ Counts = @(54, 0); Orphan = 'TestVersion6' }
$p = Test-NugetgoPrediction -Want @(53, 1) -Alternate $alt -Matched 53 -Disclosed 1 -Orphaned @()
Check 'the disclosed shape: 53 + 1, met' ($p.Met -and $p.Shape -ceq 'predicted') "met $($p.Met) shape $($p.Shape)"
$p = Test-NugetgoPrediction -Want @(53, 1) -Alternate $alt -Matched 54 -Disclosed 0 -Orphaned @('TestVersion6')
Check 'the orphan shape: 54 + 0 with TestVersion6 orphaned, met' ($p.Met -and $p.Shape -ceq 'orphaned TestVersion6') "met $($p.Met) shape $($p.Shape)"
$p = Test-NugetgoPrediction -Want @(53, 1) -Alternate $alt -Matched 54 -Disclosed 0 -Orphaned @()
Check '54 + 0 without the orphan record: missed' (-not $p.Met) "met $($p.Met)"
$p = Test-NugetgoPrediction -Want @(53, 1) -Alternate $alt -Matched 54 -Disclosed 0 -Orphaned @('TestSomethingElse')
Check '54 + 0 with another entry orphaned: missed' (-not $p.Met) "met $($p.Met)"
$p = Test-NugetgoPrediction -Want @(53, 1) -Alternate $alt -Matched 52 -Disclosed 1 -Orphaned @('TestVersion6')
Check 'any other count: missed' (-not $p.Met) "met $($p.Met)"
$p = Test-NugetgoPrediction -Want @(37, 0) -Matched 37 -Disclosed 0 -Orphaned @()
Check 'no alternate: the one count, as before' ($p.Met) "met $($p.Met)"
$p = Test-NugetgoPrediction -Want @(37, 0) -Matched 38 -Disclosed 0 -Orphaned @('TestX')
Check 'no alternate: an orphan excuses nothing' (-not $p.Met) "met $($p.Met)"

Write-Host 'a validation of an earlier run is taken only when all it is of is the same'
$stampRoot = Join-Path ([System.IO.Path]::GetTempPath()) "nugetgo-stamp-$([guid]::NewGuid().ToString('N'))"
try {
    New-Item -ItemType Directory $stampRoot | Out-Null
    foreach ($name in 'tool', 'other') { [System.IO.File]::WriteAllText((Join-Path $stampRoot $name), "the bytes of $name") }
    $same = @{ Module = 'example.com/m@v1.2.3'; ModuleSum = 'h1:aaa='; Trees = @{ Library = 'a' * 40; Generator = 'b' * 40; ConverterSource = 'c' * 40; Disclosures = 'd' * 40 }; Conversion = 'options '; Converter = (Join-Path $stampRoot 'tool'); ConverterVersion = @('go2cs.release=1.26.12.3', 'go2cs.converter=exe-1'); Release = '1.26.12.3'; Platform = 'linux/amd64'; TestTimeout = '' }
    $file = Join-Path $stampRoot 'section1.json'
    [System.IO.File]::WriteAllText($file, (New-NugetgoValidationStamp @same | ConvertTo-Json))
    $why = @(Test-NugetgoValidationStamp -File $file -Now (New-NugetgoValidationStamp @same))
    Check 'the same module, converter, trees and options: taken' ($why.Count -eq 0) ($why -join ' | ')
    $others = [ordered]@{
        'another version of the module' = @('Module', 'example.com/m@v1.2.4'); 'other files under the same version' = @('ModuleSum', 'h1:bbb='); 'other options' = @('Conversion', 'options -cgo')
        'another converter that says the same of itself' = @('Converter', (Join-Path $stampRoot 'other')); 'a converter that says something else of itself' = @('ConverterVersion', @('go2cs.release=1.26.12.3', 'go2cs.converter=exe-2'))
        'another library' = @('Library', ('e' * 40)); 'another generator' = @('Generator', ('e' * 40)); 'another source of the converter' = @('ConverterSource', ('e' * 40)); 'other disclosures' = @('Disclosures', ('e' * 40))
        'another release' = @('Release', '1.26.12.2'); 'another platform' = @('Platform', 'linux/arm64'); 'another time limit' = @('TestTimeout', '30m')
    }
    foreach ($name in $others.Keys) {
        $key, $value = $others[$name][0], $others[$name][1]; $now = $same.Clone(); if ($same.Trees.ContainsKey($key)) { $now.Trees = $same.Trees.Clone(); $now.Trees[$key] = $value } else { $now[$key] = $value }
        $why = @(Test-NugetgoValidationStamp -File $file -Now (New-NugetgoValidationStamp @now))
        Check "$name`: refused, for that alone" ($why.Count -eq 1 -and $why[0].StartsWith("its $key is ", [StringComparison]::Ordinal)) ($why -join ' | ')
    }
    $old = New-NugetgoValidationStamp @same; $old.Reading = 0; [System.IO.File]::WriteAllText((Join-Path $stampRoot 'old.json'), ($old | ConvertTo-Json))
    $why = @(Test-NugetgoValidationStamp -File (Join-Path $stampRoot 'old.json') -Now (New-NugetgoValidationStamp @same))
    Check 'a run that the scripts read in another way: refused, for that alone' ($why.Count -eq 1 -and $why[0].StartsWith('its Reading is ', [StringComparison]::Ordinal)) ($why -join ' | ')
    Check 'every part of the stamp has its case here' (@(@($others.Values | ForEach-Object { $_[0] }) + 'Reading' | Sort-Object -Unique).Count -eq (New-NugetgoValidationStamp @same).Count) 'a part was added without one'
    foreach ($key in 'Module', 'Converter', 'Library', 'Disclosures', 'Reading') {
        $short = New-NugetgoValidationStamp @same; $short.Remove($key); [System.IO.File]::WriteAllText((Join-Path $stampRoot 'short.json'), ($short | ConvertTo-Json))
        $why = @(Test-NugetgoValidationStamp -File (Join-Path $stampRoot 'short.json') -Now (New-NugetgoValidationStamp @same))
        Check "a stamp that does not name its $key`: refused" ($why.Count -eq 1 -and $why[0] -ceq "it does not say its $key") ($why -join ' | ')
    }
    Check 'no stamp, so a run that did not pass: refused' (@(Test-NugetgoValidationStamp -File (Join-Path $stampRoot 'none.json') -Now (New-NugetgoValidationStamp @same)).Count -eq 1) 'taken'
    [System.IO.File]::WriteAllText((Join-Path $stampRoot 'bad.json'), 'not json')
    Check 'a stamp that cannot be read: refused' (@(Test-NugetgoValidationStamp -File (Join-Path $stampRoot 'bad.json') -Now (New-NugetgoValidationStamp @same)).Count -eq 1) 'taken'

    $tree = (Resolve-Path (Join-Path $PSScriptRoot '../../..')).Path; $head = git -C $tree rev-parse HEAD
    $says = { param($revision, $modified) @('go2cs.release=1.26.12.3', "vcs.revision=$revision", "vcs.modified=$modified") }
    Check 'a converter of a clean commit of the tree''s history: the published tool' (@(Test-NugetgoPublishedConverter -ConverterVersion (& $says $head 'false') -Tree $tree).Count -eq 0) 'refused'
    Check 'one built from changed files: refused' (@(Test-NugetgoPublishedConverter -ConverterVersion (& $says $head 'true') -Tree $tree).Count -eq 1) 'taken'
    Check 'one that names no commit, as a build by hand does: refused' (@(Test-NugetgoPublishedConverter -ConverterVersion (& $says 'unknown' 'unknown') -Tree $tree).Count -eq 1) 'taken'
    Check 'one of a commit the tree does not have: refused' (@(Test-NugetgoPublishedConverter -ConverterVersion (& $says ('0' * 39 + '1') 'false') -Tree $tree).Count -eq 1) 'taken'
    $trees = Get-NugetgoStampTrees $tree
    Check 'the trees are those of the commit, each its own' (@($trees.Values | Where-Object { $_ -cmatch '^[0-9a-f]{40}$' } | Sort-Object -Unique).Count -eq 4 -and $trees.Library -ceq (git -C $tree rev-parse 'HEAD:src/core') -and $trees.Disclosures -ceq (git -C $tree rev-parse 'HEAD:src/tests/ModuleDisclosures')) ($trees | Out-String)
    $lines = @(@{}, @{ Options = @('-cgo') }, @{ DependencyOptions = @('-cgo') }, @{ RaisedRequirement = @{ 'm.test/y' = 'v1.1.0' } }, @{ RaisedRequirement = @{ 'm.test/y' = 'v1.2.0' } }, @{ GoLine = '1.26.0' }, @{ OwnFolder = $true }, @{ Cgo = $true }) | ForEach-Object { Get-NugetgoConversionLine $_ }
    Check 'each way to ask for another conversion is another line' (@($lines | Sort-Object -Unique).Count -eq 8) ($lines -join ' | ')
    # The functions that say what a run validated, matched and disclosed. A change of one of them needs the next number.
    $module = Get-Module NugetgoValidationBinding
    $reading = & $module { @(foreach ($name in 'Get-NugetgoValidatedCounts', 'Get-NugetgoUnvalidatedPackages', 'Test-NugetgoPrediction') { (Get-Command $name).Definition -replace "`r", '' }) -join "`n" }
    $digest = [Convert]::ToHexString([System.Security.Cryptography.SHA256]::HashData([System.Text.Encoding]::UTF8.GetBytes($reading))).ToLowerInvariant().Substring(0, 16)
    $is = "$(& $module { $script:readingVersion }) $digest"
    Check 'the reading has the number that its functions were given' ($is -ceq '1 7b5be06e8263a231') "it is '$is': raise `$script:readingVersion and write both here"
    $repack = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'Invoke-NugetgoRepack.ps1'))
    $asked = $repack.IndexOf('Test-NugetgoValidationStamp -File'); $refused = $repack.IndexOf('if ($reasons.Count) { Refuse', $asked + 1); $taken = $repack.IndexOf('Copy-Item -LiteralPath (Join-Path $Validated ''VR'')')
    Check 'Invoke-NugetgoRepack.ps1 stops on any reason before it takes the validation' ($asked -ge 0 -and $refused -gt $asked -and $taken -gt $refused) "asked at $asked, refused at $refused, taken at $taken"
    Check 'and a release pack asks for the published tool' ($repack.Contains('if ($Packs -contains ''release'') { $reasons += @(Test-NugetgoPublishedConverter')) 'it does not'
}
finally { if (Test-Path -LiteralPath $stampRoot) { Remove-Item -Recurse -Force -LiteralPath $stampRoot } }

Write-Host 'a package that did not validate, and that the package leaves out'
$dot = [char]0x00B7
foreach ($eol in "`n", "`r`n") {
    $summary = @('# `m.test/x`', '', '| Package | Matched | Disclosed | Input digest | Proof |', '|:--|--:|--:|:--|:--|', '| `m.test/x` | 5 | 0 | `sha256-00` | [x.md](x.md) |', '', "**Total: 5 matched $dot 0 disclosed** across 1 package(s).", '',
        '## Packages that did not validate', '', '1 package(s) of this module have Go tests that this run did not validate.', '', '- `m.test/x/tool`: failing: TestA', '', '## Excluded declarations', '', '1 declaration(s) were excluded', '', '- `m.test/x`: BenchmarkA (benchmark): b', '') -join $eol
    Check 'it is read by its name' ((Get-NugetgoUnvalidatedPackages $summary) -ceq 'm.test/x/tool') "$(Get-NugetgoUnvalidatedPackages $summary)"
    $text = (Select-NugetgoPackedProof $summary @('m.test/x/tool')).Text
    Check 'VALIDATION.md names it in one line, without the section' ($text.Contains("**Total: 5 matched $dot 0 disclosed** across 1 package(s).$eol$eol``m.test/x/tool`` did not validate and is not packed") -and -not $text.Contains('## Packages that') -and $text.Contains("$eol$eol## Excluded declarations$eol")) $text
    Check 'left in, nothing is changed' ((Select-NugetgoPackedProof $summary @()).Text -ceq $summary) 'changed'
    $why = try { Select-NugetgoPackedProof ($summary.Replace('- `m.test/x/tool`:', "- ``m.test/x/b``: failing$eol- ``m.test/x/tool``:")) @('m.test/x/tool') | Out-Null; '' } catch { "$_" }
    Check 'another beside it that is packed: refused' ($why -like '*m.test/x/b did not validate*') $why
}
Write-Host 'a validated package that is no library'
$tree = Join-Path ([System.IO.Path]::GetTempPath()) "nugetgo-nolib-$([guid]::NewGuid().ToString('N'))"
try {
    $put = { param($path, $text) [void](New-Item -ItemType Directory -Force (Split-Path (Join-Path $tree $path))); [System.IO.File]::WriteAllText((Join-Path $tree $path), $text) }
    & $put 'pr/src/m.test/x/a/a.csproj' '<OutputType>Library</OutputType>'; & $put 'go/a/a.go' 'package a'
    & $put 'pr/src/m.test/x/cmd/cmd.csproj' '<OutputType>Exe</OutputType>'; & $put 'go/cmd/main.go' 'package main'
    & $put 'go/only_test/x_test.go' 'package x'; & $put 'go/only_test/gen.go' "//go:build ignore`n`npackage main"
    & $put 'go/lost/lost.go' 'package lost'
    $why = Get-NugetgoPackagesWithoutLibrary -RecurseRoot (Join-Path $tree 'pr') -ModuleDir (Join-Path $tree 'go') -ModulePath 'm.test/x' -Paths 'm.test/x/a', 'm.test/x/cmd', 'm.test/x/only_test', 'm.test/x/lost'
    Check 'a command and a folder of tests are named, each with its reason' ($why.Count -eq 2 -and $why['m.test/x/cmd'] -ceq 'it is a command' -and $why['m.test/x/only_test'] -ceq 'it holds tests alone') ($why | Out-String)
    Check 'a package with Go files and no C# stays for the binding to refuse' (-not $why.Contains('m.test/x/lost')) 'named'
    $text = (Select-NugetgoPackedProof "| ``m.test/x`` | 5 | 0 | ``sha256-00`` | [x.md](x.md) |`n| ``m.test/x/cmd`` | 2 | 0 | ``sha256-01`` | [c.md](c.md) |`n`n**Total: 7 matched $dot 0 disclosed** across 2 package(s).`n" @() $why).Text
    Check 'VALIDATION.md counts without it and says why' ($text.Contains("**Total: 5 matched $dot 0 disclosed** across 1 package(s).") -and $text.Contains('and is not packed: it is a command, so')) $text
}
finally { if (Test-Path -LiteralPath $tree) { Remove-Item -Recurse -Force -LiteralPath $tree } }
Check 'a summary without the section names none' (-not @(Get-NugetgoUnvalidatedPackages '# x').Count) 'it does'

Write-Host 'the counts of MODULE.md'
foreach ($eol in "`n", "`r`n") {
    $counts = Get-NugetgoValidatedCounts (@('| Package | Matched | Disclosed | Input digest | Proof |', '|:--|--:|--:|:--|:--|', '| `m.test/x` | 5 | 1 | `sha256-00` | [x.md](x.md) |', '| `m.test/x/only_test` | 468 | 0 | none | [o.md](o.md) |') -join $eol)
    Check 'a row with a digest and one without are both read' ($counts.Count -eq 2 -and $counts['m.test/x'].Matched -eq 5 -and $counts['m.test/x'].Disclosed -eq 1 -and $counts['m.test/x'].Digest -ceq 'sha256-00' -and $counts['m.test/x/only_test'].Matched -eq 468 -and $counts['m.test/x/only_test'].Digest -ceq '') ($counts.Keys -join ' ')
}

Write-Host 'the pack uses it'
$pack = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'nugetgo-pack.ps1'))
Check 'nugetgo-pack.ps1 passes -Excluded to the binding and packs the selected summary' (
    $pack -match 'Test-NugetgoValidationBinding [^\r\n]*-Excluded \$notCarried' -and $pack.Contains('Select-NugetgoPackedProof -ModuleSummary') -and
    $pack.Contains('$proofSummary') -and -not $pack.Contains('[System.IO.File]::ReadAllText($validationPage) +')) 'the pack still binds or packs MODULE.md unselected'
Check 'nugetgo-pack.ps1 reads each packed project''s digest and the proof''s' (
    $pack.Contains('Get-NugetgoProjectInputDigest') -and $pack.Contains('Get-NugetgoProofInputDigests')) 'the pack does not read both digests'
Check 'nugetgo-pack.ps1 tells the binding which packed packages have Go tests' ($pack -match 'Get-NugetgoTestedImportPaths' -and $pack -match 'Test-NugetgoValidationBinding [^\r\n]*-Tested') 'the pack does not pass -Tested'
$bound = $pack.IndexOf('Test-NugetgoValidationBinding')
Check 'nugetgo-pack.ps1 checks the binding before it packs' ($bound -ge 0 -and $bound -lt $pack.IndexOf('& dotnet pack')) 'no binding check ahead of dotnet pack'

Write-Host "ran $ran, failed $failed"
exit $failed
