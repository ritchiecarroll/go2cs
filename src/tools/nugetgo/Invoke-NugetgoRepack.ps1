<#
.SYNOPSIS
    Rebuilds one nugetgo module against a go.* release: docs/NugetgoPublish.md sections 1 and 2, end to end.

.DESCRIPTION
    One module per run, from nugetgo-modules.psd1 (the pack arguments each module was published with, and the counts
    its kit recorded). The steps are the runbook's, in its order:

      1.1  build G once in T (or take -Converter), and refuse unless G's corpus release is -Release
      1.2  G -recurse -tests -test-action all -platforms P -module-disclosures ... SRC VR      (watched for free disk)
      1.3  gate: exit 0, MODULE.md present; every row compared with the kit's counts (the prediction)
      1.4  G -recurse=nuget -nuget-map off -stack-append=on [-provenance] -platforms P SRC PR                 (watched for free disk)
           -provenance when the row's LicenseSpdx asks each modified file to say so (Apache-2.0); the pack refuses
           a PR without it
      1.5  gate: every PR project's GoInputDigest equals its MODULE.md row (the binding)
      2    nugetgo-pack.ps1 for each requested pack (int.1 and/or release), -Converter G, -ClosureVersion -Release;
           the pack writes the package page from the module's parts, pages/<conversion repository>/. For a module without
           parts, -PackageReadme puts the author's page in place first, and the pack rewrites only its fence
      2a   after int.1: the example is taken out of the page it wrote and run with the int.1 package; the release pack
           takes that record. A run.txt beside the parts that holds for this page is used instead
      3    after the release pack: the conversion repository's folder and its README.md, kit/conversion
           (New-NugetgoConversionRepository.ps1)

    A module with no Go tests (its row's NoGoTests, mousetrap) has no VR and no MODULE.md, so 1.2, 1.3 and 1.5 do
    not run (runbook section 1, "A module with no Go tests"). Its rehearsal pack states NoGoTests as
    -UnvalidatedReason; its release pack takes -BehaviorProofDir, the hosted rows run against that rehearsal package
    (runbook section 3), so the release is a second run: -Packs int1 first, then -Packs release -BehaviorProofDir.

    SRC is the module cache directory, never a copy: a copy has no module version, so -module-disclosures would not
    be consulted for it. The packages land in <Work>/kit/nupkg/<role>/<ID>.nupkg with a SHA256SUMS in the form the
    kits and their checksum gate use, and the package README the release pack left in <Work>/kit/nuget/README.md.
    Build output under VR, PR and T/src/core is purged when the run ends, whatever its outcome.

    It refuses to start over an existing -Work, with a conversion of G already running, or below the disk floor,
    and it stops a conversion that takes free disk below -FloorGB. Exit 0 only when every gate passed and every
    count matched the kit's.

.PARAMETER Module
    module@version, a key of nugetgo-modules.psd1 (e.g. golang.org/x/sync@v0.19.0).
.PARAMETER Revision
    B3's fourth part for this package version: 0 for a first publish, then one more for each rebuild of the same
    module version.
.PARAMETER T
    The go2cs worktree at the release record the module is packed against (runbook 0.3). Must be clean.
.PARAMETER Release
    The go.* release (R): the closure the packages reference, and the corpus G must report.
.PARAMETER Work
    A directory that must not exist yet. Everything the run writes goes under it.
.PARAMETER Converter
    G, when already built from T. Without it, G is built into <Work>/bin from T/src/go2cs.
.PARAMETER Platform
    P, the conversion target. Defaults to this host's GOOS/GOARCH.
.PARAMETER Packs
    Which packs to make: int1, release, or both (the default). none stops after section 1, the counts and the bindings: a check of
    the modules against a converter whose packages are not published yet.
.PARAMETER Validated
    The -Work folder of an earlier run of this module with -Packs none, whose validation (1.2) is taken instead of a new one. Section 1
    reads the converter and T alone, so it can be done when the release's tool is public and before every go.* package is listed. The
    earlier run must have passed for the same module files, over the same library, generator, converter source and module disclosures, with
    this converter and these options (its section1.json says so; the commit of T and the scripts that pack may differ), and a
    release pack also asks that the converter is the published tool. Anything else stops the run. 1.3 and 1.5 are read again here.
.PARAMETER TestTimeout
    Passed to -tests as -test-timeout when given; state it beside the proof.
.PARAMETER FloorGB
    Free-disk floor in GB for the watched conversions. Default 10.
.PARAMETER PackageReadme
    The author's package README (docs/NugetgoPublish.md, "Customizing the package page"): a fenced generated block,
    which the pack fills, and the author's text outside it. Refused for a module with parts in pages/, whose page is
    written from them.
.PARAMETER ExampleRun
    The record of the example's run, for a release pack without its rehearsal in the same call.
.PARAMETER ThirdPartyPackage
    For a module that requires other nugetgo modules (cobra): '<module>=<nuget-id>@<package-version>', one per
    module, passed to the pack, which makes each a NuGet dependency. Under pwsh -File, pass them comma-joined in one
    argument; the driver splits them.
.PARAMETER Feed
    The pack's single restore source. nuget.org by default; a local folder when it must hold release candidates that
    are not published yet, beside the go.* release they were packed against.
.PARAMETER BehaviorProofDir
    For a module with no Go tests: the directory of its hosted behavior rows (<rid>.md, one per shipped RID), run
    against this module's rehearsal package. Required for its release pack; refused for a module with Go tests, whose
    proof is the test comparison.
.PARAMETER Zig
    For a cgo module (its row's Cgo): the pinned zig (.github/cgo-toolchain.ps1). It compiles the module's C for the proof, for Go's
    side of it, for the conversion and for every platform of the package. Refused for any other module.
.PARAMETER ApiCompatSuppressions
    A same-floor deliberate break: the CompatibilitySuppressions.xml file passed to the pack, which lists each member
    the revision removes from its previous revision's surface (an announced break). A previous revision built below
    the break floor needs none: the pack reports it and does not compare it.
.PARAMETER ConversionReadme
    A root README written by hand, as it will be committed at nuget-<PV>: a local file, which the pack checks. For a module
    with parts the README is written after the release pack, and this is not needed.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Module,
    [Parameter(Mandatory)][int]$Revision,
    [Parameter(Mandatory)][string]$T,
    [Parameter(Mandatory)][string]$Release,
    [Parameter(Mandatory)][string]$Work,
    [string]$Converter,
    [string]$Platform,
    [ValidateSet('int1', 'release', 'none')][string[]]$Packs = @('int1', 'release'),
    [string]$Validated,
    [string]$TestTimeout,
    [int]$FloorGB = 10,
    [string]$PackageReadme,
    [string[]]$ThirdPartyPackage = @(),
    [string]$Feed = 'https://api.nuget.org/v3/index.json',
    [string]$ConversionReadme,
    [string]$ExampleRun,
    [string]$BehaviorProofDir,
    [string]$Zig,
    [string]$ApiCompatSuppressions,
    [string]$ModulesFile = (Join-Path $PSScriptRoot 'nugetgo-modules.psd1')
)

$ErrorActionPreference = 'Stop'
function Refuse([string]$why) { throw "REFUSED: $why" }
Import-Module (Join-Path $PSScriptRoot 'NugetgoValidationBinding.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoLicense.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoSelfDescription.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoPages.psm1') -Force
# Under pwsh -File a list arrives as one comma-joined string (Split-NugetgoListArgument in the pack does the same).
$ThirdPartyPackage = @($ThirdPartyPackage | ForEach-Object { "$_" -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
function Say([string]$line) { Write-Host $line }

if ($PSVersionTable.PSVersion.Major -lt 7) { Refuse "PowerShell $($PSVersionTable.PSVersion) is not 7.x: start pwsh 7 and run again" }
if ($Release -notmatch '^(\d+)\.(\d+)\.(\d+)\.(\d+)$') { Refuse "-Release '$Release' is not a four-part go.* release" }
$goWant = "go$($Matches[1]).$($Matches[2]).$($Matches[3])"

if ($PackageReadme -and -not (Test-Path -LiteralPath $PackageReadme -PathType Leaf)) { Refuse "-PackageReadme $PackageReadme is not a file" }
if ($PackageReadme) { $PackageReadme = (Resolve-Path -LiteralPath $PackageReadme).Path }
if ($ApiCompatSuppressions -and -not (Test-Path -LiteralPath $ApiCompatSuppressions -PathType Leaf)) { Refuse "-ApiCompatSuppressions $ApiCompatSuppressions is not a file" }
if ($ApiCompatSuppressions) { $ApiCompatSuppressions = (Resolve-Path -LiteralPath $ApiCompatSuppressions).Path }
$table = Import-PowerShellDataFile -LiteralPath $ModulesFile
if (-not $table.ContainsKey($Module)) { Refuse "$Module is not in $ModulesFile ($($table.Keys -join ', '))" }
$row = $table[$Module]
if ($row.Cgo) {
    Import-Module (Join-Path $PSScriptRoot 'NugetgoCgo.psm1') -Force
    if (-not $Zig) { Refuse "$Module is a cgo module: -Zig names the pinned zig its C is compiled with (.github/cgo-toolchain.ps1)" }
    $zigProblem = Test-NugetgoCgoZig -Zig $Zig
    if ($zigProblem) { Refuse $zigProblem }
    $Zig = (Resolve-Path -LiteralPath $Zig).Path
} elseif ($Zig) { Refuse "-Zig: $Module is not a cgo module (its row has no Cgo)" }
$modPath, $goVersion = $Module -split '@', 2
# The hand-written parts of the module's pages, in T as the pack reads them. Refused here, before the long steps.
$parts = Join-Path $T "src/tools/nugetgo/pages/$($row.RepositoryUrl.TrimEnd('/').Split('/')[-1])"
if (Test-Path -LiteralPath $parts -PathType Container) {
    if ($PackageReadme) { Refuse "-PackageReadme: the page of $Module is written from $parts" }
    $partReasons = @((Read-NugetgoPageParts $parts).Reasons)
    if ($partReasons.Count) { Refuse "the page parts of ${Module}: $($partReasons -join '; ')" }
}
elseif ($Packs -contains 'release') { Refuse "no page parts in ${parts}: a release needs page.psd1, program.txt and output.txt (NugetgoPages.psm1)" }
else { $parts = '' }
if ($ExampleRun) { $ExampleRun = (Resolve-Path -LiteralPath $ExampleRun).Path }
elseif ($parts -and $Packs -contains 'release' -and $Packs -notcontains 'int1' -and -not (Test-Path -LiteralPath (Join-Path $parts 'run.txt'))) { Refuse '-ExampleRun: a release pack without its rehearsal needs the record of the example''s run, the rehearsal''s kit/example-run.txt' }
# A module with no Go tests: NoGoTests is the reason its rehearsal states, and its release needs the hosted rows.
$noGoTests = [string]$row.NoGoTests
# The nugetgo packages this module's package depends on: -ThirdPartyPackage, or the row's own list.
if (-not $ThirdPartyPackage.Count -and $row.ThirdPartyPackage) { $ThirdPartyPackage = @($row.ThirdPartyPackage) }
if ($BehaviorProofDir -and -not $noGoTests) { Refuse "-BehaviorProofDir: $Module has Go tests, and its proof is the test comparison" }
if ($noGoTests -and $Packs -contains 'release') {
    if (-not $BehaviorProofDir) { Refuse "$Module has no Go tests: its release pack needs -BehaviorProofDir, the hosted rows run against its rehearsal package (pack -Packs int1 first)" }
    if (-not (Test-Path -LiteralPath $BehaviorProofDir -PathType Container)) { Refuse "-BehaviorProofDir $BehaviorProofDir is not a directory" }
    $BehaviorProofDir = (Resolve-Path -LiteralPath $BehaviorProofDir).Path
}

$T = (Resolve-Path -LiteralPath $T).Path
$top = git -C $T rev-parse --show-toplevel 2>$null
if ($LASTEXITCODE -or -not $top) { Refuse "$T is not a git worktree" }
$dirty = @(git -C $T status --porcelain)
if ($dirty.Count) { Refuse "$T has $($dirty.Count) uncommitted change(s): the input digests would not name a commit" }
$tHead = git -C $T rev-parse HEAD

if (Test-Path -LiteralPath $Work) { Refuse "$Work exists: every run starts from a fresh root" }

$goVer = (go version) -split ' ' | Select-Object -Index 2
if ($goVer -ne $goWant) { Refuse "go is $goVer; release $Release needs $goWant first on PATH (GOTOOLCHAIN=local)" }
$dotnetVer = dotnet --version
if ($dotnetVer -notlike '10.*') { Refuse "dotnet is $dotnetVer; the packs need the .NET 10 SDK first on PATH" }

if (-not $Platform) {
    $os = if ($IsWindows) { 'windows' } elseif ($IsMacOS) { 'darwin' } else { 'linux' }
    $arch = if ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq 'Arm64') { 'arm64' } else { 'amd64' }
    $Platform = "$os/$arch"
}

# A cgo module is proved, converted and packed with one C compiler: the input digest holds what it says of the C, so the pack's own
# conversion would not reproduce one made with another. Go's side of the proof builds its C with it too.
$cgoArgs = @()
if ($row.Cgo) {
    $env:CC = Get-NugetgoCgoCompiler -Zig $Zig -Flavor $Platform; $env:CGO_ENABLED = '1'; $env:SOURCE_DATE_EPOCH = Get-NugetgoCgoSourceDate; $cgoArgs = @('-cgo')
}

function Get-FreeBytes { [IO.DriveInfo]::new([IO.Path]::GetPathRoot((Resolve-Path -LiteralPath $Work).Path)).AvailableFreeSpace }
New-Item -ItemType Directory -Path $Work | Out-Null
$Work = (Resolve-Path -LiteralPath $Work).Path
$floor = [int64]$FloorGB * 1GB
$free0 = Get-FreeBytes
if ($free0 -lt $floor) { Refuse ("free disk {0:N1} GB is below the {1} GB floor" -f ($free0 / 1GB), $FloorGB) }
$script:minFree = $free0

# 1.1 G, built once, and the corpus it was built for.
$exe = if ($IsWindows) { '.exe' } else { '' }
if ($Converter) {
    $G = (Resolve-Path -LiteralPath $Converter).Path
} else {
    $G = Join-Path $Work "bin/go2cs$exe"
    Push-Location (Join-Path $T 'src/go2cs')
    # A release build (-X main.releaseBuild=true): G reports the corpus release T records, which the check below holds.
    try { go build -ldflags '-X main.releaseBuild=true' -o $G . ; if ($LASTEXITCODE) { Refuse "go build of G exited $LASTEXITCODE" } } finally { Pop-Location }
}
$gVersion = @(& $G -version)
$gRelease = ($gVersion | Where-Object { $_ -like 'go2cs.release=*' }) -replace '^go2cs\.release=', ''
if ($gRelease -ne $Release) { Refuse "G reports go2cs.release=$gRelease, not ${Release}: T is not the $Release record" }
$alive = @(Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $G })
if ($alive.Count) { Refuse "a conversion by $G is already running (pid $($alive[0].Id))" }

Say "module   $Module  rev $Revision  release $Release  platform $Platform"
Say "T        $tHead (clean)"
Say "G        $($gVersion -join ' ')"
Say "tools    go $goVer, dotnet $dotnetVer, pwsh $($PSVersionTable.PSVersion)"

$SRC = (go mod download -json $Module | ConvertFrom-Json).Dir
if (-not $SRC -or -not (Test-Path -LiteralPath $SRC)) { Refuse "go mod download $Module gave no module directory" }
Say "SRC      the module cache directory of $Module"
# What a validation is of (NugetgoValidationBinding.psm1). An earlier one is taken only when all of it is the same; anything else stops here.
$source = go mod download -json $Module | ConvertFrom-Json
$stamp = New-NugetgoValidationStamp -Module $Module -ModuleSum $source.Sum -Trees (Get-NugetgoStampTrees $T) -Conversion (Get-NugetgoConversionLine $row) -Converter $G -ConverterVersion $gVersion -Release $Release -Platform $Platform -TestTimeout "$TestTimeout"
if ($Validated) {
    if ($noGoTests) { Refuse "-Validated: $Module has no Go tests" }
    $reasons = @(Test-NugetgoValidationStamp -File (Join-Path $Validated 'section1.json') -Now $stamp)
    if ($Packs -contains 'release') { $reasons += @(Test-NugetgoPublishedConverter -ConverterVersion $gVersion -Tree $T) }
    if ($reasons.Count) { Refuse "-Validated ${Validated}: $($reasons -join '; ')" }
}
$disclosures = @('-module-disclosures', (Join-Path $T 'src/tests/ModuleDisclosures'))
# RaisedRequirement: the module is converted, tested and packed from a copy with these requirements raised. The copy is in
# a folder of the module's own name, not NAME@VERSION: zap's tests look for zap/config_test.go in a caller's path, and
# four fail in Go itself in the module cache. Such a folder names no version, so no disclosure can be read for it. OwnFolder
# asks for the copy alone, with nothing raised.
if ($row.RaisedRequirement -or $row.OwnFolder) {
    $escaped = [regex]::Replace($modPath, '[A-Z]', { param($m) '!' + $m.Value.ToLowerInvariant() })
    if (Test-Path -LiteralPath (Join-Path $T "src/tests/ModuleDisclosures/$escaped@$goVersion")) { Refuse "$Module has disclosures and is taken from a copy: a copy of a module names no version to read them for" }
    $disclosures = @()
    $copy = Join-Path $Work "source/$modPath"
    New-Item -ItemType Directory -Force -Path (Split-Path $copy) | Out-Null
    Copy-Item -LiteralPath $SRC -Destination $copy -Recurse
    if (-not $IsWindows) { chmod -R u+w $copy } else { Get-ChildItem -LiteralPath $copy -Recurse -File | ForEach-Object { $_.IsReadOnly = $false } }
    if (-not $row.RaisedRequirement) { Say 'SRC      a copy in a folder of the module''s own name, nothing changed' }
    if ($row.GoLine) {
        $was = [regex]::Match([IO.File]::ReadAllText((Join-Path $copy 'go.mod')), '(?m)^go (\S+)').Groups[1].Value
        if (-not $row.RaisedRequirement -or -not $was -or [version]$was -ge [version]$row.GoLine) { Refuse "GoLine $($row.GoLine) raises nothing: the module's go line is '$was'" }
        go mod edit "-go=$($row.GoLine)" (Join-Path $copy 'go.mod'); if ($LASTEXITCODE) { Refuse "go mod edit -go=$($row.GoLine) exited $LASTEXITCODE" }
        Say "SRC      a copy: its go line raised from $was to $($row.GoLine)"
    }
    foreach ($dependency in @($row.RaisedRequirement.Keys | Where-Object { $_ } | Sort-Object)) {
        $version = $row.RaisedRequirement[$dependency]
        $got = go mod download -json "$dependency@$version" | ConvertFrom-Json
        if (-not $got.Sum) { Refuse "go mod download $dependency@$version gave no sum" }
        $old = Set-NugetgoRaisedRequirement -ModuleDir $copy -Dependency $dependency -Version $version -Sum $got.Sum -GoModSum $got.GoModSum
        Say "SRC      a copy: its requirement of $dependency raised from $old to $version"
    }
    $SRC = $copy
}

# Start-Process does not quote the elements of an -ArgumentList array, so an argument holding a space (an upstream
# holder, a Windows profile path) would split. Every argument is passed double-quoted in one string instead, which
# .NET parses back into the same argv on every OS.
function Join-Argv([string[]]$argv) { ($argv | ForEach-Object { '"' + (($_ -replace '(\\*)"', '$1$1\"') -replace '(\\+)$', '$1$1') + '"' }) -join ' ' }

function Read-NuspecMetadata([string]$nupkg) {
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [IO.Compression.ZipFile]::OpenRead($nupkg)
    try {
        $entry = $zip.Entries | Where-Object { $_.FullName -like '*.nuspec' } | Select-Object -First 1
        $reader = [IO.StreamReader]::new($entry.Open())
        try { ([xml]$reader.ReadToEnd()).package.metadata } finally { $reader.Dispose() }
    } finally { $zip.Dispose() }
}

# A conversion run as a child, watched for free disk. Output goes to <log>.out / <log>.err.
function Invoke-Watched([string]$label, [string[]]$argv, [string]$log) {
    $start = Get-Date
    $p = Start-Process -FilePath $G -ArgumentList (Join-Argv $argv) -NoNewWindow -PassThru `
        -RedirectStandardOutput "$log.out" -RedirectStandardError "$log.err"
    while (-not $p.HasExited) {
        $f = Get-FreeBytes
        if ($f -lt $script:minFree) { $script:minFree = $f }
        if ($f -lt $floor) {
            Stop-Process -Id $p.Id -Force
            $p.WaitForExit()
            Refuse ("{0}: free disk {1:N1} GB fell below the {2} GB floor; pid {3} stopped" -f $label, ($f / 1GB), $FloorGB, $p.Id)
        }
        Start-Sleep -Seconds 10
    }
    $p.WaitForExit()
    Say ("{0,-8} rc {1}  {2:N0} s" -f $label, $p.ExitCode, ((Get-Date) - $start).TotalSeconds)
    return $p.ExitCode
}

$failures = [Collections.Generic.List[string]]::new()
$VR = Join-Path $Work 'VR'
$PR = Join-Path $Work 'PR'
try {
    $rows = @{}
    if ($noGoTests) {
        Say "1.2-1.3  not run: $noGoTests"
    } else {
        # 1.2 and 1.3: the proof, and the prediction.
        if ($Validated) {
            Copy-Item -LiteralPath (Join-Path $Validated 'VR') -Destination $VR -Recurse
            Say 'VR       of the earlier run, over the same library, generator and disclosures, and with this G'
            $rc = 0
        }
        $vrArgs = @('-recurse', '-tests', '-test-action', 'all', '-platforms', $Platform, '-go2cspath', (Join-Path $T 'src')) + $cgoArgs + $disclosures + @(@($row.Options) + @($row.DependencyOptions) | Where-Object { $_ })
        if ($TestTimeout) { $vrArgs += @('-test-timeout', $TestTimeout) }
        if (-not $Validated) { $rc = Invoke-Watched 'VR' ($vrArgs + @($SRC, $VR)) (Join-Path $Work 'VR') }
        $moduleMd = Join-Path $VR "validation/$modPath/MODULE.md"
        if (-not (Test-Path -LiteralPath $moduleMd)) { Refuse "1.3: $moduleMd was not written" }
        # Unvalidated: the packages whose tests are known not to validate. The package leaves each of them out, and the run names no other.
        $unvalidated = @(Get-NugetgoUnvalidatedPackages ([IO.File]::ReadAllText($moduleMd)))
        $shipped = @($row.Unvalidated | Where-Object { $_ -and @($row.ExcludePackage) -cnotcontains $_ })
        if ($shipped.Count) { Refuse "the row's Unvalidated names $($shipped -join ', '), which ExcludePackage does not leave out" }
        $expected = (@($row.Unvalidated | Where-Object { $_ } | Sort-Object) -join ', '); $read = ($unvalidated | Sort-Object) -join ', '
        if ($read -cne $expected) { $failures.Add("1.2: these packages did not validate: $(if ($read) { $read } else { 'none' }). The row expects: $(if ($expected) { $expected } else { 'none' })") }
        elseif ($rc -and -not $unvalidated.Count) { $failures.Add("1.2: -tests exited $rc, and MODULE.md names no package that did not validate") }
        elseif ($unvalidated.Count) { Say "1.2      -tests exited ${rc}: $read did not validate, as the row says, and the package leaves it out" }
        $rows = Get-NugetgoValidatedCounts ([IO.File]::ReadAllText($moduleMd))
        Say 'PREDICTION (the kit''s counts; a re-pack moves the digests, never the counts)'
        foreach ($pkg in ($row.Expect.Keys + $rows.Keys | Sort-Object -Unique)) {
            $want = $row.Expect[$pkg]
            $got = $rows[$pkg]
            # A timing-sensitive disclosure's other shape (ExpectOrphaned): the record must list that entry as orphaned.
            $alternate = if ($row.ExpectOrphaned) { $row.ExpectOrphaned[$pkg] } else { $null }
            $orphaned = @()
            $record = Join-Path $VR "src/$pkg/go2cs_test_comparison.json"
            if ($alternate -and (Test-Path -LiteralPath $record)) {
                $orphaned = @((Get-Content -Raw -LiteralPath $record | ConvertFrom-Json).orphanedDisclosures | Where-Object { $_ } | ForEach-Object { $_.name })
            }
            $wantText = if ($want) { "$($want[0]) + $($want[1])$(if ($alternate) { " or $($alternate.Counts[0]) + $($alternate.Counts[1]) with $($alternate.Orphan) orphaned" })" } else { 'no row' }
            $gotText = if ($got) { "$($got.Matched) + $($got.Disclosed)$(if ($orphaned) { " (orphaned: $($orphaned -join ', '))" })" } else { 'no row' }
            $prediction = if ($want -and $got) { Test-NugetgoPrediction -Want $want -Alternate $alternate -Matched $got.Matched -Disclosed $got.Disclosed -Orphaned $orphaned } else { $null }
            $met = $prediction -and $prediction.Met
            Say ("  {0,-6} {1}: predicted {2}, read {3}" -f $(if ($met) { 'MET' } else { 'MISSED' }), $pkg, $wantText, $gotText)
            if (-not $met) { $failures.Add("1.3: $pkg predicted $wantText, read $gotText") }
        }
    }

    # 1.4 and 1.5: the pack's input, and the binding.
    # A license that asks each modified file to carry a notice that it was changed (Apache-2.0 section 4(b)) gets
    # go2cs's -provenance notice in every converted file; the pack refuses a PR without it.
    $provenanceArgs = @(if (Test-NugetgoProvenanceLicense $row.LicenseSpdx) { '-provenance' })
    # -stack-append=on packs the emission 1.2 validated (-tests resolves it on, -recurse=nuget off); 1.5 binds the two by
    # GoInputDigest, which records the mode (owner ruling, 2026-11-24).
    # -nuget-map off: a module that this one needs is converted beside it, and the pack makes the dependency of it. With the registry's map it
    # would come as a package as soon as one is public for this release, and what is packed would hang on the day.
    $rc = Invoke-Watched 'PR' (@('-recurse=nuget', '-nuget-map', 'off', '-stack-append=on') + $provenanceArgs + @('-platforms', $Platform, '-go2cspath', (Join-Path $T 'src')) + $cgoArgs + @(@($row.Options) + @($row.DependencyOptions) | Where-Object { $_ }) + @($SRC, $PR)) (Join-Path $Work 'PR')
    if ($rc) { Refuse "1.4: -recurse=nuget exited $rc" }
    $prModule = Join-Path $PR "src/$modPath"
    $excluded = @($row.ExcludePackage)
    # 1.5 binds each project to its MODULE.md row; a module with no Go tests has none.
    if ($noGoTests) { Say "1.5      not run: no MODULE.md to bind" }
    else {
        foreach ($proj in Get-ChildItem -LiteralPath $prModule -Recurse -Filter '*.csproj' | Where-Object { $_.FullName -notmatch '[\\/](bin|obj)[\\/]' }) {
            $rel = [IO.Path]::GetRelativePath((Join-Path $PR 'src'), $proj.DirectoryName) -replace '\\', '/'
            $digest = ([regex]::Match((Get-Content -Raw -LiteralPath $proj.FullName), '<GoInputDigest>([^<]+)</GoInputDigest>')).Groups[1].Value
            if (-not $rows.ContainsKey($rel)) {
                $why = if ($excluded -contains $rel) { 'excluded by the kit' } else { 'no MODULE.md row (untested, or the pack drops it)' }
                Say "  binding  $rel  $why"
                continue
            }
            $ok = $digest -eq $rows[$rel].Digest
            Say ("  binding  {0}  {1}" -f $rel, $(if ($ok) { 'equal' } else { "DIFFERS: PR $digest, MODULE.md $($rows[$rel].Digest)" }))
            if (-not $ok) { $failures.Add("1.5: $rel input digest differs from MODULE.md") }
        }
    }
    if ($failures.Count) { Refuse "section 1 failed; no pack made:`n  $($failures -join "`n  ")" }

    if ($Packs -contains 'none') {
        # Last, so that it stands for a section 1 that passed.
        Set-Content -LiteralPath (Join-Path $Work 'section1.json') -Value ($stamp | ConvertTo-Json)
        Say ("min free during run: {0:N1} GB" -f ($script:minFree / 1GB))
        Say 'DONE: section 1 only, no pack: every count matched the kit''s.'
        return
    }

    # 2: the packs. The author's package README goes in place first: the pack rewrites only its fence.
    $packageReadmePath = Join-Path $prModule 'nuget/README.md'
    if ($PackageReadme) {
        New-Item -ItemType Directory -Force -Path (Split-Path $packageReadmePath) | Out-Null
        Copy-Item -LiteralPath $PackageReadme -Destination $packageReadmePath -Force
        Say "package README  the author's, put in place"
    }
    $readme = $null
    if ($ConversionReadme) {
        $readme = (Resolve-Path -LiteralPath $ConversionReadme).Path
        Say "readme   $readme"
    }
    # The pack runs in a child pwsh 7: the one on PATH. Not this process's own path, which is `dotnet` when pwsh is
    # installed as a .NET global tool (the i7's and the cloud lanes' layout).
    $pwsh = (Get-Command pwsh -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1).Source
    if (-not $pwsh) { Refuse 'no pwsh on PATH for the pack child' }
    $kitDir = Join-Path $Work 'kit/nupkg'
    $sums = [Collections.Generic.List[string]]::new()
    foreach ($pack in $Packs) {
        $packArgs = @('-NoProfile', '-NonInteractive', '-File', (Join-Path $T 'src/tools/nugetgo/nugetgo-pack.ps1'),
            '-ModulePath', $modPath, '-GoVersion', $goVersion, '-Revision', $Revision, '-RecurseRoot', $PR,
            '-ClosureVersion', $Release,
            '-Feed', $Feed, '-OutDir', (Join-Path $Work "out-$pack"),
            '-Scratch', (Join-Path $Work "scratch-$pack"), '-RepositoryUrl', $row.RepositoryUrl, '-Upstream', $row.Upstream,
            '-LicenseSpdx', $row.LicenseSpdx, '-Converter', $G)
        # The proof: the test comparison, or for a module with no Go tests its reason (rehearsal) or its rows (release).
        $packArgs += if (-not $noGoTests) { @('-ValidationDir', (Join-Path $VR "validation/$modPath")) }
                     elseif ($pack -eq 'int1') { @('-UnvalidatedReason', $noGoTests) }
                     else { @('-BehaviorProofDir', $BehaviorProofDir) }
        if ($row.RaisedRequirement -or $row.OwnFolder) { $packArgs += @('-ModuleSource', $SRC) }
        if ($row.Cgo) { $packArgs += @('-Cgo', '-Zig', $Zig) }
        if ($row.UpstreamPublishes) { $packArgs += '-UpstreamPublishes' }
        if ($row.DependencyOptions) { $packArgs += @('-DependencyOptions', ($row.DependencyOptions -join ' ')) }
        if ($row.Options) { $packArgs += @('-Options', ($row.Options -join ' ')) }
        # A license with no Copyright line (cobra): the row states the holder, one of the module's source-header lines.
        if ($row.Copyright) { $packArgs += @('-Copyright', $row.Copyright) }
        if ($readme) { $packArgs += @('-ConversionReadme', $readme) }
        if ($ExampleRun -and $pack -ne 'int1') { $packArgs += @('-ExampleRun', $ExampleRun) }
        # pwsh -File binds a repeated parameter as an error: each list goes once, comma-joined, and the pack splits it.
        if ($excluded) { $packArgs += @('-ExcludePackage', ($excluded -join ',')) }
        if ($ThirdPartyPackage) { $packArgs += @('-ThirdPartyPackage', ($ThirdPartyPackage -join ',')) }
        if ($ApiCompatSuppressions) { $packArgs += @('-ApiCompatSuppressions', $ApiCompatSuppressions) }
        $packArgs += if ($pack -eq 'int1') { @('-RehearsalSuffix', 'int.1') } else { @('-Release') }
        # The rehearsal's conversions and builds have served when the release pack begins: 1.7 GB for protobuf, and the release pack makes 1.3 GB of its own.
        $rehearsed = Join-Path $Work 'scratch-int1'
        if ($pack -ne 'int1' -and (Test-Path -LiteralPath $rehearsed)) { Remove-Item -LiteralPath $rehearsed -Recurse -Force }
        $start = Get-Date
        $p = Start-Process -FilePath $pwsh -ArgumentList (Join-Argv $packArgs) -NoNewWindow -PassThru -Wait `
            -RedirectStandardOutput (Join-Path $Work "pack-$pack.out") -RedirectStandardError (Join-Path $Work "pack-$pack.err")
        Say ("pack {0,-7} rc {1}  {2:N0} s" -f $pack, $p.ExitCode, ((Get-Date) - $start).TotalSeconds)
        if ($p.ExitCode) { Refuse "the $pack pack exited $($p.ExitCode): see pack-$pack.out" }
        $nupkg = @(Get-ChildItem -LiteralPath (Join-Path $Work "out-$pack") -Filter '*.nupkg')
        if ($nupkg.Count -ne 1) { Refuse "the $pack pack wrote $($nupkg.Count) nupkg files, not 1" }
        $role = if ($pack -eq 'int1') { 'int.1' } else { 'release' }
        $id = Read-NuspecMetadata $nupkg[0].FullName
        New-Item -ItemType Directory -Force -Path (Join-Path $kitDir $role) | Out-Null
        $dest = Join-Path $kitDir "$role/$($id.id).nupkg"
        Copy-Item -LiteralPath $nupkg[0].FullName -Destination $dest
        $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $dest).Hash.ToLowerInvariant()
        $sums.Add("$hash  $role/$($id.id).nupkg")
        Say "  $role  $($id.id) $($id.version)  sha256 $hash"
        # 2a: the example, out of the page this pack wrote, with the package it made.
        if ($pack -eq 'int1' -and $parts -and -not $ExampleRun) {
            $page = [IO.File]::ReadAllText($packageReadmePath); $record = Join-Path $parts 'run.txt'
            if ((Test-Path -LiteralPath $record) -and -not @(Test-NugetgoExampleRun $page $record).Count) { Say "  example  the record beside its parts holds for this page" }
            else {
                $record = Join-Path $Work 'kit/example-run.txt'
                & $pwsh -NoProfile -NonInteractive -File (Join-Path $T 'src/tools/nugetgo/Invoke-NugetgoPageExample.ps1') -Page $packageReadmePath -Id $id.id -Version $id.version `
                    -Feed (@((Join-Path $Work "out-$pack"), $Feed) -join ',') -Record $record | ForEach-Object { Say "  example  $_" }
                if ($LASTEXITCODE) { Refuse "the example of $Module's page did not run as the page shows it" }
            }
            $ExampleRun = $record
        }
    }
    Set-Content -LiteralPath (Join-Path $kitDir 'SHA256SUMS') -Value $sums
    # The package README as the last pack left it: the file the conversion commit carries (runbook 4.5).
    if (Test-Path -LiteralPath $packageReadmePath) {
        $kitReadme = Join-Path $Work 'kit/nuget/README.md'
        New-Item -ItemType Directory -Force -Path (Split-Path $kitReadme) | Out-Null
        Copy-Item -LiteralPath $packageReadmePath -Destination $kitReadme
        Say "package README  kit/nuget/README.md"
    }
    # 3: the conversion repository's folder, with its README.
    if ($Packs -contains 'release') {
        $releaseKit = Join-Path $kitDir 'release'
        $folderArgs = @('-Module', $Module, '-Package', @(Get-ChildItem -LiteralPath $releaseKit -Filter '*.nupkg')[0].FullName, '-RecurseRoot', $PR,
            '-Flavors', (Join-Path $Work 'scratch-release/flavors'), '-Folder', (Join-Path $Work 'kit/conversion'), '-Commit', $tHead, '-SdkVersion', $dotnetVer)
        if ($ExampleRun) { $folderArgs += @('-ExampleRun', $ExampleRun) }
        & $pwsh -NoProfile -NonInteractive -File (Join-Path $T 'src/tools/nugetgo/New-NugetgoConversionRepository.ps1') @folderArgs | ForEach-Object { Say "conversion  $_" }
        if ($LASTEXITCODE) { Refuse "the conversion repository's folder is not complete" }
    }
    Say ("min free during run: {0:N1} GB" -f ($script:minFree / 1GB))
    Say 'DONE: every gate passed and every count matched the kit''s.'
} finally {
    foreach ($root in @($VR, $PR, (Join-Path $T 'src/core'))) {
        if (Test-Path -LiteralPath $root) {
            Get-ChildItem -LiteralPath $root -Recurse -Directory -Force -ErrorAction SilentlyContinue |
                Where-Object { $_.Name -in 'bin', 'obj' } | Sort-Object { $_.FullName.Length } -Descending |
                ForEach-Object { if (Test-Path -LiteralPath $_.FullName) { Remove-Item -LiteralPath $_.FullName -Recurse -Force } }
        }
    }
    $after = @(git -C $T status --porcelain)
    if ($after.Count) { Write-Warning "T has $($after.Count) change(s) after the run's purge: read them before the next run" }
}
