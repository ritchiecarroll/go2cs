import random,sys,os
r=random.Random(int(sys.argv[1])); N=int(sys.argv[2]); d=sys.argv[3]; os.makedirs('./'+d,exist_ok=True)
out=['''package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
)

var ch = make(chan int, 64)
var b strings.Builder

func w(a ...any)  { fmt.Fprint(&b, a...); b.WriteByte(' ') }
func wait()       { ch <- 1; <-ch }
func over()       { if b.Len() > 4000 { panic("budget") } }

type E struct{ s string }

func (e E) Error() string { return "E" + e.s }
''']
S=[]
def iters(k):
    for i in range(k):
        two=r.random()<.3; T='int, string' if two else 'int'; Y=lambda x: f'yield({x}, "s")' if two else f'yield({x})'
        L=[f'func it{i}(yield func({T}) bool) {{','\tok := false']
        k2=r.randrange(7)
        if r.random()<.6: L.append(f'\tdefer func() {{ w("i{i}", ok) }}()')
        if k2==0: L.append(f'\tdefer func() {{ w("rec", recover()) }}()')
        if k2==1: L.append(f'\tdefer func() {{ if r := recover(); r != nil {{ w("re", r); panic(r) }} }}()')
        if k2==2: L.append(f'\tdefer func() {{ if r := recover(); r != nil {{ panic(fmt.Sprint("n{i}-", r)) }} }}()')
        n=r.randrange(1,4); inner=[s for s in S if s[0]!=i]
        form=r.randrange(6)
        if form==0: L+= [f'\t{Y(1)}',f'\tw("a")']
        elif form==1: L+=[f'\tfor x := range {n} {{',f'\t\tif !{Y("x")} {{',f'\t\t\tw("st{i}")','\t\t\treturn' if r.random()<.5 else '\t\t\tbreak','\t\t}','\t}']
        elif form==2 and inner:
            s=r.choice(inner); v='x, _' if s[1] else 'x'
            L+=[f'\tfor {v} := range it{s[0]} {{']+(['\t\twait()'] if r.random()<.7 else [])+[f'\t\tif !{Y("x+10")} {{','\t\t\tw("in")','\t\t\treturn','\t\t}','\t}']
        elif form==3: L+=['\tfunc() {',f'\t\tdefer func() {{ w("f", recover()) }}()',f'\t\t{Y(3)}','\t}()']+([f'\t{Y(4)}'] if r.random()<.5 else [])
        elif form==4: L+=[f'\t_ = {Y(5)} && {Y(6)} && {Y(7)}']
        else: L+=[f'\tdefer func() {{ defer w("dd"); w("d1") }}()',f'\tif {Y(8)} {{ w("t") }} else {{ w("e") }}']
        L+=['\t_ = ok','\tok = true','\tw("z")','}\n']; S.append((i,two)); out.append('\n'.join(L))
iters(14)
def body(dep,lab,I):
    t='\t'*I; L=[]
    for _ in range(r.randrange(1,4)):
        k=r.randrange(15)
        if k<3 and dep<3: L+=loop(dep+1,lab,I)
        elif k==3: L.append(f'{t}defer w("bd", n)')
        elif k==4: L.append(f'{t}if n++; n > {r.randrange(1,6)} {{ panic({r.choice([chr(34)+"p"+chr(34),"n","E{"+chr(34)+"x"+chr(34)+"}","fmt.Sprint(n)"])}) }}')
        elif k==5: L.append(f'{t}if n++; n > {r.randrange(1,6)} {{ break }}')
        elif k==6: L.append(f'{t}if n++; n%2 == 0 {{ continue }}')
        elif k==7: L.append(f'{t}if n++; n > {r.randrange(2,7)} {{ return n }}')
        elif k==8 and lab: L.append(f'{t}if n++; n > {r.randrange(1,5)} {{ {r.choice(["break","continue"])} {r.choice(lab)} }}')
        elif k==9: L.append(f'{t}if n++; n > {r.randrange(1,6)} {{ var m map[int]int; m[n] = 1 }}')
        elif k==10: L.append(f'{t}func() {{ defer func() {{ w("q", recover()) }}(); if n++; n%2 == 1 {{ panic("i") }} }}()')
        elif k==11: L.append(f'{t}if n++; n > {r.randrange(2,6)} {{ runtime.Goexit() }}')
        elif k==12: L.append(f'{t}if n++; n > {r.randrange(1,6)} {{ var e *E; w(e.s) }}')
        elif k==13: L.append(f'{t}time.Sleep(1)')
        else: L.append(f'{t}n++')
    return L+[f'{t}w(n)']
LN=[0]
def loop(dep,lab,I):
    t='\t'*I; s=r.choice(S); LN[0]+=1; l=f'L{LN[0]}'; v=f'v{LN[0]}'; use=r.random()<.4
    B=body(dep,lab+[l] if use else lab,I+1); X=[]
    if use:
        if not any((' '+l+' ') in x+' ' for x in B): B.append(f'{t}\tif n > 40 {{ break {l} }}')
        X.append(f'{"	"*(I-1)}{l}:')
    return X+[f'{t}for {v}{", _" if s[1] else ""} := range it{s[0]} {{',f'{t}\tover()']+([f'{t}\twait()'] if r.random()<.75 else [])+[f'{t}\tw("v", {v})']+B+[t+'}']
for f in range(N):
    LN[0]=0; L=[f'func f{f}() (n int) {{']
    k=r.randrange(4)
    if k==0: L.append('\tdefer func() { w("fr", recover()) }()')
    if k==1: L.append('\tdefer w("fd")')
    L+=loop(0,[],1)
    if r.random()<.4: L+=loop(1,[],1)
    out.append('\n'.join(L+['\tw("end")','\treturn n','}\n']))
out.append('''func one(i int, f func() int) {
	b.Reset()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		done := false
		defer func() { w("|", done, recover()) }()
		w("=", f())
		done = true
	}()
	wg.Wait()
	fmt.Println(i, b.String())
}

func main() {
'''+''.join(f'\tone({f}, f{f})\n' for f in range(N))+'}\n')
open(f'./{d}/main.go','w').write('\n'.join(out)); open(f'./{d}/go.mod','w').write(f'module example.com/{d}\n\ngo 1.26\n')
