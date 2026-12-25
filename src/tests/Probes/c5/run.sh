#!/usr/bin/env bash
# run.sh CASE... : converts each case (a folder with go.mod and main.go), builds the C#, runs it, and compares with Go.
# One line for each: SAME, DIFF with the first lines that differ, CONV (refused), BUILD with the first errors, or GO (the Go program does not build, or takes over two minutes).
#
#   GO2CS      the converter (default: go2cs from PATH)
#   GO2CS_SRC  the src folder of a checkout whose library the C# is built against; without it the go.* packages are used,
#              of the version in GoStdLibVersion when that is set
#   PROBE_OUT  a folder for the output (default: a new temporary one). It is not cleared, and a case needs about 10 MB of it when
#              hard links to the NuGet cache are possible (the same volume), 50 MB or more when not
#
# The exit code and standard output are compared. Standard error is not: a traceback has addresses and paths.
set -u
converter=${GO2CS:-go2cs}
out=${PROBE_OUT:-$(mktemp -d)}
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1
bad=0

if [ -n "${GO2CS_SRC:-}" ]; then
  export GoTargetOS=${GoTargetOS:-$(go env GOOS)} GoTargetArch=${GoTargetArch:-$(go env GOARCH)}
  mode=(-go2cspath "$GO2CS_SRC" -recurse)
else
  mode=(-recurse=nuget -nuget-map off)
fi

for case in "$@"; do
  dir=$(cd "$case" && pwd) || { bad=1; continue; }
  name=$(basename "$dir"); work=$out/$name; mkdir -p "$work"

  (cd "$dir" && go build -o "$work.go.exe" .) || { echo "$name GO"; bad=1; continue; }
  (cd "$dir" && timeout 120 "$work.go.exe" > "$work.go.out" 2> "$work.go.err" < /dev/null); goExit=$?
  [ $goExit = 124 ] && { echo "$name GO"; bad=1; continue; }

  (cd "$dir" && "$converter" "${mode[@]}" . "$work" > "$work.conv" 2>&1 < /dev/null) || {
    echo "$name CONV $(grep -oE 'GO2CS[0-9]+' "$work.conv" | sort -u | tr '\n' ' ')"; bad=1; continue; }

  module=$(awk '$1 == "module" { print $2; exit }' "$dir/go.mod")
  project=$(ls "$work/src/$module"/*.csproj 2> /dev/null | head -1)
  dotnet build -c Debug -p:CreateHardLinksForCopyLocalIfPossible=true "$project" > "$work.build" 2>&1 < /dev/null || {
    echo "$name BUILD"; grep -oE '[^/\\( ]+\.cs\([0-9,]+\): error [A-Z0-9]+: [^[]*' "$work.build" | sort -u | head -5; bad=1; continue; }

  (cd "$dir" && timeout 120 dotnet run --no-build -c Debug --project "$project" > "$work.cs.out" 2> "$work.cs.err" < /dev/null); csExit=$?

  if [ $goExit = $csExit ] && cmp -s "$work.go.out" "$work.cs.out"; then echo "$name SAME"
  else echo "$name DIFF exit $goExit/$csExit"; diff "$work.go.out" "$work.cs.out" | head -8; bad=1; fi
done
exit $bad
