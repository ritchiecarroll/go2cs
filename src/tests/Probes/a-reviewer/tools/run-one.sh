#!/bin/bash
# run-one.sh <name> <module dir>
#
# One program against one go2cs tree: Go's output three times, every package of the module converted
# in dependency order, the main project built, the program run three times, the two sides compared by line.
#
# Needs in the environment:
#   GO2CS_TREE   a go2cs checkout; its src/ holds core, gen and golib
#   GO2CS_EXE    the converter built from that checkout
#   CONFIG       Debug (default) or Release
# and on PATH: go, dotnet. GOROOT must be spelled exactly as `go env GOROOT` prints it.
#
# The work folder is $GO2CS_TREE/src/tests/Behavioral/now_<name>; the script stops if it exists.
# It never writes into <module dir>. One build at a time: do not start two of these on one tree.
name="$1"; src="$2"; cfg="${CONFIG:-Debug}"
[ -n "$name" ] && [ -d "$src" ] && [ -d "$GO2CS_TREE/src" ] && [ -x "$GO2CS_EXE" ] || { echo "usage: GO2CS_TREE=... GO2CS_EXE=... run-one.sh <name> <module dir>"; exit 2; }
native() { if command -v cygpath > /dev/null; then cygpath -w "$1"; else printf '%s' "$1"; fi; }
posix() { if command -v cygpath > /dev/null; then cygpath -u "$1"; else printf '%s' "$1"; fi; }
export GOPROXY=off GOWORK=off DOTNET_CLI_TELEMETRY_OPTOUT=1 MSBUILDDISABLENODEREUSE=1; unset GOFLAGS
D="$GO2CS_TREE/src/tests/Behavioral/now_$name"
[ -e "$D" ] && { echo "$name: the work folder exists: $D"; exit 1; }
mkdir -p "$D" && cp -r "$src/." "$D/" && cd "$D" || exit 1
for i in 1 2 3; do go run . 2> "goerr$i.txt" | tr -d '\r' > "go$i.txt"; done
cmp -s go1.txt go2.txt && cmp -s go1.txt go3.txt && echo "$name go runs identical" || echo "$name GO RUNS DIFFER: this program is not compared by line"
go list -deps -f '{{if not .Standard}}{{.Dir}}{{end}}' ./... 2> golist.err | tr -d '\r' > order.txt
fail=0; n=0
while read -r dir; do
  [ -n "$dir" ] || continue; n=$((n+1))
  ( cd "$(posix "$dir")" && "$GO2CS_EXE" -go2cspath "$(native "$GO2CS_TREE/src")" . . > conv.log 2>&1 ); rc=$?
  [ $rc -eq 0 ] || { fail=$((fail+1)); echo "$name conversion rc=$rc in ${dir##*now_}: $(grep -a -o 'GO2CS[0-9]*' "$(posix "$dir")/conv.log" | sort | uniq -c | tr '\n' ' ')"; }
done < order.txt
echo "$name packages=$n conversions failed=$fail"
proj="$(ls *.csproj 2> /dev/null | head -1)"
[ -n "$proj" ] || { echo "$name: no project was written"; exit 1; }
dotnet build "$proj" -c "$cfg" -v:m -nologo > build.log 2>&1; rc=$?
echo "$name build rc=$rc errors=$(grep -a -c 'error [A-Z][A-Z]*[0-9]' build.log) $(grep -a -o 'error [A-Z][A-Z]*[0-9]*' build.log | sort | uniq -c | tr '\n' ' ')"
[ $rc -eq 0 ] || exit 1
exe="$(ls "bin/$cfg"/net*/*.exe 2> /dev/null | head -1)"
[ -n "$exe" ] || exe="$(ls "bin/$cfg"/net*/"${proj%.csproj}" 2> /dev/null | head -1)"
[ -n "$exe" ] || { echo "$name: no program was built"; exit 1; }
for i in 1 2 3; do timeout 900 "$exe" 2> "stderr$i.txt" | tr -d '\r' > "cs$i.txt"; done
cmp -s cs1.txt cs2.txt && cmp -s cs1.txt cs3.txt && echo "$name cs runs identical" || echo "$name CS RUNS DIFFER"
echo "$name lines go=$(grep -a -c '' go1.txt) cs=$(grep -a -c '' cs1.txt) differing=$(diff -a go1.txt cs1.txt | grep -a -c '^<')"
