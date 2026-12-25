# esb.sh <exe> <out>
E=$1; F=$2; O=$WORK/eout; cd $WORK/web; find $O -delete 2>/dev/null; mkdir -p $O
r(){ local n=$1; shift; "$E" "$@" > $O/$n.out 2> $O/$n.err; echo "rc=$?" >> $O/$n.out; sed -i -E 's/Done in .*//; s#'$O'#OUT#g' $O/$n.err; }
r ver --version
r help --help
r plain src/app.tsx --bundle --splitting --format=esm --loader:.svg=text --outdir=$O/plain --metafile=$O/plain.json --color=false
r min src/app.tsx --bundle --minify --sourcemap --target=es2017 --supported:bigint=true --loader:.svg=dataurl --outfile=$O/min.js --color=false
r es5 src/lazy.ts --target=es2015 --sourcemap=inline --outfile=$O/lazy.js --color=false
r cjs node_modules/svelte/src/compiler/index.js --bundle --platform=node --format=cjs --outfile=$O/svelte.js --color=false --analyze
r mangle node_modules/three/build/three.module.js --minify --mangle-props=_$ --outfile=$O/three.js --color=false
r css src/style.css --minify --target=chrome80 --outfile=$O/s.css --color=false
r bad src/bad.js --bundle --outfile=$O/bad.js --color=false
r badc src/bad.js --bundle --outfile=$O/bad.js --color=true
r iife node_modules/rxjs/dist/esm/index.js --bundle --global-name=rx.js --format=iife --charset=utf8 --drop:console --legal-comments=linked --outfile=$O/rx.js --color=false
"$E" --loader=ts --color=false > $O/stdin.out 2>&1 < src/lazy.ts
sed -i "s#$O#OUT#g" $O/*.json $O/*.map 2>/dev/null; find $O -type f | wc -l
find $F -delete 2>/dev/null; mv $O $F
