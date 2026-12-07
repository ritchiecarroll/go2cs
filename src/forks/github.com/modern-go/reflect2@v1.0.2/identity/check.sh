#!/usr/bin/env bash
# Byte-identity check of the go2cs reflect2 fork against the original modern-go/reflect2 v1.0.2, both under real Go.
# Runs the same program (identity/original/main.go = identity/fork/main.go) against each and compares the outputs.
# Exit 0 only when they are byte-identical. Until the fork's interface model moves to go2cs's own interface words,
# the outputs differ on the LikePtr lines that FORK.md lists under "Known differences".
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
cmp "$here/original/main.go" "$here/fork/main.go"
out="$(mktemp -d)"
(cd "$here/original" && go run . > "$out/original.out")
(cd "$here/fork" && go run . > "$out/fork.out")
echo "original: $(wc -l < "$out/original.out") lines, sha256 $(sha256sum < "$out/original.out" | cut -c1-16)"
echo "fork:     $(wc -l < "$out/fork.out") lines, sha256 $(sha256sum < "$out/fork.out" | cut -c1-16)"
if ! cmp -s "$out/original.out" "$out/fork.out"; then
    diff "$out/original.out" "$out/fork.out" || true
    echo "DIFFERENT"
    exit 1
fi
echo "IDENTICAL"
