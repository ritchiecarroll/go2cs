# loop.sh FROM TO : the three generators, seed after seed, against both states
. "$(dirname "$0")/../env.sh"; D=$(cd "$(dirname "$0")" && pwd)
for s in $(seq $1 $2); do for a in "gen.py $((s+500)) 14" "nn.py $((s+100)) 10" "ms.py $s 8"; do echo "## $a"; timeout 1200 python3 "$D/drv.py" $a 2>&1 | cut -c1-300 | head -40
  find "$H" -path "$H/out-*" -type f -delete; done; done; echo LOOPDONE
