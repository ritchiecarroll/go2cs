#!/bin/bash
# run.sh <program folder>...: run each with Go, convert it with -recurse=nuget, build it, run it, compare the two outputs.
# Prints one line per program: SAME, DIFFERS, CRASH, NOBUILD, REFUSED or GO FAILS, and the first message of it.
#   PROBE_WORK          a work folder; a nuget.config in it may name a folder of packages
#   GO2CS               the converter
#   GoStdLibVersion     the version of the go.* packages, those of the converter's own commit
#   PROBE_JOBS          programs at a time (2)
# Standard output is compared; numbers of pointers (0x...) are masked. Standard error is not compared: Go's print and a
# panic's trace go there.
here=$(cd "$(dirname "$0")" && pwd)
: "${PROBE_WORK:?}" "${GO2CS:?}" "${GoStdLibVersion:?}"
native() { command -v cygpath > /dev/null && cygpath -w "$1" || echo "$1"; }
mask() { tr -d '\r' < "$1" | sed 's/0x[0-9a-f]*/PTR/g'; }

one() {
  local src name out mod proj dll rc
  src=$(cd "$1" && pwd) || return; name=${src#"$here/"}; name=${name//\//.}; name=${name#.}; out=$PROBE_WORK/$name
  rm -rf "$out"; mkdir -p "$out/go"; cp -r "$src/." "$out/go"
  # A module that is not tidied needs its sums; the converter reads the same copy.
  (cd "$out/go" && go mod tidy > ../tidy.log 2>&1; go build -o ../prog.exe . > ../gobuild.log 2>&1) || { echo "$name GO FAILS $(grep -v '^#' "$out/gobuild.log" | head -1)"; return; }
  (cd "$out/go" && timeout 120 ../prog.exe > ../go.txt 2> ../go.err); rc=$?
  "$GO2CS" -recurse=nuget -nuget-map off "$(native "$out/go")" "$(native "$out/cs")" > "$out/convert.log" 2>&1 || { echo "$name REFUSED $(grep -oE 'GO2CS[0-9]+: .*' "$out/convert.log" | head -1 | cut -c1-200)"; return; }
  mod=$(sed -n 's/^module //p' "$out/go/go.mod" | tr -d '\r'); proj=$out/cs/src/$mod/${mod//\//.}.csproj
  timeout 1800 dotnet build "$(native "$proj")" -c Debug -m:2 -nr:false > "$out/build.log" 2>&1 || { echo "$name NOBUILD $(grep -oE 'error [A-Z]+[0-9]+: .*' "$out/build.log" | head -1 | cut -c1-200)"; return; }
  dll=$(find "$out/cs/.artifacts/bin" -name '*.runtimeconfig.json' | head -1); dll=${dll%.runtimeconfig.json}.dll
  (cd "$out/go" && timeout 120 dotnet "$(native "$dll")" > ../cs.txt 2> ../cs.err); local cs=$?
  if [ $cs != $rc ]; then echo "$name CRASH exit $cs, Go $rc: $(head -1 "$out/cs.err" | cut -c1-160)"
  elif diff <(mask "$out/go.txt") <(mask "$out/cs.txt") > "$out/diff.txt"; then echo "$name SAME $(wc -l < "$out/go.txt")"
  else echo "$name DIFFERS $(grep -c '^[<>]' "$out/diff.txt"): $(head -3 "$out/diff.txt" | tr '\n' ' ' | cut -c1-200)"; fi
  rm -rf "$out/cs/.artifacts" "$out/prog.exe"
}

for p in "$@"; do
  while [ "$(jobs -rp | wc -l)" -ge "${PROBE_JOBS:-2}" ]; do wait -n; done
  one "$p" &
done
wait
