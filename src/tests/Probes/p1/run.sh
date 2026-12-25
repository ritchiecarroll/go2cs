#!/usr/bin/env bash
# run.sh NAME...: convert programs/NAME, build it, run it and compare its output with `go run .`
#   GO2CS   the converter (required)
#   GO2CS_SRC  the src directory of a checkout: references are local. Without it, package references with
#   GO2CS_VERSION, the version of the go.* packages, and NUGET_CONFIG, a NuGet.config that names their feed
#   WORK    where the output goes (default: a new temporary directory)
set -u
here=$(cd "$(dirname "$0")" && pwd); work=${WORK:-$(mktemp -d)}; unset go2csPath GO2CSPATH GoTargetArch
export GoTargetOS=${GoTargetOS:-linux} MSBUILDDISABLENODEREUSE=1; bad=0
for d in "$@"; do
  o=$work/$d; cd "$here/programs/$d" || exit 1
  if [ -n "${GO2CS_SRC:-}" ]; then "$GO2CS" -recurse -go2cspath "$GO2CS_SRC" . "$o" > "$o.log" 2>&1; rc=$?
  else export GoStdLibVersion=$GO2CS_VERSION; "$GO2CS" -recurse=nuget -nuget-map off . "$o" > "$o.log" 2>&1; rc=$?; cp "$NUGET_CONFIG" "$o/NuGet.config"; fi
  [ $rc = 0 ] || { echo "$d: conversion rc=$rc, see $o.log"; bad=1; continue; }
  dotnet build "$o"/src/example.com/"$d"/*.csproj -c Debug -m:1 -clp:ErrorsOnly > "$o.bld" 2>&1 || { echo "$d: build failed"; grep -oE 'error [A-Z]+[0-9]+: .*' "$o.bld" | sort -u | head -5; bad=1; continue; }
  dotnet "$(find "$o" -name "$d.dll" -path '*/bin/*' | head -1)" > "$o.cs.txt" 2>&1; go run . > "$o.go.txt" 2>&1
  if cmp -s "$o.cs.txt" "$o.go.txt"; then echo "$d: EQUAL"; else echo "$d: DIFFERENT"; diff "$o.cs.txt" "$o.go.txt" | head -20; bad=1; fi
done
exit $bad
