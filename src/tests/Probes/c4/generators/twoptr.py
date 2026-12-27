# twoptr.py NAME PART PARTS: every struct of two pointer embeds and one other embed, in three orders, converted to each interface Go lets it have
import itertools,os,re,subprocess,sys
name,part,parts=sys.argv[1],int(sys.argv[2]),int(sys.argv[3])
LIB='''package lib

type Decoder interface{ Dec() string }
type Name interface{ Name() string }
type Said string

func (s Said) Dec() string { return "said" }

type Str struct{ S string }

func (Str) Other() string { return "Str.Other" }

type Low struct{ N int }

func (Low) Dec() string { return "Low.Dec" }

type LowP struct{ N int }

func (*LowP) Dec() string { return "*LowP.Dec" }

type Deep struct{ Low }
type Held struct{ Decoder }
type Nm struct{ N int }

func (*Nm) Name() string { return "*Nm.Name" }
'''
P={'A':'type A struct{ a int }\n\nfunc (*A) Name() string { return "*A.Name" }','B':'type B struct{ lib.Low }','C':'type C struct{ lib.LowP }','D':'type D struct{ b }\ntype b struct{ b2 }\ntype b2 struct{ x int }\n\nfunc (b2) Dec() string { return "b2.Dec" }','E':'type E struct{ lib.Deep }','F':'type F struct{ *lib.Low }','G':'type G struct{ lib.Nm; w int }','H':'type H struct{ v int }\n\nfunc (H) Dec() string { return "H.Dec" }\nfunc (H) Name() string { return "H.Name" }','I':'type I struct{ lib.Held }','lib.Low':'','lib.Str':'','lib.LowP':''}
V={'lib.Str':'lib.Str{}','lib.Low':'lib.Low{}','lib.LowP':'lib.LowP{}','lib.Deep':'lib.Deep{}','lib.Nm':'lib.Nm{}','V':'V{}'}
PV={'F':'&F{&lib.Low{}}','I':'&I{lib.Held{Decoder: lib.Said("")}}'}
out=[f'package main\n\nimport (\n\t"fmt"\n\n\t"example.com/{name}/lib"\n)\n',*[x for x in P.values() if x],'type V struct{ lib.Str }\n']; asks=[]; n=0
for (p,q),v in itertools.product(itertools.permutations(P,2),V):
    fn=lambda x: x.split('.')[-1]
    if len({fn(p),fn(q),fn(v)})<3: continue
    for order in range(3):
        n+=1
        if n%parts!=part: continue
        e=[('*'+p,PV.get(p,'&'+p+'{}')),('*'+q,PV.get(q,'&'+q+'{}'))]; e.insert(order,(v,V[v])); t=f't{n}'
        out.append(f'type {t} struct {{ {"; ".join(x for x,_ in e)} }}'); lit=f'{t}{{{", ".join(x for _,x in e)}}}'
        for m,i in(('Dec','lib.Decoder'),('Name','lib.Name')): asks+=[(f'{t} {p} {q} {v} {order} {m} var',f'func() string {{ var i {i} = {lit}; return i.{m}() }}()'),(f'{t} {p} {q} {v} {order} {m} varp',f'func() string {{ var i {i} = &{lit}; return i.{m}() }}()'),(f'{t} {p} {q} {v} {order} {m} any',f'func() string {{ i, ok := any({lit}).({i}); if !ok {{ return "no" }}; return i.{m}() }}()')]
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); open(name+'/lib/lib.go','w').write(LIB); keep=list(enumerate(asks))
for _ in range(6):
    s='\n'.join(out)+'\n\n'; base=s.count('\n'); s+=''.join(f'func q{i}() string {{ return {x} }} // {h}\n' for i,(h,x) in keep)+'\nfunc main() {\n'+''.join(f'\tfmt.Println("q{i}", q{i}())\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:500])
    keep=k
print(name,len(keep),'questions of',n,'structs in all')
