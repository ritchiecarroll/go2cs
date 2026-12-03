#!/usr/bin/env bash
# Target Atlas, MEASURED stub count: convert each listed module with `go2cs -recurse` (no compile) and count
# the functions the emitted C# leaves without a body. go2cs emits a Go function with no Go body (assembly the
# build tags did not deselect, or a //go:linkname pull it cannot forward) as a body-less C# `partial` method;
# go2cs-gen fills each one with a stub that throws when called unless a hand-written companion implements it,
# and a converted third-party module has no companions. A compile cannot see these: they compile.
#
# One TSV row per module: rank module version own_stubs dep_stubs own_stub_files
#   own  = the module's own packages (<out>/src/<module>), dep = its converted dependencies (<out>/pkg)
#
# usage: stubs.sh <modules.tsv> <first> <last> <go2cs-binary> <go2cs-src-root> <work-dir> <out.tsv>
set -u
list=${1:?} first=${2:?} last=${3:?} conv=${4:?} root=${5:?} work=${6:?} out=${7:?}
export GOFLAGS=-mod=mod
mkdir -p "$work"
[ -s "$out" ] || printf '#rank\tmodule\tversion\town_stubs\tdep_stubs\town_stub_files\n' > "$out"
count() { # dir -> number of body-less partial method declarations under it
  [ -d "$1" ] || { echo 0; return; }
  grep -rhE '^\s*[^/]*\bpartial\b[^=]*\)\s*;\s*$' --include='*.cs' "$1" | grep -vcE '\bpartial\s+(class|struct|interface|record)\b'
}
while IFS=$'\t' read -r rank mod ver _; do
  case "$rank" in \#*|'') continue;; esac
  [ "$rank" -lt "$first" ] && continue
  [ "$rank" -gt "$last" ] && break
  grep -q -P "^$rank\t" "$out" && continue
  o=$work/s; rm -rf "${o:?}"
  dir=$(go mod download -json "$mod@$ver" 2>/dev/null | python3 -I -c 'import json,sys;print(json.load(sys.stdin).get("Dir",""))' 2>/dev/null)
  if [ -z "$dir" ]; then printf '%s\t%s\t%s\t-\t-\tdownload-failed\n' "$rank" "$mod" "$ver" >> "$out"; continue; fi
  timeout 900 "$conv" -recurse -go2cspath "$root" "$dir" "$o" > "$work/convert-$rank.log" 2>&1
  own=$(count "$o/src/$mod"); dep=$(count "$o/pkg")
  files=$( [ -d "$o/src/$mod" ] && grep -rlE '^\s*[^/]*\bpartial\b[^=]*\)\s*;\s*$' --include='*.cs' "$o/src/$mod" | sed "s|$o/src/$mod/||" | head -5 | paste -sd, - )
  printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$rank" "$mod" "$ver" "$own" "$dep" "${files:--}" >> "$out"
  rm -rf "${o:?}"
  echo "rank $rank $mod: own $own dep $dep" >&2
done < "$list"
