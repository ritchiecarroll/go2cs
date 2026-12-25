# namedfields.py SEED CASES NAME: structs with an ordinary field that is named as its type (`type H struct { Pos; Node Node }`), beside none, one or
# two embeds that give the same or another method; generic or not, one to three levels deep. Every method says who answered.
import os,random,re,subprocess,sys
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; plain=len(sys.argv)>4 and sys.argv[4]!='all'; hide=len(sys.argv)>5; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
LIB=['''package lib

import "fmt"

type Whoer interface{ Who() string }
type Valer interface{ Val() int }
type Both interface {
	Who() string
	Val() int
}

func Show(v Whoer) string  { return v.Who() }
func ShowV(v Valer) string { return fmt.Sprint(v.Val()) }
func ShowB(v Both) string  { return fmt.Sprint(v.Who(), v.Val()) }
func Ask(v any) string {
	s := ""
	if w, ok := v.(Whoer); ok {
		s += "W" + w.Who()
	}
	if w, ok := v.(Valer); ok {
		s += fmt.Sprint("V", w.Val())
	}
	if w, ok := v.(Both); ok {
		s += fmt.Sprint("B", w.Who(), w.Val())
	}
	return s
}
''']
TOP=['''func callW[T interface{ Who() string }](v T) string { return v.Who() }
func callB[T lib.Both](v T) string { return fmt.Sprint(v.Who(), v.Val()) }

type box[T lib.Whoer] struct{ v T }

func (b box[T]) ask() string { return b.v.Who() }

type getter[T any] interface{ Get() T }

func look(v any) string {
	s := lib.Ask(v)
	if w, ok := v.(interface{ Who() string }); ok { s += " w" + w.Who() }
	if w, ok := v.(interface{ Val() int }); ok { s += fmt.Sprint(" v", w.Val()) }
	if w, ok := v.(getter[int]); ok { s += fmt.Sprint(" gi", w.Get()) }
	if w, ok := v.(getter[string]); ok { s += fmt.Sprint(" gs", w.Get()) }
	return s
}
''']
num=[0]
def n(): num[0]+=1; return num[0]
def meth(recv,who,val,get,lab,v='x.n'):
    o=''
    if who: o+=f'func ({recv}) Who() string {{ return "{lab}/" + x.id }}\n'
    if val: o+=f'func ({recv}) Val() int {{ return {v} }}\n'
    if get: o+=f'func ({recv}) Get() {get} {{ return x.v }}\n'
    return o
uses=[]
def case(c):
    lib,top=[],[]
    # what can be a field: name, type, a value with a label. {T} is the holder's type parameter, or int
    def ms(): return pick([(1,0),(1,0),(1,1),(1,1),(0,1)])
    cand=[]
    for where,out,q in (('main',top,''),('lib',lib,'lib.')):
        up='' if where=='main' else 'l'
        a,b=ms(); out.append(f'type A{c}{up} struct {{ id string; n int }}\nfunc NewA{c}{up}(id string, n int) A{c}{up} {{ return A{c}{up}{{id, n}} }}\n'+meth(f'x A{c}{up}',a,b,'',f'A{c}{up}'))
        cand+=[(f'A{c}{up}',f'{q}A{c}{up}',lambda l,T,f=f'{q}NewA{c}{up}':f'{f}("{l}", {n()})'),(f'A{c}{up}',f'*{q}A{c}{up}',lambda l,T,f=f'{q}NewA{c}{up}':f'ptr({f}("{l}", {n()}))')]
        a,b=ms(); out.append(f'type B{c}{up} struct {{ id string; n int }}\nfunc NewB{c}{up}(id string, n int) B{c}{up} {{ return B{c}{up}{{id, n}} }}\n'+meth(f'x *B{c}{up}',a,b,'',f'B{c}{up}'))
        cand+=[(f'B{c}{up}',f'{q}B{c}{up}',lambda l,T,f=f'{q}NewB{c}{up}':f'{f}("{l}", {n()})'),(f'B{c}{up}',f'*{q}B{c}{up}',lambda l,T,f=f'{q}NewB{c}{up}':f'ptr({f}("{l}", {n()}))')]
        a,b=pick([(1,0),(1,1),(1,1),(0,1)]); body='; '.join(['Who() string']*a+['Val() int']*b)
        out.append(f'type I{c}{up} interface {{ {body} }}\n'); cand+=[(f'I{c}{up}',f'{q}I{c}{up}',lambda l,T:f'any_{c}{{"{l}", {n()}}}')]*4
        a,b=ms(); out.append(f'type G{c}{up}[T any] struct {{ id string; n int; v T }}\nfunc NewG{c}{up}[T any](id string, n int, v T) G{c}{up}[T] {{ return G{c}{up}[T]{{id, n, v}} }}\n'+meth(f'x G{c}{up}[T]',a,b,'T' if P(.6) else '',f'G{c}{up}'))
        cand+=[(f'G{c}{up}',f'{q}G{c}{up}[{{T}}]',lambda l,T,f=f'{q}NewG{c}{up}':f'{f}[{T}]("{l}", {n()}, {val(T)})')]*2+[(f'G{c}{up}',f'*{q}G{c}{up}[{{T}}]',lambda l,T,f=f'{q}NewG{c}{up}':f'ptr({f}[{T}]("{l}", {n()}, {val(T)}))')]
        body='; '.join(['Get() T']+['Who() string']*P(.8)+['Val() int']*P(.4))
        out.append(f'type K{c}{up}[T any] interface {{ {body} }}\n'); cand+=[(f'K{c}{up}',f'{q}K{c}{up}[{{T}}]',lambda l,T:f'gen_{c}[{T}]{{"{l}", {n()}, {val(T)}}}')]*3
    top.append(f'type any_{c} struct {{ id string; n int }}\n'+meth(f'x any_{c}',1,1,'',f'any{c}')+f'type gen_{c}[T any] struct {{ id string; n int; v T }}\n'+meth(f'x gen_{c}[T]',1,1,'T',f'gen{c}'))
    al=pick(cand[:0]+[x for x in cand if '{T}' not in x[1] and '*' not in x[1]]); top.append(f'type Al{c} = {al[1]}\n'); cand+=[(f'Al{c}','Al%d'%c,al[2])]*2
    if P(.6): di=pick([x for x in cand if x[0][0]=='I' and x[0][-1]!='l'] or cand[:1]); top.append(f'type De{c} {di[1]}\n') if di[0][0]=='I' else None; cand+=[(f'De{c}',f'De{c}',di[2])]*2 if di[0][0]=='I' else []
    held=[]
    def struct(sn,generic,below):
        """One level: its fields in random order, its own methods, and a constructor."""
        used,fields,vals=set(),[],[]
        T='T' if generic else pick(['int','string'])
        def add(x,emb):
            if x[0] in used: return
            used.add(x[0]); t=x[1].replace('{T}',T); lab=('e' if emb else 'f')+'.'+sn
            fields.append((x[0],t,emb)); vals.append((x[0],x[2](lab,T)))
        if below:
            bn,bg=below; bt=bn+(f'[{T}]' if bg else ''); p=P(.3)
            emb=P(.8); used.add(bn); fields.append((bn,('*' if p else '')+bt,emb)); vals.append((bn,(f'ptr(New{bn}{f"[{T}]" if bg else ""}())' if p else f'New{bn}{f"[{T}]" if bg else ""}()')))
        for _ in range(pick([0,1,1,1,2,2]) if not below else pick([0,0,0,1])): add(pick(cand),True)
        for _ in range(pick([1,1,1,2,2,3]) if not hide else pick([0,1,1,2])): add(pick(cand),False)
        if hide:
            for _ in range(pick([0,1,1,2])):                                              # an ordinary field of any name that holds a candidate
                x=pick(cand); f=pick(['held','other','Held','m']); 
                if f in used: continue
                used.add(f); fields.append((f,x[1].replace('{T}',T),False)); vals.append((f,x[2]('f.'+sn,T)))
            if P(.45):                                                                    # a field named as a method
                f,t,v=pick([('Who','int',str(n())),('Who','string','"field"'),('Val','int',str(n())),('Get','int',str(n())),('Who','func() string','func() string { return "FUNC" }')])
                if f not in used: used.add(f); fields.append((f,t,False)); vals.append((f,v))
        o=list(range(len(fields))); R.shuffle(o)
        tp,ta=('[T any]','[T]') if generic else ('','')
        top.append(f'type {sn}{tp} struct {{\n'+''.join(f'\t{fields[i][1]}\n' if fields[i][2] else f'\t{fields[i][0]} {fields[i][1]}\n' for i in o)+'\tz int\n}\n')
        top.append(f'func New{sn}{tp}() {sn}{ta} {{\n\treturn {sn}{ta}{{'+', '.join(f'{k}: {v}' for k,v in vals)+f', z: {n()}}}\n}}\n')
        if P(.15): top.append(f'func (h {pick(["","*"])}{sn}{ta}) {pick(["Who() string","Val() int"])} {{ return OWN }}\n')
        held.append((sn,generic,[f for f in fields]))
        return sn,generic
    b=struct(f'H{c}',P(.5),None)
    if P(.75): b=struct(f'L{c}',b[1] and P(.8) or P(.3),b)
    if P(.35): b=struct(f'M{c}',b[1] and P(.8) or P(.3),b)
    ifs=['interface{ Who() string }','lib.Whoer','lib.Valer','lib.Both',f'I{c}',f'lib.I{c}l',f'K{c}[%s]',f'lib.K{c}l[%s]',f'Al{c}','getter[%s]']
    for sn,g,fields in held:
        for T in (['int','string'] if g else ['']):
            t=sn+(f'[{T}]' if g else ''); mk=f'New{t}()'; TT=T or pick(['int','string'])
            U=[f'fmt.Println(ID, look({mk}))',f'x := {mk}; fmt.Println(ID, look(&x))']
            for _ in range(9 if not plain else 12):
                i=pick(ifs); i=i%TT if '%s' in i else i
                m=pick(['Who','Who','Val','Get']); r=R.random()*(.6 if plain else 1); ad=pick(['',f'x := {mk}; ']); v='&x' if ad else mk
                if r<.38: U.append(f'{ad}var i {i} = {v}; fmt.Println(ID, i.{m}())')
                elif r<.5: U.append(f'{ad}i, ok := any({v}).({i}); fmt.Println(ID, ok); if ok {{ fmt.Println(ID, i.{m}()) }}')
                elif r<.6: U.append(f'{ad}fmt.Println(ID, lib.{pick(["Show","ShowV","ShowB"])}({v}))')
                elif r<.7: U.append(f'{ad}fmt.Println(ID, {pick(["callW","callB"])}({v}))')
                elif r<.76: U.append(f'x := {mk}; fmt.Println(ID, box[{pick([t,"*"+t])}]{{{pick(["x","&x"])}}}.ask())')
                elif r<.84: U.append(f'x := {mk}; f := x.{m}; fmt.Println(ID, f())')
                elif r<.89: U.append(f'fmt.Println(ID, {pick([t+"."+m,"(*"+t+")."+m])}({pick([mk,"ptr("+mk+")"])}))')
                elif r<.95: U.append(f'{ad}s := []{i}{{{v}}}; for _, e := range s {{ fmt.Println(ID, e.{m}()) }}')
                else: f=pick(fields); U.append(f'x := {mk}; fmt.Println(ID, x.{f[0]}.{m}(), x.{m}())')
            uses.extend((c,u) for u in U)
    for i,x in enumerate(top): top[i]=re.sub(r'Who\(\) string \{ return OWN',lambda m:f'Who() string {{ return "own{n()}"',re.sub(r'Val\(\) int \{ return OWN',lambda m:f'Val() int {{ return {n()}',x))
    LIB.append('\n'.join(lib)); TOP.append('\n'.join(top))
def val(T): return {'int':str(1000+n()),'string':f'"v{n()}"','T':'*new(T)'}[T]
for c in range(N): case(c)
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); open(name+'/lib/lib.go','w').write('\n'.join(LIB))
keep=[(i,u) for i,(c,u) in enumerate(uses)]
for _ in range(12):
    s=f'package main\n\nimport (\n\t"example.com/{name}/lib"\n\t"fmt"\n)\n\nfunc ptr[T any](v T) *T {{ return &v }}\n\n'+'\n'.join(TOP)+'\n'
    base=s.count('\n')
    s+=''.join(f'func u{i}() {{ {u.replace("ID",chr(34)+f"u{i}"+chr(34))} }}\n' for i,u in keep)+'\nfunc main() {\n'+''.join(f'\tu{i}()\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s)
    said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}
    if not said: break
    k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:900])
    keep=k
