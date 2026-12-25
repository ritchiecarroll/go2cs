# usage: exitp.sh exe outfile -- runs every mode of the exit probe; one block a mode: exit code, standard output, panic lines
exe="$1"; out="$2"; T="$out.tmp"; : > "$out"
for m in none unlock runlock rwunlock condwait wgnegative deep100k deep1m deep10m overflow; do
  timeout 120 "$exe" $m > "$T.o" 2> "$T.e"; rc=$?
  { echo "== $m exit=$rc"; tr -d '\r' < "$T.o" | sed 's/^/out: /'; tr -d '\r' < "$T.e" | grep -a '^panic:\|^fatal error:\|^	panic:\|^fatal by\|^panic by\|^to stderr\|^runtime: goroutine stack\|Stack overflow\|^Unhandled' | sed 's/^/err: /'; } >> "$out"
done
