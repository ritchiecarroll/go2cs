#!/bin/bash
# usage: run-probe.sh <set/name> [<suffix>]
#
# Runs one case program under Go, converts it inside a go2cs checkout, builds it, runs it three times and compares
# each run with Go's output. Prints one line: "<name> go=<exit> conv=<ok|FAIL> build rc=<n> [<error codes>] run1=<exit>/<same|DIFF> ...".
#
#   GO2CS_TREE   a go2cs checkout whose src/core is already built for the configuration (required)
#   GO2CS_BIN    the converter (default: $GO2CS_TREE/src/go2cs/bin/go2cs)
#   PROBE_OUT    a folder for outputs and logs (default: ./probe-out)
#   GO_TARGET_OS linux, windows or darwin (default: linux)
#
# The program is copied to $GO2CS_TREE/src/tests/Behavioral/<name><suffix>, an untracked folder that this script
# leaves in place for reading and never removes. It stops if the folder is already there. One build at a time: the
# script does not guard against a second copy of itself in the same tree.
# A suffix renames the module in the copy, so a program that prints its own module path differs from Go under one.
: "${GO2CS_TREE:?set GO2CS_TREE to a go2cs checkout}"
HERE=$(cd "$(dirname "$0")/.." && pwd)
P=$1; SUF=$2; N=$(basename "$P"); D=$N$SUF
BIN=${GO2CS_BIN:-$GO2CS_TREE/src/go2cs/bin/go2cs}; OUT=${PROBE_OUT:-$PWD/probe-out}; OS=${GO_TARGET_OS:-linux}
B=$GO2CS_TREE/src/tests/Behavioral
[ -d "$HERE/cases/$P" ] || { echo "$P: no such case"; exit 2; }
[ -e "$B/$D" ] && { echo "$D exists in the tree"; exit 2; }
mkdir -p "$OUT" || exit 3
export GOWORK=off GOFLAGS=
# The built program is an apphost: where dotnet is not installed machine-wide it needs DOTNET_ROOT.
[ -n "$DOTNET_ROOT" ] || { d=$(command -v dotnet) && export DOTNET_ROOT=$(dirname "$(readlink -f "$d")"); }

(cd "$HERE/cases/$P" && timeout 100 go run . > "$OUT/$N.go.out" 2>&1); gorc=$?

mkdir -p "$B/$D" && cp -r "$HERE/cases/$P/." "$B/$D/" || exit 3
if [ "$N" != "$D" ]; then
  grep -rl "$N" "$B/$D" --include='*.go' --include=go.mod | while read -r f; do sed -i "s#$N#$D#g" "$f"; done
fi
# Packages are converted dependencies first: order.txt where the case has one, Go's own order otherwise.
if [ -f "$B/$D/order.txt" ]; then cat "$B/$D/order.txt"; else
  (cd "$B/$D" && go list -deps -f '{{if not .Standard}}{{.Dir}}{{end}}' . | sed "s#^$B/$D/\{0,1\}##; s#^\$#.#")
fi > "$OUT/$D.order"
conv=ok
while read -r d; do
  [ -z "$d" ] && continue
  cp "$B/ArrayPassByValue/go2cs.ico" "$B/$D/$d/" 2>/dev/null
  tag=$(echo "$d" | tr '/.' '__')
  (cd "$B/$D/$d" && "$BIN" -go2cspath "$GO2CS_TREE/src" . > "$OUT/$D-conv-$tag.log" 2>&1) || conv=FAIL
done < "$OUT/$D.order"

line="$D go=$gorc conv=$conv"
(cd "$B/$D" && MSBUILDDISABLENODEREUSE=1 DOTNET_NOLOGO=1 dotnet build "$D.csproj" -c Release "-p:go2csPath=$GO2CS_TREE/src/" "-p:GoTargetOS=$OS" -p:UseSharedCompilation=false > "$OUT/$D-build.log" 2>&1); rc=$?
errs=$(grep -E ' error [A-Z0-9]+' "$OUT/$D-build.log" | grep -oE 'error [A-Z0-9]+' | sort | uniq -c | tr -s ' \n' ' ')
line="$line build rc=$rc [$errs]"
if [ $rc -eq 0 ]; then
  exe=$(find "$B/$D/bin/Release" -maxdepth 2 -type f \( -name "$D" -o -name "$D.exe" \) | head -1)
  for i in 1 2 3; do
    (cd "$B/$D" && timeout 60 "$exe" > "$OUT/$D.$i.out" 2>&1); r=$?
    line="$line run$i=$r/$(cmp -s "$OUT/$D.$i.out" "$OUT/$N.go.out" && echo same || echo DIFF)"
  done
fi
echo "$line"
