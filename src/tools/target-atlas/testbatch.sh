#!/usr/bin/env bash
# Target Atlas test leg over a rank range, unattended: testrun.sh per module, one TSV row each, appended as soon as
# the module finishes (a stopped run keeps every finished row). Each module's output root is deleted after its row
# and its root census are written; its run log is kept. The run stops itself, between modules, under a free-disk
# floor.
#
# usage: testbatch.sh <modules.tsv> <first> <last> <go2cs-binary> <go2cs-src-root> <work-dir> <out.tsv>
#   modules.tsv rows: rank<TAB>module<TAB>version<TAB>dependents (a header line starting with '#' is skipped)
#   out.tsv rows:     rank module version dependents class matched total go_fail not_built_pkgs seconds detail
#   <work-dir>/roots/<rank>.txt   the module's --roots census (failing rows grouped by first C# output line)
#   <work-dir>/logs/<rank>.log    the converter's run log (+ .vet-on.log when the vet-off retry ran)
# env: ATLAS_DISK_FLOOR_MB (default 3072); ATLAS_TEST_CAP_S (default 3600) per module, ATLAS_LONG_CAP_S (default
#      5400) for the modules in ATLAS_LONG_MODULES; ATLAS_PURGE_CORE=1 also deletes bin/obj under
#      <go2cs-src-root>/core after every module (a small disk pays a rebuild; a large one should leave it unset).
set -u
list=${1:?modules.tsv} first=${2:?first rank} last=${3:?last rank} conv=${4:?go2cs binary}
root=${5:?go2cs src root} work=${6:?work dir} out=${7:?out.tsv}
floor=${ATLAS_DISK_FLOOR_MB:-3072} cap=${ATLAS_TEST_CAP_S:-3600} longcap=${ATLAS_LONG_CAP_S:-5400}
long=${ATLAS_LONG_MODULES:-google.golang.org/grpc google.golang.org/protobuf k8s.io/client-go sigs.k8s.io/controller-runtime google.golang.org/api github.com/aws/aws-sdk-go golang.org/x/tools}
here=$(cd "$(dirname "$0")" && pwd)
export MSBUILDDISABLENODEREUSE=1 DOTNET_CLI_TELEMETRY_OPTOUT=1 GOFLAGS=-mod=mod
mkdir -p "$work/roots" "$work/logs"
[ -s "$out" ] || printf '#rank\tmodule\tversion\tdependents\tclass\tmatched\ttotal\tgo_fail\tnot_built_pkgs\tseconds\tdetail\n' > "$out"

while IFS=$'\t' read -r rank mod ver deps _; do
  case "$rank" in '#'*|'') continue;; esac
  [ "$rank" -ge "$first" ] && [ "$rank" -le "$last" ] || continue
  f=$(df -Pm "$work" | awk 'NR==2{print $4}')
  if [ "$f" -lt "$floor" ]; then echo "STOP: free disk ${f} MB is under the ${floor} MB floor before rank $rank" >&2; exit 3; fi
  c=$cap; case " $long " in *" $mod "*) c=$longcap;; esac
  o=$work/m-$rank
  t0=$(date +%s)
  ATLAS_TEST_CAP_S=$c bash "$here/testrun.sh" "$mod@$ver" "$conv" "$root" "$o" > "$work/roots/$rank.txt" 2>&1
  secs=$(( $(date +%s) - t0 ))
  row=$(awk -F'\t' -v m="$mod" '$1==m{print;exit}' "$work/roots/$rank.txt")
  if [ -z "$row" ]; then row=$(printf '%s\tno-row\t0\t0\t0\t0\ttestrun printed no class row; see roots/%s.txt' "$mod" "$rank"); fi
  IFS=$'\t' read -r _ cls m t gf nb detail <<< "$row"
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$rank" "$mod" "$ver" "$deps" "$cls" "$m" "$t" "$gf" "$nb" "$secs" "$detail" >> "$out"
  for l in "$o.log" "$o.vet-on.log"; do [ -f "$l" ] && mv "$l" "$work/logs/$rank${l#$o}"; done
  rm -rf "${o:?}" "${o:?}.vet-on"
  if [ "${ATLAS_PURGE_CORE:-0}" = 1 ]; then
    find "${root:?}/core" -type d \( -name bin -o -name obj \) -prune -exec rm -rf {} + 2>/dev/null
  fi
done < "$list"
echo "DONE ranks $first-$last" >&2
