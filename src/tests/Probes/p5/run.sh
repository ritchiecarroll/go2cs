#!/usr/bin/env bash
# run.sh DIR... : runs each program with Go and converted, and prints one line for each.
#   GO2CS      the converter (a go2cs binary)
#   GO2CS_SRC  the src folder of a go2cs checkout; without it the library comes from NuGet:
#   GoStdLibVersion  the version of the packages, and NUGET_CONFIG  a nuget.config, if they are not on nuget.org
#   OUT        where the output goes (default: a new temporary folder)
# Files in OUT/NAME: go.out go2.out (a second run of Go) cs.out cs.err cs.conv cs.bld. Output of the build is removed again.
set -u
: "${GO2CS:?the converter}"; OUT=${OUT:-$(mktemp -d)}; mkdir -p "$OUT"; OUT=$(cd "$OUT" && pwd); echo "output: $OUT"
export MSBUILDDISABLENODEREUSE=1
for dir in "$@"; do
  dir=$(cd "$dir" && pwd); name=$(basename "$dir"); o=$OUT/$name; mkdir -p "$o/cs"
  for f in go go2; do (cd "$dir" && timeout 300 go run -mod=mod . > "$o/$f.out" 2> "$o/$f.err" < /dev/null); done
  if [ -n "${GO2CS_SRC:-}" ]; then "$GO2CS" -recurse -go2cspath "$GO2CS_SRC" "$dir" "$o/cs" > "$o/cs.conv" 2>&1; c=$?
  else [ -n "${NUGET_CONFIG:-}" ] && cp "$NUGET_CONFIG" "$o/cs/nuget.config"
    "$GO2CS" -recurse=nuget "$dir" "$o/cs" > "$o/cs.conv" 2>&1; c=$?; fi
  project=$(grep -rl '<OutputType>Exe' "$o/cs/src" --include='*.csproj' | head -1)
  (cd "$o/cs" && dotnet build "$project" -c Release -v:q -nologo -clp:ErrorsOnly > "$o/cs.bld" 2>&1); b=$?
  config=$(find "$o/cs" -name '*.runtimeconfig.json' -path '*Release*' -not -path '*/obj/*' | head -1)
  (cd "$dir" && timeout 300 dotnet "${config%.runtimeconfig.json}.dll" > "$o/cs.out" 2> "$o/cs.err" < /dev/null); x=$?
  echo "$name convert=$c build=$b exit=$x differ=$(diff -a "$o/go.out" "$o/cs.out" | grep -c '^[<>]')"
  rm -rf "${o:?}/cs"
done
