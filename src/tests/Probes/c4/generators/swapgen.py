import random,sys,os,subprocess,re
r=random.Random(int(sys.argv[1])); n=int(sys.argv[2]); name=sys.argv[3]
HEAD='''package main

import "fmt"

type Arr interface{ ~[3]int }
type D3 [3]int
type D4 [3]int
type S[E any] struct { a [3]E; n int }
type H[P Arr] struct { v P; n int }
type K[P Arr, E any] struct { v P; a [2]E; e E }
type N struct { a [3]int; n int }

func two[T any](a, b T) (T, T)       { return b, a }
func same[T any](a, b T) (T, T)      { return a, b }
func rot[T any](a, b, c T) (T, T, T) { return b, c, a }
func pick[T any](c bool, a, b T) T   { if c { return a }; return b }
func id[T any](v T) T                { return v }
'''
KD={'P':('[P Arr]','P',['[3]int','D3'],'{t}{{{i}, {j}}}',lambda x:f'{x}[1]','int'),
    'S':('[E any]','S[E]',['S[int]','S[string]','S[N]'],None,None,None),
    'H':('[P Arr]','H[P]',['H[D3]','H[D4]'],'{t}{{v: {p}{{{i}, {j}}}, n: {i}}}',lambda x:f'{x}.v[1]','int'),
    'K':('[P Arr, E any]','K[P, E]',['K[D3, int]','K[D4, N]'],None,lambda x:f'{x}.v[2]','int'),
    'T':('[T any]','T',['[3]int','D3','N','S[int]','H[D3]'],None,None,None),
    'C':('','N',['N'],None,lambda x:f'{x}.a[1]','int'),
    'A':('','[3]int',['[3]int'],None,lambda x:f'{x}[1]','int')}
MK={'[3]int':'[3]int{i, j}','D3':'D3{i, j}','S[int]':'S[int]{a: [3]int{i, j}, n: i}','S[string]':'S[string]{a: [3]string{fmt.Sprint(i)}, n: j}','S[N]':'S[N]{a: [3]N{{n: i}, {a: [3]int{j}}}}','H[D4]':'H[D4]{v: D4{i, j}, n: i}','H[D3]':'H[D3]{v: D3{i, j}, n: j}','K[D3, int]':'K[D3, int]{v: D3{i, j}, a: [2]int{j, i}, e: i}','K[D4, N]':'K[D4, N]{v: D4{i, j}, a: [2]N{{n: i}, {a: [3]int{j}}}, e: N{n: i}}','N':'N{a: [3]int{i, j}, n: i}'}
c=[9]
def num(): c[0]+=1; return c[0]
def gen(t):
    k=r.choice('PPPPSHHKKTCA'); tp,ty,inst,_,elt,_=KD[k]; V=['x','y']; L=[]; q=[0]
    named=r.random()<.45
    if named: V.append('res')
    def fresh():
        z=r.random()
        if z<.5: return f'mk({num()}, {num()})'
        if z<.65: return f'pick(true, {r.choice(V)}, y)'
        if z<.75: return f'id({r.choice(V)})'
        return r.choice(V)
    def decl():
        q[0]+=1; v=f'v{q[0]}'; s=f'{v} := {fresh()}; _ = {v}'; V.append(v); return s
    def par():
        z=r.random(); m=min(len(V),r.choice([2,2,2,3,3,4])); T=r.sample(V,m)
        if z<.45: R=T[1:]+T[:1]
        elif z<.6: R=T[:]; r.shuffle(R)
        elif z<.75: R=[r.choice(V) for _ in T]
        elif z<.85 and m==2: return [f'{T[0]}, {T[1]} = {r.choice(["two","same"])}({T[1]}, {T[0]})']
        elif z<.9 and m==3: return [f'{T[0]}, {T[1]}, {T[2]} = rot({T[1]}, {T[2]}, {T[0]})']
        else: R=[r.choice([r.choice(V),fresh()]) for _ in T]
        if r.random()<.12: j=r.randrange(m); T[j]=f'sl[{r.randint(0,1)}]'
        elif r.random()<.12: j=r.randrange(m); R[j]=f'sl[{r.randint(0,1)}]'
        elif r.random()<.1: T.append('box'); R.append(r.choice(V))
        elif r.random()<.1: q[0]+=1; v=f'v{q[0]}'; T.append(v); R.append(r.choice(V)); s=', '.join(T)+' := '+', '.join(R); 
        if T[-1].startswith('v') and T[-1] not in V and ' ' not in T[-1]:
            if any('[' in x or x=='box' for x in T): T.pop(); R.pop()
            else: V.append(T[-1]); return [', '.join(T)+' := '+', '.join(R)+f'; _ = {T[-1]}']
        if elt and r.random()<.12: T.append(elt(r.choice(V))); R.append(str(num()))
        o=list(range(len(T))); r.shuffle(o)
        return [', '.join(T[i] for i in o)+' = '+', '.join(R[i] for i in o)]
    def stmt(d):
        z=r.random(); I=lambda b:['\t'+x for x in b]
        if z<.2: return [decl()]
        if z<.7 or d==0: return par()
        keep=list(V)
        if z<.82:
            b=[]; it=r.random()
            if it<.5: q[0]+=1; g=f'g{q[0]}'; V.append(g); h=f'for _, {g} := range sl {{ _ = {g}'
            else: h=f'for i := 0; i < {r.randint(1,3)}; i++ {{'
            for _ in range(r.randint(1,3)): b+=stmt(d-1)
            b.append(f'sink = append(sink, {r.choice(V)})'); V[:]=keep; return [h]+I(b)+['}']
        if z<.92:
            b=[]; w=r.random()<.5
            if w:
                q[0]+=1; g=f'g{q[0]}'; V[:]=[g]
                b.append(decl())
                for _ in range(r.randint(1,2)): b+=par()
                b.append(f'return {r.choice(V)}'); V[:]=keep
                return [f'sink = append(sink, func({g} {ty}) {ty} {{']+I(b)+[f'}}({r.choice(V)}))']
            for _ in range(r.randint(1,2)): b+=stmt(0)
            V[:]=keep; return ['func() {']+I(b)+['}()']
        b=[]
        for _ in range(r.randint(1,2)): b+=stmt(d-1)
        V[:]=keep; return [f'if len(sink) {r.choice(["==","<",">"])} {r.randint(0,2)} {{']+I(b)+['}']
    L.append('sl := []'+ty+'{x, y}'); L.append('var box any')
    if named: L.append(f'res = {fresh()}')
    for _ in range(r.randint(1,3)): L.append(decl())
    for _ in range(r.randint(1,4)): L+=stmt(2)
    use=set(re.findall(r'\bv\d+\b',' '.join(L)))
    a=r.choice(V)
    L.append(f'sink = append(sink, {r.choice(V)})') if r.random()<.5 else None
    ret='return' if named and r.random()<.6 else f'return {a}, box, sink, sl'
    sig=f'func t{t}{tp}(x, y {ty}, mk func(int, int) {ty}) (res {ty}, bx any, sink []{ty}, s0 []{ty}) {{' if named else f'func t{t}{tp}(x, y {ty}, mk func(int, int) {ty}) (_ {ty}, _ any, sink []{ty}, _ []{ty}) {{'
    if ret=='return': L+=['bx, s0 = box, sl']
    # unused locals: read nothing, blank them at the top of use
    body=[x for x in L if x]
    top=[f'_ = {v}' for v in sorted({m for x in body if not x.startswith('\t') for m in re.findall(r'(v\d+)(?=[^=]*:=)',x)})]
    calls=[]
    for tt in r.sample(inst,min(2,len(inst))):
        calls.append(f'{{\n\t\tmk := func(i, j int) {tt} {{ return {MK[tt]} }}\n\t\ta, b := mk(1, 2), mk(3, 4)\n\t\tr, bx, sk, sl := t{t}(a, b, mk)\n\t\tfmt.Println({t}, r, bx, sk, sl, a, b)\n\t}}')
    return sig+'\n\t'+'\n\t'.join(body+[ret])+'\n}',f'func c{t}() {{\n\t'+'\n\t'.join(calls)+'\n}'
F=[(t,)+gen(t) for t in range(n)]
def prog(keep): return HEAD+'\n'+'\n\n'.join(a+'\n\n'+b for t,a,b in F if t in keep)+'\n\nfunc main() {\n'+'\n'.join(f'\tc{t}()' for t,_,_ in F if t in keep)+'\n}\n'
d='./'+name; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); keep={t for t,_,_ in F}
for k in range(30):
    src=prog(keep); open(d+'/main.go','w').write(src); p=subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=d,capture_output=True,text=True)
    if p.returncode==0: break
    L=src.split('\n'); bad=set()
    for m in re.finditer(r'main\.go:(\d+):',p.stderr):
        j=int(m[1])-1
        while j>=0 and not re.match(r'func [tc]\d+[\[(]',L[j]): j-=1
        if j>=0: bad.add(int(re.match(r'func [tc](\d+)',L[j])[1]))
    if k==0: print(p.stderr[:900])
    if not bad: print(p.stderr[:600]); break
    keep-=bad
print(name,len(keep),'functions')
