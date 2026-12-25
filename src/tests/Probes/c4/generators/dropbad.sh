#!/bin/bash
# dropbad.sh DIR : takes the lines of an arithgen.py program out that Go refuses (a constant that overflows, a division by zero)
cd "$1" || exit 1
for k in $(seq 15); do
  L=$({ go vet .; go build -gcflags=-e -o /dev/null .; } 2>&1 | grep -oE 'main.go:[0-9]+' | cut -d: -f2 | sort -un)
  [ -z "$L" ] && break
  python3 -I - $L <<'P'
import sys
L = open('main.go').read().split('\n')
for n in map(int, sys.argv[1:]):
    l = L[n-1].strip()
    if l.startswith('show('): L[n-1] = ''
    elif l.startswith('x := '): L[n-1] = '\t\tx := 0'; L[n+1] = '\t\tif y := 0; y == x {'
    elif l.startswith('if y'): L[n-1] = '\t\tif y := 0; y == x {'; L[n-3] = '\t\tx := 0'
open('main.go', 'w').write('\n'.join(L))
P
done
