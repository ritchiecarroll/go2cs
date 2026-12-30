# The trial of J614 on one system. Not part of the tools.
param([Parameter(Mandatory)][string]$Rid, [Parameter(Mandatory)][string]$Target, [string]$Missing, [string]$Keep)
$ErrorActionPreference = 'Stop'
$repo = Split-Path $PSScriptRoot; $tools = Join-Path $repo 'src/tools/nugetgo'; $release = '1.26.12.2'
Import-Module (Join-Path $tools 'NugetgoLayout.psm1') -Force
# The real path: through macOS's link to its temporary folder no project that references another builds (docs/KnownIssues.md, MSB3202).
$work = Join-Path (Get-NugetgoRealTempPath) "trial-$([guid]::NewGuid().ToString('N'))"; [void](New-Item -ItemType Directory $work)
$bad = 0
function Say([bool]$ok, [string]$text) { if (-not $ok) { $script:bad++ }; Write-Host "$(if ($ok) { 'OK  ' } else { 'FAIL' }) [$Rid] $text" }
$cases = @(
    @{ Name = 'mousetrap-cs'; Id = 'nugetgo.github.com.inconshreveable.mousetrap'; Go = 'v1.1.0'; At = 'mousetrap'; Project = 'github.com.inconshreveable.mousetrap'; Here = @{ windows = 'trap_windows.cs'; other = 'trap_others.cs' } }
    @{ Name = 'cobra-cs'; Id = 'nugetgo.github.com.spf13.cobra'; Go = 'v1.10.2'; At = 'src/github.com/spf13/cobra'; Project = 'github.com.spf13.cobra'; Here = @{ windows = 'command_win.cs'; other = 'command_notwin.cs' } }
)

# Before anything is judged, every package the checks need is brought into the package folder. nuget.org serves some version lists old, at
# some places (run 52801655627: NU1102, "nearest version 1.26.12.1", three days after the publish), and that is no fault of the layout. A restore
# that stops with NU1102 alone, on packages of this release that nuget.org does have, is made again, without NuGet's own copy of the list.
$probed = @(if ($Missing -and (Test-Path -LiteralPath $Missing)) { Get-Content -LiteralPath $Missing })
$served = $true
foreach ($case in $cases) {
    $copy = Join-Path $work "restore-$($case.Name)"; Copy-Item -Recurse -LiteralPath (Join-Path $PSScriptRoot $case.Name) -Destination $copy
    foreach ($for in 'windows-amd64', 'linux-amd64', 'linux-arm64', 'darwin-amd64', 'darwin-arm64') {
        $goos, $goarch = $for -split '-'
        for ($try = 1; $try -le 8; $try++) {
            $log = @(& dotnet restore (Join-Path $copy "$($case.At)/$($case.Project).csproj") --no-http-cache "-p:GoStdLibVersion=$release" "-p:GoTargetOS=$goos" "-p:GoTargetArch=$goarch" -v q 2>&1 | ForEach-Object { "$_" }); $code = $LASTEXITCODE
            if ($code -eq 0) { if ($try -gt 1) { Write-Host "LIST [$Rid] $($case.Name) for ${for}: restored at try $try" }; break }
            $errors = @([regex]::Matches(($log -join "`n"), 'error (\w+)') | ForEach-Object { $_.Groups[1].Value } | Select-Object -Unique)
            $lacks = @([regex]::Matches(($log -join "`n"), 'Unable to find package (\S+) with version') | ForEach-Object { $_.Groups[1].Value } | Select-Object -Unique)
            $there = @($lacks | Where-Object { $_ -like 'go.*' -and (Invoke-WebRequest -Method Head -SkipHttpErrorCheck "https://api.nuget.org/v3-flatcontainer/$_/$release/$_.$release.nupkg").StatusCode -eq 200 })
            if (($errors -join ',') -ne 'NU1102' -or -not $lacks.Count -or $there.Count -ne $lacks.Count) { Say $false "$($case.Name) does not restore for ${for}: $(@($log | Where-Object { $_ -match 'error' } | Select-Object -First 3) -join ' | ')"; break }
            Write-Host "LIST [$Rid] $($case.Name) for ${for}, try ${try}: nuget.org's list lacks $(@($lacks | ForEach-Object { "$_$(if ($probed -contains $_) { ' (probe: too)' } else { ' (probe: had it)' })" }) -join ', '); the package itself is there"
            if ($try -eq 8) { $served = $false } else { Start-Sleep -Seconds 15 }
        }
    }
    Remove-Item -Recurse -Force -LiteralPath $copy
}
if (-not $served) { Write-Host "NOT MEASURED on ${Rid}: nuget.org's list, not the layout. What follows can fail for that alone." }

foreach ($case in $cases) {
    $id = $case.Id
    # The published package of this release: the last one of this Go version whose go.* dependencies are of it.
    $versions = @((Invoke-RestMethod "https://api.nuget.org/v3-flatcontainer/$id/index.json").versions | Where-Object { $_ -like "$($case.Go.TrimStart('v'))*" -and $_ -notlike '*-*' })
    $package = $null
    foreach ($version in $versions[($versions.Count - 1)..0]) {
        $file = Join-Path $work "$id.$version.nupkg"
        Invoke-WebRequest "https://api.nuget.org/v3-flatcontainer/$id/$version/$id.$version.nupkg" -OutFile $file
        $zip = [System.IO.Compression.ZipFile]::OpenRead($file)
        try { $reader = [System.IO.StreamReader]::new($zip.GetEntry('go2cs/source-metadata.txt').Open()); $text = $reader.ReadToEnd(); $reader.Dispose() } finally { $zip.Dispose() }
        if ($text -match "(?m)^go2cs-release $([regex]::Escape($release))\s*$") { $package = $file; break }
    }
    if (-not $package) { Say $false "$id has no package for $release"; continue }

    # 0. What the folder of a build does to the assembly: once with the path map the check gave before (with '/' everywhere), once with
    # the machine's own. Only what is printed counts, not the outcome.
    if ($case.Name -eq 'mousetrap-cs') {
        Import-Module (Join-Path $repo 'src/tools/pushnuget/GoAssemblyMaterial.psm1') -Force
        $zip = [System.IO.Compression.ZipFile]::OpenRead($package)
        try { $stream = $zip.GetEntry("runtimes/$Rid/lib/net10.0/$($case.Project).dll").Open(); $buffer = [System.IO.MemoryStream]::new(); $stream.CopyTo($buffer); $stream.Dispose() } finally { $zip.Dispose() }
        $packed = $buffer.ToArray(); $pdb = { param($bytes) [regex]::Match([System.Text.Encoding]::Latin1.GetString($bytes), '[ -~]{6,}\.pdb').Value }
        Write-Host "WHY  [$Rid] .NET SDK $(& dotnet --version); the package names $(& $pdb $packed)"
        $there = Join-Path $work 'why'; $at = Join-Path $there 'src/github.com/inconshreveable'; [void](New-Item -ItemType Directory $at)
        Copy-Item (Join-Path $PSScriptRoot 'mousetrap-cs/Directory.Build.*') $there; Copy-Item -Recurse (Join-Path $PSScriptRoot 'mousetrap-cs/mousetrap') $at
        foreach ($root in "$there/", "$there$([System.IO.Path]::DirectorySeparatorChar)") {
            $out = Join-Path $there 'out'
            [void](& dotnet build (Join-Path $at "mousetrap/$($case.Project).csproj") -c Release -o $out --no-incremental --nologo -v q -nodeReuse:false "-p:GoStdLibVersion=$release" -p:ContinuousIntegrationBuild=true "-p:PathMap=$root=/_/" "-p:Go2csArtifactsRoot=$root.artifacts/")
            $built = [System.IO.File]::ReadAllBytes((Join-Path $out "$($case.Project).dll")); $why = Get-GoLibEntryDifference -Name "$($case.Project).dll" -A $packed -B $built
            Write-Host "WHY  [$Rid] mapped from '...$($root[-1])': $(if ($why) { 'differs from the package' } else { 'is the package''s' }); it names $(& $pdb $built)"
            if ($why -and $Keep -and $root[-1] -eq [System.IO.Path]::DirectorySeparatorChar) { [void](New-Item -ItemType Directory -Force $Keep); [System.IO.File]::WriteAllBytes((Join-Path $Keep 'built.dll'), $built); [System.IO.File]::WriteAllBytes((Join-Path $Keep 'package.dll'), $packed) }
        }
        Remove-Item -Recurse -Force -LiteralPath $there
    }

    # 1. The build a visitor makes: a copy of the repository, the README's command, no target named.
    $copy = Join-Path $work $case.Name; Copy-Item -Recurse -LiteralPath (Join-Path $PSScriptRoot $case.Name) -Destination $copy
    # The README here has the example of the page alone; the page itself is written by New-NugetgoConversionRepository.ps1.
    $project = Join-Path $copy "$($case.At)/$($case.Project).csproj"
    $log = & dotnet build $project -c Release "-p:GoStdLibVersion=$release" --nologo -v q -nodeReuse:false 2>&1
    Say ($LASTEXITCODE -eq 0) "$($case.Name) builds as its README says"
    if ($LASTEXITCODE) { $log | Select-Object -Last 8 | ForEach-Object { Write-Host "       $_" }; continue }
    Say (Test-Path (Join-Path $copy ".artifacts/$Target")) "$($case.Name) was built for $Target without being told"
    $asked = (& dotnet build $project -c Release "-p:GoStdLibVersion=$release" --nologo -getItem:Compile | Out-String | ConvertFrom-Json).Items.Compile.Identity | ForEach-Object { $_.Replace('\', '/') }
    $want = if ($Target -like 'windows*') { $case.Here.windows } else { $case.Here.other }; $not = if ($Target -like 'windows*') { $case.Here.other } else { $case.Here.windows }
    Say (@($asked | Where-Object { $_ -eq "$($Target.Split('-')[0])/$want" }).Count -eq 1 -and @($asked | Where-Object { $_ -like "*$not" }).Count -eq 0) "$($case.Name) compiles $want, and not $not"

    # 2. The page's example, run with the converted source of this repository. A build with no target named, again.
    $page = Join-Path $copy 'README.md'
    & pwsh -NoProfile -File (Join-Path $tools 'Invoke-NugetgoPageExample.ps1') -Page $page -Project $project -ClosureVersion $release | ForEach-Object { Write-Host "       $_" }
    Say ($LASTEXITCODE -eq 0) "$($case.Name): the example of its README, with the source"

    # 3. All five targets built here, against the published package.
    & pwsh -NoProfile -File (Join-Path $tools 'Assert-NugetgoRepositorySource.ps1') -Package $package -Folder (Join-Path $PSScriptRoot $case.Name) -Build | ForEach-Object { Write-Host "       $_" }
    Say ($LASTEXITCODE -eq 0) "$($case.Name): its assemblies for the five targets are the package's"
}
Remove-Item -Recurse -Force -LiteralPath $work -ErrorAction SilentlyContinue
Write-Host "$bad finding(s) on $Rid$(if (-not $served) { ', with packages missing by nuget.org''s list: NOT MEASURED' })"
exit $(if ($bad) { $bad } elseif (-not $served) { 99 } else { 0 })
