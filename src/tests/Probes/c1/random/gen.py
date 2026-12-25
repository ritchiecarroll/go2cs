# gen.py SEED UNITS OUTDIR MODNAME [only,units] : a random Go program. Each unit has its own types (some in package lib) and one function;
# every value is printed through fmt and through dump (reflect), so a program is compared with Go line by line, "uN:" first.
import random,sys,os
seed,units,out,mod=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3],sys.argv[4]
only=set(map(int,sys.argv[5].split(','))) if len(sys.argv)>5 else None
INTS=['int','int8','int16','int32','int64','uint','uint8','uint16','uint32','uint64','uintptr']
class T:
    # k: basic named arr slice map ptr struct any func chan ; name for basics
    def __init__(s,k,**a): s.k=k; s.__dict__.update(a)
    def u(s):
        t=s
        while t.k=='named': t=t.base
        return t
class Gen:
    def __init__(g,r,n): g.r=r; g.n=n; g.decl=[]; g.lib=[]; g.named=[]; g.c=0; g.body=[]; g.usesLib=False; g.v=0; g.funcs=[]
    def nm(g,p): g.c+=1; return f'{p}{g.n}_{g.c}'
    def basic(g,cmp=True): return T('basic',name=g.r.choice(INTS+['string']*4+['bool','float64','float32','complex128','rune','byte']+['int']*4))
    def typ(g,d,comparable=False,inlib=False):
        r=g.r; x=r.random()
        pool=[t for t in g.named if (not comparable or g.cmpb(t)) and (not inlib or t.lib)]
        if pool and x<.40: return r.choice(pool)
        if d<=0 or x<.58: return g.basic()
        ks=['arr','arr','struct'] if comparable else ['arr','arr','slice','slice','map','ptr','struct','any']
        k=r.choice(ks)
        if k=='arr': return T('arr',n=r.randint(1,3),e=g.typ(d-1,comparable,inlib))
        if k=='slice': return T('slice',e=g.typ(d-1,False,inlib))
        if k=='map': return T('map',key=g.typ(0 if r.random()<.6 else 1,True,inlib),e=g.typ(d-1,False,inlib))
        if k=='ptr':
            e=g.typ(d-1,False,inlib); return T('ptr',e=e)
        if k=='any': return T('any')
        return T('struct',f=[(f'{"ABCD"[i]}',g.typ(d-1,comparable,inlib),False) for i in range(r.randint(1,3))])
    def cmpb(g,t):
        t=t.u()
        if t.k=='basic': return True
        if t.k=='arr': return g.cmpb(t.e)
        if t.k=='struct': return all(g.cmpb(f[1]) for f in t.f)
        return False
    def flt(g,t):  # holds a float key trouble? none generated as NaN
        return False
    def s(g,t,lib=False):
        if t.k=='basic': return t.name
        if t.k=='named':
            a=f'[{", ".join(g.s(x,lib) for x in t.args)}]' if t.args else ''
            if t.lib and not lib: g.usesLib=True; return 'lib.'+t.name+a
            return t.name+a
        if t.k=='arr': return f'[{t.n}]{g.s(t.e,lib)}'
        if t.k=='slice': return '[]'+g.s(t.e,lib)
        if t.k=='map': return f'map[{g.s(t.key,lib)}]{g.s(t.e,lib)}'
        if t.k=='ptr': return '*'+g.s(t.e,lib)
        if t.k=='any': return 'any'
        if t.k=='chan': return 'chan '+g.s(t.e,lib)
        if t.k=='struct': return 'struct { '+'; '.join((g.s(f[1],lib) if f[2] else f'{f[0]} {g.s(f[1],lib)}') for f in t.f)+' }'
    def declare(g):
        r=g.r; lib=r.random()<.35; x=r.random(); nm=g.nm('T')
        base=None
        same=[t for t in g.named if (not lib or t.lib)]
        if same and x<.22: base=r.choice(same)      # defined over a defined type
        elif x<.62:                                  # struct, maybe with embedding
            fs=[]; emb=[t for t in same if t.base.k!='ptr' and t.u().k not in('ptr','any')]; used=set()
            if emb and r.random()<.55:
                e=r.choice(emb); 
                if r.random()<.25: fs.append((e.name,T('ptr',e=e),True))
                else: fs.append((e.name,e,True))
            for i in range(r.randint(1,3)): fs.append((r.choice('ABCDEF')+str(i),g.typ(2,r.random()<.4,lib),False))
            base=T('struct',f=fs)
        else:
            base=g.typ(2,r.random()<.4,lib)
            if base.k in('ptr','any'): base=T('arr',n=2,e=g.basic())
        t=T('named',name=nm,base=base,lib=lib,args=None,m=[])
        L=g.lib if lib else g.decl
        L.append(f'type {nm} {g.s(base,lib)}')
        g.named.append(t)
        if r.random()<.65: # a value method and a pointer method
            f=r.choice(['Show','Name','Kind']); 
            L.append(f'func (x {nm}) {f}{nm}(k int) string {{ return fmt.Sprintf("{f}.%d.%d", k, size(x)) }}')
            t.m.append((f+nm,'v'))
            st=g.poke('x',T('ptr',e=t),lib,deref=True)
            if st: L.append(f'func (x *{nm}) Set{nm}(k int) int {{ {st}; return k }}'); t.m.append(('Set'+nm,'p'))
        return t
    def lit(g,t,d=3):
        r=g.r; u=t.u(); s=g.s(t)
        if u.k=='basic':
            n=u.name
            if n=='string': v='"'+r.choice(['','a','bc','héy','x\\ty','世','q%d'])+'"'
            elif n=='bool': v=r.choice(['true','false'])
            elif n in('float64','float32'): v=r.choice(['0','1.5','-2.25','1e10','0.125','3'])
            elif n=='complex128': v=r.choice(['1+2i','0','-1.5i'])
            else:
                hi={'int8':127,'uint8':255,'byte':255,'int16':32767,'uint16':65535,'int32':2**31-1,'rune':0x4e16,'uint32':2**32-1}.get(n,2**63-1); v=str(r.choice([0,1,2,3,7,hi,hi//3]))
            return v if (t.k=='basic' and n in('int','string','bool') and r.random()<.7) else f'{s}({v})'
        if u.k=='arr': return s+'{'+', '.join(g.lit(u.e,d-1) for _ in range(r.randint(0,u.n)))+'}'
        if u.k=='slice':
            if d<=0 or r.random()<.12: return f'{s}(nil)' if t.k=='named' else f'({s})(nil)'
            return s+'{'+', '.join(g.lit(u.e,d-1) for _ in range(r.randint(0,3)))+'}'
        if u.k=='map':
            if d<=0: return s+'{}'
            return s+'{'+(f'{g.keylit(u.key)}: {g.lit(u.e,d-1)}' if r.random()<.8 else '')+'}'
        if u.k=='ptr':
            if d<=0 or r.random()<.15: return f'({s})(nil)'
            return f'ptr({g.lit(u.e,d-1)})'
        if u.k=='any':
            if d<=0 or r.random()<.2: return 'any(nil)'
            return f'any({g.lit(g.typ(1),d-1)})'
        if u.k=='struct': return s+'{'+', '.join(f'{f[0]}: {g.lit(f[1],d-1)}' for f in u.f if r.random()<.85)+'}'
    def keylit(g,t):
        return g.lit(t,2)
    def poke(g,v,t,lib=False,deref=False,d=4):
        # a statement that changes the storage of v (of type t), or None
        r=g.r; u=t.u()
        if d<=0: return None
        if u.k=='ptr':
            e=u.e.u()
            if e.k=='struct': 
                q=g.poke(v,u.e,lib,False,d-1); return (f'if {v} != nil {{ {q} }}' if q and not deref else q)
            q=g.poke(f'(*{v})',u.e,lib,False,d-1); return (f'if {v} != nil {{ {q} }}' if q and not deref else q)
        if u.k=='basic':
            n=u.name; s=g.s(t,lib)
            if n=='string': return f'{v} += "+"'
            if n=='bool': return f'{v} = !{v}'
            if n in('float64','float32','complex128'): return f'{v} += 1.5'
            return r.choice([f'{v}++',f'{v} -= 3',f'{v} ^= 5',f'{v} = {v}*3 + 1',f'{v} <<= 2'])
        if u.k=='arr': return g.poke(f'{v}[{r.randrange(u.n)}]',u.e,lib,False,d-1)
        if u.k=='slice':
            q=g.poke(f'{v}[0]',u.e,lib,False,d-1); return f'if len({v}) > 0 {{ {q} }}' if q else None
        if u.k=='map': return f'for k := range {v} {{ delete({v}, k) }}'
        if u.k=='struct':
            f=r.choice(u.f); return g.poke(f'{v}.{f[0]}',f[1],lib,False,d-1)
        if u.k=='any': return f'{v} = "poked"'
    def under(g,t): return g.s(T('x') if 0 else t)
    def same(g,a,b):
        # identical underlying types, by text
        return g.s(a.u())==g.s(b.u())
    def unit(g):
        r=g.r
        for _ in range(r.randint(2,5)): g.declare()
        b=g.body; vs=[]
        P=lambda *a: b.append(f'p({g.n}, {", ".join(a)})')
        def new(t,e):
            g.v+=1; v=f'v{g.v}'; b.append(f'{v} := {e}'); b.append(f'_ = {v}'); vs.append((v,t)); return v
        ty=lambda: r.choice(g.named) if r.random()<.7 else g.typ(2)
        for _ in range(3): 
            t=ty(); u=t.u()
            if u.k=='any': continue
            v=new(t,g.lit(t)); P(v)
        if not vs: vs.append(('0',T('basic',name='int')))
        for _ in range(r.randint(6,12)):
            v,t=r.choice(vs); s=g.s(t); op=r.choice(['copy','call','iface','chan','map','closure','defer','conv','conv','conv','meth','meth','mval','gen','gen','sw','ptr','slice','range','eq','anon','refl','ret','nest'])
            if v=='0': break
            q=lambda x: g.poke(x,t)
            if op=='copy': w=new(t,v); k=q(w); k and b.append(k); P(v,w)
            elif op=='call': k=q('x'); b.append(f'func(x {s}) {{ {k or "_ = x"}; p({g.n}, x) }}({v})'); P(v)
            elif op=='iface':
                g.v+=1; i=f'i{g.v}'; b.append(f'var {i} any = {v}'); k=q(v); k and b.append(k); P(i,v); b.append(f'if y, ok := {i}.({s}); ok {{ p({g.n}, y, ok) }}')
            elif op=='chan':
                g.v+=1; c=f'c{g.v}'; b.append(f'{c} := make(chan {s}, 2)'); b.append(f'{c} <- {v}'); k=q(v); k and b.append(k); P(f'<-{c}',v)
            elif op=='map':
                g.v+=1; c=f'm{g.v}'; b.append(f'{c} := map[string]{s}{{"k": {v}}}'); k=q(v); k and b.append(k); P(f'{c}["k"]',f'{c}["none"]',v)
                if g.cmpb(t): b.append(f'n{g.v} := map[{s}]int{{{v}: 1}}'); b.append(f'n{g.v}[{v}]++'); P(f'n{g.v}[{v}]',f'len(n{g.v})')
            elif op=='closure':
                k=q(v); g.v+=1; b.append(f'f{g.v} := func() {s} {{ {k or "_ = 0"}; return {v} }}'); P(f'f{g.v}()',v); P(f'f{g.v}()')
            elif op=='defer': k=q(v); b.append(f'func() {{ defer p({g.n}, "deferred", {v}); {k or "_ = 0"} }}()'); P(v)
            elif op=='conv':
                c=[x for x in g.named if g.same(x,t) and x is not t]
                if t.k=='named': c.append(t.base)
                # a struct type from another package with a literal inside keeps identity: underlying text decides
                c=[x for x in c if x.k in('named','arr','slice','map','struct','basic')]
                if c:
                    x=r.choice(c); xs=g.s(x); e=f'({xs})({v})'; w=new(x,e); k=g.poke(w,x); k and b.append(k); P(v,w)
                    if r.random()<.5: P(f'({s})(({xs})({v}))')
                elif t.u().k=='basic' and t.u().name in INTS: P(f'{r.choice(INTS)}({v})',f'float64({v})')
            elif op in('meth','mval') and t.k=='named' and t.m:
                m,w=r.choice(t.m)
                if op=='meth':
                    if w=='v': P(f'{v}.{m}(1)',f'({s}).{m}({v}, 2)',f'(&{v}).{m}(3)')
                    else: P(f'{v}.{m}(1)',v); P(f'(*{s}).{m}(&{v}, 2)',v)
                else:
                    g.v+=1; b.append(f'f{g.v} := {v}.{m}'); k=q(v); k and b.append(k); P(f'f{g.v}(7)',v)
            elif op=='meth' or op=='mval':
                # promoted through an embedded field
                u=t.u()
                if u.k=='struct':
                    for f in u.f:
                        if f[2] and f[1].k=='named' and f[1].m: m,w=f[1].m[0]; P(f'{v}.{m}(4)',v); break
            elif op=='gen':
                f=r.choice(['id','twice','box','first','ptrgo'])
                if f=='id': P(f'id({v})')
                elif f=='twice': k=q('x'); P(f'twice({v}, func(x {s}) {s} {{ {k or "_ = x"}; return x }})',v)
                elif f=='box': g.v+=1; b.append(f'b{g.v} := Box[{s}]{{V: {v}}}'); b.append(f'e{g.v} := b{g.v}'); k=q(f'e{g.v}.V'); k and b.append(k); P(f'b{g.v}.Get()',f'e{g.v}.Get()',f'b{g.v}')
                elif f=='first': P(f'first([]{s}{{{v}, {v}}})',f'first([]{s}(nil))')
                else: P(f'*ptr({v})',f'List[{s}]{{{v}}}.Len()')
            elif op=='sw':
                cs=[]; seen=set()
                for x in [t]+r.sample(g.named,min(2,len(g.named)))+[T('basic',name='int'),T('basic',name='string')]:
                    xs=g.s(x)
                    if xs not in seen: seen.add(xs); cs.append(f'case {xs}: p({g.n}, "{len(cs)}", y)')
                b.append(f'switch y := any({v}).(type) {{\n'+'\n'.join(cs)+f'\ndefault: p({g.n}, "none", y) }}')
            elif op=='ptr': g.v+=1; b.append(f'q{g.v} := &{v}'); k=g.poke(f'q{g.v}',T('ptr',e=t)); k and b.append(k); b.append(f'r{g.v} := *q{g.v}'); k=q(f'r{g.v}'); k and b.append(k); P(v,f'r{g.v}')
            elif op=='slice': g.v+=1; b.append(f'l{g.v} := append([]{s}{{}}, {v}, {v})'); k=q(f'l{g.v}[1]'); k and b.append(k); b.append(f'l{g.v} = append(l{g.v}[:1:1], l{g.v}[1])'); P(f'l{g.v}',v)
            elif op=='range':
                k=q('x'); b.append(f'for i, x := range [2]{s}{{{v}, {v}}} {{ {k or "_ = x"}; p({g.n}, i, x) }}'); P(v)
            elif op=='eq':
                if g.cmpb(t): w=new(t,v); P(f'{v} == {w}'); k=q(w); k and b.append(k); P(f'{v} == {w}',f'any({v}) == any({w})',f'{v} != {w}')
                else: P(f'reflect.DeepEqual({v}, {v})')
            elif op=='anon': g.v+=1; b.append(f'a{g.v} := struct{{ X {s}; N int }}{{{v}, 3}}'); b.append(f'z{g.v} := a{g.v}'); k=q(f'z{g.v}.X'); k and b.append(k); P(f'a{g.v}',f'z{g.v}')
            elif op=='refl':
                b.append(f'{{ rv := reflect.ValueOf(&{v}).Elem(); rn := reflect.New(rv.Type()).Elem(); rn.Set(rv)'); k=q(v); k and b.append(k); b.append(f'p({g.n}, rn.Interface(), rv.Interface(), rv.Kind(), rv.Type().String(), rv.Type().NumMethod()) }}')
            elif op=='ret': k=q('x'); b.append(f'func() {{ x, y := func(x {s}) (r {s}, s string) {{ defer func() {{ r = x }}(); {k or "_ = x"}; return x, "r" }}({v}); p({g.n}, x, y) }}()'); P(v)
            elif op=='nest':
                g.v+=1; b.append(f'h{g.v} := [2][]{s}{{{{{v}}}, nil}}'); b.append(f'j{g.v} := h{g.v}'); k=q(f'j{g.v}[0][0]'); k and b.append(k); P(f'h{g.v}',f'j{g.v}')
        return f'func unit{g.n}() {{\n\tdefer func() {{ if e := recover(); e != nil {{ fmt.Println("u{g.n}: panic", e) }} }}()\n\t'+'\n\t'.join(b)+'\n}\n'
SIZE='''func size(x any) int {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Struct:
		return v.NumField()
	case reflect.Array, reflect.Slice, reflect.Map, reflect.String:
		return v.Len()
	}
	return -1
}
'''
HELP='''
type Box[E any] struct{ V E }

func (b Box[E]) Get() E { return b.V }

type List[E any] []E

func (l List[E]) Len() int { return len(l) }

func id[E any](x E) E { return x }

func ptr[E any](x E) *E { return &x }

func twice[E any](x E, f func(E) E) E { return f(f(x)) }

func first[S ~[]E, E any](s S) (e E) {
	if len(s) > 0 {
		e = s[0]
	}
	return
}

func dump(v reflect.Value, d int) string {
	if d > 8 {
		return "..."
	}
	if !v.IsValid() {
		return "nil"
	}
	t := v.Type().String()
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return t + "(nil)"
		}
		return "&" + dump(v.Elem(), d+1)
	case reflect.Interface:
		return "i:" + dump(v.Elem(), d+1)
	case reflect.Struct:
		s := t + "{"
		for i := 0; i < v.NumField(); i++ {
			s += v.Type().Field(i).Name + "=" + dump(v.Field(i), d+1) + ";"
		}
		return s + "}"
	case reflect.Array, reflect.Slice:
		s := t + "["
		if v.Kind() == reflect.Slice && v.IsNil() {
			return t + "(nil)"
		}
		for i := 0; i < v.Len(); i++ {
			s += dump(v.Index(i), d+1) + ","
		}
		return s + "]"
	case reflect.Map:
		var ks []string
		for _, k := range v.MapKeys() {
			ks = append(ks, dump(k, d+1)+":"+dump(v.MapIndex(k), d+1))
		}
		sort.Strings(ks)
		return t + "{" + strings.Join(ks, ",") + "}"
	}
	return fmt.Sprintf("%s(%v)", t, v)
}

func hasPtr(v reflect.Value, d int) bool {
	if !v.IsValid() || d > 8 {
		return false
	}
	switch v.Kind() {
	case reflect.Pointer:
		return true
	case reflect.Interface:
		return hasPtr(v.Elem(), d+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if hasPtr(v.Field(i), d+1) {
				return true
			}
		}
	case reflect.Array, reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			if hasPtr(v.Index(i), d+1) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			if hasPtr(k, d+1) || hasPtr(v.MapIndex(k), d+1) {
				return true
			}
		}
	}
	return false
}

func p(n int, args ...any) {
	s := fmt.Sprintf("u%d:", n)
	for _, a := range args {
		v := reflect.ValueOf(a)
		s += " | " + dump(v, 0)
		if !hasPtr(v, 0) {
			s += fmt.Sprintf(" %v %+v %#v", a, a, a)
		}
	}
	fmt.Println(strings.ReplaceAll(s, "\\n", "\\\\n"))
}
'''
root=random.Random(seed); lib=[]; main=[]; use=False; called=[]
for n in range(units):
    g=Gen(random.Random(root.getrandbits(64)),n); f=g.unit()
    if only is not None and n not in only: continue
    lib+=g.lib; main+=g.decl+[f]; use=use or g.usesLib or 'lib.' in f or any('lib.' in x for x in g.decl); called.append(n)
os.makedirs(out+'/lib',exist_ok=True)
open(out+'/go.mod','w').write(f'module {mod}\n\ngo 1.23\n')
open(out+'/lib/lib.go','w').write('package lib\n\nimport (\n\t"fmt"\n\t"reflect"\n)\n\nvar _ = fmt.Sprint\n\n'+SIZE+'\n'+'\n\n'.join(lib)+'\n')
open(out+'/main.go','w').write('package main\n\nimport (\n\t"fmt"\n\t"reflect"\n\t"sort"\n\t"strings"\n'+(f'\n\t"{mod}/lib"\n' if use else '')+')\n\n'+SIZE+HELP+'\n'+'\n\n'.join(main)+'\nfunc main() {\n'+''.join(f'\tunit{n}()\n' for n in called)+'}\n')
