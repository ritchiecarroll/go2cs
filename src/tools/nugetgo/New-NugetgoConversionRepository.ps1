<#
.SYNOPSIS
    Writes the conversion repository's folder for a packed module: its files (docs/NugetgoPublish.md, section 4, step 5) and
    its README.md in the form of the pages (NugetgoPages.psm1).

.DESCRIPTION
    Everything is read from the release package and the converted tree it was packed from, so the folder says what the package
    is. The license, the NOTICE and the validation pages are the packed bytes. The counts, their day and the .NET SDK come
    from the packed proof pages and the caller; the checksum from the Go module proxy; the example's run from its record.
    A module whose projects reference other conversions keeps the converter's own layout, src/ and pkg/, with those beside it; a
    module with no Directory.Build.targets of its own lies flat; every other lies one directory below the root build files.
    A module whose C# differs by system gets the files of every system the package has, joined from the pack's own conversions
    (-Flavors; NugetgoLayout.psm1). Assert-NugetgoRepositorySource.ps1 and Assert-NugetgoConversionRepository.ps1 read the finished
    folder. Exit code 0 when both accept it.

.PARAMETER Module
    A key of nugetgo-modules.psd1, <module path>@v<version>.
.PARAMETER Package
    The release <ID>.nupkg.
.PARAMETER RecurseRoot
    The converted tree the package was packed from (PR).
.PARAMETER Flavors
    The pack's conversions of the module for each target: <the pack's -Scratch>/flavors. Without it the folder holds the one target
    of -RecurseRoot, which is refused for a package that differs by system.
.PARAMETER Folder
    The folder to write. It must not exist.
.PARAMETER Commit
    The go2cs commit of the conversion and the comparison.
.PARAMETER SdkVersion
    The .NET SDK that built and packed.
#>
#Requires -Version 7.0
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Module,
    [Parameter(Mandatory)][string]$Package,
    [Parameter(Mandatory)][string]$RecurseRoot,
    [string]$Flavors,
    [Parameter(Mandatory)][string]$Folder,
    [Parameter(Mandatory)][string]$Commit,
    [Parameter(Mandatory)][string]$SdkVersion,
    # The hand-written parts; pages/<conversion repository> beside this script when not given.
    [string]$PageParts,
    # The record of the example's run, run.txt beside the parts when not given.
    [string]$ExampleRun,
    [string]$ModulesFile = (Join-Path $PSScriptRoot 'nugetgo-modules.psd1')
)

$ErrorActionPreference = 'Stop'
foreach ($name in 'NugetgoReadme', 'NugetgoPages', 'NugetgoFlavors', 'NugetgoLayout') { Import-Module (Join-Path $PSScriptRoot "$name.psm1") -Force }
function Refuse([string]$why) { throw "REFUSED: $why" }
$utf8 = [System.Text.UTF8Encoding]::new($false)

$row = (Import-PowerShellDataFile -LiteralPath $ModulesFile)[$Module]
if (-not $row) { Refuse "$Module is not in $ModulesFile" }
$modPath, $goVersion = $Module -split '@', 2
$repository = $row.RepositoryUrl.TrimEnd('/').Split('/')[-1]
if (-not $PageParts) { $PageParts = Join-Path $PSScriptRoot "pages/$repository" }
$read = Read-NugetgoPageParts $PageParts
if ($read.Reasons.Count) { Refuse "the page parts of ${modPath}: $($read.Reasons -join '; ')" }
if (Test-Path -LiteralPath $Folder) { Refuse "$Folder exists: the folder is written fresh" }
# A folder this run did not finish is no folder to push.
trap { if ($Folder -and (Test-Path -LiteralPath $Folder)) { Remove-Item -Recurse -Force -LiteralPath $Folder }; break }
$moduleRoot = (Resolve-Path -LiteralPath (Join-Path $RecurseRoot "src/$modPath")).Path
$RecurseRoot = (Resolve-Path -LiteralPath $RecurseRoot).Path

# ---- the package ---------------------------------------------------------------------------------------------------------
$zip = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $Package).Path)
$packed = @{}
try {
    foreach ($entry in $zip.Entries) {
        if ($entry.FullName -notmatch '\.(nuspec|md|txt)$|^[^/]*$' -or $entry.FullName.EndsWith('/')) { continue }
        $stream = $entry.Open(); $buffer = [System.IO.MemoryStream]::new()
        try { $stream.CopyTo($buffer); $packed[$entry.FullName] = $buffer.ToArray() } finally { $stream.Dispose(); $buffer.Dispose() }
    }
    $names = @($zip.Entries | ForEach-Object { $_.FullName })
} finally { $zip.Dispose() }
$textOf = { param($name) $utf8.GetString($packed[$name]).TrimStart([char]0xFEFF) }
$nuspecName = @($packed.Keys | Where-Object { $_ -notmatch '/' -and $_.EndsWith('.nuspec') })[0]
$metadata = ([xml](& $textOf $nuspecName)).package.metadata
$id, $version = [string]$metadata.id, [string]$metadata.version
if ($version.Contains('-')) { Refuse "$id $version is a rehearsal: the repository carries the release" }
$licenseName = [string]$metadata.license.'#text'
$notices = @($packed.Keys | Where-Object { $_ -match '^(?i)notice(\.md|\.txt)?$' } | Sort-Object)
$proofPages = @($packed.Keys | Where-Object { $_.EndsWith('.md') -and $_ -cne 'README.md' -and $notices -cnotcontains $_ -and $_ -cne $licenseName } | Sort-Object)
$assemblies = @($names | Where-Object { $_ -match '^lib/.*\.dll$' } | ForEach-Object { ($_ -split '/')[-1] -replace '\.dll$' } | Sort-Object -Unique)
$rids = @($names | Where-Object { $_ -match '^runtimes/[^/]+/.*\.dll$' } | ForEach-Object { ($_ -split '/')[1] } | Sort-Object -Unique)
$dependencies = @{}
foreach ($node in $metadata.SelectNodes("//*[local-name()='dependency']")) { if ($node.id.StartsWith('nugetgo.')) { $dependencies[$node.id] = $node.version } }

if ($rids.Count -and -not $Flavors) { Refuse "$id differs by system, and -Flavors is not given: a folder with one system's C# is the wrong source on the others" }
$roots = [ordered]@{}
if ($Flavors) {
    foreach ($flavor in Get-NugetgoFlavors) {
        $roots[$flavor] = Join-Path $Flavors (Get-NugetgoFlavorFolder $flavor)
        if (-not (Test-Path -LiteralPath (Join-Path $roots[$flavor] "src/$modPath") -PathType Container)) { Refuse "$Flavors has no conversion of $modPath for $flavor" }
        $roots[$flavor] = (Resolve-Path -LiteralPath $roots[$flavor]).Path
    }
}

# ---- the files -----------------------------------------------------------------------------------------------------------
$skip = @('bin', 'obj', '.artifacts', 'Generated')
function Get-Tree([string]$Root) {
    foreach ($item in Get-ChildItem -LiteralPath $Root -Force) {
        if ($item.PSIsContainer) { if ($skip -cnotcontains $item.Name) { Get-Tree $item.FullName } } else { $item.FullName }
    }
}
$relative = { param($from, $path) [System.IO.Path]::GetRelativePath($from, $path).Replace('\', '/') }
$moduleFiles = @(Get-Tree $moduleRoot)
$projects = @($moduleFiles | Where-Object { $_.EndsWith('.csproj') -and $assemblies -ccontains [System.IO.Path]::GetFileNameWithoutExtension($_) } | Sort-Object { (& $relative $moduleRoot $_).Split('/').Count }, { $_ })
if (-not $projects.Count) { Refuse "no project under $moduleRoot is one of the package's" }
$leaf = @($modPath -split '/' | Where-Object { $_ -notmatch '^v\d+$' })[-1] -replace '\.v\d+$', ''
$nested = Test-Path -LiteralPath (Join-Path $moduleRoot 'Directory.Build.targets') -PathType Leaf
$base = if ($dependencies.Count) { "src/$modPath" } elseif ($nested) { $leaf } else { '' }
$place = { param($path) if ($base) { "$base/$path" } else { $path } }
$put = {
    param($name, $from, $bytes)
    $to = Join-Path $Folder $name
    [void](New-Item -ItemType Directory -Force -Path (Split-Path $to))
    if ($from) { Copy-Item -LiteralPath $from -Destination $to } else { [System.IO.File]::WriteAllBytes($to, $bytes) }
}
foreach ($name in 'Directory.Build.props', 'Directory.Build.targets') {
    if ($base -or -not (Test-Path -LiteralPath (Join-Path $moduleRoot $name))) { & $put $name (Join-Path $RecurseRoot $name) }
}
& $put '.gitignore' $null $utf8.GetBytes(".artifacts/`nbin/`nobj/`n")
& $put '.gitattributes' $null $utf8.GetBytes("# The C# is CRLF as go2cs writes it, and VALIDATION.md and its proof pages are the packed bytes: no conversion.`n* -text`n")
$bySystem = $false
if ($Flavors) {
    $folders = [ordered]@{}; foreach ($flavor in $roots.Keys) { $folders[$flavor] = Join-Path $roots[$flavor] "src/$modPath" }
    $joined = Join-NugetgoFlavorTrees -Folders $folders
    $bySystem = $joined.Folders.Count -gt 0
    foreach ($path in $joined.Files.Keys) { & $put (& $place $path) $null $joined.Files[$path] }
    # What the pack wrote beside the module, which no conversion has.
    foreach ($file in $moduleFiles) { $path = & $relative $moduleRoot $file; if ($path -notmatch '\.(cs|csproj|slnx)$' -and -not $joined.Files.Contains($path)) { & $put (& $place $path) $file } }
}
else { foreach ($file in $moduleFiles) { & $put (& $place (& $relative $moduleRoot $file)) $file } }
& $put (& $place 'nuget/README.md') $null $packed['README.md']
foreach ($name in @($licenseName) + $notices + $proofPages) { & $put $name $null $packed[$name] }

# The other conversions a packed project references, at the paths the conversion gave them, so that the repository builds as it is.
$beside = [ordered]@{}
foreach ($root in $(if ($Flavors) { @($roots.Values) } else { $RecurseRoot })) {
    $own = Join-Path $root "src/$modPath"
    $todo = [System.Collections.Generic.Queue[string]]::new([string[]]@($projects | ForEach-Object { Join-Path $own (& $relative $moduleRoot $_) })); $seen = @{}
    while ($todo.Count) {
        $project = [System.IO.Path]::GetFullPath($todo.Dequeue())
        if ($seen[$project] -or -not (Test-Path -LiteralPath $project)) { continue }
        $seen[$project] = $true
        foreach ($match in [regex]::Matches([System.IO.File]::ReadAllText($project), '<ProjectReference Include="([^"$]+)"')) { $todo.Enqueue((Join-Path (Split-Path $project) $match.Groups[1].Value.Replace('\', '/'))) }
        $at = & $relative $root (Split-Path $project)
        if (-not $at.StartsWith('pkg/') -or $beside.Contains($at)) { continue }
        $as = 'nugetgo.' + $at.Substring(4).Replace('/', '.')
        $owner = @($dependencies.Keys | Where-Object { $as -eq $_ -or $as.StartsWith("$_.", [StringComparison]::OrdinalIgnoreCase) } | Sort-Object Length -Descending)
        if (-not $owner.Count) { Refuse "a packed project references $at, which is no dependency of $id" }
        $beside[$at] = $owner[0]
    }
}
foreach ($at in @($beside.Keys)) {
    if ($Flavors) {
        $folders = [ordered]@{}; foreach ($flavor in $roots.Keys) { $there = Join-Path $roots[$flavor] $at; if (Test-Path -LiteralPath $there) { $folders[$flavor] = $there } }
        $joined = Join-NugetgoFlavorTrees -Folders $folders -OnePackage
        if ($joined.Folders.Count) { $bySystem = $true }
        foreach ($path in $joined.Files.Keys) { & $put "$at/$path" $null $joined.Files[$path] }
    }
    else { foreach ($file in Get-ChildItem -LiteralPath (Join-Path $RecurseRoot $at) -File -Force) { & $put "$at/$($file.Name)" $file.FullName } }
}
if ($bySystem) {
    $props, $targets = 'Directory.Build.props', 'Directory.Build.targets' | ForEach-Object { Join-Path $Folder $_ }
    & $put 'Directory.Build.props' $null $utf8.GetBytes((Set-NugetgoTargetProps ([System.IO.File]::ReadAllText($props))))
    & $put 'Directory.Build.targets' $null $utf8.GetBytes((Set-NugetgoTargetTargets ([System.IO.File]::ReadAllText($targets))))
}

# ---- the page ------------------------------------------------------------------------------------------------------------
$behavior = [bool]$row.NoGoTests
$summary = & $textOf 'VALIDATION.md'
$counts = @([regex]::Matches($summary, '(?m)^\| `(?<p>[^`]+)` \| (?<m>\d+) \| (?<d>\d+) \|') | ForEach-Object { [pscustomobject]@{ Path = $_.Groups['p'].Value; Matched = [int]$_.Groups['m'].Value; Disclosed = [int]$_.Groups['d'].Value } })
$days = @($proofPages | ForEach-Object { [regex]::Match((& $textOf $_), '(?m)^\*Validated (\d{4}-\d\d-\d\d)\*').Groups[1].Value } | Where-Object { $_ } | Sort-Object -Unique)
# A test that fails in Go and in C# counts as matched and shows nothing: the pages must say how many.
$both = 0; foreach ($name in $proofPages) { $both += [regex]::Matches((& $textOf $name), '(?m)^\| `[^`]+` \| fail \| fail \|').Count }
if ($both -and -not ((& $textOf 'README.md') -match "(?s)\b$both of the.{0,60}fail in Go")) { Refuse "$both matched tests fail in Go too, and the page does not say so: put '$both of the matched tests fail in Go ...' into Tested or Limits of $PageParts" }
if (-not $behavior -and (-not $counts.Count -or -not $days.Count)) { Refuse 'the packed VALIDATION.md gives no counts, or its proof pages no day' }
$sum = (& go mod download -json "$modPath@$goVersion" | ConvertFrom-Json).Sum
if (-not $sum) { Refuse "the Go module proxy gave no checksum for $Module" }
$release = [regex]::Match((& $textOf 'README.md'), '/badge/go2cs-@(\d+\.\d+\.\d+\.\d+)-').Groups[1].Value
if (-not $release) { Refuse "the package page of $id names no go2cs release" }

$factArgs = @{
    Id = $id; ModulePath = $modPath; GoVersion = $goVersion; PackageVersion = $version; ClosureVersion = $release; StdLibGoVersion = $release -replace '\.\d+$'
    RepositoryUrl = $row.RepositoryUrl; LicenseSpdx = $row.LicenseSpdx; Upstream = $row.Upstream; Author = [bool]$row.UpstreamPublishes; Checksum = $sum
    ManyProjects = @($projects | Where-Object { (Split-Path $_) -ceq $moduleRoot }).Count -eq 0
}
if ($behavior) { $factArgs.BehaviorRids = 5 }
else { $factArgs.Matched = ($counts | Measure-Object Matched -Sum).Sum; $factArgs.Disclosed = ($counts | Measure-Object Disclosed -Sum).Sum; $factArgs.Date = $days[-1] }
$facts = New-NugetgoPageFacts @factArgs

$code = { param($text) '`' + $text + '`' }
$table = [System.Collections.Generic.List[string]]::new()
$table.AddRange([string[]]@('| Path | What it is |', '|:--|:--|'))
$table.Add("| $(if ($base) { & $code "$base/" } else { '`*.cs`, `*.csproj` and the folders beside them' }) | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |")
if ($bySystem) { $table.Add('| `windows/`, `linux/`, `darwin/` in a package''s folder | the C# files that differ by system. A name such as `linux-arm64/` has the files of one processor. The project compiles the common files and those of the system it is built for |') }
if ($nested) { $table.Add("| $(& $code (& $place 'Directory.Build.targets')) | written by the nugetgo pack: the assembly's copyright names the upstream holder |") }
$table.Add("| $(& $code (& $place 'nuget/README.md')) | the package's page on nuget.org, as packed |")
$table.Add('| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |')
$table.Add("| $(& $code $licenseName) | the upstream license, verbatim ($($row.LicenseSpdx)) |")
foreach ($at in $beside.Keys) { $table.Add("| $(& $code "$at/") | the conversion of a dependency, which the module's projects reference. The package depends on $(& $code $beside[$at]) instead; it is here so that this repository builds as it is |") }
foreach ($name in $notices) { $table.Add("| $(& $code $name) | the upstream notice that the Apache License asks to carry, verbatim |") }
$table.Add("| $(@($proofPages | Sort-Object { $_ -cne 'VALIDATION.md' }, { $_ } | ForEach-Object { & $code $_ }) -join ', ') | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |")
$here = $table -join "`n"
if ($dependencies.Count) { $here += "`n`n" + (Format-NugetgoPageText 'The tree is the converter''s own: the module''s projects reach the ones under `pkg/` by relative paths, so `src/` and `pkg/` keep the paths the conversion gave them.') }
elseif ($nested) { $here += "`n`n" + (Format-NugetgoPageText "The module sits one directory below the root build files on purpose: ``$base/Directory.Build.targets`` imports the nearest ``Directory.Build.targets`` above its own directory, which is the root one.") }

$shown = @(if ((Split-Path $projects[0]) -ceq $moduleRoot -or $projects.Count -gt 4) { $projects[0] } else { $projects })
$build = '```' + "`n" + $(if ($base) { "cd $base`n" }) + (@($shown | ForEach-Object { "dotnet build $(& $relative $moduleRoot $_) -c Release -p:GoStdLibVersion=$release" }) -join "`n") + "`n" + '```' + "`n`n" +
    (Format-NugetgoPageText "This needs the .NET 10 SDK alone. The restore takes the ``go.*`` packages from nuget.org. ``-p:GoStdLibVersion=$release`` pins the go2cs standard-library release the package was built against; without it the build takes the newest ``$(($release -split '\.')[0..1] -join '.').*``.") +
    $(if ($bySystem) { "`n`n" + (Format-NugetgoPageText 'The build takes the files of the system it runs on. For another system, add for example `-p:GoTargetOS=linux -p:GoTargetArch=arm64`. The systems are `windows`, `linux` and `darwin`, which is macOS; the processors are `amd64` and `arm64`, and `windows` has `amd64` alone.') })

$how = if ($bySystem) { "$(& $code 'go2cs -recurse=nuget'), once for each target ($(@($roots.Keys | ForEach-Object { & $code $_ }) -join ', ')), and joined into one tree," } else { & $code 'go2cs -recurse=nuget -platforms linux/amd64' }
$made = "Converted with $how at go2cs commit ``$($Commit.Substring(0, 10))``, against the ``go.*`` packages of release $release. Built and packed with the .NET SDK $SdkVersion."
$made += if ($behavior) { ' The package ships the runs of the sample program as `VALIDATION.md`.' }
         else { " The module's Go tests were converted and compared at the same commit: $(@($counts | ForEach-Object { "``$($_.Path)`` $($_.Matched) matched, $($_.Disclosed) disclosed" }) -join '; ').$(if ($both) { " $both of the matched tests fail in Go as well: *$(if ((@($read.Parts.Tested) -join ' ') -match "\b$both of the") { 'What was tested' } else { 'Differences and limits' })* says why." }) The package ships that report as ``VALIDATION.md``." }

$goVersionPlain = $goVersion.TrimStart('v')
$notes = "A rebuild of the same Go version adds a fourth, revision part: ``$goVersionPlain.N``, where N counts up from 1. The package holds " +
    $(if ($assemblies.Count -eq 1) { 'one assembly.' } else { "$($assemblies.Count) assemblies, one for each package of the module: $(@($assemblies | ForEach-Object { & $code $_ }) -join ', ')." }) +
    $(if ($rids.Count) { " Its builds differ by platform, so ``lib/net10.0/`` carries the Windows one and ``runtimes/<rid>/lib/net10.0/`` carries each runtime's ($($rids -join ', '))." } else { ' Its builds are equal on every platform, so it carries one set.' }) +
    $(if ($dependencies.Count) { " It depends on $(@($dependencies.Keys | Sort-Object | ForEach-Object { "$(& $code $_) $($dependencies[$_])" }) -join ' and ')." })

if (-not $ExampleRun) { $ExampleRun = Join-Path $PageParts 'run.txt' }
$reasons = @(Test-NugetgoExampleRun -Text (& $textOf 'README.md') -Record $ExampleRun)
if ($reasons.Count) { Refuse "the example: $($reasons -join '; ')" }
$run = @((Read-NugetgoPageText $ExampleRun) -split "`n" | Where-Object { $_.StartsWith('ran ') })[0]
if ($run -notmatch '^ran (?<day>\S+) on (?<rid>\S+) with (?<with>.+)$') { Refuse "$ExampleRun gives no run" }
$day, $rid, $with = $Matches['day'], $Matches['rid'], $Matches['with']
if ($with -match '-int\.\d+$') { $with = 'this package' } # the rehearsal package has the release's assemblies, and its name says nothing to a visitor
$badges = @((& $textOf 'README.md') -split "`r?`n" | Where-Object { $_.StartsWith('[![') } | ForEach-Object { $_ -replace '\\$' }) -join "`n"
$license = "The conversion is a derivative of the upstream source and carries its license. [$licenseName]($licenseName) is the upstream license, verbatim ($($row.LicenseSpdx))." +
    $(if ($notices.Count) { " [$($notices[0])]($($notices[0])) is the upstream's notice, verbatim." })

$pageArgs = @{
    Facts = $facts; Parts = $read.Parts; Badges = $badges; Here = $here; Build = $build; Made = (Format-NugetgoPageText $made); License = (Format-NugetgoPageText $license)
    Notes = $notes; ExampleRun = "run on $rid on $day, with $with"
}
if (-not $row.UpstreamPublishes) { $pageArgs.Maintainers = New-NugetgoMaintainersSection -ModulePath $modPath -Maintainer ([string]$row.Maintainer) }
$page = New-NugetgoRepositoryPage @pageArgs
$reasons = @(Test-NugetgoConversionReadme -Text $page -ModulePath $modPath -Author:([bool]$row.UpstreamPublishes))
if ($reasons.Count) { Refuse "README.md: $($reasons -join '; ')" }
& $put 'README.md' $null $utf8.GetBytes($page)
Write-Host "$repository`: $(@(Get-ChildItem -LiteralPath $Folder -Recurse -File -Force).Count) files, $(if ($base) { "the module in $base/" } else { 'flat' })$(if ($beside.Count) { ", beside it $(@($beside.Keys) -join ', ')" })"
# Assert reads the ID from the file's name, <ID>.<version>.nupkg.
$named = Join-Path ([System.IO.Path]::GetTempPath()) "nugetgo-$([guid]::NewGuid().ToString('N'))/$id.$version.nupkg"
[void](New-Item -ItemType Directory -Force -Path (Split-Path $named))
try {
    Copy-Item -LiteralPath $Package -Destination $named
    $findings = 0
    foreach ($check in 'Assert-NugetgoRepositorySource.ps1', 'Assert-NugetgoConversionRepository.ps1') {
        & (Get-Command pwsh -CommandType Application | Select-Object -First 1).Source -NoProfile -File (Join-Path $PSScriptRoot $check) -Package $named -Folder $Folder
        $findings += $LASTEXITCODE
    }
}
finally { Remove-Item -Recurse -Force -LiteralPath (Split-Path $named) -ErrorAction SilentlyContinue }
exit $findings
