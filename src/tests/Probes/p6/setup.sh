#!/usr/bin/env bash
# WORK=<empty folder> setup.sh : the modules at their pinned versions, and every program built with Go into $WORK/go
set -e; : "${WORK:?}"; H=$(cd "$(dirname "$0")" && pwd); mkdir -p $WORK/{src,go,agebin,agets}; export GOTOOLCHAIN=local CGO_ENABLED=0
cp -r $H/gen2 $H/colordemo $H/caddyc $WORK/src/; cp -r $H/esbuild/web $WORK/; cp -r $H/age/{a_test.go,go.mod,go.sum,plug} $WORK/agets/
get() { git clone -q --depth 1 --branch $2 https://github.com/$1 $WORK/src/${1#*/}; }
get itchyny/gojq v0.12.21; get evanw/esbuild v0.28.2; get FiloSottile/age v1.4.0
cp $H/age/p6hook.go.txt $WORK/src/age/cmd/age/p6hook.go   # the two settings that age's tests make, by an environment variable
for m in gen2 colordemo caddyc; do (cd $WORK/src/$m && go build -o $WORK/go/$m .); done
for m in gojq esbuild age; do (cd $WORK/src/$m && go build -o $WORK/go/ ./cmd/$m); done
(cd $WORK/src/age && go build -o $WORK/agebin/ ./cmd/age ./cmd/age-keygen ./cmd/age-plugin-batchpass ./extra/age-plugin-pq)
(cd $WORK/agets && go build -o $WORK/agebin/age-plugin-test ./plug && go test -c -o agets.test .)
(cd $WORK/web && npm install --silent --no-fund --no-audit)
echo "ready: $(ls $WORK/go | tr '\n' ' ')"
