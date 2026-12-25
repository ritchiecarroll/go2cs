#!/bin/bash
# seeds.sh <output folder> [first seed] [last seed]: write the random programs p<seed>, each with the arguments its seed
# was run with. Seeds that were run: 101-160, 401-460, 501-560 and 601-660; any other takes the rule of its block.
set -e
here=$(cd "$(dirname "$0")" && pwd)
out=${1:?output folder}; first=${2:-101}; last=${3:-660}
mkdir -p "$out"; out=$(cd "$out" && pwd)

args() {  # level, flags
  local n=$1
  if   [ $n -lt 151 ]; then echo "$((n % 3))"
  elif [ $n -eq 156 ]; then echo "0 m"
  elif [ $n -lt 401 ]; then echo "$((n % 3)) mx"
  elif [ $n -lt 421 ]; then echo "$((n % 3)) s"
  elif [ $n -lt 441 ]; then echo "$((n % 3)) n"
  elif [ $n -lt 501 ]; then echo "$((n % 3)) sn"
  elif [ $n -lt 601 ]; then
    local f=g; [ $((n % 2)) = 0 ] && f=${f}d; [ $((n % 5)) = 0 ] && f=${f}n; echo "2 $f"
  else
    case $((n % 6)) in 0) echo "2 sg";; 1) echo "2 gdn";; 2) echo "2 sn";; 3) echo "2 sgd";; 4) echo "2 s";; 5) echo "2 sgdn";; esac
  fi
}

(cd "$here" && go build -o "$out/fzgen.exe" .)
n=$first
while [ $n -le $last ]; do
  case $n in 1[0-5]?|160|4[0-5]?|460|5[0-5]?|560|6[0-5]?|660) [ $((n % 100)) = 0 ] || "$out/fzgen.exe" $n "$out/p$n" $(args $n);; esac
  n=$((n + 1))
done
rm -f "$out/fzgen.exe"
