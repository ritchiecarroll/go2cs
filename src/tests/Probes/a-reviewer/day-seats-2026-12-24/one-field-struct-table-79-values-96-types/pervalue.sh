# usage: pervalue.sh <exe> <out file> <count>: the table one value per process, so a crash loses that value's remaining rows only.
exe="$1"; out="$2"; n="$3"; : > "$out"; : > "$out.crashes"
i=0
while [ $i -lt $n ]; do
  PG_FROM=$i PG_TO=$((i+1)) "$exe" > "$out.part" 2> "$out.err"; rc=$?
  grep -a -v '^values \|^done$' "$out.part" >> "$out"
  if [ $rc -ne 0 ]; then echo "value $i rc=$rc rows=$(grep -a -c ' -> ' "$out.part") $(head -1 "$out.err" | cut -c1-160)" >> "$out.crashes"; fi
  i=$((i+1))
done
echo "PERVALUE DONE $(wc -l < "$out") rows, crashed values $(wc -l < "$out.crashes")"
