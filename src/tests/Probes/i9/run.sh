#!/usr/bin/env bash
# run.sh <work folder> [program...]: runs the probe programs as Go and as converted C#, and compares them.
#
# A program is a folder below hunt/ or probes/ (hunt/H01ArrayAssignCopy); with none named, all of them run. Each one
# is built and run with Go, converted by the converter of this checkout (go2cs -recurse, against src/core), built in
# Release together with the others, run, and compared by standard output and exit code. A cases.txt beside a program
# holds one run per line, the arguments separated by tabs; without it the program runs once, without arguments.
# The work folder must be empty or new. Its results.txt has one line per run; exit 1 when one differs. GO2CS_REPO names
# another checkout of go2cs to test in place of this one, such as the last release's.
set -u
HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd); REPO=$(cd "${GO2CS_REPO:-$HERE/../../../..}" && pwd)
[ $# -ge 1 ] || { sed -n '2,10p' "$0"; exit 2; }
mkdir -p "$1" && WORK=$(cd "$1" && pwd) && shift || exit 2
[ -z "$(ls -A "$WORK")" ] || { echo "$WORK is not empty"; exit 2; }
native() { if command -v cygpath > /dev/null; then cygpath -m "$1"; else echo "$1"; fi; }
EXE=$(go env GOEXE); LIMIT=${LIMIT:-60}
export CGO_ENABLED=0 GOFLAGS=${GOFLAGS:--mod=mod}
[ $# -gt 0 ] || set -- $(cd "$HERE" && ls -d hunt/*/ probes/*/ | sed 's#/$##')
(cd "$REPO/src/go2cs" && go build -o "$(native "$WORK")/go2cs$EXE" .) || exit 2

{ echo '<Solution>'
for p in "$@"; do
    w=$WORK/$p; mkdir -p "$w"
    (cd "$HERE/$p" && go build -o "$(native "$w")/go$EXE" .) > "$w/gobuild.log" 2>&1 || continue
    (cd "$HERE/$p" && "$WORK/go2cs$EXE" -recurse -go2cspath "$(native "$REPO")/src" "$(native "$HERE/$p")" "$(native "$w")/cs") > "$w/convert.log" 2>&1
    echo $? > "$w/convert.rc"
    find "$w/cs/src" -name '*.csproj' -exec grep -liE '<OutputType>Exe' {} + 2> /dev/null | while read -r f; do echo "  <Project Path=\"$(native "$f")\" />"; done
done
echo '</Solution>'; } > "$WORK/all.slnx"
dotnet build "$(native "$WORK")/all.slnx" -c Release -m:4 -nologo -clp:ErrorsOnly > "$WORK/build.log" 2>&1

compare() { # <program> <arguments>: one run of both, one line of result
    local w=$WORK/$1 app label=$1${2:+ [${2//$'\t'/, }]} args=() o=same r=same
    [ -z "$2" ] || IFS=$'\t' read -r -a args <<< "$2"
    app=$(find "$w/cs/.artifacts/bin" -name '*.runtimeconfig.json' 2> /dev/null | head -1)
    [ -x "$w/go$EXE" ] || { echo "$label: GO BUILD FAILED"; return; }
    [ "$(cat "$w/convert.rc")" = 0 ] || { echo "$label: CONVERSION FAILED"; return; }
    [ -n "$app" ] || { echo "$label: C# BUILD FAILED"; return; }
    (cd "$w" && timeout "$LIMIT" "./go$EXE" ${args[@]+"${args[@]}"} > go.out 2> go.err); local g=$?
    (cd "$w" && timeout "$LIMIT" dotnet "$(native "${app%.runtimeconfig.json}.dll")" ${args[@]+"${args[@]}"} > cs.out 2> cs.err); local c=$?
    cmp -s <(tr -d '\r' < "$w/go.out") <(tr -d '\r' < "$w/cs.out") || o=DIFFERS
    [ $g = $c ] || r="DIFFERS (Go $g, C# $c)"
    if [ "$o$r" = samesame ]; then echo "$label: same"; else
        echo "$label: output $o, exit code $r"; mkdir -p "$w/differs"; local k; k=$(ls "$w/differs" | wc -l)
        diff <(tr -d '\r' < "$w/go.out") <(tr -d '\r' < "$w/cs.out") > "$w/differs/$k.diff"; cp "$w/cs.err" "$w/differs/$k.err"; fi
}
for p in "$@"; do
    if [ -f "$HERE/$p/cases.txt" ]; then while IFS= read -r line || [ -n "$line" ]; do compare "$p" "${line%$'\r'}" < /dev/null; done < "$HERE/$p/cases.txt"
    else compare "$p" "" < /dev/null; fi
done | tee "$WORK/results.txt"
echo "$(grep -c ': same$' "$WORK/results.txt") of $(wc -l < "$WORK/results.txt") runs the same as Go"
! grep -qv ': same$' "$WORK/results.txt"
