# publish-aot.ps1 -- Native AOT images for the go2cs 1.26.12.1 performance table (Windows, win-x64).
#
#   pwsh -NoProfile -File publish-aot.ps1 -Root C:\perf12612
#
# Publishes the converted projects under src\ (converted on the timing laptop with the published go2cs tools), one at a
# time, with each release's own defaults and no added setting but PublishAot. go.* come from nuget.org into a fresh
# package folder. Writes <Root>\drop\<leg>\<program>.exe and <Root>\drop\manifest.tsv. A second start continues: an
# image already in the manifest is not built again.
param(
    [Parameter(Mandatory)] [string] $Root,      # an empty folder with a short path, outside any repository
    [string] $Filter = '*',                     # one program, for a trial
    [switch] $NoAot                             # trial of the script itself: the ReadyToRun publish, to <Root>\trial
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

foreach ($name in @(Get-ChildItem Env: | ForEach-Object Name)) {
    if ($name -match '^(GO2CS|GoStdLib|DOTNET_(Tier|gc|GC|ReadyToRun|ROLL)|COMPlus_|Ilc|Publish)') { Remove-Item "Env:$name" }
}
$env:NUGET_PACKAGES = Join-Path $Root 'nuget'
$env:MSBUILDDISABLENODEREUSE = '1'
$env:DOTNET_CLI_TELEMETRY_OPTOUT = '1'

$drop = Join-Path $Root $(if ($NoAot) { 'trial' } else { 'drop' })
$manifest = Join-Path $drop 'manifest.tsv'
New-Item -ItemType Directory -Force $drop | Out-Null
if (-not (Test-Path $manifest)) { "leg`tprogram`tsha256`tsize`tilc`tsdk`tseconds" | Set-Content $manifest }
$done = @(Get-Content $manifest | Select-Object -Skip 1 | ForEach-Object { $f = $_ -split "`t"; "$($f[0])/$($f[1])" })
$sdk = (dotnet --version).Trim()

# leg, folder of the sources, pinned version ('' = the default a user gets), programs
$all = @(Get-ChildItem -Directory (Join-Path $PSScriptRoot 'src\go1.26.12.1') | ForEach-Object Name)
$jobs = @(
    @{ leg = 'go1.26.12.1';   src = 'go1.26.12.1'; pin = '';          programs = $all }
    @{ leg = 'go1.26.11.1';   src = 'go1.26.11.1'; pin = '1.26.11.1'; programs = $all }
    @{ leg = 'go1.26.12.1-2'; src = 'go1.26.12.1'; pin = '';          programs = @('PerfRefLower', 'PerfIface') }
    @{ leg = 'go1.26.11.1-2'; src = 'go1.26.11.1'; pin = '1.26.11.1'; programs = @('PerfRefLower', 'PerfIface') }
)
$failed = @()
foreach ($job in $jobs) {
    foreach ($program in $job.programs) {
        if ($program -notlike $Filter -or "$($job.leg)/$program" -in $done) { continue }
        $work = Join-Path $Root "work\$($job.leg)\$program"
        if (Test-Path $work) { Remove-Item -Recurse -Force $work }
        New-Item -ItemType Directory -Force (Split-Path $work) | Out-Null
        Copy-Item -Recurse (Join-Path $PSScriptRoot "src\$($job.src)\$program") $work
        $project = (Get-ChildItem -Recurse $work -Filter "$program.csproj").FullName
        $out = Join-Path $work 'publish'
        $arguments = @('publish', $project, '-nologo', '-c', 'Release', '-r', 'win-x64', '-o', $out)
        if (-not $NoAot) { $arguments += '-p:PublishAot=true' }
        if ($job.pin) { $arguments += "-p:GoStdLibVersion=$($job.pin)" }

        $clock = [Diagnostics.Stopwatch]::StartNew()
        dotnet @arguments *> (Join-Path $drop "$($job.leg)-$program.txt")
        $code = $LASTEXITCODE
        $seconds = [int] $clock.Elapsed.TotalSeconds
        $exe = Join-Path $out "$program.exe"
        if ($code -ne 0 -or -not (Test-Path $exe)) {
            $failed += "$($job.leg)/$program"
            Write-Host "FAILED $($job.leg)/$program, exit $code, $seconds s"
            continue
        }

        # The go.* release and the ILC that the restore really resolved.
        $assets = Get-Content -Raw (Get-ChildItem -Recurse -Force $work -Filter 'project.assets.json' | Select-Object -First 1).FullName
        $lib = [regex]::Match($assets, '"go\.lib/([0-9.]+)"').Groups[1].Value
        $want = $job.src.Substring(2)
        if ($lib -ne $want) { throw "$($job.leg)/${program}: resolved go.lib $lib, want $want" }
        $ilc = 'none'
        $pack = Get-ChildItem -Directory (Join-Path $env:NUGET_PACKAGES 'runtime.win-x64.microsoft.dotnet.ilcompiler') -ErrorAction SilentlyContinue
        if ($pack) { $ilc = ($pack | ForEach-Object Name) -join ',' }
        if (-not $NoAot -and $ilc -match '^none$|,') { throw "the ILC version is not single: $ilc" }

        $folder = Join-Path $drop $job.leg
        New-Item -ItemType Directory -Force $folder | Out-Null
        Copy-Item $exe (Join-Path $folder "$program.exe") -Force
        $sha = (Get-FileHash -Algorithm SHA256 (Join-Path $folder "$program.exe")).Hash.ToLowerInvariant()
        ($job.leg, $program, $sha, (Get-Item $exe).Length, $ilc, $sdk, $seconds) -join "`t" | Add-Content $manifest
        Write-Host "ok $($job.leg)/$program $seconds s"
        Remove-Item -Recurse -Force $work
    }
}
"images in the manifest: $(@(Get-Content $manifest).Count - 1); failed now: $($failed.Count) $($failed -join ' ')"
"manifest sha256: $((Get-FileHash -Algorithm SHA256 $manifest).Hash.ToLowerInvariant())"
if ($failed.Count) { exit 1 }
