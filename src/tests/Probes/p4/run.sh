#!/usr/bin/env bash
# Convert, build and run each program folder and compare its RESULT lines with `go run`.
# usage: GO2CS=<go2cs binary> GO2CS_SRC=<go2cs src folder> [WORK=<dir>] [NUGET_VERSION=<v>] ./run.sh <folder>...
# With NUGET_VERSION the program builds from packages (-recurse=nuget); without it, from GO2CS_SRC (-recurse).
: "${GO2CS:?}" "${GO2CS_SRC:?}"
WORK=${WORK:-$(mktemp -d)}
export CGO_ENABLED=0
for f in "$@"; do
  name=$(basename "$f"); out=$WORK/$name; rm -rf "${out:?}"; mkdir -p "$out"
  (cd "$f" && go run . > "$out.go.out" 2> "$out.go.err")
  flag=-recurse; props=()
  [ -n "$NUGET_VERSION" ] && { flag=-recurse=nuget; props=(-p:GoStdLibVersion="$NUGET_VERSION"); }
  "$GO2CS" $flag -go2cspath "$GO2CS_SRC" "$f" "$out" > "$out.convert.log" 2>&1
  p=$(grep -rl '<OutputType>Exe' "$out/src" --include=*.csproj 2>/dev/null | head -1)
  [ -n "$p" ] || { echo "$name NO-PROJECT"; continue; }
  dotnet build "$p" -c Release "${props[@]}" -clp:ErrorsOnly -tl:off > "$out.build.log" 2>&1 || {
    echo "$name BUILD-FAIL $(grep -m1 -oE 'error [A-Z]+[0-9]+: [^[]{0,160}' "$out.build.log")"; continue; }
  an=$(sed -n 's:.*<AssemblyName>\(.*\)</AssemblyName>.*:\1:p' "$p")
  dll=$(find "$out/.artifacts/bin" -name "$an.dll" -path '*Release*' | head -1)
  (cd "$f" && timeout 300 dotnet "$dll" > "$out.cs.out" 2> "$out.cs.err"); rc=$?
  if cmp -s <(grep ^RESULT "$out.go.out") <(grep ^RESULT "$out.cs.out"); then echo "$name EQUAL rc=$rc"; else
    echo "$name DIFF rc=$rc $(head -c 200 "$out.cs.err" | tr '\n' ' ')"; fi
done
echo "logs in $WORK"
