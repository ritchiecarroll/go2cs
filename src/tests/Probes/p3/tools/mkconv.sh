#!/bin/bash
# usage: GO2CS_REPO=<clone> PROBE_OUT=<folder> mkconv.sh <name> <sha>
# Builds $PROBE_OUT/bin/go2cs-<name> from an archive of src/go2cs at <sha>, so that two converters can be compared
# without a checkout of either.
: "${GO2CS_REPO:?set GO2CS_REPO to a clone of go2cs}" "${PROBE_OUT:?set PROBE_OUT to a scratch folder}"
N=$1; SHA=$2; D=$PROBE_OUT/cv/$N
[ -e "$D" ] && { echo "$N exists"; exit 2; }
mkdir -p "$D" "$PROBE_OUT/bin" || exit 3
git -C "$GO2CS_REPO" archive "$SHA" src/go2cs | tar -x -C "$D" || exit 4
(cd "$D/src/go2cs" && go build -o "$PROBE_OUT/bin/go2cs-$N" .); echo "$N $SHA rc=$? $(date -u +%H:%M:%SZ)"
