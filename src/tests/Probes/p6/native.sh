#!/usr/bin/env bash
# WORK=.. GO2CS=<converter> VERSION=<package version> [FEED=<folder of .nupkg files>] native.sh <name>
# converts a program against the published packages and publishes it natively into $WORK/nat/<name>
: "${WORK:?}" "${GO2CS:?}" "${VERSION:?}"; m=$1; case $m in gojq|esbuild|age) p=./cmd/$m;; *) p=.;; esac
X=$WORK/out/$m; O=$WORK/log; mkdir -p $O $WORK/nat; [ -d $X ] && find $X -delete
export GOTOOLCHAIN=local LC_ALL=C.UTF-8 CGO_ENABLED=0 GoStdLibVersion=$VERSION MSBUILDDISABLENODEREUSE=1 DOTNET_gcServer=0 DOTNET_gcConcurrent=0
s=$SECONDS; (cd $WORK/src/$m && $GO2CS -recurse=nuget -nuget-map off $p $X > $O/$m.conv 2>&1 </dev/null); echo "$m convert rc=$? $((SECONDS-s))s"
[ -n "$FEED" ] && printf '<configuration><packageSources><clear /><add key="feed" value="%s" /><add key="nuget" value="https://api.nuget.org/v3/index.json" /></packageSources></configuration>\n' "$FEED" > $X/nuget.config
P=$(grep -l '<OutputType>Exe' $(find $X/src -name '*.csproj') | head -1)
s=$SECONDS; dotnet publish "$P" -c Release -r linux-x64 -p:PublishAot=true -p:CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true -o $WORK/nat/$m > $O/$m.pub 2>&1 </dev/null
echo "$m publish rc=$? $((SECONDS-s))s"; grep -E 'error ' $O/$m.pub | sort -u | cut -c1-250
