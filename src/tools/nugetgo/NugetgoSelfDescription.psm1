<#
.SYNOPSIS
    What a nugetgo module pack's self-description lists (docs/PLAN-nugetgo.md section 5, stage S2).

.DESCRIPTION
    Two questions nugetgo-pack.ps1 asks of a `go2cs -recurse=nuget` output root before it packs a module:

      Get-NugetgoPackedPackages      each packed library's Go import path and assembly name -- the self-description's
                                     `package` lines.
      Get-NugetgoThirdPartyRequires  the third-party MODULES the packed libraries reference -- each becomes a
                                     `require` line (module, the version go2cs.modules.lock says was converted, and
                                     its NuGet ID) and a NuGet dependency on the package version the caller names
                                     (owner ruling B4: the first revision built for the same corpus).

    A reference the tool cannot account for is REFUSED by name rather than dropped: a packed module whose
    dependency vanished from its nuspec restores, then fails at the first type it cannot find, on the user's
    machine. The writer and the format live in Go (internal/sourcemeta, through internal/gensourcemeta); this
    module only gathers their arguments.
#>

# The import path a project directory converts: its directory under <RecurseRoot>/<tree>/, forward slashes.
function Get-RelativeImportPath([string]$TreeRoot, [string]$ProjectDirectory) {
    $tree = [System.IO.Path]::GetFullPath($TreeRoot).TrimEnd('\', '/')
    $dir = [System.IO.Path]::GetFullPath($ProjectDirectory).TrimEnd('\', '/')
    if (-not $dir.StartsWith($tree + [System.IO.Path]::DirectorySeparatorChar, [StringComparison]::Ordinal)) { return $null }
    return $dir.Substring($tree.Length + 1).Replace('\', '/')
}

function Get-NugetgoPackedPackages {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$RecurseRoot, [Parameter(Mandatory)][object[]]$Libraries)

    $srcRoot = Join-Path $RecurseRoot 'src'

    foreach ($library in $Libraries) {
        $importPath = Get-RelativeImportPath $srcRoot $library.DirectoryName
        if (-not $importPath) { throw "REFUSED: $($library.FullName) is not under $srcRoot" }
        [xml]$project = Get-Content -Raw -LiteralPath $library.FullName
        $assembly = @($project.Project.PropertyGroup | ForEach-Object { $_.AssemblyName } | Where-Object { $_ })[0]
        if (-not $assembly) { $assembly = [System.IO.Path]::GetFileNameWithoutExtension($library.Name) }
        [pscustomobject]@{ ImportPath = $importPath; Assembly = [string]$assembly }
    }
}

# A list parameter of a script run as `pwsh -File`: a repeated parameter does not bind there, and a comma list arrives
# as ONE string, so a list is passed once, comma-joined, and split here. Entries are trimmed and empties dropped.
function Split-NugetgoListArgument([string[]]$Values) {
    @($Values | ForEach-Object { "$_" -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
}

function Get-NugetgoThirdPartyRequires {
    [CmdletBinding()]
    # -AllowUnreferenced: one flavor of a module whose requires differ by GOOS (nugetgo-pack.ps1 checks the union instead).
    param([Parameter(Mandatory)][string]$RecurseRoot, [Parameter(Mandatory)][object[]]$Libraries, [string[]]$ThirdPartyPackage = @(), [switch]$AllowUnreferenced)

    # -ThirdPartyPackage '<module>=<nuget-id>@<package-version>', one per dependency module.
    $named = @{}
    foreach ($entry in $ThirdPartyPackage) {
        if ($entry -notmatch '^(?<module>[^=@\s]+)=(?<id>[^=@\s]+)@(?<version>[^=@\s]+)$') {
            throw "REFUSED: -ThirdPartyPackage '$entry': want <module>=<nuget-id>@<package-version>"
        }
        # "go." is the converted Go standard library, in any letter case (owner ruling, 2026-10-02): the registry's lint
        # exactly (nugetgo cmd/sitegen/parse.go at 90cc7d7409) -- the prefix only, the dot included, after the shape
        # check above -- in the same words as the converter's -nuget-map lint and sourcemeta.CheckModuleNuGetID.
        if ($Matches['id'].ToLowerInvariant().StartsWith('go.', [StringComparison]::Ordinal)) {
            throw "REFUSED: -ThirdPartyPackage '$entry': nuget-id `"$($Matches['id'])`" uses the `"go.`" prefix, which is the converted Go standard library; the ID of a converted module starts with `"nugetgo.`""
        }
        $named[$Matches['module']] = [pscustomobject]@{ NuGetId = $Matches['id']; PackageVersion = $Matches['version'] }
    }

    # The converted dependency modules and their versions, as the conversion recorded them.
    $locked = @{}
    $lockFile = Join-Path $RecurseRoot 'go2cs.modules.lock'
    if (Test-Path -LiteralPath $lockFile) {
        foreach ($line in [System.IO.File]::ReadAllLines($lockFile)) {
            if ($line.Trim() -eq '' -or $line.StartsWith('#')) { continue }
            $fields = $line -split '\s+'
            $locked[$fields[0]] = $fields[1]
        }
    }

    $pkgRoot = Join-Path $RecurseRoot 'pkg'
    $modules = New-Object 'System.Collections.Generic.SortedSet[string]' ([StringComparer]::Ordinal)

    foreach ($library in $Libraries) {
        [xml]$project = Get-Content -Raw -LiteralPath $library.FullName
        # A MAPPED third-party module (COORD, 2026-10-26): where the converter reaches the nugetgo.net registry, it
        # references a published module as an exact-pinned PackageReference instead of converting it into pkg/. Only
        # pkg/ modules become NuGet dependencies here, so the mapped one would be missing from the nuspec, silently.
        foreach ($reference in @($project.Project.ItemGroup | ForEach-Object { $_.PackageReference } | Where-Object { $_ })) {
            if (([string]$reference.Include).ToLowerInvariant().StartsWith('go.', [StringComparison]::Ordinal)) { continue }
            throw ("REFUSED: $($library.Name) references the third-party package $($reference.Include) $($reference.Version) as a " +
                "PackageReference: the converter mapped it to its published package rather than converting it into pkg/, and the " +
                "pack makes a NuGet dependency only of a module converted into pkg/, so this package's nuspec would lack it. " +
                "Convert where the mapping does not apply (no registry row for that module at this go2cs release), so it converts locally")
        }
        foreach ($reference in @($project.Project.ItemGroup | ForEach-Object { $_.ProjectReference } | Where-Object { $_ })) {
            $include = ([string]$reference.Include).Replace('\', [System.IO.Path]::DirectorySeparatorChar).Replace('/', [System.IO.Path]::DirectorySeparatorChar)
            $target = [System.IO.Path]::GetFullPath((Join-Path $library.DirectoryName $include))
            $importPath = Get-RelativeImportPath $pkgRoot (Split-Path $target)
            if (-not $importPath) { continue }   # the module's own packages (src/), or the runtime

            # The longest locked module path covering the import path.
            $module = @($locked.Keys | Where-Object { $importPath -ceq $_ -or $importPath.StartsWith("$_/", [StringComparison]::Ordinal) } |
                Sort-Object Length -Descending)[0]
            if (-not $module) { throw "REFUSED: $($library.Name) references the third-party package $importPath, which no go2cs.modules.lock entry covers ($lockFile)" }
            [void]$modules.Add($module)
        }
    }

    foreach ($module in $modules) {
        if (-not $named.ContainsKey($module)) {
            throw ("REFUSED: the packed packages reference the third-party module $module (converted locally into this root); a packed " +
                "module carries it as a NuGet dependency instead -- pass -ThirdPartyPackage '$module=<nuget-id>@<package-version>' naming its " +
                "published package (owner ruling B4: the first revision built for the same corpus)")
        }
    }

    foreach ($module in $named.Keys) {
        if (-not $modules.Contains($module) -and -not $AllowUnreferenced) { throw "REFUSED: -ThirdPartyPackage names $module, which no packed package references" }
    }

    # The package named for a module must be of the version this root compiled (COORD ruling 2026-12-26, zap: it asked for
    # multierr v1.10.0 where v1.11.0 was the published one). The fourth number is the package's revision, and a rehearsal
    # adds its label.
    foreach ($module in $modules) {
        $goVersion = ([string]$locked[$module]) -replace '^v', '' -replace '\+incompatible$', ''
        if ($named[$module].PackageVersion -notmatch ('^' + [regex]::Escape($goVersion) + $(if ($goVersion -match '-') { '(\.0\.\d+)?' } else { '(\.\d+)?' }) + '(-int\.\d+)?$')) {
            throw ("REFUSED: the packed packages were compiled against $module $($locked[$module]), and -ThirdPartyPackage names " +
                "$($named[$module].NuGetId) $($named[$module].PackageVersion): convert with the module's requirement at that version, or name a package of this one")
        }
    }

    foreach ($module in $modules) {
        [pscustomobject]@{ Module = $module; Version = $locked[$module]; NuGetId = $named[$module].NuGetId; PackageVersion = $named[$module].PackageVersion }
    }
}

<#
.SYNOPSIS
    The libraries a module pack carries: every library of the module except the packages -ExcludePackage names (COORD
    ruling 2026-10-09: jwt/v5's `test` package holds jwt's own test fixtures, not API a consumer imports). An exclusion
    that names no library package of the module is refused, so a misspelt one cannot pack the package it meant to
    leave out; so is an excluded package that a packed package references, whose assembly the package would then lack.
#>
function Select-NugetgoPackedLibraries {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$RecurseRoot, [Parameter(Mandatory)][object[]]$Libraries, [string[]]$ExcludePackage = @(), [string[]]$TestOnlyPackage = @(), [string[]]$Unvalidated = @())

    $srcRoot = Join-Path $RecurseRoot 'src'
    $byPath = @{}
    foreach ($library in $Libraries) { $byPath[(Get-RelativeImportPath $srcRoot $library.DirectoryName)] = $library }

    $excluded = @{}
    foreach ($importPath in @($ExcludePackage | Where-Object { $_ })) {
        # A command is no library, so it is left out already; its row names it where its tests do not validate (Unvalidated).
        $command = @(Get-ChildItem -LiteralPath (Join-Path $srcRoot $importPath) -Filter '*.csproj' -File -ErrorAction SilentlyContinue | Where-Object { [System.IO.File]::ReadAllText($_.FullName) -match '<OutputType>Exe</OutputType>' })
        # -Unvalidated: what MODULE.md names as not validated. A folder that holds tests alone has no project here (xxhash's dynamic).
        if (-not $byPath.ContainsKey($importPath) -and ($command.Count -or @($Unvalidated) -ccontains $importPath)) { continue }
        if (-not $byPath.ContainsKey($importPath)) { throw "REFUSED: -ExcludePackage $importPath names no library package of the module under $srcRoot" }
        $excluded[[System.IO.Path]::GetFullPath($byPath[$importPath].FullName)] = $importPath
    }
    # -TestOnlyPackage (Get-NugetgoTestOnlyPackages): left out as well. One the -recurse=nuget root did not convert has
    # nothing to leave out, so it is not a refusal.
    foreach ($importPath in @($TestOnlyPackage | Where-Object { $_ -and $byPath.ContainsKey($_) })) {
        $excluded[[System.IO.Path]::GetFullPath($byPath[$importPath].FullName)] = $importPath
    }

    $kept = @($Libraries | Where-Object { -not $excluded.ContainsKey([System.IO.Path]::GetFullPath($_.FullName)) })
    foreach ($library in $kept) {
        [xml]$project = Get-Content -Raw -LiteralPath $library.FullName
        foreach ($reference in @($project.Project.ItemGroup | ForEach-Object { $_.ProjectReference } | Where-Object { $_ })) {
            $include = ([string]$reference.Include).Replace('\', [System.IO.Path]::DirectorySeparatorChar).Replace('/', [System.IO.Path]::DirectorySeparatorChar)
            $target = [System.IO.Path]::GetFullPath((Join-Path $library.DirectoryName $include))
            if ($excluded.ContainsKey($target)) {
                throw "REFUSED: -ExcludePackage $($excluded[$target]) is excluded, and the packed package $(Get-RelativeImportPath $srcRoot $library.DirectoryName) references it"
            }
        }
    }
    return $kept
}

<#
.SYNOPSIS
    The module's test-only internal packages (COORD ruling 2026-10-13): Excluded, the ones a pack leaves out, and Kept,
    the ones it packs because they have Go tests of their own.
.DESCRIPTION
    Production is every non-internal, non-main package of the module and every package a main package imports, closed
    over NON-TEST imports within the module, read with `go list` in -ModuleDir once per -Platforms entry ('goos/goarch')
    and unioned: a package production on any shipped platform is production. A library package outside that closure is
    test-only -- imported only from _test.go files, or imported by nothing. It is internal by construction, because
    every non-internal package is a root, so the rule never reaches a public helper. A test-only package with Go tests
    of its own is Kept: its proof row stays a proof of something shipped. What it imports is packed with it, in neither
    list (google.golang.org/protobuf: internal/testprotos/legacy/bug1052 has a test, and imports internal/protolegacy).
#>
function Get-NugetgoTestOnlyPackages {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$ModuleDir, [Parameter(Mandatory)][string]$ModulePath, [Parameter(Mandatory)][string[]]$Platforms)

    $inModule = { param($p) $p -ceq $ModulePath -or $p.StartsWith("$ModulePath/", [System.StringComparison]::Ordinal) }
    $isInternal = { param($p) @($p.Substring($ModulePath.Length).Trim('/') -split '/') -contains 'internal' }
    $libraries = New-Object 'System.Collections.Generic.SortedSet[string]' ([StringComparer]::Ordinal)
    $production = New-Object 'System.Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
    $tested = New-Object 'System.Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
    $needed = New-Object 'System.Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
    $saved = @{ GOOS = $env:GOOS; GOARCH = $env:GOARCH; GOFLAGS = $env:GOFLAGS }

    # go list writes what a module's go.mod or go.sum leaves out. It gets copies to write (-modfile keeps go.sum beside its
    # go.mod), since the module may be a read-only module-cache directory: yaml.v3 v3.0.1, which ships no go.sum, was refused.
    $scratch = Join-Path ([System.IO.Path]::GetTempPath()) ('nugetgo-golist-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $scratch | Out-Null
    foreach ($file in 'go.mod', 'go.sum') {
        $own = Join-Path $ModuleDir $file
        if (Test-Path -LiteralPath $own) { [System.IO.File]::WriteAllBytes((Join-Path $scratch $file), [System.IO.File]::ReadAllBytes($own)) }
    }
    # A module with no go.mod of its own (pkg/errors) has nothing to write to, and go list reads it as it stands.
    $modFile = @(if (Test-Path -LiteralPath (Join-Path $scratch 'go.mod')) { "-modfile=$(Join-Path $scratch 'go.mod')" })

    Push-Location -LiteralPath $ModuleDir
    try {
        foreach ($platform in $Platforms) {
            $goos, $goarch = $platform -split '/', 2
            $env:GOOS = $goos; $env:GOARCH = $goarch; $env:GOFLAGS = '-mod=mod'
            $lines = @(& go list @modFile -e -f '{{.ImportPath}}|{{.Name}}|{{join .Imports ","}}|{{len .GoFiles}}|{{len .TestGoFiles}}|{{len .XTestGoFiles}}' ./... 2>$null)
            if ($LASTEXITCODE -ne 0) { throw "REFUSED: go list could not read $ModuleDir for $platform ($LASTEXITCODE)" }

            $imports = @{}
            $roots = New-Object System.Collections.Generic.List[string]
            foreach ($line in $lines) {
                $path, $name, $importList, $goFiles, $testFiles, $xTestFiles = $line -split '\|'
                if (-not (& $inModule $path)) { continue }
                if ([int]$testFiles + [int]$xTestFiles -gt 0) { [void]$tested.Add($path) }
                $imports[$path] = @($importList -split ',' | Where-Object { $_ -and (& $inModule $_) })
                if ([int]$goFiles -eq 0) { continue }
                if ($name -ceq 'main') { foreach ($i in $imports[$path]) { $roots.Add($i) } ; continue }
                [void]$libraries.Add($path)
                if (-not (& $isInternal $path)) { $roots.Add($path) }
            }

            $stack = New-Object System.Collections.Generic.Stack[string]
            foreach ($r in $roots) { $stack.Push($r) }
            while ($stack.Count -gt 0) {
                $p = $stack.Pop()
                if (-not $production.Add($p)) { continue }
                foreach ($i in @($imports[$p])) { if ($i) { $stack.Push($i) } }
            }

            foreach ($p in $tested) { if ($libraries.Contains($p)) { $stack.Push($p) } }
            $reached = New-Object 'System.Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
            while ($stack.Count -gt 0) {
                $p = $stack.Pop()
                if (-not $reached.Add($p)) { continue }
                foreach ($i in @($imports[$p])) { if ($i) { $stack.Push($i) } }
            }
            $needed.UnionWith($reached)
        }
    }
    finally {
        Pop-Location
        Remove-Item -LiteralPath $scratch -Recurse -Force
        foreach ($k in $saved.Keys) { if ($null -eq $saved[$k]) { Remove-Item "Env:$k" -ErrorAction SilentlyContinue } else { Set-Item "Env:$k" $saved[$k] } }
    }

    $testOnly = @($libraries | Where-Object { -not $production.Contains($_) })
    return [pscustomobject]@{
        Excluded = @($testOnly | Where-Object { -not $needed.Contains($_) })
        Kept     = @($testOnly | Where-Object { $tested.Contains($_) })
    }
}

# A module whose own go.mod asks for a lower version of a dependency than the one that is published as a package is
# converted, and its tests run, with the requirement raised (COORD ruling 2026-12-26, zap and multierr v1.11.0). This
# raises ONE requirement in a copy of the module, never in the module cache: go.mod's one require line, and the two
# go.sum lines of the version. It refuses a dependency the module does not require, a version that is not higher, and a
# go.mod that differs in anything else.
function Set-NugetgoRaisedRequirement {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$ModuleDir, [Parameter(Mandatory)][string]$Dependency, [Parameter(Mandatory)][string]$Version,
        [Parameter(Mandatory)][string]$Sum, [Parameter(Mandatory)][string]$GoModSum)
    $goMod = Join-Path $ModuleDir 'go.mod'
    $before = [System.IO.File]::ReadAllText($goMod)
    $line = [regex]::Match($before, '(?m)^((?:require)?\s*' + [regex]::Escape($Dependency) + '\s+)(v\S+)')
    if (-not $line.Success) { throw "REFUSED: $goMod does not require ${Dependency}: there is nothing to raise" }
    $old = $line.Groups[2].Value
    if ($old -notmatch '^v\d+\.\d+\.\d+$' -or $Version -notmatch '^v\d+\.\d+\.\d+$' -or [version]$Version.Substring(1) -le [version]$old.Substring(1)) {
        throw "REFUSED: $Dependency $Version does not raise the module's requirement, which is $old"
    }
    & go mod edit "-require=$Dependency@$Version" $goMod
    if ($LASTEXITCODE -ne 0) { throw "REFUSED: go mod edit exited $LASTEXITCODE on $goMod" }
    $after = [System.IO.File]::ReadAllText($goMod)
    $want = $before.Substring(0, $line.Groups[2].Index) + $Version + $before.Substring($line.Groups[2].Index + $old.Length)
    if (($after -replace "`r`n", "`n") -cne ($want -replace "`r`n", "`n")) { throw "REFUSED: raising $Dependency changed more of $goMod than its one line" }
    $goSum = Join-Path $ModuleDir 'go.sum'
    $sums = if (Test-Path -LiteralPath $goSum) { [System.IO.File]::ReadAllText($goSum) } else { '' }
    foreach ($entry in "$Dependency $Version $Sum", "$Dependency $Version/go.mod $GoModSum") {
        if ($sums -notmatch ('(?m)^' + [regex]::Escape($entry) + '\s*$')) { $sums = $sums.TrimEnd("`r", "`n") + "`n$entry`n" }
    }
    [System.IO.File]::WriteAllText($goSum, $sums.TrimStart("`n"))
    return $old
}

# The files of a module copy that are not the module's own: missing, added, or with other bytes. go.mod and go.sum are left
# out, which a raised requirement changes (Set-NugetgoRaisedRequirement checks those).
function Compare-NugetgoModuleCopy {
    [CmdletBinding()]
    param([Parameter(Mandatory)][string]$Copy, [Parameter(Mandatory)][string]$ModuleDir)
    $read = {
        param($root)
        $root = (Resolve-Path -LiteralPath $root).Path
        $files = @{}
        foreach ($file in Get-ChildItem -LiteralPath $root -Recurse -File -Force) {
            $name = [System.IO.Path]::GetRelativePath($root, $file.FullName) -replace '\\', '/'
            if ($name -cnotin 'go.mod', 'go.sum') { $files[$name] = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash }
        }
        $files
    }
    $mine = & $read $Copy
    $own = & $read $ModuleDir
    @(@($mine.Keys) + @($own.Keys) | Sort-Object -Unique -CaseSensitive | Where-Object { $mine[$_] -cne $own[$_] })
}

Export-ModuleMember -Function Split-NugetgoListArgument, Get-NugetgoPackedPackages, Get-NugetgoThirdPartyRequires, Select-NugetgoPackedLibraries, Get-NugetgoTestOnlyPackages, Set-NugetgoRaisedRequirement, Compare-NugetgoModuleCopy
