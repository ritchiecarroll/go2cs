#!/usr/bin/env bash
# Converted-module proof run: convert, build and test each module at one go2cs commit, and say what is worse than its
# recorded baseline. One module at a time; what a run leaves on disk is deleted after its records are copied out.
# usage: module-proof.sh <go2cs-clone> <work-dir> <group|all|module-path-substring> [platform]
#   go2cs-clone  a clean checkout of the commit to prove (its converter is built from source here)
#   work-dir     an empty or earlier work directory of this script, outside the clone
# Needs go (the corpus release), dotnet 10, python3 and, for go-sqlite3, a C compiler. Results: <work-dir>/summary.tsv.
# A module already in summary.tsv for the same commit is skipped, so an interrupted run is continued by the same command.
set -u
tree=$(cd "$1" && pwd) || exit 2; mkdir -p "$2"; work=$(cd "$2" && pwd); pick=$3
plat=${4:-$(go env GOHOSTOS)/$(go env GOHOSTARCH)}; here=$(cd "$(dirname "$0")" && pwd)
export MSBUILDDISABLENODEREUSE=1 GOTOOLCHAIN=${GOTOOLCHAIN:-local}
export CreateHardLinksForCopyLocalIfPossible=true CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true
export CreateHardLinksForAdditionalFilesIfPossible=true CreateHardLinksForPublishFilesIfPossible=true
py=$(command -v python3 || command -v python); cap=${PROOF_CAP_S:-5400}; floor=${PROOF_FLOOR_MB:-6000}
sha=$(git -C "$tree" rev-parse --short=10 HEAD) || exit 2
if [ -n "$(git -C "$tree" status --porcelain -uno)" ]; then echo "refused: $tree has modified files" >&2; exit 2; fi
exe=$work/go2cs-$sha; case "$(go env GOHOSTOS)" in windows) exe=$exe.exe;; esac
[ -x "$exe" ] || (cd "$tree/src/go2cs" && go build -o "$exe" .) || exit 2
sum=$work/summary.tsv
[ -f "$sum" ] || printf 'commit\tplatform\tmodule\tverdict\tbaseline\tnow\tseconds\trc\tdetail\n' > "$sum"

# With root's CAP_DAC_OVERRIDE, a read-only file is writable, which some modules' own tests expect to be refused.
drop=(); if [ "$(id -u)" = 0 ] && command -v capsh >/dev/null; then drop=(capsh --drop=cap_dac_override --); fi
capped() { # capped <log> cmd...
  local l=$1; shift
  if [ ${#drop[@]} -gt 0 ]; then timeout --kill-after=60 "$cap" "${drop[@]}" -c "$(printf '%q ' "$@")" > "$l" 2>&1
  else timeout --kill-after=60 "$cap" "$@" > "$l" 2>&1; fi
}
free_mb() { df -Pm "$work" | awk 'NR==2{print $4}'; }

while IFS=$'\t' read -r group mv judge base flags note <&3; do
  case "$group" in ''|\#*) continue;; esac
  case "$pick" in all) ;; "$group") ;; *) case "$mv" in *"$pick"*) ;; *) continue;; esac;; esac
  if awk -F'\t' -v s="$sha" -v p="$plat" -v m="$mv" '$1==s && $2==p && $3==m && $4!="NOT MEASURED"{f=1} END{exit !f}' "$sum"; then echo "done before: $mv"; continue; fi
  name=$(printf %s "$mv" | tr '/@' '__'); log=$work/$name.log; out=$work/out-$$; keep=$work/records/$name
  rm -rf "${out:?}" "${keep:?}"; mkdir -p "$keep"
  row() { printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$sha" "$plat" "$mv" "$1" "$2" "$3" "$(( $(date +%s)-t0 ))" "$rc" "$4" | tee -a "$sum"; }
  t0=$(date +%s); rc=-
  if [ "$(free_mb)" -lt "$floor" ]; then row "NOT MEASURED" "$base" - "free disk $(free_mb) MB is under $floor MB"; continue; fi
  opt=(); [ "$flags" = - ] || read -r -a opt <<< "$flags"
  if [ "$judge" = sample ]; then
    src=$work/sample; rm -rf "${src:?}"; cp -r "$tree/src/tests/ModuleBehavior/$mv" "$src"
    (cd "$src" && go run .) > "$keep/go.txt" 2> "$keep/go.err"; gorc=$?
    capped "$log" "$exe" -recurse "${opt[@]}" -platforms "$plat" -go2cspath "$tree/src" "$src" "$out"; rc=$?
    proj=$(grep -rl '<OutputType>Exe' --include=*.csproj "$out/src" 2>/dev/null | head -1)
    csrc=-; if [ $rc -eq 0 ] && [ -n "$proj" ]; then
      dotnet build "$proj" -c Release -p:GoTargetOS=${plat%/*} >> "$log" 2>&1 &&
      dotnet run --no-build --project "$proj" -c Release -p:GoTargetOS=${plat%/*} > "$keep/cs.txt" 2> "$keep/cs.err"; csrc=$?; fi
    if [ $rc -ne 0 ] || [ -z "$proj" ]; then row WORSE "output equals go run" "no program" "conversion rc=$rc; read $log"
    elif [ "$gorc" = "$csrc" ] && diff -q <(tr -d '\r' < "$keep/go.txt") <(tr -d '\r' < "$keep/cs.txt") >/dev/null; then row SAME "output equals go run" "equal, exit $csrc" -
    else row WORSE "output equals go run" "differs, exit $csrc (go $gorc)" "read $keep and $log"; fi
  else
    mod=$work/$name.mod.json; go mod download -json "$mv" > "$mod" || { row "NOT MEASURED" "$base" - "go mod download failed"; continue; }
    IFS=$'\t' read -r dir gomod < <("$py" -I -c 'import json,sys;d=json.load(open(sys.argv[1]));print(d["Dir"],d["GoMod"],sep="\t")' "$mod" | tr -d '\r')
    if [ ! -f "$dir/go.mod" ]; then # a release from before modules: the copy carries the go.mod Go made for it
      rm -rf "${work:?}/src-copy"; mkdir "$work/src-copy"; cp -r "$dir/." "$work/src-copy/"; chmod -R u+w "$work/src-copy"
      cp "$gomod" "$work/src-copy/go.mod"; dir=$work/src-copy; fi
    cmd=("$exe" -recurse -tests -test-action all -test-timeout 20m "${opt[@]}" -platforms "$plat" -go2cspath "$tree/src"
         -module-disclosures "$tree/src/tests/ModuleDisclosures")
    capped "$log" "${cmd[@]}" "$dir" "$out"; rc=$?
    if grep -q 'the Go side did not build' "$log"; then # go test's vet refused the tests: once more, without vet
      mv "$log" "$log.vet-on"; rm -rf "${out:?}"; capped "$log" "${cmd[@]}" -test-oracle-vet-off "$dir" "$out"; rc=$?; fi
    (cd "$out" 2>/dev/null && find . \( -name MODULE.md -o -name go2cs_test_comparison.json -o -name go2cs_test_results.json \) \
      -exec cp --parents {} "$keep/" \;)
    echo "testrun rc=$rc $(( $(date +%s)-t0 ))s" >> "$log" # the line testclass.py takes as the run's end
    raw=$("$py" -I "$tree/src/tools/target-atlas/testclass.py" "${mv%@*}" "$out" "$log" 2>>"$log" | head -1 | tr -d '\r')
    IFS=$'\t' read -r verdict was now detail < <("$py" -I "$here/judge.py" "$tree" "$mv" "$judge" "$base" "$keep" "$rc" "$raw" | tr -d '\r')
    row "$verdict" "$was" "$now" "$detail"
  fi
  rm -rf "${out:?}"
done 3< "$here/modules.tsv"
echo; echo "== not SAME at $sha ($plat):"; awk -F'\t' -v s="$sha" -v p="$plat" '$1==s && $2==p {last[$3]=$0; v[$3]=$4} END{for(m in v) if (v[m]!="SAME") print last[m]}' "$sum"
