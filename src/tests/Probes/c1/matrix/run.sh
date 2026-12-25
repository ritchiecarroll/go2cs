# run.sh NAME "GENERATOR SHAPES" ["new old"] : the matrix with Go (built twice run, a line that changes is no case), then each state:
# convert, build, take out the cases that do not build, build again until the rest is one program, run, compare by the line's id.
# log/NAME-STATE.excl lists what did not build, log/NAME.STATE.sum the result. KEEP=1 starts from the list of the run before.
. "$(dirname "$0")/../env.sh"; M=$(cd "$(dirname "$0")" && pwd); n=$1; g=$2; cd "$H" || exit 9
gen() { rm -rf "src/$2"; python3 -I "$M/${g%% *}" ${g#* } "$1" "src/$2" "$2"; }
gen - $n || exit 1; (cd src/$n && gofmt -w . && go build -o "$H/$n.go.bin" .) || { echo GOFAIL; exit 1; }
./$n.go.bin > log/$n.go.out 2>&1; ./$n.go.bin 2>&1 | diff -q - log/$n.go.out; echo "$n: Go $(wc -l < log/$n.go.out) lines"
for v in ${3:-new old}; do w=$n-$v; [ -n "$KEEP" ] && [ -f log/$w.excl ] || : > log/$w.excl
  for r in 1 2 3 4 5 6 7 8; do gen log/$w.excl $w > /dev/null || exit 1
    [ -d out-$v/$w ] && find "out-$v/$w" -type f -delete
    bash "$HERE/conv.sh" $v $w "$H/src/$w"; bash "$HERE/build.sh" $v $w | grep -v distinct; python3 "$M/red.py" $v $w src/$w > log/$w.red.$r
    k=$(grep -c . log/$w.$v.red); echo "$w round $r: $k cases do not build"; [ "$k" = 0 ] && break; cat log/$w.$v.red >> log/$w.excl; done
  B=$(find out-$v/$w/.artifacts/bin -name $w -type f | head -1); [ -n "$B" ] || { echo "$w: NO PROGRAM"; continue; }
  timeout 300 "$B" > log/$w.out 2>&1; echo "$w run=$?"; python3 "$M/cmp.py" $n $v > log/$n.$v.sum; tail -3 log/$n.$v.sum; find "out-$v/$w" -type f -delete; done
