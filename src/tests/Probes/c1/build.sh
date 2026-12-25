# build.sh new|old NAME [parallel] : builds every converted project and goes on after an error; the errors are in log/NAME.STATE.err
# Hard links in place of copies: a program over a module takes some 100 MB that way, and gigabytes without.
. "$(dirname "$0")/env.sh"; use $1; O=$H/out-$1/$2; cd "$O" 2>/dev/null || { echo "$1 $2 NO OUTPUT"; exit 8; }; [ -n "$PROBES_NUGET" ] && cp "$PROBES_NUGET" NuGet.config
{ echo '<Project Sdk="Microsoft.Build.Traversal/4.1.0"><ItemGroup>'; find . -name '*.csproj' | sort | sed 's#.*#<ProjectReference Include="&"/>#'; echo '</ItemGroup></Project>'; } > all.proj
dotnet build all.proj -c Debug -m:${3:-2} -p:ContinueOnError=true -p:DebugType=none -p:CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true \
  -p:CreateHardLinksForCopyLocalIfPossible=true -nologo -v q -clp:NoSummary > "$H/log/$2.$1.build" 2>&1; echo "$1 $2 build=$?"
grep -oE 'error [A-Z]+[0-9]+' "$H/log/$2.$1.build" | sort | uniq -c
grep -E 'error ' "$H/log/$2.$1.build" | sed -E 's/^ +//; s# \[[^]]*\]$##' | sort -u > "$H/log/$2.$1.err"; echo "distinct errors $(wc -l < "$H/log/$2.$1.err")"
