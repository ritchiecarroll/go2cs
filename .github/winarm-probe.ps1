# PROBE, not for master: two rows on a Mac, many times, with the cure of 170039a751 and without it
$ErrorActionPreference = 'Continue'
Remove-Item Env:GoTargetOS, Env:GoTargetArch -ErrorAction SilentlyContinue
$root = (Get-Location).Path; $W = Join-Path $env:RUNNER_TEMP 'macsig'; New-Item -ItemType Directory -Force $W | Out-Null
"PROBE os $([Runtime.InteropServices.RuntimeInformation]::OSArchitecture) dotnet $(dotnet --version) $(go version)"
$rows = 'UnixSignalState', 'ExecBesideSignals'
foreach ($r in $rows) { Push-Location "$root/src/tests/Behavioral/$r"; go build -o "$W/go-$r" . ; "PROBE go build $r $LASTEXITCODE"; Pop-Location }
function Run($exe) {
    $p = [Diagnostics.Process]::new()
    if ($exe -like '*.dll') { $p.StartInfo.FileName = (Get-Command dotnet).Source; $p.StartInfo.ArgumentList.Add($exe) } else { $p.StartInfo.FileName = $exe }
    $p.StartInfo.UseShellExecute = $false; $p.StartInfo.RedirectStandardOutput = $true; $p.StartInfo.RedirectStandardError = $true
    $p.StartInfo.WorkingDirectory = $W; [void]$p.Start(); $o = $p.StandardOutput.ReadToEndAsync(); $e = $p.StandardError.ReadToEndAsync()
    if (-not $p.WaitForExit(180000)) { $p.Kill($true); return @{ code = 'HANG'; out = ''; err = '' } }
    @{ code = $p.ExitCode; out = $o.Result; err = $e.Result }
}
function Arm($name, $times) {
    foreach ($r in $rows) {
        $b = dotnet build "$root/src/tests/Behavioral/$r/$r.csproj" -c Release "-p:OutDir=$W/$name-$r/" -p:go2csPath="$root/src/" 2>&1
        "PROBE $name build $r exit $LASTEXITCODE"; if ($LASTEXITCODE) { $b | Select-String 'error' | Select-Object -First 4 | ForEach-Object { "PROBE   $_" }; continue }
        $g = Run "$W/go-$r"; "PROBE $name go $r exit $($g.code) lines $(($g.out -split "`n").Count)"
        $c = @{}; $t0 = Get-Date
        $cs = Get-Item "$W/$name-$r/$r", "$W/$name-$r/$r.dll" -ErrorAction SilentlyContinue | Select-Object -First 1
        if (-not $cs) { "PROBE $name $r NO PROGRAM: $((Get-ChildItem "$W/$name-$r" | Where-Object Name -like "*$r*" | ForEach-Object Name) -join ' ')"; $cs = Get-ChildItem "$W/$name-$r" -Filter '*.runtimeconfig.json' | Select-Object -First 1 | ForEach-Object { $_.FullName -replace '\.runtimeconfig\.json$', '.dll' } | Get-Item }
        "PROBE $name $r runs $($cs.Name)"
        for ($i = 0; $i -lt $times; $i++) {
            $x = Run $cs.FullName
            $k = if ($x.code -eq $g.code -and $x.out -eq $g.out) { 'equal' } elseif ($x.code -eq $g.code) { 'other output' } else { "exit $($x.code) $((($x.err -split "`n") | Where-Object { $_ } | Select-Object -First 1))" }
            $c[$k] = 1 + $c[$k]
        }
        "PROBE RESULT $name $r $times runs in $([int]((Get-Date) - $t0).TotalSeconds) s: $(($c.GetEnumerator() | ForEach-Object { "$($_.Value) x $($_.Key)" }) -join '; ')"
    }
}
"PROBE built: $((Get-ChildItem $W | ForEach-Object Name) -join " ")"
Arm 'cured' 20
git apply -R .github/mac-cure.patch; "PROBE cure taken out: $LASTEXITCODE"
Arm 'without' 10
exit 0
