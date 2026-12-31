#!/usr/bin/env bash
# image.sh - Gbtc
# Copyright © 2026 The go2cs Authors. All rights reserved.
# SPDX-License-Identifier: AGPL-3.0-only
#
# Makes the folder the playground needs, as the build of its container image would:
#   dotnet/   the .NET 10 SDK        tool/   go2cs, with its Go in cache/
#   app/      the go.* packages, compiled ahead of time     csc.rsp, project.assets.json   how to compile against them
# Usage: ./image.sh <folder> <go2cs version>
set -euo pipefail
mkdir -p "$1"; I=$(cd "$1" && pwd); V=$2; W=$I/build; mkdir -p "$W"
export DOTNET_ROOT=$I/dotnet PATH=$I/dotnet:$I/tool:/usr/bin:/bin NUGET_PACKAGES=$I/packages DOTNET_CLI_HOME=$W/home XDG_CACHE_HOME=$I/cache
export GOCACHE=$I/cache/go-build GOPATH=$I/gopath GOTOOLCHAIN=local GOTELEMETRY=off CGO_ENABLED=0 DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1
unset GOROOT GO2CS_GOROOT GOFLAGS || true
mkdir -p "$W/home"

if [ ! -x "$I/dotnet/dotnet" ]; then
  curl -fsSL https://dot.net/v1/dotnet-install.sh -o "$W/dotnet-install.sh"
  bash "$W/dotnet-install.sh" --channel 10.0 --install-dir "$I/dotnet" --no-path
fi
[ -x "$I/tool/go2cs" ] || dotnet tool install go2cs --version "$V" --tool-path "$I/tool"
go2cs -version | grep -qx "go2cs.release=$V"
go2cs toolchain install
go2cs toolchain env | sed -n 's/^GOROOT=//p' > "$I/goroot"
GO=$(cat "$I/goroot")/bin/go

# One program that imports every public package: its build restores them all, and compiles Go's own into the Go cache.
rm -rf "$W/all"; mkdir -p "$W/all/go"; cd "$W/all/go"
printf 'module example.com/play\n\ngo 1.26\n' > go.mod
{ echo 'package main'; echo 'import ('
  "$GO" list std | grep -vE '(^|/)internal(/|$)|^vendor/|^runtime/cgo$' | sed 's/.*/\t_ "&"/'
  echo ')'; echo 'func main() {}'; } > main.go
"$GO" build -o /dev/null .
"$GO" build -trimpath -o /dev/null .   # the playground's own way to build, which the cache keeps apart
go2cs -recurse=nuget -comments . ../cs
cd ../cs/src/example.com/play
dotnet publish ./*.csproj -c Release -r linux-x64 --self-contained false -p:GoStdLibVersion="$V" -p:PublishTrimmed=false \
  -p:PublishSingleFile=false -o "$I/app" -v:d > "$W/publish.log" || { tail -30 "$W/publish.log"; exit 1; }
rm -f "$I"/app/*.pdb "$I/app/play"

# The compiler's command line, from the log. A request brings its own main.cs, package_info.cs and Usings.g.cs.
# Analyzers that only advise are left out; go2cs's own two stay.
grep -m1 '/noconfig .*/out:[^ ]*play\.dll' "$W/publish.log" | sed -E \
  -e 's#^.*/noconfig ##' -e 's#/(generatedfilesout|refout):[^ ]*##g' -e 's#/out:[^ ]*#/out:play.dll#' -e 's#/unsafe-#/unsafe+#' \
  -e 's#/debug[-:][^ ]*##g' -e 's#/win32icon:[^ ]*##' -e 's#[^ ]*play\.GlobalUsings\.g\.cs##' \
  -e 's# (package_info|package_init|main)\.cs##g' \
  -e 's#/analyzer:[^ ]*(NetAnalyzers|ILLink|Interop|Json|RegularExpressions)[^ ]*##g' > "$I/csc.rsp"
grep -q 'go2cs-gen.dll' "$I/csc.rsp"; ! grep -q 'main\.cs' "$I/csc.rsp"
cp ../../../.artifacts/obj/*/project.assets.json "$I/project.assets.json"

# What a request does not need goes: most of the SDK, the packages' archives and other systems' files, and what
# only building or testing Go itself uses.
if [ "${3:-}" = trim ]; then
  # The analyzers' settings and the ready-made source files the command line names are kept beside it.
  mkdir -p "$I/options"
  for name in $(tr ' ' '\n' < "$I/csc.rsp" | tr -d '"' | sed -n -e 's#^/analyzerconfig:##p' -e '/^\/.*\.cs$/p' | grep "^$I/"); do
    [ -e "$name" ] || continue
    cp "$name" "$I/options/$(basename "$name")"
    sed -i "s#$name#$I/options/$(basename "$name")#g" "$I/csc.rsp"
  done
  for sdk in "$I"/dotnet/sdk/*/; do
    find "$sdk" -mindepth 1 -maxdepth 1 ! -name Roslyn -exec rm -rf {} +
    find "$sdk/Roslyn" -mindepth 1 -maxdepth 1 ! -name bincore -exec rm -rf {} +
  done
  rm -rf "$I"/dotnet/shared/Microsoft.AspNetCore.App "$I"/dotnet/packs/Microsoft.AspNetCore.App.Ref "$I"/dotnet/{sdk-manifests,templates}
  tr ' ' '\n' < "$I/csc.rsp" | grep -o "$I/packages/[^\"]*" | sort -u > "$W/used"
  find "$I/packages" -type f | sort > "$W/all-files"
  comm -13 "$W/used" "$W/all-files" | grep -E '\.(dll|pdb|xml|nupkg|png|md|txt|so|dylib|exe|a|lib|sha512|metadata|nuspec|props|targets|p7s|json|ico)$|/LICENSE|/NOTICE' | tr '\n' '\0' | xargs -0 rm -f
  R=$(cat "$I/goroot")
  rm -rf "$R"/{test,doc,api,misc} "$R"/pkg/tool/*/{cgo,cover,trace,pprof,vet,fix,objdump,nm,doc,addr2line,distpack,test2json}
  find "$R/src" -name testdata -type d -prune -exec rm -rf {} +
  find "$R/src" -name '*_test.go' -delete
  rm -rf "$W" "$I/gopath"
  find "$I" -type d -empty -delete
fi
du -sh "$I"/* 2>/dev/null
