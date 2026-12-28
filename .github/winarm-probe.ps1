# PROBE, not for master: two rows on a Mac, many times, with the cure of 170039a751 and without it
$ErrorActionPreference = 'Continue'
Remove-Item Env:GoTargetOS, Env:GoTargetArch -ErrorAction SilentlyContinue
$root = (Get-Location).Path; $W = Join-Path $env:RUNNER_TEMP 'macsig'; New-Item -ItemType Directory -Force $W | Out-Null
"PROBE os $([Runtime.InteropServices.RuntimeInformation]::OSArchitecture) dotnet $(dotnet --version) $(go version)"
$rows = 'UnixSignalState', 'ExecBesideSignals'
foreach ($r in $rows) { Push-Location "$root/src/tests/Behavioral/$r"; go build -o "$W/go-$r" . ; "PROBE go build $r $LASTEXITCODE"; Pop-Location }
function Run($exe, $out) {
    $p = [Diagnostics.Process]::new(); $p.StartInfo.FileName = $exe; $p.StartInfo.RedirectStandardOutput = $true; $p.StartInfo.RedirectStandardError = $true
    $p.StartInfo.WorkingDirectory = $W; [void]$p.Start(); $o = $p.StandardOutput.ReadToEndAsync(); $e = $p.StandardError.ReadToEndAsync()
    if (-not $p.WaitForExit(180000)) { $p.Kill($true); return @{ code = 'HANG'; out = ''; err = '' } }
    @{ code = $p.ExitCode; out = $o.Result; err = $e.Result }
}
function Arm($name, $times) {
    foreach ($r in $rows) {
        $b = dotnet build "$root/src/tests/Behavioral/$r/$r.csproj" -c Release -o "$W/$name-$r" -p:go2csPath="$root/src/" 2>&1
        "PROBE $name build $r exit $LASTEXITCODE"; if ($LASTEXITCODE) { $b | Select-String 'error' | Select-Object -First 4 | ForEach-Object { "PROBE   $_" }; continue }
        $g = Run "$W/go-$r"; "PROBE $name go $r exit $($g.code) lines $(($g.out -split "`n").Count)"
        $c = @{}; $t0 = Get-Date
        for ($i = 0; $i -lt $times; $i++) {
            $x = Run "$W/$name-$r/$r"
            $k = if ($x.code -eq $g.code -and $x.out -eq $g.out) { 'equal' } elseif ($x.code -eq $g.code) { 'other output' } else { "exit $($x.code) $((($x.err -split "`n") | Where-Object { $_ } | Select-Object -First 1))" }
            $c[$k] = 1 + $c[$k]
        }
        "PROBE RESULT $name $r $times runs in $([int]((Get-Date) - $t0).TotalSeconds) s: $(($c.GetEnumerator() | ForEach-Object { "$($_.Value) x $($_.Key)" }) -join '; ')"
    }
}
Arm 'cured' 20
git apply -R .github/mac-cure.patch; "PROBE cure taken out: $LASTEXITCODE"
Arm 'without' 10
exit 0
