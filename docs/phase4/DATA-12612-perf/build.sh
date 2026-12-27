#!/usr/bin/env bash
# build.sh -- the three proof repositories for the 1.26.12.1 table: native builds with go1.26.12, conversions with the
# published go2cs tool 1.26.12.1, Release builds against go.* 1.26.12.1 from nuget.org. Strictly one step at a time.
set -u
P=/c/go2cs/proof; W=$P/work; L=$W/build.log; G2=/c/go2cs/scratch/p12612/go2cs-pub-1.26.12.1.exe
export DOTNET_ROOT='C:\Users\Admin\dotnet10' GOROOT='C:\Users\Admin\sdk\go1.26.12' GOTOOLCHAIN=local GOFLAGS= CGO_ENABLED=0
export PATH="/c/Users/Admin/sdk/go1.26.12/bin:/c/Users/Admin/dotnet10:$PATH" NUGET_PACKAGES='C:\go2cs-perf\nuget-12612'
export GO2CSPATH='C:\go2cs\empty-go2cspath' DOTNET_CLI_TELEMETRY_OPTOUT=1 MSBUILDDISABLENODEREUSE=1
export CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true CreateHardLinksForCopyLocalIfPossible=true CreateHardLinksForCopyAdditionalFilesIfPossible=true
unset DOTNET_ROLL_FORWARD
CCX='C:/go2cs/tools/llvm-mingw/llvm-mingw-20261020-ucrt-x86_64/bin/x86_64-w64-mingw32-clang.exe'
echo "start $(date '+%F %T') $(go version) dotnet $(dotnet --version)" > "$L"
step() { local n=$1; shift; local s; s=$(date +%s); "$@" > "$W/log/$n.txt" 2>&1; local r=$?; echo "$n rc=$r $(( $(date +%s)-s ))s errors=$(grep -c ' error ' "$W/log/$n.txt") free=$(df -h /c | awk 'NR==2{print $4}')" >> "$L"; return $r; }
at() { ( cd "$1" && shift && "$@" ); }
T=$W/tsc
step ts-tree git -C /c/go2cs/ts/TypeScript worktree add --detach "$T" ba29a562991ceb942481e2a00810b4e5e4062e52
cp -r "$P"/typescript-go-cs/go/cmd/* "$T/tsc/cmd/"
for d in parsedemo checkdemo emitdemo mfdemo; do step go-$d at "$T/tsc" go build -o "$W/native/$d-go.exe" ./cmd/$d; done
step go-sqlite-perf at $W/sqlite-perf go build -o ../native/sqlite-perf-go.exe .
step go-sqlite-old at $W/sqlite-old go build -o ../native/sqlite-old-go.exe .
export CGO_ENABLED=1 CC="$CCX"
step go-cgo-perf at $W/cgo-perf go build -o ../native/cgo-perf-go.exe .
step conv-cgo-perf at $W/cgo-perf "$G2" -cgo -recurse=nuget "$(cygpath -w $W/cgo-perf)" "$(cygpath -w $W/out-cgo)"
export CGO_ENABLED=0; unset CC
step conv-sqlite-perf at $W/sqlite-perf "$G2" -recurse=nuget "$(cygpath -w $W/sqlite-perf)" "$(cygpath -w $W/out-sqlite)"
step conv-sqlite-old at $W/sqlite-old "$G2" -recurse=nuget "$(cygpath -w $W/sqlite-old)" "$(cygpath -w $W/out-old)"
cp -r $W/out-old/src/sqlitecs/sqlbench $W/out-sqlite/src/sqlitecs/ 2>> "$L"
bd() { step "cs-$1" at "$2" dotnet build "$3" -c Release -nologo -v:m; }
for d in parsedemo checkdemo emitdemo mfdemo; do step cs-$d at $P/typescript-go-cs dotnet build src/github.com/microsoft/TypeScript/tsc/cmd/$d/$d.csproj -c Release -p:GoStdLibVersion=1.26.12.1 -nologo -v:m; done
bd cgo-perf $W/out-cgo "$(cd $W/out-cgo && find src -name '*.csproj' | grep -i perf | head -1)"
bd sqlite-perf $W/out-sqlite "$(cd $W/out-sqlite && find src/sqlitecs/perf -name '*.csproj' | head -1)"
bd sqlite-old $W/out-sqlite "$(cd $W/out-sqlite && find src/sqlitecs/sqlbench -name '*.csproj' | head -1)"
echo "end $(date '+%F %T')" >> "$L"
