#!/bin/bash
# compare.sh <out-dir> [program...]: converts each program below programs/, builds it, runs it and compares what it prints
# and its exit code with Go's. One line for each program: EQUAL, DIFFERS, NO-BUILD, NO-CONVERT or NO-GO.
#   GO2CS      the converter to test (default: go2cs on the PATH)
#   GO2CSROOT  a go2cs clone's src folder: the programs are built against its library
#   GO2CSFEED  a folder with go.* packages, with GO2CSVERSION their version: the programs are built against these instead
# The build output of a program is removed when it is EQUAL; the outputs stay in <out-dir>/<program>.
here=$(cd "$(dirname "$0")" && pwd); out=${1:?out-dir}; shift; mkdir -p "$out"; out=$(cd "$out" && pwd); go2cs=${GO2CS:-go2cs}
export MSBUILDDISABLENODEREUSE=1
pin=(); [ -n "$GO2CSFEED" ] && pin=("-p:GoStdLibVersion=${GO2CSVERSION:?}") # a Directory.Build.rsp does not reach the restore of dotnet build
[ $# = 0 ] && set -- $(ls "$here/programs")
for p in "$@"; do
  o=$out/$p; rm -rf "${o:?}"; mkdir -p "$o"; cd "$here/programs/$p" || exit 1
  [ "$p" = moqt ] && [ ! -f store/mock.go ] && go run github.com/matryer/moq@v0.5.3 -out store/mock.go store Store && go run github.com/matryer/moq@v0.5.3 -skip-ensure -out store/cache_mock.go store Cache
  go build -o "$o/goprog" . > "$o/gobuild.txt" 2>&1 || { echo "NO-GO $p"; continue; }
  (cd "$o"; timeout 60 ./goprog > go.txt 2> go.err.txt; echo "rc=$?" >> go.txt)
  if [ -n "$GO2CSFEED" ]; then
    "$go2cs" -recurse=nuget -nuget-map off . "$o/x" > "$o/convert.txt" 2>&1 || { echo "NO-CONVERT $p"; continue; }
    printf '<configuration><packageSources><clear/><add key="feed" value="%s"/><add key="nuget" value="https://api.nuget.org/v3/index.json"/></packageSources></configuration>' "$GO2CSFEED" > "$o/x/nuget.config"
  else
    "$go2cs" -recurse -go2cspath "${GO2CSROOT:?}" . "$o/x" > "$o/convert.txt" 2>&1 || { echo "NO-CONVERT $p"; continue; }
  fi
  proj=$(grep -l '<OutputType>Exe' $(find "$o/x/src" -name '*.csproj') | head -1)
  dotnet build "$proj" -c Release -v q -nologo -nodeReuse:false "${pin[@]}" > "$o/build.txt" 2>&1 || { echo "NO-BUILD $p $(grep -oE 'error [A-Z]+[0-9]+' "$o/build.txt" | sort | uniq -c | sort -rn | head -3 | tr -s ' \n' ' ')"; continue; }
  dll=$(find "$o/x" -name '*.runtimeconfig.json' -not -path '*/obj/*' | head -1); dll=${dll%.runtimeconfig.json}.dll
  (cd "$o"; timeout 60 dotnet "$dll" > cs.txt 2> cs.err.txt; echo "rc=$?" >> cs.txt)
  if cmp -s "$o/go.txt" "$o/cs.txt"; then echo "EQUAL $p"; rm -rf "$o/x" "$o/goprog"; else echo "DIFFERS $p"; fi
done
