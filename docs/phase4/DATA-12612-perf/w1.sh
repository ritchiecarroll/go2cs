#!/usr/bin/env bash
# w1.sh -- WINDOW 1 of the 1.26.12.1 perf run (COORD 2026-12-26; method of p12611/w1.sh). Go, JIT and ReadyToRun for
# two legs, timed in one session, legs interleaved:
#   go1.26.12.1  the new column: the published go2cs tool 1.26.12.1 (54816f38...), unpinned; Go 1.26.12
#   go1.26.11.1  the release before: the published go2cs tool 1.26.11.1 (ff856c5f...), pin=true; Go 1.26.11
# 19 programs (PerfFuncConv is new since the last run). Runner: the 1.26.12.1 release record a2444c05ce.
# Sequence, control and A/A pair as before. Writes w1.log, w1.rc and w1.finished last; relay hold OPEN/CLOSE.
set -u
S=/c/go2cs/scratch/p12612
W=/c/go2cs/abw/g-perf5
F=/c/go2cs/scratch/p1262/fixed
H=/c/go2cs/scratch/p1262/armab/bin/Release/net10.0/armab.exe
L=$S/w1.log
R=a2444c05cebf5dae77ee75b2a5904d65fea2784f
rm -f "$S/w1.rc" "$S/w1.finished"
export DOTNET_ROOT='C:\Users\Admin\dotnet10' PATH="/c/Users/Admin/dotnet10:$PATH" GOTOOLCHAIN=local CGO_ENABLED=0
export NUGET_PACKAGES='C:\go2cs-perf\nuget-12612'
export MSBUILDDISABLENODEREUSE=1 DOTNET_CLI_USE_MSBUILD_SERVER=0
unset GOROOT GOFLAGS DOTNET_ROLL_FORWARD
fin() { echo "$1" > "$S/w1.rc"; echo "end $(date '+%F %T') rc=$1" >> "$L"; echo done > "$S/w1.finished"; exit "$1"; }
box() {  # label
  {
    echo "== box $1 $(date '+%F %T')"
    powercfg /getactivescheme
    powershell.exe -NoProfile -Command "\$n = @('dotnet.exe','go.exe','MSBuild.exe','link.exe','VBCSCompiler.exe','go2cs.exe','go2cs-pub-1.26.12.1.exe','go2cs-pub-1.26.11.1.exe','cl.exe','ilc.exe','crossgen2.exe','testhost.exe'); 'AC=' + (Get-CimInstance -Namespace root/wmi -ClassName BatteryStatus | Select-Object -First 1).PowerOnline; \$h = @(Get-Process | Where-Object { \$_.Path -and (\$n -contains [System.IO.Path]::GetFileName(\$_.Path)) }); 'build/toolchain processes: ' + \$h.Count; \$h | ForEach-Object { 'proc ' + \$_.Id + ' ' + \$_.Path }"
    echo "free=$(df -h /c | awk 'NR==2{print $4}')"
    echo "drop newest=$(find /c/go2cs-perf -path /c/go2cs-perf/nuget-12612 -prune -o -type f -printf '%T@ %p\n' | sort -n | tail -1) files=$(find /c/go2cs-perf -path /c/go2cs-perf/nuget-12612 -prune -o -type f -print | wc -l)"
  } >> "$L" 2>&1
}
harness() {  # arms rounds out label
  echo "== $4 $(date '+%T')" >> "$L"
  "$H" "$(cygpath -w "$S/$1")" "$2" "$(cygpath -w "$S/$3")" >> "$L" 2>&1 || { echo "harness $4 FAILED" >> "$L"; fin 4; }
}
w() { cygpath -w "$1"; }
echo "start $(date '+%F %T') runner=$(git -C "$W" rev-parse HEAD) dotnet=$(dotnet --version)" > "$L"
[ "$(git -C "$W" rev-parse HEAD)" = "$R" ] || { echo "runner tree is not $R" >> "$L"; fin 3; }
[ -z "$(git -C "$W" status --porcelain)" ] || { echo "runner tree is dirty" >> "$L"; fin 3; }
sha256sum "$S/go2cs-pub-1.26.12.1.exe" "$S/go2cs-pub-1.26.11.1.exe" >> "$L"
[ "$(sha256sum "$S/go2cs-pub-1.26.12.1.exe" | cut -d' ' -f1)" = 54816f38e0ce6fd6e4e9709beec98b23455557c4a27d835d6b3791a00b85174f ] || { echo "the 1.26.12.1 converter is not 54816f38" >> "$L"; fin 3; }
[ "$(sha256sum "$S/go2cs-pub-1.26.11.1.exe" | cut -d' ' -f1)" = ff856c5f7b96ee820fc3eb25aa585dc49847e51c4b4b2b160ff0a074c0fbb850 ] || { echo "the 1.26.11.1 converter is not ff856c5f" >> "$L"; fin 3; }
sha256sum "$F"/*.exe "$F/jitfib/PerfFib.exe" >> "$L"
export MSYS_NO_PATHCONV=1   # after the git checks: powercfg and the tools need native paths
printf 'OPEN %s G 1.26.12.1 perf window 1, about 1 h: no relay or share copy to G-LAPTOP.\n' "$(date -u +%FT%TZ)" > /c/go2cs-perf/g-relay-hold.txt
box start
WD=$(w "$F")
printf '%s\t%s\t%s\t%s\n' PerfFib C "$(w "$F/go124-PerfFib.exe")" "$WD" PerfSieve C "$(w "$F/go124-PerfSieve.exe")" "$WD" > "$S/arms-control.tsv"
printf '%s\t%s\t%s\t%s\n' NullJit A "$(w "$F/jitfib/PerfFib.exe")" "$WD" NullJit AA "$(w "$F/jitfib/PerfFib.exe")" "$WD" \
  NullAot A "$(w "$F/aot124-PerfFib.exe")" "$WD" NullAot AA "$(w "$F/aot124-PerfFib.exe")" "$WD" > "$S/arms-null.tsv"
harness arms-control.tsv 11 w1-warm-ctl.tsv warm-control-DISCARDED
harness arms-null.tsv 11 w1-warm-null.tsv warm-null-DISCARDED
harness arms-control.tsv 11 w1-ctl-start.tsv control-start
harness arms-null.tsv 11 w1-null-start.tsv null-start
echo "== runner $(date '+%T')" >> "$L"
cd "$W/src/tests/Performance/PerformanceRunner" || fin 2
dotnet run -c Release -- \
  --leg 'name=go1.26.12.1;go2cs=C:\go2cs\scratch\p12612\go2cs-pub-1.26.12.1.exe;version=1.26.12.1;go=C:\Users\Admin\sdk\go1.26.12\bin\go.exe' \
  --leg 'name=go1.26.11.1;go2cs=C:\go2cs\scratch\p12612\go2cs-pub-1.26.11.1.exe;version=1.26.11.1;go=C:\Users\Admin\sdk\go1.26.11\bin\go.exe;pin=true' \
  --work 'C:\go2cs\scratch\p12612\w1' --runs 5 --review-runs 11 >> "$L" 2>&1
rr=$?
echo "== runner rc=$rr $(date '+%T')" >> "$L"
cd "$S" || fin 2
harness arms-control.tsv 11 w1-ctl-mid.tsv control-mid
harness arms-control.tsv 11 w1-ctl-end.tsv control-end
harness arms-null.tsv 11 w1-null-end.tsv null-end
box end
printf 'CLOSE %s G 1.26.12.1 perf window 1 done.\n' "$(date -u +%FT%TZ)" > /c/go2cs-perf/g-relay-hold.txt
fin "$rr"
