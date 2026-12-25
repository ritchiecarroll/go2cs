import random,sys
R=random; R.seed(int(sys.argv[1])); N=int(sys.argv[2]) if len(sys.argv)>2 else 1500
W={'int8':-8,'int16':-16,'int32':-32,'int64':-64,'int':-64,'uint8':8,'uint16':16,'uint32':32,'uint64':64,'uint':64,'uintptr':64,'rune':-32,'byte':8,'I8':-8,'U16':16,'U64':64,'I':-64,'By':8,'Rn':-32}
T=list(W)
def lit(t):
    w=W[t]; hi=(1<<w)-1 if w>0 else (1<<(-w-1))-1; lo=0 if w>0 else -hi-1
    k=R.random()
    if k<.5: v=R.choice([1,2,3,5,7,10,100])
    elif k<.65: v=hi
    elif k<.75: v=hi//2+1
    elif k<.8: v=lo if lo else hi-1
    else: v=R.randint(lo,hi)
    if v>hi: v=hi
    f=R.random()
    if 33<=v<127 and f<.4 and v not in(39,92): return f"'{chr(v)}'"
    if v<0: return f'({v})'
    if f<.6: return hex(v)
    b=v.bit_length()
    if v and v==1<<(b-1): return f'(1<<{b-1})'
    if v==(1<<b)-1 and b>2: return f'(1<<{b}-1)'
    return str(v)
class F:
    def __init__(s): s.vars={}; s.k=0
    def leaf(s,t):
        c=[n for n,x in s.vars.items() if x==t]
        if c: return R.choice(c)
        n,x=R.choice(list(s.vars.items())); return f'{t}({n})'
    def cnt(s,d):
        k=R.random()
        if k<.4: return str(R.choice([0,1,3,7,8,15,31,32,33,63,64,70]))
        t=R.choice(['uint','uint8','int','int32','uint64','U16'])
        return f'({s.e(t,d-1)} & {R.choice([7,15,31,63,67])})'
    def e(s,t,d):
        if d<=0: return s.leaf(t)
        k=R.random()
        if k<.12: return s.leaf(t)
        if k<.5:
            o=R.choice('+ - * & | ^ &^ + - * / %'.split())
            a=s.e(t,d-1)
            if o in '/%':
                w=W[t]; b=R.choice([str(R.choice([3,7,10])),f'({s.e(t,d-1)} | 1)'])
                return f'({a} {o} {b})'
            b=s.e(t,d-1) if R.random()<.6 else lit(t)
            if R.random()<.3: a,b=b,a
            return f'({a} {o} {b})'
        if k<.62: return f'({s.e(t,d-1)} {R.choice(["<<",">>"])} {s.cnt(d)})'
        if k<.70: # constant shifted by a variable: takes the type of its context
            c=R.choice(['1','1','3','0xf',"'a'"]); w=abs(W[t])
            if c=="'a'" and w==8: c='1'
            return f'({s.e(t,d-1)} {R.choice(["&","|","+","-","&^","^"])} ({c}<<{s.cnt2(d)} {R.choice(["- 1","+ 2","| 4",""])}))'
        if k<.8: return f'{t}({s.e(R.choice(T),d-1)})'
        if k<.86: return f'{R.choice(["-","^","-","^","+"])}{s.leaf(t)}'
        if k<.9: return f'{R.choice(["min","max"])}({s.e(t,d-1)}, {s.e(t,d-1)})'
        if k<.93: return f'id({s.e(t,d-1)})'
        if k<.96: return f'pick({s.b(d-1)}, {s.e(t,d-1)}, {s.e(t,d-1)})'
        return f'{t}({R.choice(["bits.OnesCount64","bits.TrailingZeros64","bits.Len64"])}({s.e("uint64",d-1)}))'
    def cnt2(s,d):
        t=R.choice(['uint','uint8','int']); return f'({s.leaf(t)} & {R.choice([7,31,63])})'
    def b(s,d):
        k=R.random()
        if d>0 and k<.25: return f'({s.b(d-1)} {R.choice(["&&","||"])} {s.b(d-1)})'
        if d>0 and k<.32: return f'!{s.b(d-1)}'
        t=R.choice(T); b=s.e(t,d-1) if R.random()<.6 else lit(t)
        return f'({s.e(t,max(d-1,0))} {R.choice(["==","!=","<","<=",">",">="])} {b})'
def func(i):
    f=F(); ps=R.sample(T,R.randint(2,3));
    for j,p in enumerate(ps): f.vars['abc'[j]]=p
    L=[]; ind='\t'
    def new(t,x):
        n=f'v{f.k}'; f.k+=1
        c=R.random()
        if c<.6: L.append(f'var {n} {t} = {x}')
        else: L.append(f'{n} := {t}({x})')
        f.vars[n]=t; return n
    def asg(d=2):
        n=R.choice(list(f.vars)); t=f.vars[n]; k=R.random()
        if k<.15: return f'{n}{R.choice(["++","--"])}'
        if k<.7:
            o=R.choice('+ - * & | ^ &^ << >> / %'.split())
            if o in('<<','>>'): return f'{n} {o}= {f.cnt(d)}'
            if o in '/%': return f'{n} {o}= ({f.e(t,d-1)} | 1)'
            return f'{n} {o}= {f.e(t,d)}'
        if k<.8:
            m=R.choice([x for x in f.vars if f.vars[x]==t]); return f'{n}, {m} = {f.e(t,1)}, {f.e(t,1)}' if m!=n else f'{n} = {f.e(t,d)}'
        return f'{n} = {f.e(t,d)}'
    for _ in range(R.randint(1,3)): t=R.choice(T); new(t,f.e(t,3))
    pr=[]
    for _ in range(R.randint(2,5)):
        k=R.random(); t=R.choice(T)
        if k<.35: L.append(asg())
        elif k<.45: L.append(f'if {f.b(2)} {{ {asg()} }} else {{ {asg()} }}')
        elif k<.55: q=f.k; f.k+=1; L.append(f'for i{q} := {R.choice(["0","int8(120)","uint8(250)"])}; i{q} != {R.choice(["3","5"])}; i{q}++ {{ {asg()} }}')
        elif k<.65:
            q=f.k; f.k+=1; L.append(f's{q} := []{t}{{{f.e(t,1)}, {f.e(t,1)}, {f.e(t,1)}}}; s{q}[{f.leaf("uint")} % 3] {R.choice(["+=","^=","*=","|=","-="])} {f.e(t,2)}; s{q}[1]{R.choice(["++","--"])}; s{q}[0], s{q}[2] = s{q}[2], s{q}[0]'); pr.append(f's{q}')
        elif k<.72:
            q=f.k; f.k+=1; L.append(f'm{q} := map[{t}]{t}{{}}; m{q}[{f.e(t,1)}] {R.choice(["+=","-=","|="])} {f.e(t,1)}; m{q}[{f.leaf(t)}]++'); pr.append(f'm{q}')
        elif k<.8:
            q=f.k; f.k+=1; L.append(f'g{q} := func(x {t}) {t} {{ {asg(1)}; return x {R.choice("+-*^&|")} {f.e(t,1)} }}; '); n=f'v{f.k}'; f.k+=1; L.append(f'{n} := g{q}({f.e(t,1)}) + g{q}({f.e(t,1)})'); f.vars[n]=t
        elif k<.87:
            q=f.k; f.k+=1; L.append(f'p{q} := &struct {{ a [2]{t}; b {t} }}{{b: {f.e(t,1)}}}; p{q}.a[1] {R.choice(["+=","-=","^="])} {f.e(t,2)}; p{q}.b {R.choice(["*=","<<=",">>="])} 3; q{q} := *p{q}; q{q}.a[0]--'); pr+=[f'*p{q}',f'q{q}']
        elif k<.94:
            x=f.e(t,1); L.append(f'switch {f.b(1)} {{ case {f.b(1)}: {asg(1)}; case {f.b(0)}: {asg(1)}; default: {asg(1)} }}')
        else: new(t,f.e(t,3))
    fl=[f'float64({n})' if W[f.vars[n]] else n for n in R.sample(list(f.vars),2)]
    args=list(f.vars)+pr+[f'({fl[0]} / ({fl[1]} + 0.5))',f'{f.b(2)}']
    # typed any and strings
    n=R.choice(list(f.vars)); args+=[f'fmt.Sprintf("%T %x", {n}, {n})']
    sig=', '.join(f'{"abc"[j]} {p}' for j,p in enumerate(ps))
    body='\n\t'.join(L)
    return ps,f'func f{i}({sig}) {{\n\t{body}\n\tfmt.Println({", ".join(args)})\n}}\n'
out=['package main','import ("fmt"; "math/bits")','type I8 int8','type U16 uint16','type U64 uint64','type I int','type By byte','type Rn rune','func id[T any](x T) T { return x }','func pick[T any](c bool, a, b T) T { if c { return a }; return b }','var _ = bits.Len64']
calls=[]
for i in range(N):
    ps,s=func(i); out.append(s)
    for r in range(3):
        a=[]
        for p in ps:
            w=W[p]; hi=(1<<w)-1 if w>0 else (1<<(-w-1))-1; lo=0 if w>0 else -hi-1
            a.append(str([R.randint(0,9),R.choice([hi,lo]),R.randint(lo,hi)][r]))
        calls.append((i,', '.join(a)))
k=0; mains=[]
for c in range(0,len(calls),300):
    out.append(f'func m{k}() {{\n'+''.join(f'call({i}, func() {{ f{i}({a}) }})\n' for i,a in calls[c:c+300])+'}'); mains.append(f'm{k}()'); k+=1
out.append('func call(i int, f func()) { defer func() { if r := recover(); r != nil { fmt.Println("panic", r) } }(); fmt.Print("f", i, " "); f() }')
out.append('func main() { '+'; '.join(mains)+' }')
print('\n'.join(out))
