#!/bin/bash
# generate.sh BASE DIR : one set of random programs in DIR, with seeds from BASE. The same BASE makes the same programs.
# Needs go and python3 on PATH. Prints the name of each program that Go builds; a program that Go refuses is left out.
b=${1:?BASE}; mkdir -p "${2:?DIR}"; G=$(cd "$(dirname "$0")/generators" && pwd); cd "$2" || exit 1
g() { n=$1; f=$2; shift 2; rm -rf "./$n"; python3 "$G/$f.py" "$@" > /dev/null 2>&1; (cd "./$n" 2> /dev/null && go build -o /dev/null . 2> /dev/null) && echo "$n" || { echo "$n left out" >&2; rm -rf "./$n"; }; }
for i in 1 2 3 4; do s=$((b+i))
  g order$s ordgen $s 200 order$s; g reads$s ordgen $((s+500)) 200 reads$s r; g loops$s loopgen $s 250 loops$s; done
for i in 1 2 3; do s=$((b+i))
  g generic$s gengen $s 60 generic$s; g generics$s gengen2 $s 60 generics$s; g slices$s slicegen $s 200 slices$s
  g anys$s anygen $s 700 anys$s; g funcs$s fngen $s 500 funcs$s; g appends$s appgen $s 200 appends$s; done
for i in 1 2; do s=$((b+i))
  g panics$s pangen $s 250 panics$s; g defers$s defgen $s 300 defers$s; g sets$s setgen $s sets$s 16 0
  g bits$s bitgen $s 700 bits$s; g recv$s recvgen $s 400 recv$s; g copies$s copygen $s 420 copies$s; g swaps$s swapgen $s 500 swaps$s
  g frames$s crossgen $s 250 frames$s; g literals$s litgen $s 700 literals$s; g boxes$s boxgen $s 400 boxes$s; g embeds$s embgen $s 60 embeds$s
  g litapps$s litappgen $s 200 litapps$s; g paths$s embedpathgen $s 60 paths$s; g pathsb$s embedpathgen2 $s 60 pathsb$s
  n=arith$s; rm -rf "./$n"; mkdir -p "$n"; printf 'module example.com/%s\n\ngo 1.26\n' "$n" > "$n/go.mod"; python3 "$G/arithgen.py" $s 2400 "$n"; bash "$G/dropbad.sh" "$n"
  (cd "$n" && go build -o /dev/null . 2> /dev/null) && echo "$n" || { echo "$n left out" >&2; rm -rf "./$n"; }
done
