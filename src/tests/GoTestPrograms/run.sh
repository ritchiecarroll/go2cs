#!/bin/bash
# run.sh <tree> <work> [new-reading] : Go's own test programs, converted by the checkout <tree> and compared with go run.
#
#   <tree>        a clean checkout at the commit to read
#   <work>        a scratch folder; a second start with the same folder and commit carries on where the first stopped
#   [new-reading] where to write this reading (default <work>/reading.txt)
#
# last-reading.txt beside this script holds one line per program, `<name> <state>`, from the previous reading. The report
# names every program that was SAME and is not any more. Go's sources are fetched from the release's own archive and stay
# in <work>. Needs go (the release below), dotnet and python3 on PATH, and network access to codeload.github.com.
set -u
export LC_ALL=C.UTF-8
GOREL=1.26.12
here=$(cd "$(dirname "$0")" && pwd); T=$(cd "$1" && pwd) || exit 2; mkdir -p "$2"; R=$(cd "$2" && pwd); OUT=${3:-$R/reading.txt}; N=${BATCH:-30}
fail(){ echo "STOP: $*"; exit 2; }
say(){ echo "$(date -u +%T) $*"; }

[ "$(GOTOOLCHAIN=local go version | awk '{print $3}')" = go$GOREL ] || fail "go on PATH is not go$GOREL"
sha=$(git -C "$T" rev-parse HEAD); [ -z "$(git -C "$T" status --porcelain)" ] || fail "the tree is not clean"
free=$(df -Pk "$R" | awk 'NR==2 {print int($4/1048576)}'); [ "$free" -ge 12 ] || fail "$free GB free, 12 needed"
export GOROOT=$(GOTOOLCHAIN=local go env GOROOT) GOTOOLCHAIN=local go2csPath=$T/src/ GoTargetOS=linux GoTargetArch=amd64
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 T R W=$R/w X=$R/go/test C=$R/go2cs
say "tree $sha, go$GOREL, $free GB free"
if [ "$(cat "$R/sha" 2>/dev/null)" != "$sha" ]; then rm -f "$R/ready" "$R/sha" "$W"/*/cs.state 2>/dev/null; fi

# 1. Go's test programs, and what each prints.
if [ ! -f "$R/go/.complete" ]; then
    say "fetching the go$GOREL tests"; mkdir -p "$R/go"
    curl -fsSL "https://codeload.github.com/golang/go/tar.gz/refs/tags/go$GOREL" | tar xz -C "$R/go" --strip-components=1 "go-go$GOREL/test" && touch "$R/go/.complete" || fail "no tests"
fi
awk '{print $1}' "$here/last-reading.txt" > "$R/names"
python3 -I - "$R/names" "$X" "$W" > "$R/ids" <<'P' || exit 2
# One module per program under <w>/<id>; a rundir program becomes one folder per package.
import sys,os,re
names,X,W=sys.argv[1:]
for n in open(names).read().split():
    id=n.replace('/','_').replace('.','_'); id=id if id[0].isalpha() else 't'+id
    d=os.path.join(W,id); print(id)
    if os.path.exists(d+'/order'): continue
    os.makedirs(d+'/src',exist_ok=True); text=open(f'{X}/{n}.go',encoding='utf-8',errors='surrogateescape').read(); open(d+'/name','w').write(n)
    if not re.search(r'^// rundir',text,re.M):
        open(d+'/src/main.go','wb').write(open(f'{X}/{n}.go','rb').read()); order=['.']
    else:
        packages={}; order=[]
        for f in sorted(os.listdir(f'{X}/{n}.dir')):
            if f.endswith('.go'):
                s=open(f'{X}/{n}.dir/{f}',encoding='utf-8').read(); packages.setdefault(re.search(r'^package (\w+)',s,re.M)[1],[]).append((f,s))
        for p,fs in packages.items():
            sub='.' if p=='main' else fs[0][0][:-3]; order.append(sub); os.makedirs(f'{d}/src/{sub}',exist_ok=True)
            for f,s in fs: open(f'{d}/src/{sub}/{f}','w',encoding='utf-8').write(re.sub(r'"\./(\w+)"',lambda m:f'"{id}/{m[1]}"',s))
    open(d+'/src/go.mod','w').write(f'module {id}\n\ngo 1.26\n'); open(d+'/order','w').write('\n'.join(order)+'\n')
P
gorun(){ d=$W/$1; [ -f $d/go.state ] && return; n=$(cat $d/name); cd $d/src; go build -o $d/gobin . 2> $d/gobuild || { echo GOBUILDFAIL > $d/go.state; return; }
    timeout 30 $d/gobin > $d/go.out 2> $d/go.err < /dev/null; c=$?; echo $c > $d/go.code; rm -f $d/gobin
    if [ $c != 0 ]; then echo GOEXIT$c > $d/go.state; elif [ -f $X/$n.out ] && ! cat $d/go.out $d/go.err | cmp -s - $X/$n.out; then echo OUTDIFF > $d/go.state; else echo OK > $d/go.state; fi; }
conv(){ d=$W/$1; rm -rf $d/cs $d/cs.*; if [ $(wc -l < $d/order) = 1 ]; then timeout 60 $C -go2cspath $T/src $d/src $d/cs/src/$1 > $d/cs.conv 2>&1; else timeout 90 $C -recurse=module -go2cspath $T/src $d/src $d/cs > $d/cs.conv 2>&1; fi; echo $? > $d/cs.convcode; }
run(){ d=$W/$1; e=$(find $d/cs -name "$1.runtimeconfig.json" ! -path "*/obj/*" 2>/dev/null | head -1)
    if [ $(cat $d/cs.convcode) != 0 ]; then s=REFUSED; elif [ -z "$e" ]; then s=NOBUILD; else
        timeout ${LIMIT:-30} dotnet ${e%.runtimeconfig.json}.dll > $d/cs.out 2> $d/cs.err < /dev/null; c=$?; echo $c > $d/cs.code
        if [ $c = 124 ]; then s=HANG; elif [ $c != $(cat $d/go.code) ]; then s=EXIT$c; elif cmp -s $d/go.out $d/cs.out && cmp -s $d/go.err $d/cs.err; then s=SAME; else s=DIFF; fi
    fi
    [ -d $d/cs ] && find $d/cs -type d \( -name bin -o -name obj -o -name .artifacts \) -prune -exec rm -rf {} +; echo $s > $d/cs.state; }
export -f gorun conv run
say "running $(wc -l < "$R/ids") programs with go"; xargs -P 3 -I{} bash -c 'gorun {}' < "$R/ids" 2> "$R/go.log"

# 2. The converter and every standard-library package the programs import.
if [ ! -f "$R/ready" ]; then
    say "building the converter"; (cd "$T/src/go2cs" && go build -o "$C" .) || fail "the converter does not build"
    say "building the standard-library packages (20 to 30 minutes on a cold tree)"; p=$R/pkgs; rm -rf "$p"; mkdir -p "$p/src"; printf 'module pkgs\n\ngo 1.26\n' > "$p/src/go.mod"
    { echo 'package main'; echo 'import ('; for i in bytes container/heap container/ring context encoding encoding/json encoding/xml errors flag fmt io io/ioutil log math math/rand os os/exec path/filepath reflect regexp runtime runtime/debug sort strconv strings sync sync/atomic syscall time unicode/utf8 unsafe; do echo "	_ \"$i\""; done; echo ')'; echo 'func main() { println("ok") }'; } > "$p/src/main.go"
    "$C" -go2cspath "$T/src" "$p/src" "$p/cs" > "$p/conv.log" 2>&1 || fail "pkgs does not convert, see $p/conv.log"
    (cd "$p/cs" && dotnet build -c Release -v q -clp:ErrorsOnly pkgs.csproj) > "$p/build.log" 2>&1 < /dev/null
    dll=$(find "$p/cs" -name pkgs.runtimeconfig.json ! -path '*/obj/*' | head -1); [ -n "$dll" ] && [ "$(dotnet "${dll%.runtimeconfig.json}.dll" 2>&1)" = ok ] || fail "the library packages do not build, see $p/build.log"
    echo "$sha" > "$R/sha"; touch "$R/ready"
fi

# 3. Convert, build in package order, run, compare.
csphase(){ local L=("$@") i k m t n s p B
    for ((i=0;i<${#L[@]};i+=N)); do B=("${L[@]:i:N}"); printf '%s\n' "${B[@]}" | xargs -P 3 -I{} bash -c 'conv {}'
        m=$(for n in "${B[@]}"; do wc -l < $W/$n/order; done | sort -n | tail -1); : > "$R/build.log"
        for ((k=1;k<=m;k++)); do
            { echo '<Project><ItemGroup>'; for n in "${B[@]}"; do s=$(sed -n ${k}p $W/$n/order); [ -n "$s" ] && for p in $W/$n/cs/src/$n/$s/*.csproj; do [ -f $p ] && echo "<P Include=\"$p\"/>"; done; done
              echo '</ItemGroup><Target Name="R"><MSBuild Projects="@(P)" Targets="Restore" BuildInParallel="true" ContinueOnError="true"/></Target><Target Name="B"><MSBuild Projects="@(P)" Targets="Build" BuildInParallel="true" ContinueOnError="true"/></Target></Project>'; } > "$R/trav.proj"
            for t in R B; do timeout 600 dotnet msbuild "$R/trav.proj" -t:$t -m:3 -v:q -nologo -clp:ErrorsOnly -p:Configuration=Release -p:BuildProjectReferences=false >> "$R/build.log" 2>&1 < /dev/null; done
        done
        for n in "${B[@]}"; do grep -aF "/w/$n/cs/" "$R/build.log" | grep ' error ' | sort -u > $W/$n/cs.build; done
        printf '%s\n' "${B[@]}" | xargs -P ${RUNP:-2} -I{} bash -c 'run {}' 2>> "$R/run.log"; say "$((i+${#B[@]})) of ${#L[@]}"
    done; }
todo=(); while read -r n; do [ "$(cat $W/$n/go.state)" = OK ] && [ ! -f $W/$n/cs.state ] && todo+=("$n"); done < "$R/ids"
say "${#todo[@]} programs to convert, build and run"; [ ${#todo[@]} -gt 0 ] && csphase "${todo[@]}"

# 4. The report. A program that reads worse is read a second time, alone, with a longer limit, and the second state counts.
collect(){ while read -r n; do g=$(cat $W/$n/go.state); [ "$g" = OK ] && echo "$(cat $W/$n/name) $(cat $W/$n/cs.state)" || echo "$(cat $W/$n/name) $g"; done < "$R/ids" > "$OUT"; }
worse(){ join <(sort "$here/last-reading.txt") <(sort "$OUT") | awk '$2=="SAME" && $3!="SAME"'; }
collect; again=($(worse | awk '{print $1}' | tr '/.' '__' | sed 's/^\([0-9]\)/t\1/'))
if [ ${#again[@]} -gt 0 ]; then say "${#again[@]} read worse, reading them again"; LIMIT=120 RUNP=1; export LIMIT; csphase "${again[@]}"; collect; fi
echo; echo "== $sha"; echo "programs go runs clean: $(grep -vcE ' (GO|OUTDIFF)' "$OUT")   same as go: $(grep -c ' SAME$' "$OUT")   at the last reading: $(grep -c ' SAME$' "$here/last-reading.txt")"
awk '{print $2}' "$OUT" | sort | uniq -c
echo "-- worse than the last reading (program, then, now):"; worse
echo "-- better:"; join <(sort "$here/last-reading.txt") <(sort "$OUT") | awk '$2!="SAME" && $3=="SAME"'
echo "-- still not the same, state moved:"; join <(sort "$here/last-reading.txt") <(sort "$OUT") | awk '$2!="SAME" && $3!="SAME" && $2!=$3'
echo FINISHED
