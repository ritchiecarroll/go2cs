# ms.py SEED UNITS OUTDIR MODNAME [only,units] : random method sets, func types and what reflect says of them. Lines begin "uN:".
import random,sys,os
seed,units,out,mod=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3],sys.argv[4]
only=set(map(int,sys.argv[5].split(','))) if len(sys.argv)>5 else None
class Ty: pass
class G:
    def __init__(g,r,n): g.r=r; g.n=n; g.c=0; g.T=[]; g.I=[]; g.main=[]; g.lib=[]; g.b=[]; g.sigs={}; g.v=0; g.rare=r.random()<.15
    def nm(g): g.c+=1; return f'T{g.n}_{g.c}'
    # signature atoms: (text in package p, literal). Named ones only where visible
    def atom(g,lib,d=2):
        r=g.r; x=r.random()
        if g.rare and x<.05: a='struct{ X%d int }'%g.n; return (a,lambda q:a+'{3}')
        if x<.62:
            return r.choice([('int',lambda q:str(r.randint(0,9))),('string',lambda q:r.choice(['"a"','"b"','""'])),('bool',lambda q:'true'),('error',lambda q:'nil'),
             ('[]int',lambda q:'[]int{1, 2}'),('[]string',lambda q:'nil'),('map[string]int',lambda q:'map[string]int{"k": 1}'),('any',lambda q:r.choice(['5','"s"','nil'])),('byte',lambda q:'7'),
             ('float64',lambda q:'1.5'),('*int',lambda q:'new(int)'),('rune',lambda q:"'x'"),('fmt.Stringer',lambda q:'nil')][0 if g.rare else 7:] if r.random()<.35 else [('int',lambda q:str(r.randint(0,9))),('string',lambda q:r.choice(['"a"','"b"','""'])),('bool',lambda q:'true'),('error',lambda q:'nil'),('[]int',lambda q:'[]int{1, 2}'),('[]string',lambda q:'nil')])
        if x<.72: 
            e=r.choice(['int','string']); k=r.choice(['chan ','<-chan ','chan<- ']); return (k+e,lambda q:'nil')
        if x<.76: n=r.randint(1,3); return (f'[{n}]int',lambda q:f'[{n}]int{{4}}')
        if x<.86 and d>0:
            ps=[g.atom(lib,d-1)[0] for _ in range(r.randint(0,2))]; rs=[g.atom(lib,d-1)[0] for _ in range(r.randint(0,2))]
            t='func('+', '.join(ps)+')'+(' '+rs[0] if len(rs)==1 else ' ('+', '.join(rs)+')' if rs else ''); return (t,lambda q:'nil')
        c=[t for t in g.T if (t.lib or not lib) and t.kind=='struct']
        if c:
            t=r.choice(c); return ('@'+t.name+('!' if t.lib else ''),lambda q:g.q(t,q)+'{}')
        return ('int',lambda q:'6')
    def q(g,t,lib): return ('lib.' if t.lib and not lib else '')+t.name
    def tx(g,s,lib):
        import re
        return re.sub(r'@(\w+)(!?)',lambda m:('lib.' if m[2] and not lib else '')+m[1],s)
    def sig(g,name,lib):
        # one name has mostly one signature in a unit, so that interfaces are met
        r=g.r; key=(name,lib)
        for k in ((name,True),(name,False)) if not lib else ((name,True),):
            if k in g.sigs and r.random()<.8: return g.sigs[k]
        ps=[g.atom(lib) for _ in range(r.randint(0,3))]; vd=r.random()<.15
        rs=[g.atom(lib) for _ in range(r.randint(0,2))]
        s=(ps,vd and r.choice(['int','string','any']) or None,rs); g.sigs[key]=s; return s
    def ps(g,s,lib,names=False):
        p=[g.tx(a[0],lib) for a in s[0]]+(['...'+s[1]] if s[1] else [])
        if names: p=[f'a{i} {x}' for i,x in enumerate(p)]
        rs=[g.tx(a[0],lib) for a in s[2]]
        return '('+', '.join(p)+')'+(' '+rs[0] if len(rs)==1 else ' ('+', '.join(rs)+')' if rs else '')
    def args(g,s,lib): 
        a=[x[1](lib) for x in s[0]]
        if s[1]: a+=[{'int':'8','string':'"v"','any':'nil'}[s[1]] for _ in range(g.r.randint(0,2))]
        return a
    def declare(g):
        r=g.r; t=Ty(); t.lib=r.random()<.35; t.name=g.nm(); t.own={}; t.emb=[]; t.low=set(); L=g.lib if t.lib else g.main
        t.kind=r.choice(['struct']*7+['int','slice','map','func'])
        if t.kind=='struct':
            c=[x for x in g.T if (x.lib or not t.lib) and (x.kind!='func' or g.rare)]; fs=[]
            for x in r.sample(c,min(len(c),r.choice([0,1,1,1,2,2,3]))):
                p=x.kind!='iface' and r.random()<.35; t.emb.append((x,p)); fs.append(('*' if p else '')+g.q(x,t.lib))
            c=[x for x in g.I if x.lib or not t.lib]
            if c and r.random()<.3: x=r.choice(c); t.emb.append((x,False)); fs.append(g.q(x,t.lib))
            fs.append(f'N{g.c} int'); t.fld=f'N{g.c}'
            if r.random()<.15: f=r.choice('ABCDE'); fs.append(f'{f} string'); t.shadow=f
            else: t.shadow=None
            L.append(f'type {t.name} struct {{\n\t'+'\n\t'.join(fs)+'\n}')
        else: t.shadow=None; L.append(f'type {t.name} '+{'int':'int','slice':'[]string','map':'map[string]int','func':'func(int) string'}[t.kind])
        for m in r.sample('ABCDE',r.choice([0,1,2,2,3])):
            if m==t.shadow: continue
            s=g.sig(m,t.lib); ptr=r.random()<.45 and (t.kind!='func' or g.rare); t.own[m]=(s,ptr); body=g.body(t,m,s,ptr); L.append(f'func (x {"*" if ptr else ""}{t.name}) {m}{g.ps(s,t.lib,True)} {{\n{body}\n}}')
        if r.random()<.3: # an unexported method, of the same name in both packages
            t.low.add('low'); L.append(f'func (x {t.name}) low() string {{ return "{t.name}.low" }}')
        g.T.append(t); return t
    def body(g,t,m,s,ptr):
        o=[]; st={'struct':f'x.{t.fld}' if t.kind=='struct' else '','int':'int(x)','slice':'len(x)','map':'len(x)','func':'x == nil'}[t.kind]
        if ptr: st={'struct':st,'int':'int(*x)','slice':'len(*x)','map':'len(*x)','func':'*x == nil'}[t.kind]
        k=len(s[0])+(1 if s[1] else 0)
        o.append(f'\tfmt.Println("u{g.n}:   {t.name}.{m}", {st}'+''.join(f', show(a{i})' for i in range(k))+')')
        if ptr: o.append({'struct':f'\tx.{t.fld}++' if t.kind=='struct' else '','int':'\t*x++','slice':'\t*x = append(*x, "p")','map':'\t*x = map[string]int{"p": 1}','func':'\t*x = nil'}[t.kind])
        elif t.kind=='struct': o.append(f'\tx.{t.fld} += 100')
        if s[2]: o.append('\treturn '+', '.join(a[1](t.lib) for a in s[2]))
        return '\n'.join(o)
    def iface(g):
        r=g.r; t=Ty(); t.kind='iface'; t.lib=r.random()<.35; t.name=g.nm(); t.own={}; t.emb=[]; t.shadow=None; t.low=set(); L=g.lib if t.lib else g.main; ls=[]
        for m in r.sample('ABCDE',r.choice([1,1,2,2,3])):
            s=g.sig(m,t.lib); t.own[m]=(s,False); ls.append(f'{m}{g.ps(s,t.lib)}')
        if r.random()<.15: ls.append('low() string')
        L.append(f'type {t.name} interface {{\n\t'+'\n\t'.join(ls)+'\n}'); g.I.append(t); return t
    def find(g,t,m):
        # (declaring type, sig, ptr receiver, path via pointer) at the least depth, None when absent or ambiguous
        lvl=[(t,False)]; seen=set()
        while lvl:
            hit=[]; nx=[]
            for x,p in lvl:
                if x in seen: continue
                if x.shadow==m: hit.append(None)
                elif m in x.own: hit.append((x,)+x.own[m]+(p,))
                for e,ep in x.emb: nx.append((e,p or ep))
                if any(m==e.name for e,_ in x.emb): hit.append(None)
            for x,_ in lvl: seen.add(x)
            if hit:
                return hit[0] if len(hit)==1 else None
            dup={}; 
            for e in nx: dup.setdefault(e[0],[]).append(e)
            lvl=[e for e in nx]
        return None
    def value(g,t,d=0):
        q=g.q(t,False)
        if t.kind=='int': return f'{q}({g.r.randint(1,9)})'
        if t.kind=='slice': return q+'{"z"}'
        if t.kind=='map': return q+'{"q": 1}'
        if t.kind=='func': return f'{q}(nil)'
        fs=[]
        for e,p in t.emb:
            if e.kind=='iface':
                c=[x for x in g.T if all((lambda f:f and g.ps(f[1],False)==g.ps(s,False) and True)(g.find(x,m)) for m,(s,_) in e.own.items()) and not e.lowm]
                if c and d<3 and g.r.random()<.8:
                    x=g.r.choice(c)
                    if x is not t: fs.append(f'{e.name}: ptr({g.value(x,d+1)})')
            else: 
                v=g.value(e,d+1); fs.append(f'{e.name}: '+(f'ptr({v})' if p else v))
        fs.append(f'{t.fld}: {g.r.randint(1,50)}'); return q+'{'+', '.join(fs)+'}'
    def unit(g):
        r=g.r
        for i in range(r.randint(4,8)): (g.iface if i and r.random()<.35 else g.declare)()
        if not g.I: g.iface()
        for i in g.I: i.lowm=any(l.strip()=='low() string' for x in (g.main+g.lib) if x.startswith(f'type {i.name} ') for l in x.split('\n'))
        b=g.b; n=g.n; on={k for k in ('info','has','call','value','expr','pexpr','rcall','impl','as','low','sw','ft','field','make','conv','fsw') if r.random()<.4}
        gv=r.random()<.75
        def P(s,k=None):
            if k is None or k in on: b.append(s)
        for t in r.sample(g.T,min(3,len(g.T))):
            g.v+=1; v=f'v{g.v}'; q=g.q(t,False); val=g.value(t); (g.main.append(f'var {v}_{n} {q}'),P(f'{v}_{n} = {val}')) if gv else (P(f'{v} := {val}'),P(f'_ = {v}')); v=f'{v}_{n}' if gv else v
            P(f'info({n}, {v}); info({n}, &{v})','info')
            for m in 'ABCDE':
                f=g.find(t,m)
                P(f'has({n}, {v}, "{m}"); has({n}, &{v}, "{m}")','has')
                if not f: continue
                x,s,ptr,viap=f; a=', '.join(g.args(s,False)); k=len(s[2]); tm=lambda c:(f'show{k}({n}, "{m}")({c})' if k else f'{c}')
                inset=not ptr or viap; T=q
                P(f'try({n}, "{v}.{m}", func() {{ {self_(k,n,c_(v,m,a))} }})','call')
                y=r.random()
                if y<.4: P(f'try({n}, "{v}.{m} value", func() {{ f := {v}.{m}; {v+"."+t.fld+" += 1000; " if t.kind=="struct" else ""}{self_(k,n,"f("+a+")")}; typ({n}, f) }})','value')
                if x.kind!='iface' or True:
                    if y>.3 and inset: P(f'try({n}, "{q}.{m} expr", func() {{ f := {q}.{m}; {self_(k,n,"f("+v+(", "+a if a else "")+")")}; typ({n}, f); same({n}, f, reflect.TypeOf({v}), "{m}") }})','expr')
                    if y>.5: P(f'try({n}, "(*{q}).{m} expr", func() {{ f := (*{q}).{m}; {self_(k,n,"f(&"+v+(", "+a if a else "")+")")}; typ({n}, f); same({n}, f, reflect.TypeOf(&{v}), "{m}") }})','pexpr')
                if y<.6:
                    ra=', '.join('arg['+z[0]+']('+z[1]+')' for z in zip([g.tx(w[0],False) for w in s[0]]+([s[1]]*9 if s[1] else []),g.args(s,False)))
                    for w in ((v,'&'+v) if inset else ('&'+v,)):
                        P(f'call({n}, {w}, "{m}", {ra})' if ra else f'call({n}, {w}, "{m}")','rcall')
            for i in r.sample(g.I,min(2,len(g.I))):
                iq=g.q(i,False); it=f'reflect.TypeFor[{iq}]()'
                P(f'fmt.Println("u{n}: impl {i.name}", reflect.TypeOf({v}).Implements({it}), reflect.TypeOf(&{v}).Implements({it}), reflect.TypeOf(&{v}).AssignableTo({it}))','impl')
                for w in (v,'&'+v):
                    m=r.choice(list(i.own)); s=i.own[m][0]; a=', '.join(g.args(s,False)); k=len(s[2])
                    P(f'try({n}, "as {i.name} {w[:1]}", func() {{ if i, ok := any({w}).({iq}); ok {{ {self_(k,n,c_("i",m,a))}; f := i.{m}; {self_(k,n,"f("+a+")")}; typ({n}, f) }} else {{ fmt.Println("u{n}: not {i.name}") }} }})','as')
            P(f'low({n}, {v}); low({n}, &{v})','low')
            cs=[g.q(i,False) for i in g.I]; P(f'switch any(&{v}).(type) {{\n'+'\n'.join(f'case {c}: fmt.Println("u{n}: case {c}")' for c in cs)+f'\ndefault: fmt.Println("u{n}: case none") }}','sw')
        # func types
        for _ in range(r.randint(2,4) if 'ft' in on else 0):
            s=g.sig(r.choice('ABCDE')+'f',False); ty='func'+g.ps(s,False); k=len(s[2]); g.v+=1; f=f'f{g.v}'; nm=g.nm(); g.main.append(f'type {nm} {ty}'); g.main.append(f'func (f {nm}) Run() string {{ return fmt.Sprint(f == nil) }}')
            np=len(s[0])+(1 if s[1] else 0)
            ps=', '.join(f'a{i} {g.tx(x[0],False)}' for i,x in enumerate(s[0]))+((', ' if s[0] else '')+f'a{len(s[0])} ...{s[1]}' if s[1] else '')
            res=g.ps(((),None,s[2]),False)[2:]
            P(f'{f} := func({ps}){res} {{ fmt.Println("u{n}:   {f}"'+''.join(f', show(a{i})' for i in range(np))+')'+(f'; return {", ".join(x[1](False) for x in s[2])}' if s[2] else '')+' }')
            a=', '.join(g.args(s,False))
            P(self_(k,n,f'{f}({a})')); P(f'ftype({n}, {f}, {nm}({f}))'); P(f'fmt.Println("u{n}:", {nm}({f}).Run(), {nm}(nil).Run())')
            P(f'ftype({n}, ({ty})(nil), {nm}(nil))'); P(f'try({n}, "conv", func() {{ g := reflect.ValueOf({f}).Convert(reflect.TypeFor[{nm}]()).Interface().({nm}); {self_(k,n,"g("+a+")")} }})','conv')
            P(f'try({n}, "field", func() {{ var x struct {{ F {ty}; G {nm} }}; e := reflect.ValueOf(&x).Elem(); e.Field(0).Set(reflect.ValueOf({f})); e.Field(1).Set(reflect.ValueOf({f})); {self_(k,n,"x.F("+a+")")}; {self_(k,n,"x.G("+a+")")} }})','field')
            P(f'try({n}, "make", func() {{ h := reflect.MakeFunc(reflect.TypeOf({f}), func(a []reflect.Value) []reflect.Value {{ fmt.Println("u{n}:   made", len(a)); return zeros(reflect.TypeOf({f})) }}).Interface().({ty}); {self_(k,n,"h("+a+")")} }})','make')
            P(f'switch y := any({f}).(type) {{\ncase {nm}: fmt.Println("u{n}: named", y != nil)\ncase {ty}: fmt.Println("u{n}: plain", y != nil) }}','fsw')
        return f'func unit{n}() {{\n\tdefer func() {{ if e := recover(); e != nil {{ fmt.Println("u{n}: panic", e) }} }}()\n\t'+'\n\t'.join(b)+'\n}\n'
def c_(v,m,a): return f'{v}.{m}({a})'
def self_(k,n,c):
    if not k: return c
    vs=', '.join('r%d'%i for i in range(k)); return f'{{ {vs} := {c}; fmt.Println("u{n}:   ="'+''.join(f', show(r{i})' for i in range(k))+') }'
SHOW='''func show(x any) string {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Invalid:
		return "nil"
	case reflect.Func, reflect.Chan, reflect.Pointer:
		return fmt.Sprint(v.Kind(), v.IsNil())
	case reflect.Struct:
		return fmt.Sprint(v.Kind(), v.NumField())
	}
	return fmt.Sprintf("%v", x)
}
'''
HELP='''
func arg[T any](x T) T { return x }

func ptr[T any](x T) *T { return &x }

func try(n int, what string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 60 {
				s = s[:60]
			}
			fmt.Printf("u%d: %s panics %s\\n", n, what, s)
		}
	}()
	fmt.Printf("u%d: %s\\n", n, what)
	f()
}

func info(n int, x any) {
	t := reflect.TypeOf(x)
	fmt.Printf("u%d: %v %v methods %d fields", n, t, t.Kind(), t.NumMethod())
	if t.Kind() == reflect.Struct {
		for i := range t.NumField() {
			f := t.Field(i)
			fmt.Print(" ", f.Name, ":", f.Type, ":", f.Anonymous, ":", f.IsExported())
		}
	}
	fmt.Println()
	for i := range t.NumMethod() {
		m := t.Method(i)
		fmt.Printf("u%d:  %d %s %v %v %d %d\\n", n, m.Index, m.Name, m.Type, m.Type.IsVariadic(), m.Type.NumIn(), m.Type.NumOut())
		if n%10 == 0 {
			fmt.Printf("u%d:  bound %v\\n", n, reflect.ValueOf(x).Method(i).Type())
		}
	}
}

func has(n int, x any, m string) {
	_, ok := reflect.TypeOf(x).MethodByName(m)
	fmt.Println(fmt.Sprintf("u%d: has", n), m, ok, reflect.ValueOf(x).MethodByName(m).IsValid())
}

func typ(n int, f any) {
	t := reflect.TypeOf(f)
	fmt.Printf("u%d:   type %T %d %d %v\\n", n, f, t.NumIn(), t.NumOut(), t.IsVariadic())
}

func same(n int, f any, t reflect.Type, m string) {
	x, _ := t.MethodByName(m)
	fmt.Printf("u%d:   same %v %v\\n", n, x.Type == reflect.TypeOf(f), x.Type.AssignableTo(reflect.TypeOf(f)))
}

func call(n int, x any, m string, args ...any) {
	try(n, "call "+m, func() {
		f := reflect.ValueOf(x).MethodByName(m)
		var in []reflect.Value
		for i, a := range args {
			t := f.Type().In(min(i, f.Type().NumIn()-1))
			if f.Type().IsVariadic() && i >= f.Type().NumIn()-1 {
				t = t.Elem()
			}
			if a == nil {
				in = append(in, reflect.Zero(t))
			} else {
				in = append(in, reflect.ValueOf(a))
			}
		}
		for _, r := range f.Call(in) {
			fmt.Printf("u%d:   r %v %s\\n", n, r.Type(), show(r.Interface()))
		}
	})
}

func zeros(t reflect.Type) (r []reflect.Value) {
	for i := range t.NumOut() {
		r = append(r, reflect.Zero(t.Out(i)))
	}
	return
}

func ftype(n int, f, g any) {
	a, b := reflect.TypeOf(f), reflect.TypeOf(g)
	fmt.Printf("u%d: ftype %v %v %v %v %v %v %d", n, a, b, a == b, a.AssignableTo(b), b.AssignableTo(a), a.ConvertibleTo(b), b.NumMethod())
	for i := range a.NumIn() {
		fmt.Print(" in ", a.In(i), " ", a.In(i).Kind(), " ", a.In(i) == b.In(i))
	}
	for i := range a.NumOut() {
		fmt.Print(" out ", a.Out(i), " ", a.Out(i).Kind(), " ", a.Out(i) == b.Out(i))
	}
	m := map[reflect.Type]int{a: 1}
	m[b]++
	fmt.Println(" map", len(m), reflect.ValueOf(f).IsNil())
}

func low(n int, x any) {
	a, ok := x.(interface{ low() string })
	fmt.Print(fmt.Sprintf("u%d: low ", n), ok)
	if ok {
		try(n, "low", func() { fmt.Println(fmt.Sprintf("u%d:", n), a.low()) })
	}
	fmt.Println(fmt.Sprintf("u%d: lib low", n), lib.Low(x))
}
'''
root=random.Random(seed*7919+13); lib=[]; main=[]; called=[]
for n in range(units):
    g=G(random.Random(root.getrandbits(64)),n); f=g.unit()
    if only is not None and n not in only: continue
    lib+=g.lib; main+=g.main+[f]; called.append(n)
os.makedirs(out+'/lib',exist_ok=True)
open(out+'/go.mod','w').write(f'module {mod}\n\ngo 1.24\n')
open(out+'/lib/lib.go','w').write('package lib\n\nimport (\n\t"fmt"\n\t"reflect"\n)\n\n'+SHOW+'\nfunc Low(x any) string {\n\tif a, ok := x.(interface{ low() string }); ok {\n\t\treturn "yes " + fmt.Sprint(a != nil)\n\t}\n\treturn "no"\n}\n\n'+'\n\n'.join(lib)+'\n')
open(out+'/main.go','w').write(f'package main\n\nimport (\n\t"fmt"\n\t"reflect"\n\n\t"{mod}/lib"\n)\n\n'+SHOW+HELP+'\n'+'\n\n'.join(main)+'\nfunc main() {\n'+''.join(f'\tunit{n}()\n' for n in called)+'}\n')
