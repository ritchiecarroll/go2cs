# usage: units.sh <exe> <count> <outfile>: runs the program once for every unit (WU=n), one line a unit
exe="$1"; n="$2"; out="$3"; : > "$out"
for u in $(seq 1 "$n"); do
  o=$(WU=$u timeout 120 "$exe" 2> "$out.err" | tr -d '\r' | tr '\n' '|'); rc=${PIPESTATUS[0]}
  e=$(grep -a -m 2 'Fatal\|Exception\|CLR error' "$out.err" | tr -d '\r' | tr '\n' ' ' | cut -c1-110)
  printf '%04d rc=%s %s %s\n' "$u" "$rc" "$o" "$e" >> "$out"
done
