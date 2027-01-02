<#
.SYNOPSIS
    Table-driven arms for NugetgoSelfDescription.psm1: which Go packages a module pack carries (and as which
    assembly), and which third-party modules its self-description must REQUIRE (docs/PLAN-nugetgo.md section 5;
    owner ruling B4 for the dependency edge). Built over a fabricated -recurse output root in the temp directory;
    nothing is converted, built or packed. A case that should refuse names a fragment of its reason, so a refusal
    for the wrong cause fails too. Exit code = the number of failed cases.
#>
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoSelfDescription.psm1') -Force
$failed = 0
$ran = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}
function Refusal([scriptblock]$block) { try { & $block; return $null } catch { return $_.Exception.Message } }

# ---- a fabricated -recurse output root -----------------------------------------------------------------------------
$root = Join-Path ([System.IO.Path]::GetTempPath()) ("nugetgo-selfdesc-$PID-" + [DateTime]::UtcNow.Ticks)
function Write-Fixture([string]$rel, [string]$text) {
    $full = Join-Path $root $rel
    New-Item -ItemType Directory -Force (Split-Path $full) | Out-Null
    [System.IO.File]::WriteAllText($full, $text)
    return (Get-Item -LiteralPath $full)
}
function Project([string]$assembly, [string[]]$refs) {
    $items = ($refs | ForEach-Object { "    <ProjectReference Include=`"$_`" />" }) -join "`n"
    return "<Project Sdk=`"Microsoft.NET.Sdk`">`n  <PropertyGroup>`n    <AssemblyName>$assembly</AssemblyName>`n  </PropertyGroup>`n  <ItemGroup>`n$items`n  </ItemGroup>`n</Project>`n"
}

# The module root package references a dependency module's package (pkg/ tree, Windows separators, as an emitted
# project on Windows carries them); its sub-package references a package of the SAME module (src/ tree) and the
# dependency's root package (forward slashes). A second dependency appears in the lock but is never referenced.
$rootLib = Write-Fixture 'src/example.com/mod/example.com.mod.csproj' (Project 'example.com.mod' @('..\..\..\pkg\example.com\dep\inner\example.com.dep.inner.csproj'))
$subLib = Write-Fixture 'src/example.com/mod/sub/example.com.mod.sub.csproj' (Project 'example.com.mod.sub' @('../example.com.mod.csproj', '../../../../pkg/example.com/dep/example.com.dep.csproj'))
$plainLib = Write-Fixture 'src/example.com/mod/plain/example.com.mod.plain.csproj' (Project 'example.com.mod.plain' @())
[void](Write-Fixture 'go2cs.modules.lock' "# go2cs.modules.lock`n# module version sum converter`nexample.com/dep v0.2.0 h1:abc= rev1`nexample.com/unused v1.0.0 - rev1`n")
$depPackage = 'example.com/dep=nugetgo.example.com.dep@0.2.0'

try {
    Write-Host 'packed packages'
    $packed = @(Get-NugetgoPackedPackages -RecurseRoot $root -Libraries @($rootLib, $subLib))
    Check 'one entry per library' ($packed.Count -eq 2) "got $($packed.Count)"
    Check 'the root package by import path and assembly' (@($packed | Where-Object { $_.ImportPath -ceq 'example.com/mod' -and $_.Assembly -ceq 'example.com.mod' }).Count -eq 1) ($packed | Out-String)
    Check 'a nested package by import path and assembly' (@($packed | Where-Object { $_.ImportPath -ceq 'example.com/mod/sub' -and $_.Assembly -ceq 'example.com.mod.sub' }).Count -eq 1) ($packed | Out-String)

    # -ExcludePackage (COORD ruling 2026-10-09): a module's library package that holds its own test fixtures, not API a
    # consumer imports (jwt/v5's test helper), is left out of the pack. Refused by name: an exclusion that names no
    # library of the module, and an excluded package a packed package still references.
    Write-Host 'excluded packages'
    $all = @($rootLib, $subLib, $plainLib)
    $kept = @(Select-NugetgoPackedLibraries -RecurseRoot $root -Libraries $all -ExcludePackage @('example.com/mod/plain'))
    Check 'an excluded package is not packed' ($kept.Count -eq 2 -and @($kept | Where-Object { $_.FullName -eq $plainLib.FullName }).Count -eq 0) "kept $(@($kept | ForEach-Object { $_.Name }) -join ', ')"
    $kept = @(Select-NugetgoPackedLibraries -RecurseRoot $root -Libraries $all)
    Check 'with no exclusion every library is packed' ($kept.Count -eq 3) "kept $($kept.Count)"
    $why = Refusal { Select-NugetgoPackedLibraries -RecurseRoot $root -Libraries $all -ExcludePackage @('example.com/mod/typo') }
    Check 'an exclusion that names no library package is refused by name' ("$why" -like '*-ExcludePackage example.com/mod/typo names no library package*') "got '$why'"
    $kept = @(Select-NugetgoPackedLibraries -RecurseRoot $root -Libraries $all -ExcludePackage @('example.com/mod/typo') -Unvalidated @('example.com/mod/typo'))
    Check 'one that the tests named as not validated, and that has no project, leaves the others as they are' ($kept.Count -eq 3) "kept $($kept.Count)"
    $why = Refusal { Select-NugetgoPackedLibraries -RecurseRoot $root -Libraries $all -ExcludePackage @('example.com/mod') }
    Check 'an excluded package a packed package references is refused, naming both' ("$why" -like '*example.com/mod is excluded*example.com/mod/sub references it*') "got '$why'"

    Write-Host 'third-party requires'
    $reqs = @(Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib, $subLib) -ThirdPartyPackage @($depPackage))
    Check 'one require per referenced MODULE (two packages of one dependency module)' ($reqs.Count -eq 1) "got $($reqs.Count): $($reqs | Out-String)"
    Check 'the require carries the locked module version, the id and the package version' ($reqs.Count -eq 1 -and $reqs[0].Module -ceq 'example.com/dep' -and $reqs[0].Version -ceq 'v0.2.0' -and $reqs[0].NuGetId -ceq 'nugetgo.example.com.dep' -and $reqs[0].PackageVersion -ceq '0.2.0') ($reqs | Out-String)
    # The version named is the version compiled (COORD ruling 2026-12-26): its revisions and rehearsals are, another one is not.
    foreach ($version in '0.2.0', '0.2.0.3', '0.2.0-int.1', '0.2.0.3-int.1') {
        $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @("example.com/dep=nugetgo.example.com.dep@$version") }
        Check "v0.2.0 was compiled and the package is ${version}: accepted" (-not "$why".Trim()) "got '$why'"
    }
    foreach ($version in '0.2.1', '0.20.0', '0.3.0', '1.0.0', '0.2.0-beta') {
        $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @("example.com/dep=nugetgo.example.com.dep@$version") }
        Check "v0.2.0 was compiled and the package is ${version}: refused, naming both" ("$why" -like "*example.com/dep v0.2.0*nugetgo.example.com.dep ${version}:*") "got '$why'"
    }
    $none = @(Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($plainLib) -ThirdPartyPackage @())
    Check 'a module with no third-party reference requires nothing' ($none.Count -eq 0) "got $($none.Count)"

    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @() }
    Check 'an unnamed dependency module is refused BY NAME' ($why -like '*example.com/dep*-ThirdPartyPackage*') "got '$why'"
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @('example.com/dep=nugetgo.example.com.dep') }
    Check 'a -ThirdPartyPackage without a package version is refused' ($why -like '*-ThirdPartyPackage*<module>=<nuget-id>@<package-version>*') "got '$why'"
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @('example.com/dep=Go.Example.Com.Dep@1.0.0') }
    Check 'a go.-prefixed -ThirdPartyPackage id is refused, in any letter case' ("$why" -like '*nuget-id "Go.Example.Com.Dep" uses the "go." prefix, which is the converted Go standard library; the ID of a converted module starts with "nugetgo."*') "got '$why'"
    foreach ($id in @('gopher.example.com.dep', 'Example.go.Dep', 'go-x.dep', 'go')) {
        $why = $null
        # @( ) around the try: its output unrolls a one-element array to the bare object, which has no .Count in Windows PowerShell 5.1.
        $accepted = @(try { @(Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @("example.com/dep=$id@0.2.0")) } catch { $why = $_.Exception.Message; @() })
        Check "-ThirdPartyPackage id '$id' does not take the go. prefix: accepted" ($accepted.Count -eq 1 -and $accepted[0].NuGetId -ceq $id) "got $($accepted.Count) require(s), refusal '$why'"
    }
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($rootLib) -ThirdPartyPackage @('example.com/dep=go.example.com.dep') }
    Check 'a malformed go.-prefixed -ThirdPartyPackage is refused for its shape alone' ("$why" -like '*want <module>=<nuget-id>@<package-version>*' -and "$why" -notlike '*uses the "go." prefix*') "got '$why'"
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($plainLib) -ThirdPartyPackage @('example.com/unused=nugetgo.example.com.unused@1.0.0') }
    Check 'a -ThirdPartyPackage no packed package references is refused' ($why -like '*example.com/unused*no packed package*') "got '$why'"
    # A flavor that does not import the module (cobra's linux flavor and mousetrap, COORD ruling 2026-10-12): the pack asks
    # each flavor with -AllowUnreferenced and checks the UNION instead (Merge-NugetgoFlavorRequires).
    $allowed = try { @(Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($plainLib) -ThirdPartyPackage @('example.com/unused=nugetgo.example.com.unused@1.0.0') -AllowUnreferenced) } catch { "threw: $($_.Exception.Message)" }
    Check '-AllowUnreferenced accepts a -ThirdPartyPackage this flavor does not reference, and lists no require' ($allowed.Count -eq 0) "got '$allowed'"
    $orphan = Write-Fixture 'src/example.com/mod/orphan/example.com.mod.orphan.csproj' (Project 'example.com.mod.orphan' @('../../../../pkg/example.com/stranger/example.com.stranger.csproj'))
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($orphan) -ThirdPartyPackage @() }
    Check 'a pkg/ reference no lock entry covers is refused' ($why -like '*example.com/stranger*go2cs.modules.lock*') "got '$why'"

    # A MAPPED third-party module (COORD, 2026-10-26): on a host that reaches nugetgo.net, the converter references a
    # published module as an exact-pinned PackageReference instead of converting it into pkg/. The pack carries only
    # pkg/ modules into the nuspec, so the mapped one would be silently missing there: refused by name, with or
    # without -ThirdPartyPackage naming it. go.* PackageReferences are the standard library and pass.
    $goRefs = "<Project Sdk=`"Microsoft.NET.Sdk`">`n  <ItemGroup>`n    <PackageReference Include=`"go.gen`" Version=`"`$(GoStdLibVersion)`" PrivateAssets=`"all`" />`n    <PackageReference Include=`"go.lib`" Version=`"`$(GoStdLibVersion)`" />`n  </ItemGroup>`n</Project>`n"
    $stdLib = Write-Fixture 'src/example.com/mod/std/example.com.mod.std.csproj' $goRefs
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($stdLib) -ThirdPartyPackage @() }
    Check 'go.* PackageReferences are the standard library, not a third-party edge' ($null -eq $why) "got '$why'"
    $mapped = Write-Fixture 'src/example.com/mod/mapped/example.com.mod.mapped.csproj' ($goRefs.Replace('</ItemGroup>', "  <PackageReference Include=`"nugetgo.example.com.dep`" Version=`"[0.2.0]`" />`n  </ItemGroup>"))
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($mapped) -ThirdPartyPackage @() }
    Check 'a mapped third-party PackageReference is refused, naming the package and its version' ($why -like '*example.com.mod.mapped.csproj*nugetgo.example.com.dep `[0.2.0`]*PackageReference*') "got '$why'"
    $why = Refusal { Get-NugetgoThirdPartyRequires -RecurseRoot $root -Libraries @($mapped) -ThirdPartyPackage @($depPackage) -AllowUnreferenced }
    Check 'it is refused the same way when -ThirdPartyPackage names the module' ($why -like '*nugetgo.example.com.dep `[0.2.0`]*PackageReference*') "got '$why'"
}
finally {
    Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Host 'list arguments across pwsh -File'
# pwsh -File binds a repeated parameter as an error and a comma list as ONE string, so the driver passes a list once,
# comma-joined, and the pack splits it (C2, 2026-10-26: the cobra run's two -ThirdPartyPackage entries).
$one = @(Split-NugetgoListArgument @('example.com/a=nugetgo.example.com.a@1.0.0'))
Check 'one entry stays one' ($one.Count -eq 1 -and $one[0] -ceq 'example.com/a=nugetgo.example.com.a@1.0.0') "got [$($one -join ' | ')]"
$joined = @(Split-NugetgoListArgument @('example.com/a=nugetgo.example.com.a@1.0.0,example.com/b=nugetgo.example.com.b@2.0.0'))
Check 'a comma-joined argument is two entries' ($joined.Count -eq 2 -and $joined[1] -ceq 'example.com/b=nugetgo.example.com.b@2.0.0') "got [$($joined -join ' | ')]"
$mixed = @(Split-NugetgoListArgument @('x', 'y, z', ''))
Check 'an array of joined arguments flattens, trimmed, empties dropped' (($mixed -join '|') -ceq 'x|y|z') "got [$($mixed -join ' | ')]"
Check 'nothing is nothing' (@(Split-NugetgoListArgument @()).Count -eq 0) 'not empty'

Write-Host 'the pack uses it'
$pack = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'nugetgo-pack.ps1'))
$driver = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'Invoke-NugetgoRepack.ps1'))
Check 'nugetgo-pack.ps1 splits -ThirdPartyPackage and -ExcludePackage before using them' (
    $pack.Contains('$ThirdPartyPackage = @(Split-NugetgoListArgument $ThirdPartyPackage)') -and
    $pack.Contains('$ExcludePackage = @(Split-NugetgoListArgument $ExcludePackage)')) 'the pack does not split its list arguments'
Check 'the driver passes each list once, comma-joined' (
    $driver.Contains("'-ThirdPartyPackage', (`$ThirdPartyPackage -join ',')") -and $driver.Contains("'-ExcludePackage', (`$excluded -join ',')") -and
    -not $driver.Contains('foreach ($x in $ThirdPartyPackage)') -and -not $driver.Contains('foreach ($x in $excluded)')) 'the driver repeats a list parameter'
Check 'nugetgo-pack.ps1 takes -ExcludePackage and selects its libraries through Select-NugetgoPackedLibraries' (
    $pack.Contains('[string[]]$ExcludePackage') -and $pack.Contains('Select-NugetgoPackedLibraries')) 'the pack does not select its libraries'

# The pack's lib/ is the module's own assemblies. Its project references each packed library directly; a library's
# pkg/ reference (cobra -> pflag) must not resolve through it transitively, or pflag's dll ships in cobra's lib/ (C2,
# 2026-10-26, the cobra release pack; the pack's lib/ check refused it).
Check 'the pack project resolves its libraries only, not their references' (
    $pack.Contains('<DisableTransitiveProjectReferences>true</DisableTransitiveProjectReferences>')) 'the pack project resolves transitive references into lib/'

# RaisedRequirement (COORD ruling 2026-12-26): one require line and the version's two sums, in a copy; anything else is refused.
$raise = Join-Path ([System.IO.Path]::GetTempPath()) ('nugetgo-raise-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $raise | Out-Null
try {
    $modText = "module example.com/m`n`ngo 1.19`n`nrequire (`n`texample.com/a v1.2.0`n`texample.com/ab v1.10.0 // indirect`n)`n"
    function Reset-Raise { [System.IO.File]::WriteAllText("$raise/go.mod", $modText); [System.IO.File]::WriteAllText("$raise/go.sum", "example.com/a v1.2.0 h1:old=`n") }
    function Raise-Refused([string]$dependency, [string]$version) {
        Reset-Raise
        try { Set-NugetgoRaisedRequirement -ModuleDir $raise -Dependency $dependency -Version $version -Sum 'h1:s=' -GoModSum 'h1:m=' | Out-Null; '' } catch { "$_" }
    }
    Reset-Raise
    $was = Set-NugetgoRaisedRequirement -ModuleDir $raise -Dependency 'example.com/a' -Version 'v1.10.0' -Sum 'h1:s=' -GoModSum 'h1:m='
    Check 'a raised requirement moves its one line and adds its two sums' (
        $was -ceq 'v1.2.0' -and [System.IO.File]::ReadAllText("$raise/go.mod") -ceq $modText.Replace('example.com/a v1.2.0', 'example.com/a v1.10.0') -and
        [System.IO.File]::ReadAllText("$raise/go.sum") -ceq "example.com/a v1.2.0 h1:old=`nexample.com/a v1.10.0 h1:s=`nexample.com/a v1.10.0/go.mod h1:m=`n") "was $was"
    $copy = "$raise-copy"
    New-Item -ItemType Directory -Path "$copy/sub" | Out-Null
    New-Item -ItemType Directory -Path "$raise/sub" | Out-Null
    foreach ($root in $raise, $copy) { [System.IO.File]::WriteAllText("$root/a.go", "package m`n"); [System.IO.File]::WriteAllText("$root/sub/b.go", "package sub`n") }
    [System.IO.File]::WriteAllText("$copy/go.mod", $modText)
    Check 'a module copy with another go.mod alone has nothing changed' (@(Compare-NugetgoModuleCopy -Copy $copy -ModuleDir $raise).Count -eq 0) "changed: $(@(Compare-NugetgoModuleCopy -Copy $copy -ModuleDir $raise) -join ', ')"
    [System.IO.File]::WriteAllText("$copy/sub/b.go", "package sub // edited`n")
    [System.IO.File]::WriteAllText("$copy/new.go", "package m`n")
    [System.IO.File]::Delete("$copy/a.go")
    Check 'an edited, an added and a missing file of a module copy are named' ((@(Compare-NugetgoModuleCopy -Copy $copy -ModuleDir $raise) -join ' ') -ceq 'a.go new.go sub/b.go') "changed: $(@(Compare-NugetgoModuleCopy -Copy $copy -ModuleDir $raise) -join ' ')"
    Check 'the driver hands the raised copy to the pack, which converts every flavor from it' (
        $driver.Contains("if (`$row.RaisedRequirement -or `$row.OwnFolder) { `$packArgs += @('-ModuleSource', `$SRC) }") -and $pack.Contains('$moduleCacheDir = (Resolve-Path -LiteralPath $ModuleSource).Path')) 'the pack converts the flavors from the module cache'
    Check 'a dependency the module does not require is refused' ((Raise-Refused 'example.com/c' 'v1.0.0') -match 'nothing to raise') 'not refused'
    Check 'the same version is refused' ((Raise-Refused 'example.com/a' 'v1.2.0') -match 'does not raise') 'not refused'
    Check 'a lower version is refused, read as a number' ((Raise-Refused 'example.com/ab' 'v1.9.0') -match 'does not raise') 'not refused'
}
finally { foreach ($dir in $raise, "$raise-copy") { if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force } } }

Write-Host "ran $ran, failed $failed"
exit $failed
