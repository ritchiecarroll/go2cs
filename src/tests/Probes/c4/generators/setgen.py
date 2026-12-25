import random,sys
r=random.Random(int(sys.argv[1])); d=sys.argv[2]; N=int(sys.argv[3])
# interfaces by method set over {A,B,C}; several spellings of the same set, in lib and in main
CMP=float(sys.argv[4]) if len(sys.argv)>4 else 0
M={'A':'A() string','B':'B() int','C':'C(string) string'}
sets=['A','B','AB','AC','ABC']
lib=[];con={}  # name -> (methods, pkg)
def decl(p,i):
    ms=r.choice(sets); nm=f'{"K" if p=="lib" else "k"}{i}'; parts=[]
    left=set(ms)
    emb=[c for c,(m,q) in con.items() if set(m)<=set(ms) and (q==p or p=='main')]
    r.shuffle(emb)
    for c in emb[:r.randrange(3)]:
        parts.append(('lib.' if con[c][1]=='lib' and p=='main' else '')+c); left-=set(con[c][0])
    parts+=[M[x] for x in sorted(left)]
    if r.random()<CMP: parts.append('comparable')
    con[nm]=(ms,p,'comparable' in parts or any(con[c.split('.')[-1]][2] for c in parts if c.split('.')[-1] in con) ) if False else (ms,p)
    cmpb[nm]='comparable' in parts or any(cmpb.get(c.split('.')[-1]) for c in parts)
    return f'type {nm} interface {{\n\t'+'\n\t'.join(parts)+'\n}\n'
cmpb={}
def q(n,p,tab): return ('lib.' if tab[n]=='lib' and p=='main' else '')+n
cp={}; types={}
out={'lib':[],'main':[]}
for p in('lib','main'):
    for i in range(5):
        out[p].append(decl(p,i if p=='lib' else i+5))
def cn(c,p): return ('lib.' if con[c][1]=='lib' and p=='main' else '')+c
# generic types, each over a constraint
G={}
for p in('lib','main'):
    for i in range(5):
        cs=[c for c in con if con[c][1]=='lib' or p=='main']; c=r.choice(cs); n=f'{"G" if p=="lib" else "g"}{i}'
        k=r.randrange(5)
        inner=[g for g in G if set(con[G[g][0]][0])<=set(con[c][0]) and (cmpb[c] or not cmpb[G[g][0]])]
        ms=con[c][0]; a,b,cc=('A' in ms),('B' in ms),('C' in ms)
        call='v.A()' if a else 'fmt.Sprint(v.B())'
        if k==0 and inner:
            g=r.choice(inner); gq=('lib.' if G[g][1]=='lib' and p=='main' else '')+g
            body=f'type {n}[S {cn(c,p)}] struct {{\n\tV S\n\tIn {gq}[S]\n\tP *{gq}[S]\n}}\n'
        elif k==1: body=f'type {n}[S {cn(c,p)}] struct {{\n\tV S\n\tL []S\n\tN *{n}[S]\n}}\n'
        elif k==2: body=f'type {n}[S {cn(c,p)}] struct {{\n\tV S\n\tF func(S) *{n}[S]\n}}\n'
        else: body=f'type {n}[S {cn(c,p)}] struct{{ V S }}\n'
        body+=f'\nfunc (g {n}[S]) Say() string {{\n\tv := g.V\n\treturn {call}\n}}\n\nfunc (g *{n}[S]) Set(v S) *{n}[S] {{\n\tg.V = v\n\treturn g\n}}\n'
        G[n]=(c,p); out[p].append(body)
# aliases
AL={}
for p in('lib','main'):
    for i in range(3):
        g=r.choice([g for g in G if G[g][1]=='lib' or p=='main']); base=G[g][0]
        cs=[c for c in con if set(con[base][0])<=set(con[c][0]) and (con[c][1]=='lib' or p=='main') and (cmpb[c] or not cmpb[base])]
        c=r.choice(cs); n=f'{"L" if p=="lib" else "l"}{i}'; gq=('lib.' if G[g][1]=='lib' and p=='main' else '')+g
        AL[n]=(c,p,g); out[p].append(f'type {n}[X {cn(c,p)}] = {gq}[X]\n')
def T(n,p):
    pk=(G.get(n) or AL.get(n))[1]; return ('lib.' if pk=='lib' and p=='main' else '')+n
def usable(ms,cm,p):
    L=[]
    for n,t in list(G.items())+list(AL.items()):
        c=t[0]
        if set(con[c][0])<=set(ms) and (cm or not cmpb[c]) and (t[1]=='lib' or p=='main'): L.append(n)
    return L
F={}
for p in('lib','main'):
    for i in range(N if p=='main' else N//2):
        cs=[c for c in con if con[c][1]=='lib' or p=='main']; c=r.choice(cs); ms=con[c][0]; cm=cmpb[c]
        inline=r.random()<.25 and not cm
        U=usable(ms,cm,p)
        if not U: continue
        t=r.choice(U); u=r.choice(U); n=f'{"Fn" if p=="lib" else "fn"}{i}'
        ct=cn(c,p) if not inline else 'interface {\n\t'+'\n\t'.join([M[x] for x in ms]+(['comparable'] if cm else []))+'\n}'
        callee=[f for f in F if set(F[f][0])<=set(ms) and (cm or not F[f][1]) and (F[f][2]=='lib' or p=='main')]
        k=r.randrange(7); X=T(t,p); Y=T(u,p)
        b={0:f'g := {X}[S]{{V: v}}\n\treturn g',
           1:f'return (&{X}[S]{{}}).Set(v)',
           2:f'return []{X}[S]{{{{V: v}}}}',
           3:f'return map[string]*{Y}[S]{{"k": {{V: v}}}}',
           4:f'var a any = {X}[S]{{V: v}}\n\t_, ok := a.({Y}[S])\n\t_, ok2 := a.({X}[S])\n\treturn fmt.Sprint(ok, ok2)',
           5:f'return func(x S) {X}[S] {{ return {X}[S]{{V: x}} }}',
           6:f'c := make(chan {X}[S], 1)\n\tc <- {X}[S]{{V: v}}\n\treturn <-c',
           7:f'type loc struct{{ G {X}[S] }}\n\treturn loc{{{X}[S]{{V: v}}}}.G.Say()'}[k]
        if callee and r.random()<.45:
            f=r.choice(callee); fq=('lib.' if F[f][2]=='lib' and p=='main' else '')+f; b=f'return {fq}(v)'
        F[n]=(ms,cm,p); out[p].append(f'func {n}[S {ct}](v S) any {{\n\t{b}\n}}\n')
    # kind function: what a value is, over the widest constraint of the package
    U=usable('ABC',CMP>0,p); cs='interface {\n\tA() string\n\tB() int\n\tC(string) string\n'+('\tcomparable\n' if CMP else '')+'}'
    b=''
    seen=set()
    for t in U:
        base=AL[t][2] if t in AL else t
        if base in seen: continue
        seen.add(base); X=T(t,p)
        b+=f'\tcase {X}[S]:\n\t\treturn "{base} " + x.Say()\n\tcase *{X}[S]:\n\t\treturn "*{base} " + x.Say()\n\tcase []{X}[S]:\n\t\treturn "[]{base} " + x[0].Say()\n\tcase map[string]*{X}[S]:\n\t\treturn "map {base} " + x["k"].Say()\n\tcase func(S) {X}[S]:\n\t\treturn "func {base}"\n'
    nm='Kind' if p=='lib' else 'kind'
    out[p].append(f'func {nm}[S {cs}](v any) string {{\n\tswitch x := v.(type) {{\n{b}\tcase string:\n\t\treturn x\n\t}}\n\treturn "other"\n}}\n')
VT=['tag("t")','pt{3, 4}','&obj{5}','num(7)']; TN=['tag','pt','*obj','num']
tys='''type tag string

func (t tag) A() string         { return "A" + string(t) }
func (t tag) B() int            { return len(t) }
func (t tag) C(s string) string { return s + string(t) }

type pt struct{ x, y int }

func (t pt) A() string         { return fmt.Sprint("A", t.x) }
func (t pt) B() int            { return t.y }
func (t pt) C(s string) string { return s }

type obj struct{ n int }

func (t *obj) A() string         { return fmt.Sprint("O", t.n) }
func (t *obj) B() int            { return t.n }
func (t *obj) C(s string) string { return s }

type num int

func (t num) A() string         { return fmt.Sprint("N", int(t)) }
func (t num) B() int            { return int(t) }
func (t num) C(s string) string { return s }
'''
body=''
for f in F:
    fq=('lib.' if F[f][2]=='lib' else '')+f
    for v,t in zip(VT,TN): body+=f'\tfmt.Println("{f} {t}", kind[{t}]({fq}({v})), lib.Kind[{t}]({fq}({v})))\n'
for t in G:
    fq=('lib.' if G[t][1]=='lib' else '')+t
    for v,n in list(zip(VT,TN))[:]:
        body+=f'\t{{\n\t\tx := {fq}[{n}]{{V: {v}}}\n\t\ty := x\n\t\ty.Set({v})\n\t\tfmt.Println("{t} {n}", kind[{n}](x), lib.Kind[{n}](&y), x.Say())\n\t}}\n'
import os
os.makedirs(d+'/lib',exist_ok=True); m=os.path.basename(d)
open(d+'/go.mod','w').write(f'module example.com/{m}\n\ngo 1.26\n')
open(d+'/lib/lib.go','w').write('package lib\n\nimport "fmt"\n\nvar _ = fmt.Sprint\n\n'+'\n'.join(out['lib']))
open(d+'/main.go','w').write(f'package main\n\nimport (\n\t"fmt"\n\n\t"example.com/{m}/lib"\n)\n\n'+tys+'\n'+'\n'.join(out['main'])+'\nfunc main() {\n'+body+'}\n')
