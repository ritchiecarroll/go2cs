#!/usr/bin/env bash
# Target Atlas test leg: one module's own Go tests, converted and run in C#, compared with `go test -json` on the
# same module-cache copy. RAW: no -module-disclosures, so a curated disclosure never turns a divergence into a match.
# When Go's own test binary does not build, the run is repeated once with -test-oracle-vet-off: go test's vet is not
# test behaviour (pkg/errors' test binary fails Go 1.26's printf check), go2cs records what vet said on the comparison
# record, and go2cs itself refuses the option for a package whose vet passes -- so a non-vet build failure stays one.
# Run as root, it drops CAP_DAC_OVERRIDE (via capsh), so a root container cannot write a 0400 file that Go's own
# tests expect to be refused (cobra's TestFailGenFishCompletionFile panicked the oracle otherwise).
# usage: testrun.sh <module@version> <go2cs> <go2cs-src-root> <out-root> [cap-seconds]
# writes <out-root>.log; prints the classify row (testclass.py) when the run ends.
set -u
mv=$1; conv=$2; root=$3; out=$4; cap=${5:-${ATLAS_TEST_CAP_S:-3600}}
here=$(cd "$(dirname "$0")" && pwd)
dir=$(go mod download -json "$mv" | python3 -I -c 'import json,sys;print(json.load(sys.stdin)["Dir"])') || exit 2
rm -rf "${out:?}"; log=$out.log
run() {  # run <log> [extra converter flags...]
  local l=$1; shift
  local cmd=("$conv" -recurse -tests -test-action all "$@" -platforms linux/amd64 -go2cspath "$root" "$dir" "$out")
  if [ "$(id -u)" = 0 ] && command -v capsh >/dev/null; then  # only root holds the capability to drop
    timeout --kill-after=60 "$cap" capsh --drop=cap_dac_override -- -c "$(printf '%q ' "${cmd[@]}")" > "$l" 2>&1
  else
    timeout --kill-after=60 "$cap" "${cmd[@]}" > "$l" 2>&1
  fi
}
t0=$(date +%s)
run "$log"; rc=$?
if [ $rc -ne 124 ] && [ $rc -ne 137 ] && grep -q 'the Go side did not build' "$log"; then
  mv "$log" "$out.vet-on.log"; rm -rf "${out:?}"
  run "$log" -test-oracle-vet-off; rc=$?
  echo "testrun: Go's test binary did not build with vet on (see $(basename "$out").vet-on.log); re-ran with -test-oracle-vet-off" >> "$log"
fi
echo "testrun rc=$rc $(( $(date +%s)-t0 ))s" >> "$log"
if [ $rc -eq 124 ] || [ $rc -eq 137 ]; then printf '%s\tunfinished\t0\t0\t0\t0\ttest cap %ss expired\n' "${mv%@*}" "$cap"; exit 0; fi
python3 -I "$here/testclass.py" "${mv%@*}" "$out" "$log" --roots
