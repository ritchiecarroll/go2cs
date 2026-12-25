#!/bin/bash
# gen.sh [KIND ...] : writes the generated programs to cases/generated/, which git ignores. KIND is fields, sealed or grid;
# none means all three. The seeds and sizes are the ones the faults were found with; run.sh takes the result like any case.
set -eu
here=$(cd "$(dirname "$0")" && pwd); out=$here/cases/generated; mkdir -p "$out"
[ $# -gt 0 ] || set -- fields sealed grid
for kind in "$@"; do
    case $kind in
        fields) for s in 101 102 103 104 105 106 107 201 202 203 204 205 206 207; do
                    python3 "$here/gen/field-names.py" $s "$out/fields-$s" 30; gofmt -w "$out/fields-$s"; done ;;
        sealed) for s in $(seq 101 125) $(seq 131 134); do
                    python3 "$here/gen/sealed-names.py" $s "$out/sealed-$s" 14; gofmt -w "$out/sealed-$s"; done ;;
        grid)   t=$(mktemp -d); (cd "$here/gen/closure-grid" && go run . "$t")
                for k in "$t"/*/; do k=$(basename "$k"); rm -rf "${out:?}/grid-$k"; mv "$t/$k/src" "$out/grid-$k"; done; rm -rf "$t" ;;
        *)      echo "unknown kind $kind"; exit 1 ;;
    esac
done
