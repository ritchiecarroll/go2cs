#!/bin/bash
# run.sh [CASE ...] : converts each case module, builds all of them against published packages, runs every program
# beside Go and compares what the two print. CASE is a folder below cases/ (embeds/d1); none means all of them.
#
#   GO2CS    the converter to use                 (required)
#   VERSION  the version of the go.* packages     (required), e.g. 1.26.12.1
#   FEED     a folder with those packages         (optional, nuget.org is always asked too)
#   OUT      where the converted code goes        (default: a new temporary folder)
#   JOBS     build jobs                           (default: 3)
#
# One line for each program: EQUAL, DIFF (it prints something else), NOBUILD (a C# compiler error, in build.log), REFUSED
# (the converter names what it cannot convert), KNOWN and one of these three (known.tsv says why), or FIXED (known.tsv names
# it and it is equal now). The exit code is the number of lines that are neither EQUAL, FIXED nor KNOWN, at most 100.
set -u
here=$(cd "$(dirname "$0")" && pwd); : "${GO2CS:?}" "${VERSION:?}"
OUT=${OUT:-$(mktemp -d)}; JOBS=${JOBS:-3}; mkdir -p "$OUT"; cd "$OUT" || exit 101
export GOWORK=off GOFLAGS=-mod=mod CGO_ENABLED=0 GoStdLibVersion=$VERSION MSBUILDDISABLENODEREUSE=1 DOTNET_CLI_TELEMETRY_OPTOUT=1
if [ $# -gt 0 ]; then cases=("$@"); else mapfile -t cases < <(cd "$here/cases" && ls -d */*/ | sed 's#/$##'); fi

{ echo '<configuration><packageSources><clear />'
  [ -n "${FEED:-}" ] && echo "<add key=\"feed\" value=\"$FEED\" />"
  echo '<add key="nuget.org" value="https://api.nuget.org/v3/index.json" protocolVersion="3" /></packageSources></configuration>'; } > nuget.config

for c in "${cases[@]}"; do
    [ -f "$c.done" ] && continue
    rm -rf "${OUT:?}/$c"; mkdir -p "$(dirname "$c")"
    "$GO2CS" -recurse=nuget "$here/cases/$c" "$OUT/$c" > "$c.conv.log" 2>&1; r=$?
    if [ $r = 0 ] || grep -q 'error GO2CS' "$c.conv.log"; then touch "$c.done"; else echo "CONVERT rc=$r $c, see $OUT/$c.conv.log"; fi
done

# One solution for all. The packages are not copied beside each program (that would be 30 MB for each of them): the
# runtimeconfig.dev.json that the build writes names the package folder instead. Nor are their symbol files, so a panic's
# traceback shows no line numbers for them.
{ echo '<Solution>'
  for c in "${cases[@]}"; do find "$c" -name '*.csproj' -not -path '*/.artifacts/*'; done | sort |
      awk '{ printf "  <Folder Name=\"/p%d/\"><Project Path=\"%s\" /></Folder>\n", NR, $0 }'
  echo '</Solution>'; } > all.slnx
props=(-p:GoStdLibVersion="$VERSION" -p:CopyLocalLockFileAssemblies=false -p:GenerateRuntimeConfigDevFile=true
       -p:CopyDebugSymbolFilesFromPackages=false)
dotnet restore all.slnx -m:"$JOBS" -nr:false "${props[@]}" --configfile nuget.config -v:q > restore.log 2>&1 || echo "RESTORE failed, see $OUT/restore.log"
dotnet build all.slnx -c Debug --no-restore -m:"$JOBS" -nr:false "${props[@]}" -clp:ErrorsOnly -v:q > build.log 2>&1

known() { awk -F'\t' -v k="$1" '$1 == k { print $2; f = 1 } END { exit !f }' "$here/known.tsv"; }
bad=0; : > results.tsv
for c in "${cases[@]}"; do
    module=$(awk '/^module/ { print $2 }' "$here/cases/$c/go.mod")
    while read -r path; do
        rel=${path#"$module"}; rel=${rel#/}; key=$c${rel:+/$rel}; log=$OUT/out/$(echo "$key" | tr / _); mkdir -p out
        proj=$(find "$c/src/$module${rel:+/$rel}" -maxdepth 1 -name '*.csproj' 2> /dev/null | head -1)
        dll=$([ -n "$proj" ] && dotnet msbuild "$proj" -nologo -getProperty:TargetPath -p:Configuration=Debug "${props[@]}" 2> /dev/null)
        (cd "$here/cases/$c" && go build -trimpath -o "$OUT/go.exe" "./$rel") > "$log.go" 2>&1 &&
            timeout 60 "$OUT/go.exe" > "$log.go" 2>&1 < /dev/null; echo "exit $?" >> "$log.go"
        if [ -z "$dll" ] || [ ! -f "$dll" ]; then
            grep -q 'error GO2CS' "$c.conv.log" && v=REFUSED || v=NOBUILD
        else
            timeout 120 dotnet "$dll" > "$log.cs" 2>&1 < /dev/null; echo "exit $?" >> "$log.cs"
            cmp -s "$log.go" "$log.cs" && v=EQUAL || v=DIFF
        fi
        if why=$(known "$key"); then [ $v = EQUAL ] && v=FIXED || v="KNOWN $v"; else why=; [ $v = EQUAL ] || bad=$((bad + 1)); fi
        printf '%s\t%s\t%s\n' "$v" "$key" "$why" | tee -a results.tsv
    done < <(cd "$here/cases/$c" && go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./...)
done
echo "$(cut -f1 results.tsv | sort | uniq -c | tr -s ' ' | tr '\n' ';') out: $OUT"
exit $((bad > 100 ? 100 : bad))
