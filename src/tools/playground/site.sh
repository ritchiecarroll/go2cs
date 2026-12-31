#!/usr/bin/env bash
# site.sh - Gbtc
# Copyright © 2026 The go2cs Authors. All rights reserved.
# SPDX-License-Identifier: AGPL-3.0-only
#
# Writes the page as a folder of files for a host of its own, such as GitHub Pages, while the server is elsewhere:
#   ./site.sh <image>/examples <server, such as https://play-1.us-central1.run.app> <the page's domain> <new folder>
# <image>/examples is what "playground -record" wrote. The server has to be started with -page https://<domain>.
set -euo pipefail
[ $# = 4 ] && [ -f "$1/index.json" ] && [ ! -e "$4" ] || { sed -n '6,8s/^# *//p' "$0"; exit 2; }
from=$(cd "$(dirname "$0")" && pwd) server=${2%/}
mkdir -p "$4/examples"
cp "$from"/web/*.* "$4/"   # not the note for this folder, README
cp "$1"/*.json "$4/examples/"
sed -i "s|\(<meta name=\"playground-server\" content=\"\)\"|\1$server/\"|" "$4/index.html"
grep -q "content=\"$server/\"" "$4/index.html"
echo "$3" > "$4/CNAME"
touch "$4/.nojekyll"   # the files are ready as they are
echo "$(find "$4" -type f | wc -l) files in $4, for https://$3"
