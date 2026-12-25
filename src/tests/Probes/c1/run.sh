# run.sh "new old"|new|old DIR... : each program with Go and converted, one line of result a state; the outputs stay in $PROBES_WORK/log
. "$(dirname "$0")/env.sh"; states=$1; shift
norm() { sed -E 's/0x[0-9a-f]+/PTR/g; s#\([^ ()]*/([^/ ()]+/[^/ ()]+\.go:[0-9]+)\)#(\1)#g' "$1"; }
for d in "$@"; do d=$(cd "$d" && pwd); n=$(sed -n 's/^module //p' "$d/go.mod"); n=${n##*/}
  (cd "$d" && go run . > "$H/log/$n.go" 2>&1); g=$?
  for v in $states; do
    bash "$HERE/conv.sh" $v $n "$d" > /dev/null; bash "$HERE/build.sh" $v $n > /dev/null; b=$(find "$H/out-$v/$n/.artifacts/bin" -name $n -type f 2>/dev/null | head -1)
    if [ -n "$b" ]; then timeout 120 "$b" > "$H/log/$n.$v.out" 2>&1; r=$?; w=$(diff <(norm "$H/log/$n.go") <(norm "$H/log/$n.$v.out") | grep -c '^<')
      echo "$n $v: lines $(wc -l < "$H/log/$n.go"), not as in Go $w, exit $r (Go $g)"
    else echo "$n $v: NO BUILD, $(wc -l < "$H/log/$n.$v.err") errors: $(head -1 "$H/log/$n.$v.err" | sed 's/.*error /error /' | cut -c1-160)"; fi
    [ -n "$KEEP" ] || find "$H/out-$v/$n" -type f -delete
  done; done
