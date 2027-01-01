#Requires -Version 7
<#
.SYNOPSIS
    Gate for the go.* packages' symbol files: a NuGet consumer's STD frames resolve to their Go file:line.

.DESCRIPTION
    Restores the PackageSymbols fixture from ONE feed into a FRESH package cache. The program prints the first go.sort
    frame above a sort.Slice comparator as the converted runtime resolves it (runtime.Caller), which reads the frame's
    file:line from go.sort's .pdb beside the application: "slice.go:<n>" or "zsortfunc.go:<n>" with the symbols, "none"
    without. Arms:

      RUN        `dotnet run`: the frame resolves, and every go.* assembly in the build output has its .pdb beside it with
                 the matching debug id, and so has every go.* assembly under runtimes/<this platform>/, which are the
                 ones that run of a platform-split package (J420: only lib/'s Windows .pdb was there).
      PUBLISH    a single-file, self-contained publish for the host's RID into ONE folder, twice with nothing changed
                 between: the frame resolves after both (the second leans on go.lib.symbols.targets).
      FDD        a framework-dependent publish that is not single-file: the frame resolves, the .pdb match as in RUN. It
                 names the platform, so its folder holds one build of each package, and RUN must have given the
                 frame of os.Expand the same line, through runtime.CallersFrames and in the text of a panic.
      OFF        `dotnet run` with -p:GoCopyPackageSymbols=false: today's output, the frame "none" and no go.* .pdb
                 beside the application -- the off switch, and the proof the arms above can fail.
      AOT        (-Aot or -AotOnly; needs the ILCompiler packages and the platform's native toolchain) a Native AOT
                 publish of this consumer, which sets no trim mode of its own, RUNS: exit 0 and its PACKAGE-SYMBOLS line
                 (the value printed, not judged), and its STRUCTURAL-ASSERT line reading false, then true (judged:
                 two type assertions settled from the method set, as Go answers them), its GENERIC-ASSERT line
                 reading true, false, then a panic (judged: assertions to an instantiated generic interface, whose
                 object shell Native AOT compiles from the interface's own builder field), and its .ilc.rsp naming
                 method-body folding "none" (judged: go.lib's fold-off default reaches a package consumer that sets no
                 fold property; a pack made before that default reads "generic"), and no native debug symbols (judged:
                 go.lib's default leaves -g off the .ilc.rsp, and no PackageSymbols.pdb (Windows) or .dbg (Linux) in
                 the output; a pack made before that default reads -g and leaves the file; on macOS the SDK writes a
                 .dSYM whatever the setting, so it is printed, not judged), and a second publish with
                 -p:NativeDebugSymbols=true keeping them (judged: -g on its .ilc.rsp, and the .pdb or .dbg in its
                 output on Windows and Linux), and concurrent garbage collection off (judged: the .ilc.rsp reads
                 --runtimeknob:System.GC.Concurrent=false although a runtimeconfig.template.json beside it writes
                 false, which Native AOT never reads; and true in the second publish, which also sets
                 -p:ConcurrentGarbageCollection=true), and a JIT build with -p:PublishAot=true writing no
                 System.GC.Concurrent key into its runtimeconfig.json (judged: the default is the ILC compile's
                 alone); the publish wall time and the .pdb it leaves are printed. Under
                 go.lib's TrimMode=partial the publish compiles every referenced go.* assembly whole, so it is long:
                 release-smoke leaves it out and the os-matrix aot-smoke stage runs it alone (-AotOnly).

    Exit 0 only when every arm reads as expected. Against a feed whose packages ship no .pdb (the published 1.24.13.4
    shape) RUN, PUBLISH and FDD fail: that is the gate's red. Nothing outside a temporary work directory is written.

.PARAMETER Version
    The go.* package version to restore (the fixture's GoPackageVersion).

.PARAMETER Source
    The feed: a local folder of .nupkg files (a pack rehearsal's output) or a URL. Default nuget.org.

.PARAMETER FallbackFolder
    Optional read-only package folder for the SDK's own packs (the self-contained runtime pack), so a box with no
    network can publish. The go.* packages must still come from -Source: the gate refuses one resolved anywhere else.

.EXAMPLE
    pwsh ./test-package-symbols.ps1 -Version 1.24.13.5 -Source <feed> -FallbackFolder <package folder>
#>
param(
    [Parameter(Mandatory)] [string] $Version,
    [string] $Source = 'https://api.nuget.org/v3/index.json',
    [string] $FallbackFolder,
    [switch] $Aot,
    [switch] $AotOnly,
    [switch] $KeepWork
)

$ErrorActionPreference = 'Stop'

$fixture = $PSScriptRoot
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("package-symbols-" + [System.Guid]::NewGuid().ToString('N').Substring(0, 8))
New-Item -ItemType Directory -Path $work | Out-Null
# Every source file of the fixture: Program.cs and the generic assertion's package (GenericAssert.cs).
Copy-Item (@(Join-Path $fixture 'PackageSymbols.csproj') + @(Get-ChildItem -LiteralPath $fixture -Filter '*.cs' -File | ForEach-Object FullName)) $work

if (Test-Path $Source) { $Source = (Resolve-Path $Source).Path }

$fallback = ''
if ($FallbackFolder) {
    $fallback = @"
  <fallbackPackageFolders>
    <add key="sdk-packs" value="$((Resolve-Path $FallbackFolder).Path)" />
  </fallbackPackageFolders>
"@
}

# go.* from the source under test ONLY, and a cache nothing else has touched: a green read must come from the packages
# under test. The self-contained and Native AOT publishes also need the SDK's runtime and ILCompiler packs, which a pack
# rehearsal's local feed does not carry, so everything else maps to nuget.org (release-smoke's arm F runs this against
# such a feed). When the source IS nuget.org it is listed once: NuGet drops a URL listed under two keys.
$nugetOrg = 'https://api.nuget.org/v3/index.json'
$sources = if ($Source.TrimEnd('/') -eq $nugetOrg) { "    <add key=`"under-test`" value=`"$nugetOrg`" />" }
           else { "    <add key=`"under-test`" value=`"$Source`" />`n    <add key=`"nuget.org`" value=`"$nugetOrg`" />" }
$mapping = if ($Source.TrimEnd('/') -eq $nugetOrg) { '    <packageSource key="under-test"><package pattern="*" /></packageSource>' }
           else { "    <packageSource key=`"under-test`"><package pattern=`"go.*`" /></packageSource>`n    <packageSource key=`"nuget.org`"><package pattern=`"*`" /></packageSource>" }
@"
<?xml version="1.0" encoding="utf-8"?>
<configuration>
  <packageSources>
    <clear />
$sources
  </packageSources>
  <packageSourceMapping>
$mapping
  </packageSourceMapping>
$fallback
</configuration>
"@ | Set-Content -Path (Join-Path $work 'nuget.config') -Encoding utf8

$env:NUGET_PACKAGES = Join-Path $work 'packages'
$env:NUGET_HTTP_CACHE_PATH = Join-Path $work 'http-cache'
$env:DOTNET_CLI_TELEMETRY_OPTOUT = '1'

$rid = [System.Runtime.InteropServices.RuntimeInformation]::RuntimeIdentifier
# The packages' own spelling of it: a distribution's own .NET answers a distribution's RID above, such as ubuntu.24.04-x64.
$portableRid = "$(if ($IsWindows) { 'win' } elseif ($IsMacOS) { 'osx' } else { 'linux' })-$([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant())"
$exe = if ($IsWindows) { 'PackageSymbols.exe' } else { 'PackageSymbols' }
$project = Join-Path $work 'PackageSymbols.csproj'
$common = @("-p:GoPackageVersion=$Version", '-nologo', '-v:m')
$frame = '^PACKAGE-SYMBOLS: (slice|zsortfunc)\.go:[1-9][0-9]*$'

# The lines of the os.Expand frame, whose package has a build for each platform: runtime.CallersFrames' and a panic's.
function Get-PlatformLines([string[]] $Output, [string] $Dll) {
    $frames = "$(@($Output | ForEach-Object { "$_" } | Where-Object { $_ -like 'PLATFORM-SYMBOLS:*' }) | Select-Object -First 1)" -replace '^PLATFORM-SYMBOLS: '
    $text = @(& dotnet $Dll panic 2>&1 | ForEach-Object { "$_" })
    $at = @($text | Select-String -Pattern '^os\.Expand\(' | Select-Object -First 1)
    $panic = if ($at.Count -and $text[$at[0].LineNumber] -match '([^\\/\s]+:[0-9]+)') { $Matches[1] } else { 'none' }
    return "$frames, $panic"
}

function Clear-Build { Remove-Item -Recurse -Force (Join-Path $work 'bin'), (Join-Path $work 'obj') -ErrorAction SilentlyContinue }

function Get-FrameLine([string[]] $Output) {
    return "$(@($Output | ForEach-Object { "$_" } | Where-Object { $_ -like 'PACKAGE-SYMBOLS:*' }) | Select-Object -First 1)"
}

# Every assembly beside the application other than its own, with its .pdb's verdict: 'match' when the .pdb's id equals
# the assembly's CodeView record, else 'missing' or 'mismatch'.
function Get-SymbolPairs([string] $Folder) {
    foreach ($dll in @(Get-ChildItem $Folder -Filter '*.dll' -File | Where-Object { $_.BaseName -ne 'PackageSymbols' })) {
        $pdb = [System.IO.Path]::ChangeExtension($dll.FullName, '.pdb')
        $verdict = 'missing'

        if (Test-Path $pdb) {
            $pe = [System.Reflection.PortableExecutable.PEReader]::new([System.IO.File]::OpenRead($dll.FullName))
            try {
                $codeView = @($pe.ReadDebugDirectory() | Where-Object { $_.Type -eq 'CodeView' }) | Select-Object -First 1
                $guid = if ($codeView) { $pe.ReadCodeViewDebugDirectoryData($codeView).Guid } else { [guid]::Empty }
            }
            finally { $pe.Dispose() }

            $provider = [System.Reflection.Metadata.MetadataReaderProvider]::FromPortablePdbStream([System.IO.File]::OpenRead($pdb))
            try { $id = [System.Reflection.Metadata.BlobContentId]::new($provider.GetMetadataReader().DebugMetadataHeader.Id) }
            finally { $provider.Dispose() }

            $verdict = if ($id.Guid -eq $guid) { 'match' } else { 'mismatch' }
        }

        [pscustomobject]@{ Name = $dll.Name; Verdict = $verdict }
    }
}

function Read-Pairs([string] $Name, [string] $Folder) {
    $pairs = @(Get-SymbolPairs $Folder)
    $matched = @($pairs | Where-Object Verdict -eq 'match').Count
    $bad = @($pairs | Where-Object Verdict -ne 'match')
    Write-Host "    ${Name}: $($pairs.Count) dependency assemblies, $matched with a matching .pdb$(if ($bad.Count) { "; not: $(($bad | Select-Object -First 5 | ForEach-Object { "$($_.Name) ($($_.Verdict))" }) -join ', ')" })"
    return [pscustomobject]@{ Count = $pairs.Count; Matched = $matched }
}

function Invoke-Dotnet([string] $Name, [string[]] $Arguments) {
    $log = & dotnet @Arguments 2>&1 | ForEach-Object { "$_" }
    if ($LASTEXITCODE -ne 0) {
        $log | Select-String ' error ' | Select-Object -First 5 | ForEach-Object { Write-Host "    $_" }
        throw "FAIL ($Name): dotnet $($Arguments[0]) did not succeed"
    }
    return $log
}

$verdicts = @()
$runLines = 'none'

function Add-Verdict([string] $Name, [scriptblock] $Arm) {
    try { $script:verdicts += (& $Arm) }
    catch { $script:verdicts += "$_" }
}

Write-Host "Package symbols gate: go.* $Version from $Source ($rid)"

if (-not $AotOnly) {
Add-Verdict 'RUN' {
    Clear-Build
    $log = Invoke-Dotnet 'RUN' (@('run', '--project', $project, '-c', 'Release') + $common)
    $line = Get-FrameLine $log
    $script:runLines = Get-PlatformLines $log (Join-Path $work 'bin/Release/net10.0/PackageSymbols.dll')
    Write-Host "    RUN: $line; os.Expand (CallersFrames, panic): $runLines"
    if (-not (Test-Path (Join-Path $work 'packages/go.sort'))) { return "FAIL (RUN): go.sort did not resolve from the feed under test" }
    $pairs = Read-Pairs 'RUN' (Join-Path $work 'bin/Release/net10.0')
    if ($line -notmatch $frame) { return "FAIL (RUN): the go.sort frame has no file:line ($line)" }
    if ($pairs.Count -eq 0 -or $pairs.Matched -ne $pairs.Count) { return "FAIL (RUN): $($pairs.Count - $pairs.Matched) of $($pairs.Count) dependency assemblies lack a matching .pdb" }
    # The packages have no win-arm64 folder, and .NET does not take another architecture's (runtimes/win-x64) for it: a
    # Windows program on Arm64 loads the assemblies beside it, lib/'s Windows build (GO2CS3004). Those are the pairs read
    # above, so there is no second folder to read.
    if ($portableRid -eq 'win-arm64' -and -not (Test-Path (Join-Path $work "bin/Release/net10.0/runtimes/$portableRid"))) {
        Write-Host "    RUN runtimes/${portableRid}: none, as expected; the program loads the assemblies beside it"
        return 'PASS (RUN)'
    }
    $platform = Join-Path $work "bin/Release/net10.0/runtimes/$portableRid/lib/net10.0"
    $pairs = if (Test-Path $platform) { Read-Pairs "RUN runtimes/$portableRid" $platform } else { [pscustomobject]@{ Count = 0; Matched = 0 } }
    if ($pairs.Count -eq 0) { return "FAIL (RUN): no assembly under runtimes/$portableRid, where the platform-split packages' own are" }
    if ($pairs.Matched -ne $pairs.Count) { return "FAIL (RUN): $($pairs.Count - $pairs.Matched) of $($pairs.Count) assemblies under runtimes/$portableRid lack a matching .pdb" }
    return 'PASS (RUN)'
}

Add-Verdict 'PUBLISH' {
    Clear-Build
    $out = Join-Path $work 'out-single'
    $lines = foreach ($pass in 1, 2) {
        [void](Invoke-Dotnet "PUBLISH $pass" (@('publish', $project, '-c', 'Release', '-r', $rid, '-p:PublishSingleFile=true', '--self-contained', '-o', $out) + $common))
        $line = Get-FrameLine (& (Join-Path $out $exe) 2>&1)
        Write-Host "    PUBLISH ${pass}: $(@(Get-ChildItem $out -Filter '*.pdb' -File).Count) .pdb beside the host :: $line"
        $line
    }
    if (@($lines | Where-Object { $_ -notmatch $frame }).Count) { return "FAIL (PUBLISH): a single-file publish printed no file:line ($($lines -join ' / '))" }
    return 'PASS (PUBLISH, twice)'
}

Add-Verdict 'FDD' {
    Clear-Build
    $out = Join-Path $work 'out-fdd'
    [void](Invoke-Dotnet 'FDD' (@('publish', $project, '-c', 'Release', '-r', $rid, '--self-contained', 'false', '-o', $out) + $common))
    $log = & (Join-Path $out $exe) 2>&1
    $line = Get-FrameLine $log
    $lines = Get-PlatformLines $log (Join-Path $out 'PackageSymbols.dll')
    Write-Host "    FDD: $line; os.Expand (CallersFrames, panic): $lines"
    $pairs = Read-Pairs 'FDD' $out
    if ($line -notmatch $frame) { return "FAIL (FDD): the go.sort frame has no file:line ($line)" }
    if ($pairs.Count -eq 0 -or $pairs.Matched -ne $pairs.Count) { return "FAIL (FDD): $($pairs.Count - $pairs.Matched) of $($pairs.Count) dependency assemblies lack a matching .pdb" }
    if ($lines -notmatch '^(env\.go:[1-9][0-9]*), \1$') { return "FAIL (FDD): the os.Expand frame has no line, or two ($lines)" }
    if ($runLines -ne $lines) { return "FAIL (RUN): the os.Expand frame is at $runLines, and at $lines in the publish that names its platform" }
    return 'PASS (FDD)'
}

Add-Verdict 'OFF' {
    Clear-Build
    $line = Get-FrameLine (Invoke-Dotnet 'OFF' (@('run', '--project', $project, '-c', 'Release', '-p:GoCopyPackageSymbols=false') + $common))
    $pdbs = @(Get-ChildItem (Join-Path $work 'bin/Release/net10.0') -Filter '*.pdb' -File -Recurse | Where-Object { $_.BaseName -ne 'PackageSymbols' })
    Write-Host "    OFF: $line :: $($pdbs.Count) dependency .pdb beside the application"
    if ($line -ne 'PACKAGE-SYMBOLS: none' -or $pdbs.Count -ne 0) { return "FAIL (OFF): with the switch off the output still carries package symbols" }
    return 'PASS (OFF)'
}

}

if ($Aot -or $AotOnly) {
    Add-Verdict 'AOT' {
        Clear-Build
        $out = Join-Path $work 'out-aot'
        # P3's NOTE1 (i9, 2026-12-15): Native AOT never reads runtimeconfig.template.json, so a template is not a choice
        # of concurrent GC. This publish carries one that writes "System.GC.Concurrent": false and must still read the
        # default's knob, false; a go.lib that stepped aside for a template read no knob line at all. The template is
        # removed after this publish, before the opt-out publish and the JIT build below.
        $template = Join-Path $work 'runtimeconfig.template.json'
        Set-Content -LiteralPath $template -Value '{ "configProperties": { "System.GC.Concurrent": false } }' -Encoding utf8NoBOM
        $wall = [System.Diagnostics.Stopwatch]::StartNew()
        $publishLog = @(Invoke-Dotnet 'AOT' (@('publish', $project, '-c', 'Release', '-r', $rid, '-p:PublishAot=true', '-o', $out, '-clp:PerformanceSummary') + $common))
        $wall.Stop()
        $templateWarning = @($publishLog | Where-Object { $_ -match 'runtimeconfig\.template\.json that is not supported by PublishAot' }).Count -gt 0
        Remove-Item -LiteralPath $template -Force
        Write-Host "    AOT: publish wall $([int]$wall.Elapsed.TotalMinutes) min ($([int]$wall.Elapsed.TotalSeconds) s) for $(@(Get-ChildItem (Join-Path $work 'packages') -Directory -Filter 'go.*').Count) go.* package(s)"
        Write-Host "READ (AOT publish wall): $([int]$wall.Elapsed.TotalSeconds) s"

        # MEASURED, NOT JUDGED (2026-10-14). A local publish of this consumer logged 30,797 "ILC: Method '...' will always
        # throw because: Failed to load type ..." lines: ILC instantiating golib's array`1, ElemRefBox`1 and their
        # enumerators into self-nesting generics until its cycle cutoff, compiling each level before the cut. These two
        # lines say, per RID and per tree, how much of the wall is ILC and how much of that cycle work it did. Distinct
        # lines are counted, so a repeated summary cannot double them. "n/a" means MSBuild printed no IlcCompile line.
        $cutoffs = @($publishLog | Where-Object { $_ -match "ILC: Method '.*' will always throw because" } | Sort-Object -Unique).Count
        $ilcMs = @($publishLog | ForEach-Object { if ($_ -match '^\s*(\d+) ms\s+IlcCompile\s+\d+ calls') { $Matches[1] } } | Select-Object -First 1)
        Write-Host "READ (ILC cycle-cutoff methods): $cutoffs"
        Write-Host "READ (IlcCompile ms): $(if ($ilcMs.Count) { $ilcMs[0] } else { 'n/a' })"

        # JUDGED below (i9, 2026-11-28): this consumer sets no fold property, so its publish takes the default
        # go.lib.targets imports from go.lib.aot.targets, IlcFoldIdenticalMethodBodies=false. ILC writes its command line
        # to obj/.../native/PackageSymbols.ilc.rsp, where that reads --methodbodyfolding:none; a pack made before the
        # default reads generic, the SDK's own choice. The local-reference route has its own guard in the converter
        # suite (TestRecurseLocalRefsImportTheAotFoldDefault); this line is the package route's.
        $rsp = @(Get-ChildItem $work -Recurse -Filter 'PackageSymbols.ilc.rsp' -File -ErrorAction SilentlyContinue | Select-Object -First 1)
        $fold = if ($rsp.Count) { "$(@(Get-Content -LiteralPath $rsp[0].FullName | Where-Object { $_ -like '--methodbodyfolding:*' }) -join ' ')" } else { '' }
        Write-Host "READ (AOT method-body folding): $(if ($fold) { $fold } else { 'no .ilc.rsp line' })"

        # JUDGED below (i9, 2026-12-15; COORD ruling, P3's SF1): this consumer chooses no concurrent-GC setting (its
        # runtimeconfig.template.json, above, is not a choice), so its publish takes go.lib's default from
        # go.lib.aot.targets, concurrent garbage collection off, which ILC compiles in as one
        # --runtimeknob:System.GC.Concurrent=false line. A pack made before the default has no such line.
        $gc = if ($rsp.Count) { "$(@(Get-Content -LiteralPath $rsp[0].FullName | Where-Object { $_ -like '--runtimeknob:System.GC.Concurrent=*' }) -join ' ')" } else { '' }
        Write-Host "READ (AOT concurrent GC knob, template writing false present): $(if ($gc) { $gc } else { 'no .ilc.rsp line' }); SDK unsupported-template warning: $templateWarning"

        # JUDGED below (i9, 2026-11-29): this consumer sets no NativeDebugSymbols, so its publish takes go.lib's default
        # from go.lib.aot.targets, no native debug symbols: ILC is not passed -g, and the linker writes no native symbol
        # file, so publish copies none (PackageSymbols.pdb on Windows, PackageSymbols.dbg on Linux). A pack made before
        # the default reads one -g line and leaves the file. On macOS the SDK's strip step runs dsymutil whatever the
        # setting, so a PackageSymbols.dSYM folder is printed there and not judged.
        $gLines = if ($rsp.Count) { @(Get-Content -LiteralPath $rsp[0].FullName | Where-Object { $_ -eq '-g' }).Count } else { -1 }
        $symFiles = @(Get-ChildItem $out -Filter 'PackageSymbols.*' -ErrorAction SilentlyContinue | Where-Object { $_.Extension -in '.pdb', '.dbg', '.dSYM' } | ForEach-Object Name | Sort-Object)
        $judgedSym = @($symFiles | Where-Object { $_ -notlike '*.dSYM' })
        Write-Host "READ (AOT native debug symbols): ilc -g lines $gLines; native symbol file in the output: $(if ($symFiles.Count) { $symFiles -join ', ' } else { 'none' })"

        $run = @(& (Join-Path $out $exe) 2>&1 | ForEach-Object { "$_" })
        $code = $LASTEXITCODE
        $line = Get-FrameLine $run
        Write-Host "    AOT: exit $code :: $line :: .pdb in the output: $((@(Get-ChildItem $out -Filter '*.pdb' -File | ForEach-Object Name) | Sort-Object) -join ', ')"
        # The Gosched escalation's clock under Native AOT (C1, 2026-11-08): about 1 ms where golib's macOS kqueue import
        # binds, about 9 ms on osx-arm64 where it falls back to Thread.Sleep(1). Printed, not judged.
        Write-Host "READ (Gosched escalation, AOT): $(@($run | Where-Object { $_ -like 'GOSCHED-ESCALATION:*' } | Select-Object -First 1))"
        # The executable must RUN and print its frame line. A file:line is not required: what Native AOT resolves for a
        # frame is printed, not judged. Before go.lib set TrimMode=partial, a consumer's AOT executable died at type
        # initialization (exit 2) and printed no line at all.
        $why = @($run | Where-Object { $_ -match 'Exception' } | Select-Object -First 2) -join ' / '
        if ($line -notlike 'PACKAGE-SYMBOLS:*') {
            return "FAIL (AOT): the Native AOT executable did not run to its frame line (exit $code$(if ($why) { "; $why" }))"
        }
        # JUDGED (P2, 2026-11-21): two type assertions the runtime settles from the method set, which Go answers false
        # and true; the true one also needs an error shell built without closing a generic type at run time. Train 1
        # threw there under Native AOT (a metadata token read in the extension-method scan) and nothing hosted ran one,
        # so the release candidate carried it.
        $assert = "$(@($run | Where-Object { $_ -like 'STRUCTURAL-ASSERT:*' }) | Select-Object -First 1)"
        $want = 'STRUCTURAL-ASSERT: sort.IntSlice is runtime.Error: false; *runtime.PanicNilError is error: true'
        if ($assert -ne $want) {
            return "FAIL (AOT): the structural type assertions did not read as Go's ('$assert', exit $code$(if ($why) { "; $why" }))"
        }
        # JUDGED (P2, 2026-11-30, COORD ruling for train 22): an assertion to an instantiated generic interface, which
        # Go answers true, false and a panic. Before the cure the true one read false (no shell for a generic
        # interface), and with the object shell closed by MakeGenericType it read false under Native AOT alone.
        $generic = "$(@($run | Where-Object { $_ -like 'GENERIC-ASSERT:*' }) | Select-Object -First 1)"
        $wantGeneric = 'GENERIC-ASSERT: direct is Source[int]: true (1 direct); nextOnly is Source[int]: false; nextOnly.(Source[int]): panics'
        if ($generic -ne $wantGeneric) {
            return "FAIL (AOT): the generic interface assertions did not read as Go's ('$generic', exit $code$(if ($why) { "; $why" }))"
        }
        if ($code -ne 0) {
            return "FAIL (AOT): the Native AOT executable exited $code after its assertion line$(if ($why) { "; $why" })"
        }
        if ($fold -ne '--methodbodyfolding:none') {
            return "FAIL (AOT): the publish did not take go.lib's fold-off default (read '$(if ($fold) { $fold } else { 'no .ilc.rsp line' })', want '--methodbodyfolding:none')"
        }
        if ($gc -ne '--runtimeknob:System.GC.Concurrent=false') {
            return "FAIL (AOT): the publish, with a runtimeconfig.template.json writing false, did not take go.lib's concurrent-GC-off default (read '$(if ($gc) { $gc } else { 'no .ilc.rsp line' })', want '--runtimeknob:System.GC.Concurrent=false')"
        }
        # The symbols half collects both of its checks, the default and the opt-back-in below, and reports every one that
        # failed, so a red run names each half on its own.
        $symFails = @()
        if ($gLines -ne 0 -or $judgedSym.Count) {
            $symFails += "the publish did not take go.lib's no-native-debug-symbols default (ilc -g lines $gLines, want 0; native symbol file: $(if ($judgedSym.Count) { $judgedSym -join ', ' } else { 'none' }), want none)"
        }

        # JUDGED (i9, 2026-11-30; P3's NIT 1, COORD 2026-11-30T00:11:24Z): the opt-back-in Tuning.md promises. A second
        # publish of the same consumer with -p:NativeDebugSymbols=true keeps the symbols: one or more -g lines in its
        # .ilc.rsp, and the native symbol file in the output on Windows (.pdb) and Linux (.dbg). macOS writes its .dSYM
        # whatever the setting, so there the file is printed and only the -g line is judged. Without this, a go.lib edit
        # that dropped every publish's symbols would leave the default's check above green.
        # The same publish also sets -p:ConcurrentGarbageCollection=true (i9, 2026-12-15), the opt-out Tuning.md
        # promises for the concurrent-GC default: its .ilc.rsp must read System.GC.Concurrent=true, once. The two
        # settings reach ILC through separate lines, so one publish judges both, each failure named on its own.
        Clear-Build
        $outTrue = Join-Path $work 'out-aot-symbols'
        $null = @(Invoke-Dotnet 'AOT, NativeDebugSymbols=true' (@('publish', $project, '-c', 'Release', '-r', $rid, '-p:PublishAot=true', '-p:NativeDebugSymbols=true', '-p:ConcurrentGarbageCollection=true', '-o', $outTrue) + $common))
        $rspTrue = @(Get-ChildItem $work -Recurse -Filter 'PackageSymbols.ilc.rsp' -File -ErrorAction SilentlyContinue | Select-Object -First 1)
        $gTrue = if ($rspTrue.Count) { @(Get-Content -LiteralPath $rspTrue[0].FullName | Where-Object { $_ -eq '-g' }).Count } else { -1 }
        $symTrue = @(Get-ChildItem $outTrue -Filter 'PackageSymbols.*' -ErrorAction SilentlyContinue | Where-Object { $_.Extension -in '.pdb', '.dbg', '.dSYM' } | ForEach-Object Name | Sort-Object)
        $judgedTrue = @($symTrue | Where-Object { $_ -notlike '*.dSYM' })
        $symbolFileJudged = $rid -notlike 'osx-*'
        Write-Host "READ (AOT native debug symbols, NativeDebugSymbols=true): ilc -g lines $gTrue; native symbol file in the output: $(if ($symTrue.Count) { $symTrue -join ', ' } else { 'none' })"
        $gcTrue = if ($rspTrue.Count) { "$(@(Get-Content -LiteralPath $rspTrue[0].FullName | Where-Object { $_ -like '--runtimeknob:System.GC.Concurrent=*' }) -join ' ')" } else { '' }
        Write-Host "READ (AOT concurrent GC knob, ConcurrentGarbageCollection=true): $(if ($gcTrue) { $gcTrue } else { 'no .ilc.rsp line' })"
        if ($gTrue -lt 1 -or ($symbolFileJudged -and $judgedTrue.Count -eq 0)) {
            $symFails += "a publish with NativeDebugSymbols=true did not keep its symbols (ilc -g lines $gTrue, want 1 or more; native symbol file: $(if ($judgedTrue.Count) { $judgedTrue -join ', ' } else { 'none' })$(if ($symbolFileJudged) { ', want PackageSymbols.pdb or .dbg' } else { ', not judged on macOS' }))"
        }
        $gcFails = @()
        if ($gcTrue -ne '--runtimeknob:System.GC.Concurrent=true') {
            $gcFails += "a publish with ConcurrentGarbageCollection=true did not keep concurrent GC (read '$(if ($gcTrue) { $gcTrue } else { 'no .ilc.rsp line' })', want '--runtimeknob:System.GC.Concurrent=true')"
        }

        # JUDGED (i9, 2026-12-15; P3's SF1): the default belongs to the ILC compile alone. A build with PublishAot=true,
        # which is what a project carrying <PublishAot>true</PublishAot> gets from `dotnet build` and `dotnet run`, runs
        # under the JIT, and the SDK writes any ConcurrentGarbageCollection value into its runtimeconfig.json. With the
        # default set as that property, the JIT program ran with concurrent GC off; the default is an item added before
        # the ILC response file is written, so this runtimeconfig.json must carry no System.GC.Concurrent key.
        Clear-Build
        $null = @(Invoke-Dotnet 'build, PublishAot=true' (@('build', $project, '-c', 'Release', '-p:PublishAot=true') + $common))
        $rcfg = @(Get-ChildItem (Join-Path $work 'bin') -Recurse -Filter 'PackageSymbols.runtimeconfig.json' -File -ErrorAction SilentlyContinue | Select-Object -First 1)
        $rcfgGc = if ($rcfg.Count) { @(Select-String -LiteralPath $rcfg[0].FullName -Pattern 'System\.GC\.Concurrent' | ForEach-Object { $_.Line.Trim() }) } else { @() }
        Write-Host "READ (JIT build with PublishAot=true, runtimeconfig.json): $(if (-not $rcfg.Count) { 'no runtimeconfig.json' } elseif ($rcfgGc.Count) { $rcfgGc -join ' ' } else { 'no System.GC.Concurrent key' })"
        if (-not $rcfg.Count -or $rcfgGc.Count) {
            $gcFails += "a build with PublishAot=true $(if (-not $rcfg.Count) { 'wrote no runtimeconfig.json' } else { "wrote '$($rcfgGc -join ' ')' into its runtimeconfig.json" }), want no System.GC.Concurrent key (the default is the ILC compile's alone)"
        }
        if ($symFails.Count -or $gcFails.Count) {
            return "FAIL (AOT): $(@($symFails + $gcFails) -join '; ')"
        }
        return "PASS (AOT): $line; $assert; $generic; $fold; $gc; native debug symbols off by default, kept with NativeDebugSymbols=true; concurrent GC kept with ConcurrentGarbageCollection=true; a PublishAot=true build writes no GC key"
    }
}

$verdicts | ForEach-Object { Write-Host $_ }
if (-not $KeepWork) { Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue }
$expected = if ($AotOnly) { 1 } else { 4 }
if (@($verdicts | Where-Object { $_ -like 'FAIL*' }).Count -gt 0 -or $verdicts.Count -lt $expected) { exit 1 }
exit 0
