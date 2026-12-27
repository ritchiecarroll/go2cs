#!/usr/bin/env bash
# w3.sh a|b -- WINDOW 3 of the 1.26.12.1 perf run: the Native AOT column, i7-built images against window 1's own Go
# binaries. a = 1.26.12.1's 19 images and Go; b = also the 1.26.11.1 images and the second publishes, paired.
# Every image is SHA-256 checked against the i7's manifest first; any mismatch stops the window before timing.
set -u
S=/c/go2cs/scratch/p12612; X=$1; L=$S/w3$X.log; H=/c/go2cs/scratch/p1262/armab/bin/Release/net10.0/armab.exe
D=/c/perf12612/drop; M=${MANIFEST:-$D/manifest.tsv}; PS=/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe
rm -f "$S/w3$X.rc"; export DOTNET_ROOT='C:\Users\Admin\dotnet10' PATH="/c/Users/Admin/dotnet10:$PATH"
unset DOTNET_ROLL_FORWARD GOFLAGS DOTNET_gcServer GODEBUG GOROOT
echo "start $(date '+%F %T') manifest $(sha256sum "$M" | cut -c1-64)" > "$L"
fin() { printf 'CLOSE %s G perf window 3%s done (rc %s).\n' "$(date -u +%FT%TZ)" "$X" "$1" > /c/go2cs-perf/g-relay-hold.txt; echo "end $(date '+%F %T') rc=$1" >> "$L"; echo "$1" > "$S/w3$X.rc"; exit "$1"; }
legs="go1.26.12.1"; [ $X = b ] && legs="go1.26.12.1 go1.26.11.1 go1.26.12.1-2 go1.26.11.1-2"
bad=0; n=0; tr -d '\r' < "$M" > $S/m3.tsv
while IFS=$'\t' read -r leg p sha size ilc sdk sec; do case " $legs " in *" $leg "*) ;; *) continue;; esac
  got=$(sha256sum "$D/$leg/$p.exe" 2>/dev/null | cut -d' ' -f1); n=$((n+1)); [ "$got" = "$sha" ] || { echo "SHA MISMATCH $leg/$p $got" >> "$L"; bad=1; }; done < $S/m3.tsv
echo "images checked $n bad=$bad" >> "$L"; [ $bad = 0 ] && [ $n -gt 0 ] || fin 5
m() { cygpath -m "$1"; }
: > $S/arms-3$X-rest.tsv; : > $S/arms-3$X-review.tsv
for g in $S/w1/go1.26.12.1/bin/go/Perf*.exe; do p=$(basename "$g" .exe); f=rest
  case $p in PerfStartup|PerfSort|PerfChannel|PerfIfaceCall|PerfIface|PerfRefLower|PerfFieldView) f=review;; esac
  w=$(m $S/w1/go1.26.12.1/src/$p); printf '%s\tgo\t%s\t%s\n' $p "$(m $g)" "$w" >> $S/arms-3$X-$f.tsv
  for l in $legs; do [ -f "$D/$l/$p.exe" ] && printf '%s\t%s\t%s\t%s\n' $p "${l#go}" "$(m $D/$l/$p.exe)" "$w" >> $S/arms-3$X-$f.tsv; done; done
box() { { echo "== box $1 $(date '+%F %T')"; MSYS_NO_PATHCONV=1 powercfg /getactivescheme
  $PS -NoProfile -Command "\$n = @('dotnet','go','MSBuild','link','VBCSCompiler','clang','ilc','crossgen2','testhost','cl'); 'AC=' + (Get-CimInstance -Namespace root/wmi -ClassName BatteryStatus | Select-Object -First 1).PowerOnline; \$h = @(Get-Process | Where-Object { \$_.Path -and ((\$n -contains \$_.Name) -or \$_.Name -like 'go2cs*') }); 'build/toolchain processes: ' + \$h.Count; \$h | ForEach-Object { 'proc ' + \$_.Id + ' ' + \$_.Path }"
  echo "census rc=$? free=$(df -h /c | awk 'NR==2{print $4}')"; } >> "$L" 2>&1; }
h() { echo "== $3 $(date '+%T')" >> "$L"; "$H" "$(cygpath -w "$S/$1")" "$2" "$(cygpath -w "$S/$4")" >> "$L" 2>&1 || { echo "$3 FAILED" >> "$L"; [ "${5:-stop}" = go ] || fin 4; }; }
printf 'OPEN %s G perf window 3%s: no relay or share copy to G-LAPTOP.\n' "$(date -u +%FT%TZ)" "$X" > /c/go2cs-perf/g-relay-hold.txt
box start
h arms-control.tsv 11 warm-DISCARDED w3$X-warm.tsv; h arms-null.tsv 11 warm-null-DISCARDED w3$X-warmn.tsv
h arms-control.tsv 11 control-start w3$X-ctl-start.tsv; h arms-null.tsv 11 null-start w3$X-null-start.tsv
# one program at a time: a failed check drops that program only
for f in rest:5 review:11; do k=${f%%:*}; for p in $(cut -f1 $S/arms-3$X-$k.tsv | sort -u); do
  grep -P "^$p\t" $S/arms-3$X-$k.tsv > $S/arms-3one.tsv; H0=$H; [ $p = PerfDeferPanic ] && H=$S/armab-parts/bin/Release/net10.0/armab.exe; h arms-3one.tsv ${f##*:} $p w3$X-$p.tsv go; H=$H0; done; done
[ $X = a ] && h arms-z.tsv 11 again-rows w3$X-again.tsv go
h arms-control.tsv 11 control-end w3$X-ctl-end.tsv; h arms-null.tsv 11 null-end w3$X-null-end.tsv
box end; fin 0
