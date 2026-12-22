#!/usr/bin/env bash
# Target Atlas test leg: one module's own Go tests, converted and run in C#, compared with `go test -json` on the
# same module-cache copy. RAW: no -module-disclosures, so a curated disclosure never turns a divergence into a match.
# When Go's own test binary does not build, the run is repeated once with -test-oracle-vet-off: go test's vet is not
# test behaviour (pkg/errors' test binary fails Go 1.26's printf check), go2cs records what vet said on the comparison
# record, and go2cs itself refuses the option for a package whose vet passes -- so a non-vet build failure stays one.
# A refused package takes its verdict from the first run, whose comparison records are kept in <out-root>.vet-on.
# Run as root, it drops CAP_DAC_OVERRIDE (via capsh), so a root container cannot write a 0400 file that Go's own
# tests expect to be refused (cobra's TestFailGenFishCompletionFile panicked the oracle otherwise).
# While the run lasts, free disk under <out-root> is read every ATLAS_DISK_POLL_S seconds (default 15); under
# ATLAS_DISK_FLOOR_MB (default 3072) the run's whole process group is killed and the row is unfinished(disk) -- a run
# that dies of a full disk fails builds that would have passed, so what it leaves is never a verdict.
# A package listed for the module in test-optimize.tsv beside this script gets an optimized test host (-test-optimize):
# test hosts are built unoptimized so caller lines match Go, and the list names the packages whose tests assert that
# the collector took an object, which an unoptimized frame can keep alive. go2cs refuses an entry whose package reads
# caller lines in its tests, or does not have the test the entry names.
# ATLAS_TEST_TIMEOUT is the deadline of one package's test run (default 2m, the converter's own default).
# usage: testrun.sh <module@version> <go2cs> <go2cs-src-root> <out-root> [cap-seconds]
# writes <out-root>.log; prints the classify row (testclass.py) when the run ends.
set -u
mv=$1; conv=$2; root=$3; out=$4; cap=${5:-${ATLAS_TEST_CAP_S:-3600}}
floor=${ATLAS_DISK_FLOOR_MB:-3072} poll=${ATLAS_DISK_POLL_S:-15}
# A -recurse module builds one library project per package, and each library's bin receives its own copy of its
# whole copy-local closure, so a module with many packages fills the disk long before its last package runs. MSBuild
# reads environment variables as properties: these turn the copies into hard links. A caller's own value wins.
export CreateHardLinksForCopyLocalIfPossible=${CreateHardLinksForCopyLocalIfPossible:-true}
export CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=${CreateHardLinksForCopyFilesToOutputDirectoryIfPossible:-true}
export CreateHardLinksForAdditionalFilesIfPossible=${CreateHardLinksForAdditionalFilesIfPossible:-true}
export CreateHardLinksForPublishFilesIfPossible=${CreateHardLinksForPublishFilesIfPossible:-true}
here=$(cd "$(dirname "$0")" && pwd)
dir=$(go mod download -json "$mv" | python3 -I -c 'import json,sys;print(json.load(sys.stdin)["Dir"])') || exit 2
rm -rf "${out:?}" "${out:?}.vet-on"; log=$out.log vet=()
diskout=$out.disk  # written by the watch when it kills the run
optimize=$(awk -F'\t' -v m="${mv%@*}" '$1 == m { printf "%s%s=%s", n++ ? "," : "", $2, $3 }' "$here/test-optimize.tsv")
optflag=(); [ -n "$optimize" ] && optflag=(-test-optimize "$optimize")
run() {  # run <log> [extra converter flags...]; returns the run's exit, or 200 when the disk watch killed it
  local l=$1; shift
  local cmd=("$conv" -recurse -tests -test-action all -test-timeout "${ATLAS_TEST_TIMEOUT:-2m}" "${optflag[@]}" "$@" -platforms linux/amd64 -go2cspath "$root" "$dir" "$out")
  rm -f "$diskout"
  # setsid: the run leads its own process group, so the watch kills go2cs, its go and dotnet children and nothing else
  if [ "$(id -u)" = 0 ] && command -v capsh >/dev/null; then  # only root holds the capability to drop
    setsid timeout --kill-after=60 "$cap" capsh --drop=cap_dac_override -- -c "$(printf '%q ' "${cmd[@]}")" > "$l" 2>&1 &
  else
    setsid timeout --kill-after=60 "$cap" "${cmd[@]}" > "$l" 2>&1 &
  fi
  local pid=$! f
  while kill -0 "$pid" 2>/dev/null; do
    f=$(df -Pm "$(dirname "$out")" | awk 'NR==2{print $4}')
    if [ -n "$f" ] && [ "$f" -lt "$floor" ]; then
      echo "free disk ${f} MB under the ${floor} MB floor" > "$diskout"
      kill -TERM -- "-$pid" 2>/dev/null; sleep 10; kill -KILL -- "-$pid" 2>/dev/null
      break
    fi
    sleep "$poll"
  done
  wait "$pid"; local rc=$?
  if [ -f "$diskout" ]; then echo "testrun: the disk watch killed the run: $(cat "$diskout")" >> "$l"; return 200; fi
  return $rc
}
t0=$(date +%s)
run "$log"; rc=$?
if [ $rc -ne 124 ] && [ $rc -ne 137 ] && [ $rc -ne 200 ] && grep -q 'the Go side did not build' "$log"; then
  mv "$log" "$out.vet-on.log"; mv "$out" "$out.vet-on"; vet=(--vet-on "$out.vet-on" "$out.vet-on.log")
  find "$out.vet-on" -type f ! -name go2cs_test_comparison.json ! -name go2cs_test_results.json -delete
  run "$log" -test-oracle-vet-off; rc=$?
  echo "testrun: Go's test binary did not build with vet on (see $(basename "$out").vet-on.log); re-ran with -test-oracle-vet-off" >> "$log"
fi
echo "testrun rc=$rc $(( $(date +%s)-t0 ))s" >> "$log"
if [ $rc -eq 200 ]; then printf '%s\tunfinished(disk)\t0\t0\t0\t0\t%s\n' "${mv%@*}" "$(cat "$diskout")"; rm -f "$diskout"; exit 0; fi
if [ $rc -eq 124 ] || [ $rc -eq 137 ]; then printf '%s\tunfinished\t0\t0\t0\t0\ttest cap %ss expired\n' "${mv%@*}" "$cap"; exit 0; fi
python3 -I "$here/testclass.py" "${mv%@*}" "$out" "$log" --roots "${vet[@]}"
