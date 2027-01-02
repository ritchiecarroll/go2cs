<#
.SYNOPSIS
    Refuses a conversion repository's folder whose C# is not the package's for each system the package has.

.DESCRIPTION
    First the files: every Go file that one of the release's targets compiles has its C# file, once, and no target compiles the C# of
    a Go file it leaves out (NugetgoLayout.psm1). With -Build, the assemblies too: the folder's projects are built for each of the
    package's RIDs, and each assembly is held to the package's own with the release's comparison, which leaves out what a build stamps
    (GoAssemblyMaterial.psm1). go2cs-gen names the interceptors of a source file by a hash of the file's full path, so an assembly that
    has them is never the same bytes in two folders: of such a one the names, without that hash, and the string literals are compared. The second one also finds what Go's file lists cannot show: a constant such as runtime.GOOS is in the C#.
    A repository published before has these findings; mousetrap-cs as built for go2cs 1.26.12.2 is the case it was written for. Exit code = findings.

.PARAMETER Package
    The release <ID>.nupkg.
.PARAMETER Folder
    The conversion repository's root folder.
.PARAMETER Build
    Build and compare the assemblies as well. The build output is written to a folder of its own and removed.
.PARAMETER ClosureVersion
    The go.* release to build against; the package's own when not given.
#>
#Requires -Version 7.0
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Package, [Parameter(Mandatory)][string]$Folder, [switch]$Build, [string]$ClosureVersion)

$ErrorActionPreference = 'Stop'
foreach ($name in 'NugetgoFlavors', 'NugetgoLayout', '../pushnuget/GoAssemblyMaterial') { Import-Module (Join-Path $PSScriptRoot "$name.psm1") -Force }
$Folder = (Resolve-Path -LiteralPath $Folder).Path
$findings = [System.Collections.Generic.List[string]]::new()

$zip = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $Package).Path)
$assemblies = @{}; $described = $null
try {
    foreach ($entry in $zip.Entries) {
        if ($entry.FullName -cne 'go2cs/source-metadata.txt' -and $entry.FullName -notmatch '^(lib|runtimes)/.*\.dll$') { continue }
        $stream = $entry.Open(); $buffer = [System.IO.MemoryStream]::new()
        try { $stream.CopyTo($buffer) } finally { $stream.Dispose() }
        if ($entry.FullName.EndsWith('.dll')) { $assemblies[$entry.FullName] = $buffer.ToArray() } else { $described = [System.Text.Encoding]::UTF8.GetString($buffer.ToArray()) }
    }
}
finally { $zip.Dispose() }
$fact = { param($key) [regex]::Match($described, "(?m)^$key (\S+)").Groups[1].Value }
$modPath, $goVersion, $release = 'module', 'module-version', 'go2cs-release' | ForEach-Object { & $fact $_ }
if (-not $modPath -or -not $goVersion -or -not $release) { throw "REFUSED: $Package does not say which module it is (go2cs/source-metadata.txt)" }
if (-not $ClosureVersion) { $ClosureVersion = $release }

# The three layouts of docs/NugetgoPublish.md, section 4, step 5: src/<module>, one folder below the root, or the root.
$leaf = @($modPath -split '/' | Where-Object { $_ -notmatch '^v\d+$' })[-1] -replace '\.v\d+$', ''
$at = @("src/$modPath", $leaf, '.' | Where-Object { Test-Path -LiteralPath (Join-Path $Folder $_) -PathType Container })[0]
$own = (Resolve-Path -LiteralPath (Join-Path $Folder $at)).Path

$source = (& go mod download -json "$modPath@$goVersion" | ConvertFrom-Json).Dir
if (-not $source) { throw "REFUSED: the Go module proxy gave no source for $modPath@$goVersion" }
foreach ($each in @(Find-NugetgoSourceFindings -Source $source -Folder $own)) { $findings.Add($each) }

if ($Build) {
    $scratch = Join-Path (Get-NugetgoRealTempPath) "nugetgo-source-$([guid]::NewGuid().ToString('N'))"
    $hashed = '(?<=^<\w+_)[0-9a-f]{8}(_Interceptors_g>F)[0-9A-F]{64}'
    # A goroutine's start names the C# file it stands in, and a file of one system stands in that system's folder here.
    $foldered = '(?<=^/_/.*/)(windows|linux|darwin)(-(amd64|arm64))?/(?=[^/]+\.cs$)'
    # The compiler numbers its closures and lambdas by the place of their method in the class, over all of its files in the order it gets them:
    # the packed build reads a folder, and the project here names its files one by one.
    $numbered = '(?<=^<>c__DisplayClass|^<>9__|^<[^>]*>[bg]__(\w+\|)?)\d+(?=_\d+$)'
    $names = @($assemblies.Keys | ForEach-Object { ($_ -split '/')[-1] } | Sort-Object -Unique)
    $rids = Get-NugetgoRidFlavors
    $warned = [System.Collections.Generic.SortedSet[string]]::new([StringComparer]::Ordinal)
    $perRid = [bool]@($assemblies.Keys | Where-Object { $_.StartsWith('runtimes/') }).Count
    try {
        foreach ($rid in $rids.Keys) {
            $goos, $goarch = $rids[$rid] -split '/', 2; $equal = $alike = 0
            # Where the pack built it: an assembly names its symbol file by a path with a hash of the project's folder in it.
            $copy = Join-Path $scratch $rid; $packedAt = "src/$modPath"
            # The compiler maps a path only where it begins with this one as the machine writes it: with '\' on Windows.
            $mapped = $copy + [System.IO.Path]::DirectorySeparatorChar
            foreach ($file in (Get-NugetgoSourceFiles $Folder).GetEnumerator()) {
                $key = if ($at -eq '.') { "$packedAt/$($file.Key)" } elseif ($file.Key.StartsWith("$at/")) { $packedAt + $file.Key.Substring($at.Length) } else { $file.Key }
                $to = Join-Path $copy $key; [void](New-Item -ItemType Directory -Force (Split-Path $to)); Copy-Item -LiteralPath $file.Value -Destination $to
            }
            $given = [ordered]@{ GoStdLibVersion = "$ClosureVersion"; GoTargetOS = "$goos"; GoTargetArch = "$goarch"; ContinuousIntegrationBuild = "true"; PathMap = "$mapped=/_/"; Go2csArtifactsRoot = "$mapped.artifacts/" }
            $projects = @{}
            foreach ($name in $names) { $projects[$name] = @(Get-ChildItem -LiteralPath (Join-Path $copy $packedAt) -Recurse -Filter ($name -replace '\.dll$', '.csproj'))[0] }
            # All in one build. When that fails, each on its own, below: the finding names the assembly that does not build.
            $together = $null; $joint = Join-Path $scratch "build-$rid"
            if (-not @($names | Where-Object { -not $projects[$_] }).Count) {
                try { $together = Build-NugetgoProjects -Projects @($names | ForEach-Object { $projects[$_].FullName }) -At $joint -Properties $given -Quiet }
                catch { Write-Host "  ${rid}: $($_.Exception.Message); each is built on its own now" }
            }
            foreach ($name in $names) {
                $project = $projects[$name]
                if (-not $project) { $findings.Add("the folder has no project for the package's $name"); continue }
                $out = Join-Path $copy ".built/$name"
                if ($together) { $assembly = $together[$project.FullName]; $log = if ($name -ceq $names[0]) { [System.IO.File]::ReadAllLines("$joint.log") } else { @() }; $code = 0 }
                else { $assembly = Join-Path $out $name; $log = & dotnet build $project.FullName -c Release -o $out --nologo -v q -nodeReuse:false @($given.Keys | ForEach-Object { "-p:$_=$($given[$_])" }); $code = $LASTEXITCODE }
                foreach ($line in @($log | Where-Object { "$_" -match ': warning ' })) { [void]$warned.Add(("$line" -replace '^.*[\\/](?=[^\\/]+: warning )' -replace '\s*\[[^\]]*\]$')) }
                if ($code) { $findings.Add("$name does not build for ${rid}: $(@($log | Where-Object { "$_" -match ' error ' })[0])"); continue }
                $packed = $assemblies[$(if ($perRid) { "runtimes/$rid/lib/net10.0/$name" } else { "lib/net10.0/$name" })]
                if (-not $packed) { $findings.Add("the package has no $name for $rid"); continue }
                $built = [System.IO.File]::ReadAllBytes($assembly)
                $why = Get-GoLibEntryDifference -Name $name -A $packed -B $built
                if (-not $why) { $equal++; continue }
                $first, $second = $packed, $built | ForEach-Object { Get-GoLibEntryNames -Bytes $_ }
                if (@(@($first.Names) + @($second.Literals) | Where-Object { $_ -match $hashed -or $_ -match $foldered -or $_ -match $numbered }).Count) {
                    $why = @(foreach ($set in 'Names', 'Literals') {
                        $a, $b = $first.$set, $second.$set | ForEach-Object { , @($_ | ForEach-Object { $_ -replace $hashed, '$1' -replace $foldered -replace $numbered } | Sort-Object -Unique -CaseSensitive) }
                        Compare-Object $a $b -CaseSensitive | Select-Object -First 6 | ForEach-Object { "$(if ($_.SideIndicator -eq '<=') { 'the package' } else { 'the folder' }) alone has '$($_.InputObject)'" }
                    }) -join ', '
                    if (-not $why) { $alike++; continue }
                }
                $findings.Add("${rid}: $name, first the package's: $why")
            }
            Write-Host "  $rid ($($rids[$rid])): of $($names.Count) assemblies built from the folder $equal are the package's$(if ($alike) { ", and $alike more but for a path or for the numbers of the compiler's own names" })"
            Remove-Item -Recurse -Force -LiteralPath $copy
        }
    }
    finally { if (Test-Path -LiteralPath $scratch) { Remove-Item -Recurse -Force -LiteralPath $scratch } }
    Write-Host "  warnings of these builds: $($warned.Count)"
    foreach ($line in $warned) { Write-Host "    $line" }
}

foreach ($each in $findings) { Write-Host "REFUSED: $each" }
if (-not $findings.Count) { Write-Host "OK  $at has the C# of every Go file of $modPath@$goVersion for $(@(Get-NugetgoFlavorPlatforms) -join ', ')" }
exit [Math]::Min($findings.Count, 100)
