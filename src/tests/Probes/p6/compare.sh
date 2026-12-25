#!/usr/bin/env bash
# WORK=.. compare.sh <name> [<program>] : a program against the Go build; without <program>, the one in $WORK/nat/<name>
: "${WORK:?}"; H=$(cd "$(dirname "$0")" && pwd); T=$WORK; m=$1; O=$T/log; mkdir -p $O; N=${2:-$(find $T/nat/$m -maxdepth 1 -type f -perm -u+x ! -name '*.dbg' ! -name '*.pdb' ! -name '*.so' | head -1)}; echo "program: $N"
case $m in
 colordemo) $T/go/colordemo > $O/a; $N > $O/b; script -qc $T/go/colordemo /dev/null > $O/at; script -qc $N /dev/null > $O/bt; cmp $O/a $O/b && cmp $O/at $O/bt && echo "colordemo EQUAL, $(stat -c %s $O/bt) bytes on a terminal";;
 gen2) $T/go/gen2 > $O/a; $N > $O/b 2> $O/be; diff $O/a $O/b | cut -c1-300; echo "gen2 equal $(comm -12 <(sort $O/a) <(sort $O/b) | wc -l) of $(wc -l < $O/a)";;
 gojq) python3 $H/gojq/jq.py $T/go/gojq $N > $O/gojq.cmp 2>&1; tail -1 $O/gojq.cmp;;
 esbuild) bash $H/esbuild/esb.sh $T/go/esbuild $T/eG > /dev/null 2>&1; bash $H/esbuild/esb.sh $N $T/eN > $O/esb.log 2>&1; diff -rq $T/eG $T/eN && echo "esbuild EQUAL in $(find $T/eN -type f | wc -l) files";;
 age) mkdir -p $T/agebinN; cp $T/agebin/* $T/agebinN/; cp $N $T/agebinN/age; (cd $T/agets; BINS=$T/agebinN SCRIPTS=$T/src/age/cmd/age/testdata timeout 3000 ./agets.test -test.v > $O/age.txt 2>&1); echo "age pass $(grep -cE '^ +--- PASS' $O/age.txt) fail $(grep -cE '^ +--- FAIL' $O/age.txt)"; grep -E "^ +--- FAIL" $O/age.txt;;
 caddyc) mkdir -p $T/cadt; cd $T/cadt; for t in "version" "--help" "list-modules" "help run" "validate --config none.json" "build-info" "nosuch"; do $T/go/caddyc $t > a.g 2>&1; g=$?; $N $t > a.n 2>&1; n=$?; sed -i 's/"ts":[0-9.]*//' a.g a.n; if [ $g = $n ] && diff a.g a.n > a.d; then echo "EQUAL ($g) $t"; else echo "DIFF ($g $n) $t"; head -20 a.d | cut -c1-200; fi; done
   timeout 60 bash $H/caddyc/srv.sh g $T/go/caddyc 24019; timeout 60 bash $H/caddyc/srv.sh n $N 24039; diff <(sed -E 's/(Etag: "[^ ]+ ).*/\1E"/' g.adm) <(sed -E 's/(Etag: "[^ ]+ ).*/\1E"/' n.adm) | cut -c1-300; echo "adm lines $(wc -l < g.adm) $(wc -l < n.adm)"; diff <(python3 $H/caddyc/norm.py g.log | sort) <(python3 $H/caddyc/norm.py n.log | sort) | cut -c1-400; echo "log lines $(wc -l < g.log) $(wc -l < n.log)";;
esac
