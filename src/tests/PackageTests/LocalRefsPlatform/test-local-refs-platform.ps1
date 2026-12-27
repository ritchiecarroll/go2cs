#Requires -Version 7
<#
.SYNOPSIS
    Gate for the platform a `go2cs -recurse` conversion in local-reference mode builds, from a CLEAN tree, in both the
    separate-output-root shape and the in-place deployed shape.

.DESCRIPTION
    The output root's generated Directory.Build.props default GoTargetOS/GoTargetArch to the platform the tree was
    converted for and hand them to the referenced standard-library projects; its Directory.Build.targets hand the same
    two values to NuGet's restore walk, which ignores ProjectReference metadata. A tree that has built the target
    flavour before keeps every project.assets.json and hides a restore that skipped the flavour's own projects, so
    this gate builds against a runtime root extracted from git (tracked files only: no bin, no obj) every run:

      DEFAULT    the fixture converts with plain -recurse against that root; `dotnet build` and `dotnet run`, with
                 no flags, build and run it, and its output equals `go run`'s.
      OVERRIDE   an explicit -p:GoTargetArch=riscv64 still wins over the default and reaches the referenced runtime:
                 the standard library's layout check refuses "<host GOOS>/riscv64" by name.
      IN-PLACE   deploy-core -Target <deploy root>, then plain -recurse -go2cspath <deploy root> with no output root, so
                 the conversion lands in the deploy root itself. The converter keeps deploy-core's
                 Directory.Build.props and writes only its Directory.Build.targets, so the platform default is the one
                 deploy-core recorded; `dotnet build` and `dotnet run` with no flags build and run, output equal to
                 go run's.
      COPIES     the DEFAULT and the IN-PLACE build, with no flags, leave .NET's copies beside a library, as a project
                 without go2cs's build files does.
      TWIN       a module that brings golang.org/x/net/dns/dnsmessage beside net, which imports the standard library's own
                 copy of that package: with no flags the program and its -tests host run and pass. The host's project names
                 the module's package alone, and has the standard library's from the copies (J475).
      The switch, GoCopyReferencesToLibraryOutput=false, is read by three more:
      OUTPUT     with the folders of the DEFAULT or the IN-PLACE build deleted and the switch given, the output folder of
                 each library, the converted one and those of the standard library, holds that library's assembly and no
                 copy of what it references; the program's own folder holds them all, and it runs from there.
      OLD COPIES a library's output folder that holds copies from a build without the switch, and a reference that
                 changed since: the next build with it warns that they are out of date, names the folder and deletes
                 nothing. With the folder deleted, as the warning says, the next build writes the library alone, without
                 a warning, and what loads the library from there is told that the reference is missing.
      NOT PASSED ON  a program with DisableTransitiveProjectReferences=true that references the library alone: the build
                 warns and names what is missing; no warning, and the program runs, without the property.

      OLDER      the DEFAULT tree over a runtime root without core/GoHostTarget.props, as every go2cs before issue 140 has it:
                 that root builds windows/amd64 where nothing is named, so the tree still names its own platform;
                 `dotnet build` and `dotnet run` with no flags build and run, output equal to go run's.

    Before the restore half (release-smoke 45729437375, both linux legs) DEFAULT stopped on NETSDK1004 for each
    project the runtime references only on linux; before the platform default, a linux build compiled the windows
    runtime and died at start on kernel32.dll. Before the IN-PLACE guard the targets' generator-output path read two
    properties only the converter's own props defines, every project shared "gen/", and the build failed CS2021.
    Before deploy-core recorded the platform, IN-PLACE built the windows runtime on linux and died at start the same
    way DEFAULT once did.

    Exit 0 only when every arm reads as expected. Nothing outside a temporary work directory is written.

.PARAMETER Converter
    The go2cs executable to convert with. Default: built from this clone's src/go2cs into the work directory.

.PARAMETER Repository
    The go2cs clone whose committed standard library (HEAD) is extracted as the runtime root. Default: this clone.

.EXAMPLE
    pwsh ./test-local-refs-platform.ps1
#>
param(
    [string] $Converter,
    [string] $Repository = (Join-Path $PSScriptRoot '../../../..'),
    [switch] $KeepWork
)

$ErrorActionPreference = 'Stop'

$Repository = (Resolve-Path $Repository).Path
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("local-refs-platform-" + [System.Guid]::NewGuid().ToString('N').Substring(0, 8))
New-Item -ItemType Directory -Path $work | Out-Null
$env:DOTNET_CLI_TELEMETRY_OPTOUT = '1'
$env:MSBUILDDISABLENODEREUSE = '1'
$hostOS = if ($IsWindows) { 'windows' } elseif ($IsMacOS) { 'darwin' } else { 'linux' }
$libraryAlone = '-p:GoCopyReferencesToLibraryOutput=false'
$verdicts = @()

function Invoke-Logged([string] $Log, [scriptblock] $Command) {
    & $Command *> $Log
    return $LASTEXITCODE
}

function Get-FirstError([string] $Log) {
    $line = Select-String -Path $Log -Pattern ' error |error:' | Select-Object -First 1
    if ($line) { return ": $($line.Line.Trim())" }
    return ''
}

# OUTPUT: builds again from deleted output folders with the switch, runs the program, and reads the folders.
function Get-SwitchedOutputVerdict([string] $Arm, [string] $Log, [string] $Expected, [string[]] $Roots) {
    Get-ChildItem -Path $Roots -Recurse -Directory -Force -Filter 'net10.0' | Where-Object { $_.FullName -match '[\\/]bin[\\/]' } | Remove-Item -Recurse -Force
    $code = Invoke-Logged $Log { & dotnet build -c Debug -nologo -v:m $libraryAlone }
    if ($code -ne 0) { return "FAIL ($Arm): dotnet build $libraryAlone exited $code$(Get-FirstError $Log)" }
    $actual = (& dotnet run -c Debug --no-build 2>&1 | ForEach-Object { "$_" }) -join "`n"
    if ($LASTEXITCODE -ne 0 -or $actual -ne $Expected) { return "FAIL ($Arm): with $libraryAlone dotnet run exited $LASTEXITCODE, printed '$actual', want '$Expected'" }
    return Get-OutputVerdict $Arm $Roots
}

# COPIES: with no flags, .NET's default: the library's folder holds what it references too.
function Get-CopiesVerdict([string] $Arm, [string] $Project) {
    $folder = "$(& dotnet msbuild $Project -getProperty:TargetDir -p:Configuration=Debug)".Trim()
    $count = @(Get-ChildItem $folder -Filter *.dll).Count
    if ($count -gt 1 -and (Test-Path (Join-Path $folder 'golib.dll'))) { return "PASS ($Arm): no flags, .NET's copies are beside the library ($count assemblies)" }
    return "FAIL ($Arm): with no flags $folder holds $count assemblies, want the library and what it references"
}

# A build folder with no runtimeconfig.json is a library's. Its own assembly is the only one it may hold.
function Get-OutputVerdict([string] $Arm, [string[]] $Roots) {
    $libraries = 0
    $copies = 0
    $first = ''
    foreach ($folder in Get-ChildItem -Path $Roots -Recurse -Directory -Force -Filter 'net10.0' | Where-Object { $_.FullName -match '[\\/]bin[\\/]' }) {
        if (Test-Path (Join-Path $folder.FullName '*.runtimeconfig.json')) { continue }
        $assemblies = @(Get-ChildItem -Path $folder.FullName -Filter *.dll)
        if ($assemblies.Count -eq 0) { continue }
        $libraries++
        if ($assemblies.Count -gt 1) {
            $copies += $assemblies.Count - 1
            if (-not $first) { $first = "$($folder.FullName) holds $($assemblies.Count) assemblies" }
        }
    }
    if ($libraries -eq 0) { return "FAIL ($Arm): OUTPUT found no library's build folder" }
    if ($copies -gt 0) { return "FAIL ($Arm): $copies copied assemblies in the output of $libraries libraries; $first" }
    return "PASS ($Arm): the output of each of $libraries libraries holds its own assembly alone"
}

try {
    # The runtime root: the committed standard library, runtime and analyzer, as git holds them. No build output can
    # come along, which is the point: every project.assets.json the build needs must come from this build's restore.
    # (go2cs-gen embeds the converter's field-access collision table, so that one converter file comes along.)
    $runtime = Join-Path $work 'runtime'
    New-Item -ItemType Directory -Path $runtime | Out-Null
    $archive = Join-Path $work 'runtime.tar'
    & git -C $Repository archive --format=tar -o $archive HEAD src/core src/gen src/go2cs/fieldAccessCollisions.txt src/Directory.Build.props src/Directory.Build.targets src/version.props src/deploy-core.ps1 src/_paths.ps1
    if ($LASTEXITCODE -ne 0) { throw "git archive of $Repository exited $LASTEXITCODE" }
    & tar -xf $archive -C $runtime
    if ($LASTEXITCODE -ne 0) { throw "extracting the runtime root exited $LASTEXITCODE" }
    Remove-Item $archive
    $runtimeRoot = Join-Path $runtime 'src'

    if (-not $Converter) {
        $Converter = Join-Path $work ('go2cs' + $(if ($IsWindows) { '.exe' } else { '' }))
        Push-Location (Join-Path $Repository 'src/go2cs')
        try { & go build -o $Converter . } finally { Pop-Location }
        if ($LASTEXITCODE -ne 0) { throw "building the converter exited $LASTEXITCODE" }
    }

    $module = Join-Path $work 'module'
    New-Item -ItemType Directory -Path $module | Out-Null
    Copy-Item (Join-Path $PSScriptRoot 'go.mod'), (Join-Path $PSScriptRoot 'main.go') $module
    Copy-Item -Recurse (Join-Path $PSScriptRoot 'greet') $module

    Push-Location $module
    try {
        $expected = (& go run -tags safe,purego,noasm . 2>&1 | ForEach-Object { "$_" }) -join "`n"
        if ($LASTEXITCODE -ne 0) { throw "go run of the fixture exited $LASTEXITCODE" }
        $converted = Join-Path $work 'converted'
        $code = Invoke-Logged (Join-Path $work 'convert.log') { & $Converter -recurse -go2cspath $runtimeRoot . $converted }
    } finally { Pop-Location }

    $app = Join-Path $converted 'src/example.com/localrefsplatform'
    if ($code -ne 0 -or -not (Test-Path $app)) {
        $verdicts += "FAIL (DEFAULT): go2cs -recurse exited $code$(Get-FirstError (Join-Path $work 'convert.log'))"
    } else {
        Push-Location $app
        try {
            # DEFAULT: no flags at all, the build and then the run.
            $code = Invoke-Logged (Join-Path $work 'build.log') { & dotnet build -c Debug -nologo -v:m }
            if ($code -ne 0) {
                $verdicts += "FAIL (DEFAULT): dotnet build exited $code$(Get-FirstError (Join-Path $work 'build.log'))"
            } else {
                $actual = (& dotnet run -c Debug --no-build 2>&1 | ForEach-Object { "$_" }) -join "`n"
                $runCode = $LASTEXITCODE
                if ($runCode -ne 0 -or $actual -ne $expected) {
                    $verdicts += "FAIL (DEFAULT): dotnet run exited $runCode, printed '$actual', want '$expected'"
                } else { $verdicts += "PASS (DEFAULT): no flags, built from a clean root and printed what go run prints ($hostOS)" }

                # The generator-output redirection still HAPPENS under the converter's own props: one directory per
                # converted project in <output root>/.artifacts/gen. Its guard reads two property names; a misspelt
                # one would make it always false, and every arm would still pass.
                $projects = @(Get-ChildItem -Path $converted -Recurse -Filter *.csproj | Where-Object { $_.FullName -notlike '*.artifacts*' }).Count
                $genRoot = Join-Path $converted '.artifacts/gen'
                $genDirs = if (Test-Path $genRoot) { @(Get-ChildItem -Path $genRoot -Directory).Count } else { 0 }
                if ($projects -gt 0 -and $genDirs -eq $projects) {
                    $verdicts += "PASS (DEFAULT): generator output redirected, $genDirs of $projects project(s) under .artifacts/gen"
                } else { $verdicts += "FAIL (DEFAULT): .artifacts/gen holds $genDirs directories for $projects converted project(s)" }
            }

            $greet = @(Get-ChildItem -Path (Join-Path $app 'greet') -Filter *.csproj)[0].FullName
            $verdicts += Get-CopiesVerdict 'DEFAULT' $greet
            $verdicts += Get-SwitchedOutputVerdict 'DEFAULT' (Join-Path $work 'build-alone.log') $expected @((Join-Path $runtimeRoot 'core'), (Join-Path $converted '.artifacts/bin'))

            # OLD COPIES: a build without the switch writes them.
            $load = 'try { [Reflection.Assembly]::LoadFrom((Get-ChildItem $env:GREET_FOLDER -Filter *greet.dll).FullName).GetTypes().Where({ $_.Name -eq "greet_package" })[0].GetMethod("Greeting").Invoke($null, @()).ToString() } catch { "$_" }'
            $code = Invoke-Logged (Join-Path $work 'old-copies.log') { & dotnet build $greet -c Debug -nologo -v:m }
            $env:GREET_FOLDER = "$(& dotnet msbuild $greet -getProperty:TargetDir -p:Configuration=Debug)".Trim()
            $before = & pwsh -NoProfile -Command $load
            $had = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            $voice = Join-Path $app 'greet/voice/voice.cs'
            [System.IO.File]::WriteAllText($voice, [System.IO.File]::ReadAllText($voice).Replace('good day', 'good evening'))
            if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'new-build.log') { & dotnet build $greet -c Debug -nologo -v:m $libraryAlone } }
            $told = Select-String -Path (Join-Path $work 'new-build.log') -Pattern 'warning.*greet.*out of date|warning.*out of date.*greet' -Quiet
            $kept = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            Remove-Item -LiteralPath $env:GREET_FOLDER -Recurse -Force
            if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'folder-deleted.log') { & dotnet build $greet -c Debug -nologo -v:m $libraryAlone } }
            $toldAgain = Select-String -Path (Join-Path $work 'folder-deleted.log') -SimpleMatch 'out of date' -Quiet
            $after = & pwsh -NoProfile -Command $load
            $left = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            if ($code -eq 0 -and $before -eq 'GOOD DAY' -and $told -and $had -gt 1 -and $kept -eq $had -and -not $toldAgain -and $left -eq 1 -and $after -match 'Could not load file or assembly') {
                $verdicts += "PASS (OLD COPIES): the build names the folder and deletes nothing; with the folder deleted it holds the library alone"
            } else { $verdicts += "FAIL (OLD COPIES): build exited $code; before '$before', $had assemblies, warned: $([bool] $told), $kept kept; folder deleted: $left, warned: $([bool] $toldAgain), after '$after'" }

            # NOT PASSED ON
            $alone = Join-Path $app 'alone'
            New-Item -ItemType Directory -Path $alone | Out-Null
            Set-Content (Join-Path $alone 'alone.cs') 'System.Console.WriteLine(typeof(go.example.com.localrefsplatform.greet_package).GetMethod("Greeting").Invoke(null, null));'
            Set-Content (Join-Path $alone 'alone.csproj') @"
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net10.0</TargetFramework>
    <DisableTransitiveProjectReferences>true</DisableTransitiveProjectReferences>
  </PropertyGroup>
  <ItemGroup><ProjectReference Include="$greet" /></ItemGroup>
</Project>
"@
            $code = Invoke-Logged (Join-Path $work 'alone.log') { & dotnet build $alone -c Debug -nologo -v:m $libraryAlone }
            $warned = Select-String -Path (Join-Path $work 'alone.log') -Pattern 'warning.*DisableTransitiveProjectReferences.*voice' -Quiet
            $project = Join-Path $alone 'alone.csproj'
            [System.IO.File]::WriteAllText($project, ([System.IO.File]::ReadAllText($project) -replace '<Disable.*</Disable\w+>', ''))
            $removed = Invoke-Logged (Join-Path $work 'alone-removed.log') { & dotnet run --project $alone -c Debug $libraryAlone }
            $warnedRemoved = Select-String -Path (Join-Path $work 'alone-removed.log') -SimpleMatch 'DisableTransitiveProjectReferences' -Quiet
            if ($code -eq 0 -and $warned -and $removed -eq 0 -and -not $warnedRemoved) {
                $verdicts += "PASS (NOT PASSED ON): the build names the assemblies the program will miss; without the property it is silent and the program runs"
            } else { $verdicts += "FAIL (NOT PASSED ON): the build exited $code and the run without the property $removed; warned: $([bool] $warned) and $([bool] $warnedRemoved)" }

            # OVERRIDE: a global property beats the default and reaches the referenced runtime projects.
            $code = Invoke-Logged (Join-Path $work 'override.log') { & dotnet build -c Debug -nologo -v:m -p:GoTargetArch=riscv64 }
            $refused = Select-String -Path (Join-Path $work 'override.log') -SimpleMatch "$hostOS/riscv64 is not a target" -Quiet
            if ($code -ne 0 -and $refused) { $verdicts += "PASS (OVERRIDE): -p:GoTargetArch=riscv64 reached the runtime, refused as $hostOS/riscv64" }
            else { $verdicts += "FAIL (OVERRIDE): build exited $code; the layout check did not refuse $hostOS/riscv64" }
        } finally { Pop-Location }
    }

    # TWIN: the module's golang.org/x/net/dns/dnsmessage beside net, which imports the standard library's own copy.
    $twin = Join-Path $work 'twin'
    Copy-Item -Recurse (Join-Path $PSScriptRoot 'vendored') $twin
    Push-Location $twin
    try {
        $want = (& go run . 2>&1 | ForEach-Object { "$_" }) -join "`n"
        if ($LASTEXITCODE -ne 0) { throw "go run of the TWIN fixture exited $LASTEXITCODE" }
        $twinTree = Join-Path $work 'twin-converted'
        $code = Invoke-Logged (Join-Path $work 'twin-convert.log') { & $Converter -recurse -tests -go2cspath $runtimeRoot . $twinTree }
        $twinApp = Join-Path $twinTree 'src/example.com/vendoredtwin/example.com.vendoredtwin'
        if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'twin-build.log') { & dotnet build "$twinApp.csproj" -c Debug -nologo -v:m } }

        # The program runs before its tests are built: both build into one folder, and a build of the tests leaves the
        # program's executable starting the test host.
        $actual = (& dotnet run --project "$twinApp.csproj" -c Debug --no-build 2>&1 | ForEach-Object { "$_" }) -join "`n"
        if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'twin-tests-build.log') { & dotnet build "$twinApp.tests.csproj" -c Debug -nologo -v:m } }
        if ($code -ne 0) {
            $verdicts += "FAIL (TWIN): the conversion or a build exited $code$(Get-FirstError (Join-Path $work 'twin-tests-build.log'))"
        } else {
            $env:GO2CS_MODULE_ROOT = $twin # the host runs in a copy of the module, as `go test` runs inside it
            $testsCode = Invoke-Logged (Join-Path $work 'twin-tests.log') { & dotnet run --project "$twinApp.tests.csproj" -c Debug --no-build -- '-test.v' }
            Remove-Item Env:GO2CS_MODULE_ROOT
            $passed = Select-String -Path (Join-Path $work 'twin-tests.log') -SimpleMatch 'PASS: TestTwin' -Quiet
            if ($actual -eq $want -and $testsCode -eq 0 -and $passed) { $verdicts += "PASS (TWIN): no flags, the program and its test host run with both packages of one import path" }
            else { $verdicts += "FAIL (TWIN): the program printed '$actual', want '$want'; the test host exited $testsCode$(if ($line = Select-String -Path (Join-Path $work 'twin-tests.log') -Pattern 'FileNotFoundException' | Select-Object -First 1) { ": $($line.Line.Trim())" })" }
        }
    } finally { Pop-Location }

    # IN-PLACE: the deployed shape. deploy-core stages the same clean runtime root and writes its own props; the
    # conversion then runs with the deploy root as its only root.
    $deploy = Join-Path $work 'deploy'
    $code = Invoke-Logged (Join-Path $work 'deploy.log') { & pwsh -NoProfile -File (Join-Path $runtimeRoot 'deploy-core.ps1') -Target $deploy -NoBuild }
    if ($code -ne 0) {
        $verdicts += "FAIL (IN-PLACE): deploy-core exited $code$(Get-FirstError (Join-Path $work 'deploy.log'))"
    } else {
        Push-Location $module
        try { $code = Invoke-Logged (Join-Path $work 'convert-inplace.log') { & $Converter -recurse -go2cspath $deploy . } }
        finally { Pop-Location }
        $inPlaceApp = Join-Path $deploy 'src/example.com/localrefsplatform'
        # The arm is about deploy-core's props: a converter that overwrote it with its own (which records the
        # platform too) would pass every other check here.
        $deployProps = Get-Content -Raw (Join-Path $deploy 'Directory.Build.props')
        if ($code -ne 0 -or -not (Test-Path $inPlaceApp)) {
            $verdicts += "FAIL (IN-PLACE): go2cs -recurse exited $code$(Get-FirstError (Join-Path $work 'convert-inplace.log'))"
        } elseif ($deployProps -notmatch 'Written by deploy-core\.ps1') {
            $verdicts += "FAIL (IN-PLACE): the conversion replaced deploy-core's Directory.Build.props"
        } else {
            Push-Location $inPlaceApp
            try {
                # No flags: the platform default is the one deploy-core wrote into the deploy root's props.
                $code = Invoke-Logged (Join-Path $work 'build-inplace.log') { & dotnet build -c Debug -nologo -v:m }
                if ($code -ne 0) {
                    $verdicts += "FAIL (IN-PLACE): dotnet build exited $code$(Get-FirstError (Join-Path $work 'build-inplace.log'))"
                } else {
                    $actual = (& dotnet run -c Debug --no-build 2>&1 | ForEach-Object { "$_" }) -join "`n"
                    $runCode = $LASTEXITCODE
                    if ($runCode -ne 0 -or $actual -ne $expected) {
                        $verdicts += "FAIL (IN-PLACE): dotnet run exited $runCode, printed '$actual', want '$expected'"
                    } else { $verdicts += "PASS (IN-PLACE): no flags, converted inside a deploy-core root, built and printed what go run prints ($hostOS)" }
                }
                $verdicts += Get-CopiesVerdict 'IN-PLACE' @(Get-ChildItem -Path 'greet' -Filter *.csproj)[0].FullName
                $verdicts += Get-SwitchedOutputVerdict 'IN-PLACE' (Join-Path $work 'build-inplace-alone.log') $expected @($deploy)
            } finally { Pop-Location }
        }
    }

    # OLDER: the same tree, and a runtime root as it was before the library's default became the machine's own. Last, since
    # it changes the runtime root the other arms read.
    if (Test-Path $app) {
        Remove-Item (Join-Path $runtimeRoot 'core/GoHostTarget.props')
        foreach ($props in 'Directory.Build.props', 'core/Directory.Build.props') {
            $path = Join-Path $runtimeRoot $props
            $text = [System.IO.File]::ReadAllText($path)
            $older = [regex]::Replace($text, '(?m)^\s*<Import Project="[^"]*GoHostTarget\.props"[^>]*/>\r?\n', '')
            if ($older -eq $text) { throw "$props does not import GoHostTarget.props: the OLDER arm has no older root" }
            [System.IO.File]::WriteAllText($path, $older)
        }

        # What the other arms built would hide a build at another platform.
        Get-ChildItem -Path $runtimeRoot -Recurse -Directory -Include bin, obj, Generated | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
        Remove-Item -Recurse -Force (Join-Path $converted '.artifacts') -ErrorAction SilentlyContinue

        $default = "$(& dotnet msbuild (Join-Path $runtimeRoot 'core/os/os.csproj') -getProperty:GoTargetOS -nologo)".Trim()
        Push-Location $app
        try {
            $code = Invoke-Logged (Join-Path $work 'build-older.log') { & dotnet build -c Debug -nologo -v:m }
            if ($default -ne 'windows') {
                $verdicts += "FAIL (OLDER): the older root's own default reads '$default', not windows: the arm proves nothing"
            } elseif ($code -ne 0) {
                $verdicts += "FAIL (OLDER): dotnet build exited $code$(Get-FirstError (Join-Path $work 'build-older.log'))"
            } else {
                $actual = (& dotnet run -c Debug --no-build 2>&1 | ForEach-Object { "$_" }) -join "`n"
                $runCode = $LASTEXITCODE
                if ($runCode -ne 0 -or $actual -ne $expected) {
                    $verdicts += "FAIL (OLDER): dotnet run exited $runCode, printed '$actual', want '$expected'"
                } else { $verdicts += "PASS (OLDER): over a root whose default is windows/amd64, no flags, printed what go run prints ($hostOS)" }
            }
        } finally { Pop-Location }
    }
} finally {
    $verdicts | ForEach-Object { Write-Host $_ }
    if (-not $KeepWork) { Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue }
    else { Write-Host "work directory kept: $work" }
}

if ($verdicts.Count -eq 0 -or @($verdicts | Where-Object { $_ -like 'FAIL*' }).Count -gt 0) { exit 1 }
exit 0
