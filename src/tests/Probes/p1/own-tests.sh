#!/usr/bin/env bash
# own-tests.sh NAME MODULEDIR: a Go module's own tests, converted, beside `go test`.
#   GO2CS      the converter, built from the commit under test
#   GO2CS_SRC  the src folder of a checkout of that commit (the test tool builds against a clone, not against packages)
# Works on a copy, because the tool and the tests both write into the module. The log is ./NAME.log.
set -u
name=$1; module=$2; copy=$PWD/src-$name
[ -e "$copy" ] || [ -e "$PWD/$name" ] && { echo "$copy or $PWD/$name exists already"; exit 2; }
cp -r "$module" "$copy" && chmod -R u+w "$copy" || exit 2
"${GO2CS:?}" -tests -recurse -test-action all -go2cspath "${GO2CS_SRC:?}" "$copy" "$PWD/$name" > "$name.log" 2>&1
rc=$?
echo "$name rc=$rc"
exit $rc
