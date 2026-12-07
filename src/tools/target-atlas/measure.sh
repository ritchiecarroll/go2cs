#!/usr/bin/env bash
# Target Atlas, MEASURED arm: convert each listed module with `go2cs -recurse` and compile every package of the
# module itself (the projects under <out>/src/<module>) for GoTargetOS=linux, one module at a time, unattended.
#
# One TSV row per module, appended as soon as that module finishes, so a stopped run keeps every finished row:
#   rank module version status convert_rc pkgs_compiled pkgs_total cs_errors cs_codes seconds
# status: compiled (every own package compiled), errors (an importable package did not), errors-unimported (only
#         main or internal packages did not, which blocks no dependent), build-failed (packages failed with no
#         C# error: an MSBuild crash, not a converter result), convert-failed, no-packages,
#         timed-out (the per-module cap), download-failed, not-measurable (see below).
# "compiled" means the module's packages COMPILE; nothing is run. A page that publishes these rows says so, and a
# row the predicted arm grades D (a body-less function in the module's own code, which converts to a stub that
# throws when called) that compiles is shown as "compiles; bodies missing", never as a plain pass.
# not-measurable: the conversion failed and the module's go.mod replaces a module by a local directory
# (go.opentelemetry.io/otel's ./metric). That directory belongs to the repository, not to the module zip the
# module cache holds, so the row cannot be measured from a module-cache copy; it is not a converter failure, and
# cs_codes carries the reason (local-replace:<replaced module>).
# cs_errors counts DISTINCT (file, line, code) errors, plus (project, code) for an error with no source location
# (a source generator that threw, CS8785); cs_codes lists the distinct codes with their counts.
#
# Build output goes to ONE shared OutDir for the whole run, not a copy of the closure per project; each
# module's own outputs are deleted from it before the next module, and its conversion once its row is written. The run stops itself, between modules, when free disk falls under the
# floor. The converted standard library under <go2cs-src>/core is built once and reused by every module.
#
# usage: measure.sh <modules.tsv> <first> <last> <go2cs-binary> <go2cs-src-root> <work-dir> <out.tsv>
#   modules.tsv rows: rank<TAB>module<TAB>version (a header line starting with '#' is skipped)
# env:  ATLAS_DISK_FLOOR_MB (default 3072), ATLAS_MODULE_CAP_S (default 1800), GOMODCACHE as usual;
#       ATLAS_LONG_CAP_S (default 5400) for the modules in ATLAS_LONG_MODULES, by default the five whose
#       conversion and build outrun 30 minutes (grpc, client-go, controller-runtime, google api, aws-sdk-go).
set -u
list=${1:?modules.tsv} first=${2:?first rank} last=${3:?last rank} conv=${4:?go2cs binary}
root=${5:?go2cs src root} work=${6:?work dir} out=${7:?out.tsv}
floor=${ATLAS_DISK_FLOOR_MB:-3072} cap=${ATLAS_MODULE_CAP_S:-1800} longcap=${ATLAS_LONG_CAP_S:-5400}
long=${ATLAS_LONG_MODULES:-google.golang.org/grpc k8s.io/client-go sigs.k8s.io/controller-runtime google.golang.org/api github.com/aws/aws-sdk-go}
export MSBUILDDISABLENODEREUSE=1 DOTNET_CLI_TELEMETRY_OPTOUT=1 GOFLAGS=-mod=mod
mkdir -p "$work"
[ -s "$out" ] || printf '#rank\tmodule\tversion\tstatus\tconvert_rc\tpkgs_compiled\tpkgs_total\tcs_errors\tcs_codes\tseconds\n' > "$out"

free_mb() { df -Pm "$work" | awk 'NR==2{print $4}'; }

# ONE OutDir for the whole run. A different OutDir per module recompiles the converted standard library every
# time (measured: 9 min 38 s for a one-package module), while one fixed OutDir pays it once. Between modules
# everything in it except the standard library's own assemblies is deleted, so no module sees another's
# dependencies (two modules may need different versions of one dependency under one assembly name).
bin=$work/bin
mkdir -p "$bin"
keep=$work/keep.txt
find "$root/core" -name '*.csproj' ! -name '*.tests.csproj' -exec sed -n 's:.*<AssemblyName>\(.*\)</AssemblyName>.*:\1:p' {} + | sort -u > "$keep"
printf '%s\n' golib go2cs-gen >> "$keep"
purge_bin() {
  find "$bin" -maxdepth 1 -type f | while read -r f; do
    b=$(basename "$f"); b=${b%.dll}; b=${b%.pdb}; b=${b%.xml}; b=${b%.deps.json}; b=${b%.runtimeconfig.json}
    grep -qxF "$b" "$keep" || rm -f "$f"
  done
}
export bin

measure_one() { # rank module version -> prints the TSV row's fields after rank/module/version
  local mod=$2 ver=$3 m dir o
  m=$work/m; rm -rf "${m:?}"; mkdir -p "$m"
  dir=$(go mod download -json "$mod@$ver" 2>"$m/download.err" | python3 -I -c 'import json,sys;print(json.load(sys.stdin).get("Dir",""))' 2>/dev/null)
  if [ -z "$dir" ] || [ ! -d "$dir" ]; then printf 'download-failed\t-\t0\t0\t0\t-'; return; fi
  o=$m/out
  "$conv" -recurse -go2cspath "$root" "$dir" "$o" > "$m/convert.log" 2>&1
  local crc=$?
  local srcdir=$o/src/$mod
  mapfile -t projs < <(find "$srcdir" -name '*.csproj' 2>/dev/null | sort)
  local total=${#projs[@]}
  if [ "$total" -eq 0 ]; then
    local lr; lr=$(go mod edit -json "$dir/go.mod" 2>/dev/null | python3 -I -c 'import json,sys
print(" ".join(r["Old"]["Path"] for r in json.load(sys.stdin).get("Replace") or [] if not r["New"].get("Version")))' 2>/dev/null)
    if [ $crc -ne 0 ] && [ -n "$lr" ]; then printf 'not-measurable\t%s\t0\t0\t0\tlocal-replace:%s' "$crc" "${lr// /,}"; return; fi
    if [ $crc -ne 0 ]; then printf 'convert-failed\t%s\t0\t0\t0\t-' "$crc"; else printf 'no-packages\t%s\t0\t0\t0\t-' "$crc"; fi
    return
  fi
  # one MSBuild invocation over the own projects no other own project references, so evaluation and the shared
  # closure are paid once and every other own project builds once, as a reference. Listing a project that is also
  # referenced builds it twice in parallel (the listed call and the ProjectReference call differ in global
  # properties), and the two race on its output (CopyRefAssembly "file in use").
  mapfile -t tops < <(python3 -I -c '
import os, re, sys
projs = [os.path.realpath(p) for p in sys.argv[1:]]
refd = set()
for p in projs:
    for r in re.findall(r"<ProjectReference\s+Include=\"([^\"]+)\"", open(p, encoding="utf-8", errors="replace").read()):
        if "$(" not in r:
            refd.add(os.path.realpath(os.path.join(os.path.dirname(p), r.replace("\\", "/"))))
for p in projs:
    if p not in refd: print(p)' "${projs[@]}")
  [ "${#tops[@]}" -eq 0 ] && tops=("${projs[@]}")
  { echo '<Project><ItemGroup>'
    for p in "${tops[@]}"; do printf '<P Include="%s" />\n' "$p"; done
    echo '</ItemGroup>'
    echo '<Target Name="Build"><MSBuild Projects="@(P)" Targets="Build" BuildInParallel="true" ContinueOnError="true" /></Target></Project>'
  } > "$m/all.proj"
  for p in "${projs[@]}"; do dotnet restore "$p" -nologo -v:q -p:GoTargetOS=linux >> "$m/restore.log" 2>&1; done
  dotnet build "$m/all.proj" --no-restore -c Debug -m -nologo -clp:ErrorsOnly \
    -p:GoTargetOS=linux -p:UseSharedCompilation=false -p:OutDir="$bin/" > "$m/build.log" 2>&1
  local ok=0 blocking=0
  : > "$m/projects.tsv"
  for p in "${projs[@]}"; do
    local an c=0 kind=importable rel
    an=$(sed -n 's:.*<AssemblyName>\(.*\)</AssemblyName>.*:\1:p' "$p" | head -1)
    # compiled = its assembly exists and no error line names its project
    if [ -n "$an" ] && [ -f "$bin/$an.dll" ] && ! grep -F "[$p" "$m/build.log" | grep -q ' error '; then ok=$((ok+1)); c=1; fi
    # what a dependent can import: not a main package, and no internal/ element in its import path below the
    # module. A main or internal package that fails blocks no dependent; an importable package it breaks is
    # itself counted as failed, since the build skips it.
    rel=${p#"$srcdir"/}; rel=$(dirname "$rel")
    if grep -q '<OutputType>Exe</OutputType>' "$p"; then kind=main
    elif case "/$rel/" in */internal/*) true;; *) false;; esac; then kind=internal; fi
    [ "$kind" = importable ] && [ "$c" -eq 0 ] && blocking=$((blocking+1))
    printf '%s\t%s\t%s\n' "$kind" "$c" "$rel" >> "$m/projects.tsv"
  done
  local errs codes
  # an error at a source line is keyed by (file, line, code); one with no location -- a source generator that
  # threw (CSC : error CS8785), whose missing output is what the located errors after it report -- by
  # (project, code), so it is counted rather than hidden behind the error it causes
  local keys
  keys=$( { grep -oE '[^ ]+\.cs\([0-9]+,[0-9]+\): error CS[0-9]+' "$m/build.log"
            grep -E '^ *CSC : error CS[0-9]+' "$m/build.log" | sed -E 's/^ *CSC : error (CS[0-9]+).*\[([^]]+)\].*/\2: error \1/'
          } | sort -u)
  errs=$(printf '%s' "$keys" | grep -c 'error CS')
  codes=$(printf '%s\n' "$keys" | grep -oE 'CS[0-9]+$' | sort | uniq -c | sort -rn | awk '{printf "%s%s:%s", (NR>1?",":""), $2, $1}')
  # errors: an importable package failed. errors-unimported: only main or internal packages failed, so no
  # dependent is blocked. build-failed: packages failed with no C# error at all (an MSBuild node crash such as
  # MSB4166, a restore failure), which says nothing about the converter and is re-measured, not counted.
  local status=compiled
  if [ "$ok" -lt "$total" ]; then
    if [ "$errs" -eq 0 ]; then status=build-failed
    elif [ "$blocking" -gt 0 ]; then status=errors
    else status=errors-unimported; fi
  fi
  printf '%s\t%s\t%s\t%s\t%s\t%s' "$status" "$crc" "$ok" "$total" "$errs" "${codes:--}"
}

while IFS=$'\t' read -r rank mod ver _; do
  case "$rank" in \#*|'') continue;; esac
  [ "$rank" -lt "$first" ] && continue
  [ "$rank" -gt "$last" ] && break
  if grep -q -P "^$rank\t" "$out"; then continue; fi          # resumable: a written row is never redone
  f=$(free_mb)
  if [ "$f" -lt "$floor" ]; then echo "STOP: free disk ${f} MB is under the ${floor} MB floor before rank $rank" >&2; exit 3; fi
  purge_bin
  t0=$(date +%s)
  c=$cap; case " $long " in *" $mod "*) c=$longcap;; esac
  row=$(export -f measure_one; export work conv root; timeout --kill-after=60 "$c" bash -c 'measure_one "$@"' _ "$rank" "$mod" "$ver")
  rc=$?
  t1=$(date +%s)
  if [ $rc -eq 124 ] || [ $rc -eq 137 ]; then row=$(printf 'timed-out\t-\t0\t0\t0\t-'); fi
  printf '%s\t%s\t%s\t%s\t%s\n' "$rank" "$mod" "$ver" "$row" "$((t1-t0))" >> "$out"
  mkdir -p "$work/logs/$rank"; cp "$work/m/"*.log "$work/m/projects.tsv" "$work/m/download.err" "$work/logs/$rank/" 2>/dev/null
  rm -rf "${work:?}/m"
  echo "$(date -u +%H:%M:%SZ) rank $rank $mod: $(tail -1 "$out" | cut -f4-10)" >&2
done < "$list"
echo "DONE ranks $first-$last" >&2
