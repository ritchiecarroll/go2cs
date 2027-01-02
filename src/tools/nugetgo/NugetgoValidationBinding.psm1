<#
.SYNOPSIS
    The validation proof a module pack ships as VALIDATION.md must be a proof of the packed bytes (the nugetgo rehearsal,
    2026-10-09, gap 4). The proof is made in a `-recurse -tests` root and the package is packed from a `-recurse=nuget`
    root, so the two emissions are never byte-identical. What binds them is the input both were converted from: each
    converted module package's project records it as GoInputDigest (src/go2cs/packageInputDigest.go), and MODULE.md
    carries the value each proof page's own conversion recorded. The pack compares the two per package.
#>

$script:digestPattern = '^sha256-[0-9a-f]{64}$'

<#
.SYNOPSIS
    The package rows of a MODULE.md, as import path -> input digest ('' for a row that records none: a summary written
    before the binding, or a page whose project recorded no digest).
#>
function Get-NugetgoProofInputDigests([string]$ModuleSummary) {
    $rows = @{}
    foreach ($line in ($ModuleSummary -split "`r?`n")) {
        if ($line -notmatch '^\|\s*`(?<path>[^`]+)`\s*\|') { continue }
        $cells = @($line.Trim().Trim('|') -split '\|' | ForEach-Object { $_.Trim() })
        $digest = ''
        foreach ($cell in $cells) {
            if ($cell -match '^`(?<digest>sha256-[0-9a-f]+)`$') { $digest = $Matches['digest'] }
        }
        $rows[$cells[0].Trim('`')] = $digest
    }
    return $rows
}

<#
.SYNOPSIS
    The GoInputDigest a converted project records, or '' when it records none.
#>
function Get-NugetgoProjectInputDigest([string]$ProjectFile) {
    [xml]$project = Get-Content -Raw -LiteralPath $ProjectFile
    $digest = @($project.Project.PropertyGroup | ForEach-Object { $_.GoInputDigest } | Where-Object { $_ })[0]
    if ($digest) { return ([string]$digest).Trim() }
    return ''
}

<#
.SYNOPSIS
    The reasons -Proof (MODULE.md's rows, import path -> digest) is not a proof of -Packed (each packed package's import
    path -> its project's digest); empty when it is. A packed package with no proof row is a reason only when it is in
    -Tested, the packed packages with Go tests (Get-NugetgoTestedImportPaths): a package with no Go tests has no proof
    page, and one WITH Go tests and no row is one whose tests the -tests run did not validate (COORD ruling 2026-10-13,
    the go-cmp dry run, where the module's root package lost its comparison to the package deadline and MODULE.md
    simply had no row for it). A row for a package -Excluded names (-ExcludePackage, COORD ruling 2026-10-26: cobra/doc)
    binds nothing the package carries and is not a reason; Select-NugetgoPackedProof takes it out of VALIDATION.md.
#>
function Test-NugetgoValidationBinding([hashtable]$Proof, [hashtable]$Packed, [string[]]$Tested = @(), [string[]]$Excluded = @()) {
    $reasons = New-Object System.Collections.Generic.List[string]
    if ($Proof.Count -eq 0) { $reasons.Add('the proof lists no package'); return $reasons.ToArray() }
    foreach ($path in @($Proof.Keys | Sort-Object)) {
        $proven = [string]$Proof[$path]
        if (-not $Packed.ContainsKey($path)) {
            if (@($Excluded) -notcontains $path) { $reasons.Add("$path has a proof row and is not packed") }
            continue
        }
        $packedDigest = [string]$Packed[$path]
        if ($proven -notmatch $script:digestPattern) {
            $reasons.Add("the proof records no input digest for $path (validated by a converter before the binding: re-validate)")
        }
        elseif ($packedDigest -notmatch $script:digestPattern) {
            $reasons.Add("$path is packed from a conversion that records no input digest (reconvert the -recurse=nuget root)")
        }
        elseif ($proven -cne $packedDigest) {
            $reasons.Add("${path}: the proof was made from inputs $proven, the packed tree from $packedDigest")
        }
    }
    foreach ($path in @($Tested | Sort-Object -Unique)) {
        if ($Packed.ContainsKey($path) -and -not $Proof.ContainsKey($path)) {
            $reasons.Add("$path has Go tests and no proof row: the -tests run did not validate it. Runbook step 1.2 exits non-zero when a tested package fails, and MODULE.md names it under 'Packages that did not validate'; re-run step 1.2 until it exits 0")
        }
    }
    return $reasons.ToArray()
}

<#
.SYNOPSIS
    MODULE.md as the package's VALIDATION.md states it (COORD ruling 2026-10-26): without the rows of the packages
    -Excluded names (validated, but left out by -ExcludePackage), its total recounted over the packed rows, one line per
    such package naming it and its counts, and its excluded declarations dropped with it (the section too when none
    remain). Returns @{ Text; DroppedPages }, DroppedPages the proof pages of the dropped rows. Nothing excluded, or an
    excluded package with no row, returns the summary byte for byte. A package that did not validate and is left out is
    named in one line too, in place of the section that says a pack refuses it.
#>
function Select-NugetgoPackedProof([string]$ModuleSummary, [string[]]$Excluded = @(), $NoLibrary = @{}) {
    $Excluded = @($Excluded) + @($NoLibrary.Keys | Where-Object { @($Excluded) -cnotcontains $_ })
    $gone = @(Get-NugetgoUnvalidatedPackages $ModuleSummary | Where-Object { @($Excluded) -ccontains $_ })
    if ($gone.Count) {
        $section = [regex]'(?ms)^## Packages that did not validate\r?\n.*?(?=^## |\z)'
        $left = @(Get-NugetgoUnvalidatedPackages $ModuleSummary | Where-Object { $gone -cnotcontains $_ })
        if ($left.Count) { throw "REFUSED: $($left -join ', ') did not validate and would be packed" }
        $end = if ($ModuleSummary.Contains("`r`n")) { "`r`n" } else { "`n" }
        $ModuleSummary = $section.Replace($ModuleSummary, "$(($gone | ForEach-Object { "``$_`` did not validate and is not packed: -ExcludePackage leaves it out of this package." }) -join "$end$end")$end$end", 1)
    }
    # The converter writes MODULE.md with CRLF on every host; lines are read without their endings and joined back
    # with the summary's own, so an inserted line matches its neighbours.
    $eol = if ($ModuleSummary.Contains("`r`n")) { "`r`n" } else { "`n" }
    $lines = @($ModuleSummary -split "`r?`n")
    $dropped = New-Object System.Collections.Generic.List[object]
    $kept = New-Object System.Collections.Generic.List[string]
    foreach ($line in $lines) {
        if ($line -match '^\|\s*`(?<path>[^`]+)`\s*\|' -and @($Excluded) -contains $Matches['path']) {
            $path = $Matches['path']
            $cells = @($line.Trim().Trim('|') -split '\|' | ForEach-Object { $_.Trim() })
            $page = if ($cells[4] -match '\[[^\]]+\]\((?<page>[^)]+)\)') { $Matches['page'] } else { $null }
            $dropped.Add([pscustomobject]@{ Path = $path; Matched = [int]$cells[1]; Disclosed = [int]$cells[2]; Page = $page })
            continue
        }
        $kept.Add($line)
    }
    if ($dropped.Count -eq 0) { return [pscustomobject]@{ Text = $ModuleSummary; DroppedPages = @() } }
    $droppedPaths = @($dropped | ForEach-Object { $_.Path })
    $matched = 0; $disclosed = 0; $packages = 0
    foreach ($line in $kept) {
        if ($line -notmatch '^\|\s*`[^`]+`\s*\|') { continue }
        $cells = @($line.Trim().Trim('|') -split '\|' | ForEach-Object { $_.Trim() })
        $matched += [int]$cells[1]; $disclosed += [int]$cells[2]; $packages++
    }
    $out = New-Object System.Collections.Generic.List[string]
    $dot = [char]0x00B7   # MODULE.md's separator, spelled as a code point so this file stays ASCII (PowerShell 5.1)
    $inExcludedSection = $false; $sectionStart = -1; $declarations = 0
    foreach ($line in $kept) {
        if ($line -match '^\*\*Total: \d+ matched \u00B7 \d+ disclosed\*\* across \d+ package\(s\)\.') {
            $out.Add("**Total: $matched matched $dot $disclosed disclosed** across $packages package(s).")
            foreach ($d in $dropped) {
                $out.Add('')
                $out.Add("``$($d.Path)`` was validated ($($d.Matched) matched $dot $($d.Disclosed) disclosed) and is not packed: $(if ($NoLibrary.Contains($d.Path)) { $NoLibrary[$d.Path] } else { '-ExcludePackage leaves it out of this package' }), so it is not counted above and its proof page is not shipped.")
            }
            continue
        }
        if ($line -match '^## ') {
            if ($inExcludedSection) { $inExcludedSection = $false }
            if ($line -match '^## Excluded declarations') { $inExcludedSection = $true; $sectionStart = $out.Count; $declarations = 0 }
        }
        if ($inExcludedSection -and $line -match '^- `(?<path>[^`]+)`:') {
            if ($droppedPaths -contains $Matches['path']) { continue }
            $declarations++
        }
        $out.Add($line)
    }
    # The excluded-declarations section: recounted, or removed when every entry went with a dropped package.
    if ($sectionStart -ge 0) {
        $end = $sectionStart + 1
        while ($end -lt $out.Count -and $out[$end] -notmatch '^## ') { $end++ }
        if ($declarations -eq 0) {
            $out.RemoveRange($sectionStart, $end - $sectionStart)
            while ($out.Count -and $out[$out.Count - 1].Trim() -eq '') { $out.RemoveAt($out.Count - 1) }
            $out.Add('')
        }
        else {
            for ($i = $sectionStart; $i -lt $end; $i++) {
                $out[$i] = $out[$i] -replace '^\d+ declaration\(s\) were excluded', "$declarations declaration(s) were excluded"
            }
        }
    }
    [pscustomobject]@{ Text = ($out -join $eol); DroppedPages = @($dropped | Where-Object { $_.Page } | ForEach-Object { $_.Page }) }
}

# Why a validated package is no library that a package could carry, for those of -Paths that are none: a command, or a folder that holds
# tests alone (google.golang.org/protobuf has ten). Path -> the reason, for VALIDATION.md.
function Get-NugetgoPackagesWithoutLibrary {
    param([Parameter(Mandatory)][string]$RecurseRoot, [Parameter(Mandatory)][string]$ModuleDir, [Parameter(Mandatory)][string]$ModulePath, [string[]]$Paths = @())
    $why = @{}
    foreach ($path in $Paths) {
        $project = @(Get-ChildItem -LiteralPath (Join-Path (Join-Path $RecurseRoot 'src') $path) -Filter '*.csproj' -File -ErrorAction SilentlyContinue | Where-Object { -not $_.Name.EndsWith('.tests.csproj') })
        if ($project.Count) { if ([System.IO.File]::ReadAllText($project[0].FullName) -match '<OutputType>Exe</OutputType>') { $why[$path] = 'it is a command' }; continue }
        $source = if ($path -ceq $ModulePath) { $ModuleDir } else { Join-Path $ModuleDir $path.Substring($ModulePath.Length + 1) }
        $files = @(Get-ChildItem -LiteralPath $source -Filter '*.go' -File -ErrorAction SilentlyContinue)
        # A Go file with //go:build ignore is a program to run by hand, and no part of the package.
        if ($files.Count -and -not @($files | Where-Object { -not $_.Name.EndsWith('_test.go') -and [System.IO.File]::ReadAllText($_.FullName) -notmatch '(?m)^//go:build ignore\s*$' }).Count) { $why[$path] = 'it holds tests alone' }
    }
    $why
}

# The counts of MODULE.md's rows: path -> Matched, Disclosed, Digest. A folder that holds tests alone has no library and so the digest
# "none", read as '' (google.golang.org/protobuf has ten).
function Get-NugetgoValidatedCounts([string]$ModuleSummary) {
    $rows = @{}
    foreach ($match in [regex]::Matches($ModuleSummary, '(?m)^\| `(?<path>[^`]+)` \| (?<matched>\d+) \| (?<disclosed>\d+) \| (?:`(?<digest>sha256-[0-9a-f]+)`|none) \|')) {
        $rows[$match.Groups['path'].Value] = @{ Matched = [int]$match.Groups['matched'].Value; Disclosed = [int]$match.Groups['disclosed'].Value; Digest = $match.Groups['digest'].Value }
    }
    $rows
}

# The packages that MODULE.md names under "Packages that did not validate", sorted.
function Get-NugetgoUnvalidatedPackages([string]$ModuleSummary) {
    $section = [regex]::Match($ModuleSummary, '(?ms)^## Packages that did not validate\r?\n(?<body>.*?)(?=^## |\z)')
    if (-not $section.Success) { return }
    $named = @([regex]::Matches($section.Groups['body'].Value, '(?m)^- `(?<path>[^`]+)`:') | ForEach-Object { $_.Groups['path'].Value } | Sort-Object)
    if (-not $named.Count) { throw 'REFUSED: MODULE.md has packages that did not validate, and names none' }
    $named
}

<#
.SYNOPSIS
    Whether a package's proof reads its predicted counts. -Want is matched, disclosed. -Alternate (COORD ruling
    2026-10-26, uuid's TestVersion6) is the one other shape a timing-sensitive disclosure can read: @{ Counts; Orphan },
    met only when the record lists exactly that entry as orphaned (-Orphaned, the comparison record's
    orphanedDisclosures names), because a disclosed test that passes counts as matched. Returns @{ Met; Shape }.
#>
function Test-NugetgoPrediction([int[]]$Want, [hashtable]$Alternate, [int]$Matched, [int]$Disclosed, [string[]]$Orphaned = @()) {
    if ($Want -and $Matched -eq $Want[0] -and $Disclosed -eq $Want[1]) { return [pscustomobject]@{ Met = $true; Shape = 'predicted' } }
    if ($Alternate -and $Matched -eq $Alternate.Counts[0] -and $Disclosed -eq $Alternate.Counts[1] -and @($Orphaned) -ccontains $Alternate.Orphan) {
        return [pscustomobject]@{ Met = $true; Shape = "orphaned $($Alternate.Orphan)" }
    }
    [pscustomobject]@{ Met = $false; Shape = $null }
}

<#
.SYNOPSIS
    The import paths among -ImportPaths whose package directory in the module source (-ModuleDir, the module root for
    -ModulePath) holds Go test files: *_test.go in the package's own directory, the predicate the -tests -recurse driver
    uses to choose the packages it validates (mainModulePackagesWithTests).
#>
function Get-NugetgoTestedImportPaths([string]$ModuleDir, [string]$ModulePath, [string[]]$ImportPaths) {
    $tested = New-Object System.Collections.Generic.List[string]
    foreach ($path in @($ImportPaths | Sort-Object -Unique)) {
        if ($path -ceq $ModulePath) { $rel = '' }
        elseif ($path.StartsWith("$ModulePath/", [System.StringComparison]::Ordinal)) { $rel = $path.Substring($ModulePath.Length + 1) }
        else { continue }
        $dir = if ($rel) { Join-Path $ModuleDir $rel } else { $ModuleDir }
        if ((Test-Path -LiteralPath $dir -PathType Container) -and @(Get-ChildItem -LiteralPath $dir -Filter '*_test.go' -File | Where-Object { [System.IO.File]::ReadAllText($_.FullName) -cmatch '(?m)^func (?:Test|Fuzz)\w*\(' }).Count -gt 0) { $tested.Add($path) }
    }
    return $tested.ToArray()
}

# What a module's validation is of: the module, by its version and the checksum of its files; the converter, by its binary and by what it says
# of itself; the go2cs trees it ran on, the standard library, the generator, the converter's source and the module disclosures; how the module
# was converted; the release, the platform and the time limit of the tests; and how these scripts read a run. The input digest of a package
# binds its sources, options, target and converter, and not those trees, so a pack that takes an earlier validation (Invoke-NugetgoRepack.ps1
# -Validated) holds all of these (COORD, 2026-12-31: all the same, or the pack stops). The scripts that pack are not in it: nothing they do
# moves a test's result (COORD, 2027-01-02).
$script:stampTrees = [ordered]@{ Library = 'src/core'; Generator = 'src/gen'; ConverterSource = 'src/go2cs'; Disclosures = 'src/tests/ModuleDisclosures' }

# What counts as validated, matched, disclosed and predicted: Get-NugetgoValidatedCounts, Get-NugetgoUnvalidatedPackages and
# Test-NugetgoPrediction. Raise it with a change of one of them; Test-NugetgoValidationBinding.ps1 holds the two together.
$script:readingVersion = 1

# The go2cs trees of a stamp, as the commit of -Tree has them.
function Get-NugetgoStampTrees([string]$Tree) {
    $trees = [ordered]@{}
    foreach ($name in $script:stampTrees.Keys) {
        $id = git -C $Tree rev-parse --verify --quiet "HEAD:$($script:stampTrees[$name])"
        if ($LASTEXITCODE -or "$id" -cnotmatch '^[0-9a-f]{40}$') { throw "REFUSED: $Tree has no $($script:stampTrees[$name]) in its commit" }
        $trees[$name] = "$id"
    }
    $trees
}

# How a module's row asks for its conversion, in one line: its options, those of its dependencies, and the requirements and the go line that
# are raised in the copy that is converted.
function Get-NugetgoConversionLine([System.Collections.IDictionary]$Row) {
    $raised = $Row['RaisedRequirement']
    @("options $(@($Row['Options'] | Where-Object { $_ }) -join ' ')", "dependencies $(@($Row['DependencyOptions'] | Where-Object { $_ }) -join ' ')",
        "raised $(@(if ($raised) { $raised.Keys | Sort-Object | ForEach-Object { "$_@$($raised[$_])" } }) -join ' ')", "go $($Row['GoLine'])", "own folder $([bool]$Row['OwnFolder'])", "cgo $([bool]$Row['Cgo'])") -join '; '
}

function New-NugetgoValidationStamp {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$Module, [Parameter(Mandatory)][string]$ModuleSum, [Parameter(Mandatory)][System.Collections.IDictionary]$Trees, [Parameter(Mandatory)][string]$Conversion, [Parameter(Mandatory)][string]$Converter,
        [Parameter(Mandatory)][string[]]$ConverterVersion, [Parameter(Mandatory)][string]$Release, [Parameter(Mandatory)][string]$Platform, [string]$TestTimeout)
    [ordered]@{
        Module = $Module; ModuleSum = $ModuleSum; Conversion = $Conversion; Reading = $script:readingVersion
        Library = $Trees.Library; Generator = $Trees.Generator; ConverterSource = $Trees.ConverterSource; Disclosures = $Trees.Disclosures
        Converter = (Get-FileHash -Algorithm SHA256 -LiteralPath $Converter).Hash.ToLowerInvariant(); ConverterVersion = ($ConverterVersion -join ' ')
        Release = $Release; Platform = $Platform; TestTimeout = "$TestTimeout"
    }
}

# Why the validation whose stamp is in -File is not one for -Now. Empty when it is.
function Test-NugetgoValidationStamp {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$File, [Parameter(Mandatory)]$Now)
    if (-not (Test-Path -LiteralPath $File -PathType Leaf)) { return "there is no $(Split-Path -Leaf $File): it is not a run with -Packs none that passed" }
    try { $was = Get-Content -Raw -LiteralPath $File | ConvertFrom-Json -ErrorAction Stop } catch { return "$(Split-Path -Leaf $File) cannot be read: $($_.Exception.Message)" }
    $has = @($was.PSObject.Properties | ForEach-Object { $_.Name })
    foreach ($key in $Now.Keys) {
        if ($has -cnotcontains $key) { "it does not say its $key" }
        elseif ("$($was.$key)" -cne "$($Now[$key])") { "its $key is '$($was.$key)', and this run's is '$($Now[$key])'" }
    }
}

# Why a converter is not the published tool of a release: what `go2cs -version` says of the published one is a clean commit, the record's, and
# the pack's tree has that commit in its history. A converter built by hand says neither. Empty when it is.
function Test-NugetgoPublishedConverter {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string[]]$ConverterVersion, [Parameter(Mandatory)][string]$Tree)
    $say = { param($key) @($ConverterVersion | Where-Object { $_ -clike "$key=*" } | ForEach-Object { $_.Substring($key.Length + 1) })[0] }
    $revision, $modified = (& $say 'vcs.revision'), (& $say 'vcs.modified')
    if ($revision -cnotmatch '^[0-9a-f]{40}$' -or $modified -cne 'false') { return "the converter is not the published tool: it says vcs.revision=$revision, vcs.modified=$modified" }
    $null = git -C $Tree merge-base --is-ancestor $revision HEAD 2>$null
    if ($LASTEXITCODE) { "the converter was built from $revision, which is not in the history of $Tree" }
}

Export-ModuleMember -Function Get-NugetgoUnvalidatedPackages, Get-NugetgoValidatedCounts, Get-NugetgoPackagesWithoutLibrary, Get-NugetgoProofInputDigests, Get-NugetgoProjectInputDigest, Test-NugetgoValidationBinding, Select-NugetgoPackedProof, New-NugetgoValidationStamp, Get-NugetgoStampTrees, Get-NugetgoConversionLine, Test-NugetgoValidationStamp, Test-NugetgoPublishedConverter,
    Test-NugetgoPrediction,
    Get-NugetgoTestedImportPaths
