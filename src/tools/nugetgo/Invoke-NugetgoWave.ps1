<#
.SYNOPSIS
    Validates, packs and tries a wave of modules, each alone: a red one stops itself and what needs it, and no other.

.DESCRIPTION
    For each module, after the ones its package needs:

      1. validate   Invoke-NugetgoRepack.ps1 -Packs none, unless -Work has a validation that its stamp still holds for
      2. pack       Invoke-NugetgoRepack.ps1 -Validated: the rehearsal and the release candidate, and the conversion repository's folder
      3. source     Assert-NugetgoRepositorySource.ps1 -Build: the folder's C# builds to the package's assemblies
      4. program    Invoke-NugetgoBehaviorRow.ps1: the program of src/tests/ModuleBehavior, converted as a user converts it, against the
                    release candidate, and its output beside go run's. A module without a program is named in the table, and is not green
      5. named      for a module that calls C: the program of src/tests/CgoNugetE2E, which names the package, converted with -cgo

    -Work keeps every step's log and result, so a second call goes on where the first one stopped: a step that is done and whose input is
    the same is not repeated. It publishes, signs and commits nothing. Exit code = modules that are not green.

.PARAMETER Modules
    Rows of nugetgo-modules.psd1, module@version, or all.
.PARAMETER T
    The go2cs worktree at the release's record with the pack tools. Must be clean.
.PARAMETER Converter
    The published tool of -Release.
.PARAMETER Closure
    A folder with every go.* package of -Release. The packages of this wave are put beside them, for those that need them.
.PARAMETER Work
    The folder for everything this writes.
.PARAMETER Revision
    The revision of every package. Without it each gets the one after those that nuget.org lists, and 0 when it lists none.
.PARAMETER Zig
    The pinned zig (.github/cgo-toolchain.ps1), for a module that calls C. Without it such a module is red, and no other.
#>
#Requires -Version 7.0
[CmdletBinding()]
param([Parameter(Mandatory)][string[]]$Modules, [Parameter(Mandatory)][string]$T, [Parameter(Mandatory)][string]$Release, [Parameter(Mandatory)][string]$Converter,
    [Parameter(Mandatory)][string]$Closure, [Parameter(Mandatory)][string]$Work, [string]$TestTimeout = '8m', [int]$FloorGB = 10, [int]$Revision = -1, [string]$Zig, [string]$HostLabel)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoWave.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoValidationBinding.psm1') -Force
$T = (Resolve-Path -LiteralPath $T).Path; $Converter = (Resolve-Path -LiteralPath $Converter).Path
$tools = Join-Path $T 'src/tools/nugetgo'
$table = Import-PowerShellDataFile -LiteralPath (Join-Path $tools 'nugetgo-modules.psd1')
$Modules = @($Modules | ForEach-Object { $_ -split ',' } | Where-Object { $_ })
$order = Get-NugetgoWaveOrder $table $(if ($Modules -ceq 'all') { $table.Keys } else { $Modules })
foreach ($folder in 'validation', 'pack', 'program', 'log', 'feed') { [void](New-Item -ItemType Directory -Force (Join-Path $Work $folder)) }
$Work = (Resolve-Path -LiteralPath $Work).Path; $feed = Join-Path $Work 'feed'
# The program's go.* packages come from this folder and not from the feed: NuGet takes two names of one folder for one source.
$Closure = (Resolve-Path -LiteralPath $Closure).Path
foreach ($file in Get-ChildItem -LiteralPath $Closure -Filter "go.*.$Release.nupkg") {
    $to = Join-Path $feed $file.Name
    if (-not (Test-Path -LiteralPath $to)) { try { [void](New-Item -ItemType HardLink -Path $to -Target $file.FullName) } catch { Copy-Item -LiteralPath $file.FullName -Destination $to } }
}
$pwsh = (Get-Command pwsh -CommandType Application | Select-Object -First 1).Source
$rid = [System.Runtime.InteropServices.RuntimeInformation]::RuntimeIdentifier
$head = git -C $T rev-parse HEAD

function Invoke-Step([string]$name, [string]$step, [string]$script, [string[]]$arguments) {
    $log = Join-Path $Work "log/$name.$step.log"; $start = Get-Date
    & $pwsh -NoProfile -NonInteractive -File (Join-Path $tools $script) @arguments *> $log
    $code = $LASTEXITCODE
    Write-Host ("  {0,-9} {1,-5} {2,6:N0} s" -f $step, $(if ($code) { "RED" } else { 'ok' }), ((Get-Date) - $start).TotalSeconds)
    if ($code) {
        $why = @(Get-Content -LiteralPath $log | ForEach-Object { $_ -replace "`e\[[0-9;]*m", '' } | Where-Object { $_ -match 'REFUSED|MISSED|differ|error' } | Select-Object -Last 3)
        foreach ($line in $why) { Write-Host "            $($line.Trim().Substring(0, [Math]::Min(300, $line.Trim().Length)))" }
    }
    $code -eq 0
}
function Remove-Folder([string]$path) { if (Test-Path -LiteralPath $path) { Remove-Item -LiteralPath $path -Recurse -Force } }

$result = [ordered]@{}
foreach ($module in $order) {
    $name = Get-NugetgoWaveName $table $module; $row = $table[$module]; $path, $version = $module -split '@', 2
    if ($Revision -lt 0) {
        $answer = Invoke-WebRequest "https://api.nuget.org/v3-flatcontainer/nugetgo.$($path.ToLowerInvariant() -replace '/', '.')/index.json" -SkipHttpErrorCheck
        if ($answer.StatusCode -notin 200, 404) { throw "REFUSED: nuget.org answered $($answer.StatusCode) for $module" }
        $next = Get-NugetgoNextRevision $version.Substring(1) $(if ($answer.StatusCode -eq 200) { ($answer.Content | ConvertFrom-Json).versions })
    } else { $next = $Revision }
    Write-Host "$name  $module  rev $next"
    $red = @(Get-NugetgoWaveNeeds $table $module | Where-Object { $result.Contains($_) -and $result[$_] -cne 'green' })
    if ($red.Count) { $result[$module] = "waits for $(($red | ForEach-Object { Get-NugetgoWaveName $table $_ }) -join ', ')"; Write-Host "  $($result[$module])"; continue }

    $common = @('-Module', $module, '-Revision', "$next", '-T', $T, '-Release', $Release, '-Converter', $Converter, '-FloorGB', "$FloorGB", '-TestTimeout', $TestTimeout) + $(if ($row.Cgo -and $Zig) { @('-Zig', $Zig) })
    $validation = Join-Path $Work "validation/$name"; $pack = Join-Path $Work "pack/$name"; $done = Join-Path $pack 'wave.json'
    $kept = if (Test-Path -LiteralPath $done) { Get-Content -Raw -LiteralPath $done | ConvertFrom-Json }
    $packedAt = "$head $next $((Get-FileHash -LiteralPath $Converter).Hash) $(@(Get-NugetgoWaveNeeds $table $module | ForEach-Object { (Get-FileHash -LiteralPath (Join-Path $Work "pack/$(Get-NugetgoWaveName $table $_)/wave.json") -ErrorAction SilentlyContinue).Hash }) -join ' ')"
    if (-not $kept -or $kept.At -cne $packedAt) {
        Remove-Folder $pack
        # Repack itself refuses a validation whose stamp does not hold, so an old one is tried once, and then made new.
        $packed = $false
        foreach ($attempt in 1, 2) {
            $fresh = -not $row.NoGoTests -and -not (Test-Path -LiteralPath (Join-Path $validation 'section1.json'))
            if ($fresh) {
                Remove-Folder $validation
                if (-not (Invoke-Step $name 'validate' 'Invoke-NugetgoRepack.ps1' ($common + @('-Work', $validation, '-Packs', 'none')))) { break }
                # The proof and the C# are kept, what was built for them is not: 2 GB for golang.org/x/text.
                Get-ChildItem -LiteralPath $validation -Recurse -Directory -Force -Include '.artifacts', 'Generated' -ErrorAction SilentlyContinue |
                    Sort-Object { $_.FullName.Length } | ForEach-Object { Remove-Folder $_.FullName }
            }
            $arguments = $common + @('-Work', $pack) + $(if ($row.NoGoTests) { @('-Packs', 'int1') } else { @('-Validated', $validation) }) + $(if ($row.ThirdPartyPackage) { @('-Feed', $feed) })
            $packed = Invoke-Step $name 'pack' 'Invoke-NugetgoRepack.ps1' $arguments
            if ($packed -or $fresh -or $row.NoGoTests) { break }
            if (-not (Select-String -LiteralPath (Join-Path $Work "log/$name.pack.log") -Pattern 'its \w+ is ''|it does not say its' -Quiet)) { break }
            Write-Host '            the kept validation is of other input: it is made again'
            Remove-Folder $validation; Remove-Folder $pack
        }
        if (-not $packed) { $result[$module] = 'RED: not packed'; continue }
        foreach ($scratch in 'VR', 'PR', 'scratch-int1', 'scratch-release') { Remove-Folder (Join-Path $pack $scratch) }
        foreach ($out in Get-ChildItem -LiteralPath $pack -Directory -Filter 'out-*') { Copy-Item -Path (Join-Path $out.FullName '*.nupkg') -Destination $feed -Force }
        $kept = [pscustomobject]@{ At = $packedAt; Source = $false; Program = '' }
    }
    if ($row.NoGoTests) { $result[$module] = 'rehearsal only: its release needs the hosted rows'; $kept | ConvertTo-Json | Set-Content -LiteralPath $done; continue }

    $package = @(Get-ChildItem -LiteralPath (Join-Path $pack 'kit/nupkg/release') -Filter '*.nupkg')[0].FullName
    if (-not $kept.Source) { $kept.Source = Invoke-Step $name 'source' 'Assert-NugetgoRepositorySource.ps1' @('-Package', $package, '-Folder', (Join-Path $pack 'kit/conversion'), '-Build') }
    if ($kept.Program -cne 'equal') {
        if (-not (Test-Path -LiteralPath (Join-Path $T "src/tests/ModuleBehavior/$module/main.go"))) { $kept.Program = 'none' }
        else {
            # A cache of its own: go2cs keeps a package it has read by its version, and a wave packs one version more than once.
            $saved = $env:XDG_CACHE_HOME, $env:LOCALAPPDATA; $tried = Join-Path $Work "program/$name"; Remove-Folder $tried
            $cache = Join-Path $Work "program/$name.cache"; Remove-Folder $cache; [void](New-Item -ItemType Directory -Force $cache)
            try {
                if ($IsWindows) { $env:LOCALAPPDATA = $cache } elseif (-not $IsMacOS) { $env:XDG_CACHE_HOME = $cache }
                $packageVersion = $version.Substring(1) + $(if ($next) { ".$next" })
                $arguments = @('-ModulePath', $path, '-GoVersion', $version, '-PackageVersion', $packageVersion, '-Feed', $feed, '-Rid', $rid, '-Converter', $Converter,
                    '-OutDir', (Join-Path $pack 'program'), '-Work', $tried, '-ClosureFeed', $Closure, '-ClosureVersion', $Release) + $(if ($HostLabel) { @('-HostLabel', $HostLabel) })
                $kept.Program = if (Invoke-Step $name 'program' 'Invoke-NugetgoBehaviorRow.ps1' $arguments) { 'equal' } else { 'red' }
                # A package made with cgo on meets a second kind of program, one that names it: that is converted with -cgo.
                $naming = Join-Path $T "src/tests/CgoNugetE2E/$module"
                if ($row.Cgo -and $kept.Program -ceq 'equal' -and (Test-Path -LiteralPath (Join-Path $naming 'main.go'))) {
                    Remove-Folder $tried
                    $arguments[$arguments.IndexOf('-OutDir') + 1] = Join-Path $pack 'program-cgo'
                    if (-not (Invoke-Step $name 'named' 'Invoke-NugetgoBehaviorRow.ps1' ($arguments + @('-Cgo', '-SampleDir', $naming)))) { $kept.Program = 'red' }
                }
            }
            finally { $env:XDG_CACHE_HOME, $env:LOCALAPPDATA = $saved; Remove-Folder $cache; if ($kept.Program -ceq 'equal') { Remove-Folder $tried } }
        }
    }
    $kept | ConvertTo-Json | Set-Content -LiteralPath $done
    $result[$module] = if (-not $kept.Source) { 'RED: the repository''s source' } elseif ($kept.Program -ceq 'equal') { 'green' } elseif ($kept.Program -ceq 'none') { 'no program' } else { 'RED: the program' }
}

Write-Host "`nT $head, go.* $Release"
foreach ($module in $result.Keys) { Write-Host ("  {0,-22} {1,-50} {2}" -f (Get-NugetgoWaveName $table $module), $module, $result[$module]) }
$notGreen = @($result.Values | Where-Object { $_ -cne 'green' }).Count
Write-Host "$($result.Count) module(s), $notGreen not green"
exit $notGreen
