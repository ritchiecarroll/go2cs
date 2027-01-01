#!/usr/bin/env bash
# page.sh - Gbtc
# Copyright © 2026 The go2cs Authors. All rights reserved.
# SPDX-License-Identifier: AGPL-3.0-only
#
# Brings a clone of the page's repository to a go2cs version that is on NuGet:
#   ./page.sh <go2cs version> <clone> [<server's address>]
# It makes what the container has, runs every example there with Go and with C# on 2 processors and 2 GB, and copies the
# recordings and web/ into the clone. It fails if C# prints something else than Go. Nothing is committed, pushed or deleted.
# The server's address is taken from the clone, so it is needed only when it changes. Linux with systemd (WSL has it).
# It works in a new folder of about 3 GB, which stays. WORK=<that folder> before the command uses it again.
set -euo pipefail
[ $# = 2 ] || [ $# = 3 ] || { sed -n '6,11s/^# *//p' "$0"; exit 2; }
version=$1 clone=$(cd "$2" && pwd) here=$(cd "$(dirname "$0")" && pwd)
say() { printf '\n== %s\n' "$*"; }
stop() { echo "$*" >&2; exit 1; }
[ -d "$clone/.git" ] && [ -f "$clone/CNAME" ] || stop "$clone is not a clone of the page's repository"
[ -z "$(git -C "$clone" status --porcelain)" ] || stop "$clone has changes that are not committed"
server=${3:-$(sed -n 's/.*<meta name="playground-server" content="\([^"]*\)".*/\1/p' "$clone/index.html")}
[[ $server =~ ^https://[^/]+/?$ ]] || stop "The page has no server address yet: give it as the third argument"
work=${WORK:-$(mktemp -d "$HOME/playground-page.XXXXXX")}
echo "Working in $work"

if [ "$(cat "$work/version" 2>/dev/null)" != "$version" ]; then
  say "go2cs $version, its Go, .NET and the packages"
  [ ! -e "$work/image" ] || stop "$work holds another version, or one that was not finished: use a new folder"
  bash "$here/image.sh" "$work/image" "$version" trim > "$work/image.log" 2>&1 || { tail -40 "$work/image.log"; exit 1; }
  echo "$version" > "$work/version"
fi

say "The server, and the examples: each must print the same in Go and in C#"
run=$(mktemp -d "$work/run.XXXXXX")
(cd "$here" && CGO_ENABLED=0 GOTOOLCHAIN=local GOCACHE=$work/gocache "$(cat "$work/image/goroot")/bin/go" build -buildvcs=false -trimpath -o "$run/playground" .)
systemd-run --user --scope -q -p Delegate=yes -p CPUQuota=200% -p MemoryMax=2G -p MemorySwapMax=0 \
  env -i PATH=/usr/bin:/bin "$run/playground" -image "$work/image" -work "$run/work" -record "$here/examples"

say "The page"
"$here/site.sh" "$work/image/examples" "$server" "$(cat "$clone/CNAME")" "$run/page"
! grep -rlF -e "$HOME" -e "$work" "$run/page" || stop "These files have a folder of this machine in them, and the page is public"
cp -r "$run/page/." "$clone/"
git -C "$clone" status --short
old=$(git -C "$clone" ls-files | grep -vxE 'README\.md|\.gitattributes' | while read -r file; do [ -e "$run/page/$file" ] || echo "$file"; done)
[ -z "$old" ] || printf 'No longer part of the page, to be removed by hand:\n%s\n' "$old"
echo "Look at it, then commit and push it from $clone"
