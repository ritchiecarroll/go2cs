#!/usr/bin/env bash
# w2.sh -- WINDOW 2 of the 1.26.12.1 perf run: three suite rows again alone (11 rounds), the TlsHandshake curve-order
# reading, then the three proof repositories (5 rounds). Control and A/A pair at both ends. Hold file OPEN/CLOSE.
set -u
S=/c/go2cs/scratch/p12612; L=$S/w2.log; H=/c/go2cs/scratch/p1262/armab/bin/Release/net10.0/armab.exe; B=$S/bench3/bin/Release/net10.0/tsbench.exe
PS=/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe
rm -f "$S/w2.rc"
export DOTNET_ROOT='C:\Users\Admin\dotnet10' PATH="/c/Users/Admin/dotnet10:$PATH"
unset DOTNET_ROLL_FORWARD GOFLAGS DOTNET_gcServer GODEBUG GOROOT
fin() { printf 'CLOSE %s G perf window 2 done (rc %s).\n' "$(date -u +%FT%TZ)" "$1" > /c/go2cs-perf/g-relay-hold.txt; echo "end $(date '+%F %T') rc=$1" >> "$L"; echo "$1" > "$S/w2.rc"; exit "$1"; }
box() { { echo "== box $1 $(date '+%F %T')"; MSYS_NO_PATHCONV=1 powercfg /getactivescheme
  $PS -NoProfile -Command "\$n = @('dotnet','go','MSBuild','link','VBCSCompiler','clang','ilc','crossgen2','testhost','cl'); 'AC=' + (Get-CimInstance -Namespace root/wmi -ClassName BatteryStatus | Select-Object -First 1).PowerOnline; \$h = @(Get-Process | Where-Object { \$_.Path -and ((\$n -contains \$_.Name) -or \$_.Name -like 'go2cs*') }); 'build/toolchain processes: ' + \$h.Count; \$h | ForEach-Object { 'proc ' + \$_.Id + ' ' + \$_.Path }"
  r=$?; echo "census rc=$r free=$(df -h /c | awk 'NR==2{print $4}')"; } >> "$L" 2>&1; }
h() { echo "== $4 $(date '+%T')" >> "$L"; "$1" "$(cygpath -w "$S/$2")" "$3" "$(cygpath -w "$S/$5")" >> "$L" 2>&1 || { echo "$4 FAILED" >> "$L"; [ "${6:-stop}" = go ] || fin 4; }; }
echo "start $(date '+%F %T')" > "$L"
[ -f "$S/w2-ts.tsv" ] && { echo "w2-ts.tsv exists" >> "$L"; exit 3; }
printf 'OPEN %s G perf window 2: no relay or share copy to G-LAPTOP.\n' "$(date -u +%FT%TZ)" > /c/go2cs-perf/g-relay-hold.txt
sha256sum $(cut -f3 $S/arms-rows.tsv $S/arms-tls.tsv $S/arms-proof.tsv | sort -u) > $S/w2-binaries.sha256
box start
h $H arms-control.tsv 11 warm-control-DISCARDED w2-warm.tsv
h $H arms-null.tsv 11 warm-null-DISCARDED w2-warmn.tsv
h $H arms-control.tsv 11 control-start w2-ctl-start.tsv
h $H arms-null.tsv 11 null-start w2-null-start.tsv
h $H arms-rows.tsv 11 suite-rows w2-rows.tsv go
h $H arms-tls.tsv 11 tls w2-tls.tsv go
for f in cgo sqlite ts; do   # one family's failed check does not stop the others
  case $f in ts) grep -vE '^(cgo|sqlite)-' $S/arms-proof.tsv;; *) grep "^$f-" $S/arms-proof.tsv;; esac > $S/arms-$f.tsv
  h $B arms-$f.tsv 5 proof-$f w2-$f.tsv go
done
h $H arms-control.tsv 11 control-end w2-ctl-end.tsv
h $H arms-null.tsv 11 null-end w2-null-end.tsv
box end
fin 0
