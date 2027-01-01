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
      DEPLOYED   a project of the library deploy-core stages evaluates to what the same project of the clone does: the twins,
                 the trim mark, the standard library's flag and the files of golib's that carry them (J595).
      OUTPUT     after the DEFAULT and the IN-PLACE build, the output folder of each library, the converted one and those
                 of the standard library, holds that library's assembly and no copy of what it references.
      COPIES     with GoCopyReferencesToLibraryOutput=true the copies are beside the library, as .NET makes them.
      OLD COPIES a library's output folder that holds such copies, and a reference that changed since: the next build
                 warns that they are out of date, names the folder and deletes nothing. With the folder deleted, as the
                 warning says, the next build writes the library alone, without a warning, and what loads the library from
                 there is told that the reference is missing.
      PUBLISH    `dotnet publish` of the library itself writes what the library references too, and the library loads from
                 there; its build folder still holds the library alone.
      NOT PASSED ON  a program with DisableTransitiveProjectReferences=true that references the library alone: its build
                 takes what the library references from where that is built, and the program runs. The same through a C#
                 library that has the property too, with a satellite assembly of what that one references; its publish holds
                 all of it.
      TWO VERSIONS  two such libraries, each over its own version of one assembly, and a program with the property over both:
                 whichever of them the program names first, it runs with the higher version, as with .NET's default, and
                 its publish holds that one with its .pdb and its satellite assembly.
      TWIN       a module that brings golang.org/x/net/dns/dnsmessage beside net, which imports the standard library's own
                 copy of that package: the program and its -tests host run and pass, since the host's project names both
                 packages (J475). So does the project that go2cs 1.26.12.2 and earlier write, which leaves out the
                 standard library's: the build takes that one from where it is built.

      NAMED      the tree and the library come to one target, whatever the environment names of it: nothing, the operating
                 system, the architecture. Evaluated, not built, for trees converted for three platforms, on each of four
                 machines (GoHostTarget is given). The tree hands its target to the library only where that differs from
                 the machine's, so the library must complete a half-named target as the tree does: with GoTargetOS=linux
                 alone on linux/arm64 it took linux/amd64, and the program stopped at its start.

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
# A copy that is a link to the built file never goes out of date, and OLD COPIES would find none.
Remove-Item Env:CreateHardLinksForCopyFilesToOutputDirectoryIfPossible, Env:CreateHardLinksForCopyAdditionalFilesIfPossible, Env:CreateHardLinksForCopyLocalIfPossible, Env:CreateHardLinksForPublishFilesIfPossible -ErrorAction SilentlyContinue
$hostOS = if ($IsWindows) { 'windows' } elseif ($IsMacOS) { 'darwin' } else { 'linux' }
$withCopies = '-p:GoCopyReferencesToLibraryOutput=true'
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

# OUTPUT: a build folder with no runtimeconfig.json is a library's. Its own assembly is the only one it may hold.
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
    # Windows' own: the tar of Git Bash, first in the path there, takes the C: of the archive's name for a host.
    $tar = if ($IsWindows) { Join-Path $env:SystemRoot 'System32/tar.exe' } else { 'tar' }
    & $tar -xf $archive -C $runtime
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
            $verdicts += Get-OutputVerdict 'DEFAULT' @((Join-Path $runtimeRoot 'core'), (Join-Path $converted '.artifacts/bin'))

            # COPIES, then OLD COPIES: the switch writes them.
            $load = 'try { [Reflection.Assembly]::LoadFrom((Get-ChildItem $env:GREET_FOLDER -Filter *greet.dll).FullName).GetTypes().Where({ $_.Name -eq "greet_package" })[0].GetMethod("Greeting").Invoke($null, @()).ToString() } catch { "$_" }'
            $code = Invoke-Logged (Join-Path $work 'old-copies.log') { & dotnet build $greet -c Debug -nologo -v:m $withCopies }
            $env:GREET_FOLDER = "$(& dotnet msbuild $greet -getProperty:TargetDir -p:Configuration=Debug)".Trim()
            $before = & pwsh -NoProfile -Command $load
            $had = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            if ($code -eq 0 -and $had -gt 1 -and $before -eq 'GOOD DAY') { $verdicts += "PASS (COPIES): with $withCopies the library's folder holds $had assemblies, and the library loads from there" }
            else { $verdicts += "FAIL (COPIES): with $withCopies the build exited $code, the folder holds $had assemblies, loaded: '$before'" }
            $voice = Join-Path $app 'greet/voice/voice.cs'
            [System.IO.File]::WriteAllText($voice, [System.IO.File]::ReadAllText($voice).Replace('good day', 'good evening'))
            if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'new-build.log') { & dotnet build $greet -c Debug -nologo -v:m } }
            $told = Select-String -Path (Join-Path $work 'new-build.log') -Pattern 'warning GO2CS3006: .*out of date.*greet' -Quiet
            if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'silenced.log') { & dotnet build $greet -c Debug -nologo -v:m -warnAsMessage:GO2CS3006 } }
            $toldSilenced = Select-String -Path (Join-Path $work 'silenced.log') -SimpleMatch 'out of date' -Quiet
            $kept = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            Remove-Item -LiteralPath $env:GREET_FOLDER -Recurse -Force
            if ($code -eq 0) { $code = Invoke-Logged (Join-Path $work 'folder-deleted.log') { & dotnet build $greet -c Debug -nologo -v:m } }
            $toldAgain = Select-String -Path (Join-Path $work 'folder-deleted.log') -SimpleMatch 'out of date' -Quiet
            $after = & pwsh -NoProfile -Command $load
            $left = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            if ($code -eq 0 -and $before -eq 'GOOD DAY' -and $told -and -not $toldSilenced -and $had -gt 1 -and $kept -eq $had -and -not $toldAgain -and $left -eq 1 -and $after -match 'Could not load file or assembly') {
                $verdicts += "PASS (OLD COPIES): the build names the folder and deletes nothing; with the folder deleted it holds the library alone"
            } else { $verdicts += "FAIL (OLD COPIES): build exited $code; before '$before', $had assemblies, warned: $([bool] $told), silenced: $([bool] $toldSilenced), $kept kept; folder deleted: $left, warned: $([bool] $toldAgain), after '$after'" }

            # PUBLISH: under an output root a library is not publishable unless asked for.
            $published = Join-Path $work 'published'
            $code = Invoke-Logged (Join-Path $work 'publish.log') { & dotnet publish $greet -c Debug -nologo -v:m -p:IsPublishable=true -o $published }
            $left = @(Get-ChildItem $env:GREET_FOLDER -Filter *.dll).Count
            $env:GREET_FOLDER = $published
            $after = & pwsh -NoProfile -Command $load
            $holds = @(Get-ChildItem $published -Filter *.dll -ErrorAction SilentlyContinue).Count
            if ($code -eq 0 -and $after -eq 'GOOD EVENING' -and $holds -eq $had -and $left -eq 1) { $verdicts += "PASS (PUBLISH): the library's publish holds $holds assemblies, and the library loads from there; its build folder holds itself alone" }
            else { $verdicts += "FAIL (PUBLISH): dotnet publish exited $code and wrote $holds assemblies, want $had; loaded: '$after'; the build folder holds $left" }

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
            $code = Invoke-Logged (Join-Path $work 'alone.log') { & dotnet run --project $alone -c Debug }
            if ($code -eq 0) { $verdicts += "PASS (NOT PASSED ON): a program that references the library alone, with DisableTransitiveProjectReferences=true, runs with what the library references" }
            else { $verdicts += "FAIL (NOT PASSED ON): the program that references the library alone exited $code$(Get-FirstError (Join-Path $work 'alone.log'))" }

            # NOT PASSED ON, through a library of the user's own that has the property too.
            $words = Join-Path $app 'words'
            $between = Join-Path $app 'between'
            $through = Join-Path $app 'through'
            New-Item -ItemType Directory -Path $words, $between, $through | Out-Null
            $project = { param($Lines, $References)
                $items = ($References | ForEach-Object { '<ProjectReference Include="{0}" />' -f $_ }) -join ''
                '<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><TargetFramework>net10.0</TargetFramework>{0}</PropertyGroup><ItemGroup>{1}</ItemGroup></Project>' -f $Lines, $items
            }
            $hidden = '<DisableTransitiveProjectReferences>true</DisableTransitiveProjectReferences>'
            Set-Content (Join-Path $words 'words.csproj') (& $project '' @())
            Set-Content (Join-Path $words 'words.cs') 'public static class Words { public static string Two(string culture) => new System.Resources.ResourceManager("words.Text", typeof(Words).Assembly).GetString("two", new System.Globalization.CultureInfo(culture)); }'
            foreach ($text in @('Text.resx', 'two'), @('Text.de.resx', 'zwei')) {
                Set-Content (Join-Path $words $text[0]) ('<root><resheader name="resmimetype"><value>text/microsoft-resx</value></resheader><resheader name="version"><value>2.0</value></resheader><resheader name="reader"><value>System.Resources.ResXResourceReader, System.Windows.Forms</value></resheader><resheader name="writer"><value>System.Resources.ResXResourceWriter, System.Windows.Forms</value></resheader><data name="two"><value>{0}</value></data></root>' -f $text[1])
            }
            Set-Content (Join-Path $between 'between.csproj') (& $project $hidden @($greet, (Join-Path $words 'words.csproj')))
            Set-Content (Join-Path $between 'between.cs') 'public static class Between { public static string Say() => typeof(go.example.com.localrefsplatform.greet_package).GetMethod("Greeting").Invoke(null, null) + " " + Words.Two("en") + " " + Words.Two("de"); }'
            Set-Content (Join-Path $through 'through.csproj') (& $project "$hidden<OutputType>Exe</OutputType><PredefinedCulturesOnly>false</PredefinedCulturesOnly>" @(Join-Path $between 'between.csproj'))
            Set-Content (Join-Path $through 'through.cs') 'System.Console.WriteLine(Between.Say());'
            $said = (& dotnet run --project $through -c Debug 2>&1 | ForEach-Object { "$_" }) -join "`n"
            $code = $LASTEXITCODE
            $published = Join-Path $work 'published-between'
            $publishCode = Invoke-Logged (Join-Path $work 'publish-between.log') { & dotnet publish $between -c Debug -nologo -v:m -p:IsPublishable=true -o $published }
            $missing = @(@('*greet.dll', 'words.dll', 'de/words.resources.dll', 'golib.dll') | Where-Object { -not (Test-Path (Join-Path $published $_)) })
            if ($code -eq 0 -and $said -match 'two zwei$' -and $publishCode -eq 0 -and $missing.Count -eq 0) { $verdicts += "PASS (NOT PASSED ON): the same through a library with that property, with a satellite assembly; the library's publish holds them all" }
            else { $verdicts += "FAIL (NOT PASSED ON): through a library with that property the program exited $code and printed '$said'; the library's publish exited $publishCode and lacks '$($missing -join ', ')'" }

            # TWO VERSIONS: the text and the satellite assembly are those of the version that runs.
            foreach ($version in 1, 2) {
                $word = Join-Path $app "word$version"
                $user = Join-Path $app "user$version"
                New-Item -ItemType Directory -Path $word, $user | Out-Null
                Set-Content (Join-Path $word "word$version.csproj") (& $project "<AssemblyName>word</AssemblyName><RootNamespace>word</RootNamespace><AssemblyVersion>$version.0.0.0</AssemblyVersion>" @())
                Set-Content (Join-Path $word 'word.cs') ('public static class Word { public static string Say() => "version NUMBER " + new System.Resources.ResourceManager("word.Text", typeof(Word).Assembly).GetString("two", new System.Globalization.CultureInfo("de")); }'.Replace('NUMBER', $version))
                foreach ($text in 'Text.resx', 'Text.de.resx') { Set-Content (Join-Path $word $text) ((Get-Content -Raw (Join-Path $words $text)) -replace '<value>(two|zwei)</value>', "<value>`$1 $version</value>") }
                Set-Content (Join-Path $user "user$version.csproj") (& $project $hidden @(Join-Path $word "word$version.csproj"))
                Set-Content (Join-Path $user 'user.cs') "public static class User$version { public static string Say() => Word.Say(); }"
            }
            foreach ($order in @(1, 2), @(2, 1)) {
                $name = "first$($order[0])"
                $folder = Join-Path $app $name
                New-Item -ItemType Directory -Path $folder | Out-Null
                Set-Content (Join-Path $folder "$name.csproj") (& $project "$hidden<OutputType>Exe</OutputType><PredefinedCulturesOnly>false</PredefinedCulturesOnly>" @($order | ForEach-Object { Join-Path $app "user$_/user$_.csproj" }))
                Set-Content (Join-Path $folder "$name.cs") 'System.Console.WriteLine(User1.Say() + ", " + User2.Say());'
                $said = (& dotnet run --project $folder -c Debug 2>&1 | ForEach-Object { "$_" }) -join "`n"
                $code = $LASTEXITCODE
                $published = Join-Path $work "published-$name"
                $publishCode = Invoke-Logged (Join-Path $work "publish-$name.log") { & dotnet publish $folder -c Debug -nologo -v:m -p:IsPublishable=true -o $published }
                $missing = @(@('word.dll', 'word.pdb', 'de/word.resources.dll') | Where-Object { -not (Test-Path (Join-Path $published $_)) })
                if ($code -eq 0 -and $said -eq 'version 2 zwei 2, version 2 zwei 2' -and $publishCode -eq 0 -and $missing.Count -eq 0) { $verdicts += "PASS (TWO VERSIONS): with version $($order[0]) named first the program runs with version 2, and its publish holds it" }
                else { $verdicts += "FAIL (TWO VERSIONS): with version $($order[0]) named first the program exited $code and printed '$said'; its publish exited $publishCode$(Get-FirstError (Join-Path $work "publish-$name.log")) and lacks '$($missing -join ', ')'" }
            }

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
            $passed = Select-String -Path (Join-Path $work 'twin-tests.log') -SimpleMatch 'PASS: TestTwin' -Quiet

            # The project as go2cs 1.26.12.2 and earlier write it, into a folder that does not hold the assembly yet.
            $text = [System.IO.File]::ReadAllText("$twinApp.tests.csproj")
            $older = $text -replace '(?m)^\s*<ProjectReference Include="[^"]*/vendor\.golang\.org\.x\.net\.dns\.dnsmessage\.csproj"[^\r\n]*\r?\n', ''
            if ($older -eq $text) { throw "the TWIN test project does not name the standard library's dnsmessage" }
            [System.IO.File]::WriteAllText("$twinApp.tests.csproj", $older)
            $olderCode = Invoke-Logged (Join-Path $work 'twin-older.log') { & dotnet run --project "$twinApp.tests.csproj" -c Debug "-p:OutDir=$(Join-Path $work 'twin-older')/" -- '-test.v' }
            $olderPassed = Select-String -Path (Join-Path $work 'twin-older.log') -SimpleMatch 'PASS: TestTwin' -Quiet
            Remove-Item Env:GO2CS_MODULE_ROOT
            if ($olderCode -eq 0 -and $olderPassed) { $verdicts += "PASS (TWIN): a test project that leaves out the standard library's package, as go2cs 1.26.12.2 wrote it, runs too" }
            else { $verdicts += "FAIL (TWIN): the test project without the standard library's package exited $olderCode$(Get-FirstError (Join-Path $work 'twin-older.log'))" }
            if ($actual -eq $want -and $testsCode -eq 0 -and $passed) { $verdicts += "PASS (TWIN): the program and its test host run with both packages of one import path" }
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
                $verdicts += Get-OutputVerdict 'IN-PLACE' @($deploy)
            } finally { Pop-Location }
        }

        # DEPLOYED: read after the conversion, whose Directory.Build.targets at the root core/'s own takes in.
        $settings = 'GoTwins', 'GoStandardLibrary', 'GoLibTwinsTargetsImported', 'GoLibTrimTargetsImported', 'GoLibSymbolsTargetsImported', 'GoLibPackTargetsImported', 'GoLibOutputTargetsImported'
        $readings = foreach ($library in $runtimeRoot, $deploy) {
            $read = & dotnet msbuild (Join-Path $library 'core/io/io.csproj') -nologo @($settings | ForEach-Object { "-getProperty:$_" }) -getItem:AssemblyMetadata | ConvertFrom-Json
            $marks = @($read.Items.AssemblyMetadata | ForEach-Object { "$($_.Identity)=$($_.Value)" } | Sort-Object)
            (@($settings | ForEach-Object { "$_=$($read.Properties.$_)" }) + $marks) -join ' '
        }
        if ($readings[0] -ne $readings[1] -or $readings[0] -notmatch 'GoTwins=true' -or $readings[0] -notmatch 'IsTrimmable=') {
            $verdicts += "FAIL (DEPLOYED): core/io evaluates to '$($readings[1])', in the clone to '$($readings[0])'"
        } else { $verdicts += "PASS (DEPLOYED): core/io evaluates to what it does in the clone: $($readings[1])" }
    }

    # NAMED: what the project of the tree evaluates to, against what a project of the library evaluates to with what the tree
    # hands it. The machine is given by name, so one host reads all four.
    $wrong = @()
    $right = 0
    foreach ($platform in 'linux/amd64', 'linux/arm64', 'darwin/arm64') {
        $tree = Join-Path $work "named-$($platform.Replace('/', '-'))"
        Push-Location $module
        try { $code = Invoke-Logged (Join-Path $work 'convert-named.log') { & $Converter -recurse -platforms $platform -go2cspath $runtimeRoot . $tree } }
        finally { Pop-Location }
        $project = Join-Path $tree 'src/example.com/localrefsplatform/example.com.localrefsplatform.csproj'
        if ($code -ne 0 -or -not (Test-Path $project)) { $wrong += "the conversion for $platform exited $code"; continue }
        foreach ($machine in 'linux/amd64', 'linux/arm64', 'darwin/arm64', 'windows/amd64') {
            $own = $machine.Split('/')
            foreach ($named in @('', ''), @($own[0], ''), @('linux', ''), @('', 'arm64') | Sort-Object { "$_" } -Unique) {
                $env:GoTargetOS = $named[0]
                $env:GoTargetArch = $named[1]
                try {
                    $read = & dotnet msbuild $project -nologo "-p:GoHostTarget=$machine" -getProperty:GoTargetOS -getProperty:GoTargetArch -getItem:ProjectReference | ConvertFrom-Json
                    $handed = @($read.Items.ProjectReference | ForEach-Object { $_.AdditionalProperties } | Where-Object { $_ } | Sort-Object -Unique)
                    $given = @($handed | ForEach-Object { $_.Split(';') } | Where-Object { $_ } | ForEach-Object { "-p:$_" })
                    $library = & dotnet msbuild (Join-Path $runtimeRoot 'core/runtime/runtime.csproj') -nologo "-p:GoHostTarget=$machine" @given -getProperty:GoTargetOS -getProperty:GoTargetArch | ConvertFrom-Json
                } finally { Remove-Item Env:GoTargetOS, Env:GoTargetArch -ErrorAction SilentlyContinue }
                $ours = "$($read.Properties.GoTargetOS)/$($read.Properties.GoTargetArch)"
                $theirs = "$($library.Properties.GoTargetOS)/$($library.Properties.GoTargetArch)"
                if ($ours -eq $theirs -and $ours -match '^\w+/\w+$') { $right++ }
                else { $wrong += "a tree for $platform on $machine with GoTargetOS='$($named[0])' GoTargetArch='$($named[1])': the tree $ours, the library $theirs" }
            }
        }
    }
    if ($right -gt 0 -and -not $wrong) { $verdicts += "PASS (NAMED): the tree and the library come to one target in $right cases of machine, tree and what the environment names" }
    else { $verdicts += "FAIL (NAMED): $right cases right, $($wrong.Count) wrong; $($wrong -join '; ')" }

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
