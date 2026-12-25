# gen2.py kinds EXCL OUTDIR NAME : what shares a name (types, parameters, fields, packages, case) x what it declares x how it is used
import sys,itertools; sys.path.insert(0,__import__('os').path.dirname(__import__('os').path.abspath(__file__))); from lib import *
want,ex,out,name=sys.argv[1].split(','),excluded(sys.argv[2]),sys.argv[3],sys.argv[4]
# a type's declaration by length n: (type expression, a value of T, an expression reading something of value z)
def U(d,n,E='int',z='z'):
  a=f'[{n}]{E}'
  return {
   'arr':  (a,'{T}{{{0}}}','len(%s)'),
   'sarr': (f'struct {{\n\tA {a}\n\tN int\n}}','{T}{{N: 4}}','len(%s.A)*10 + %s.N'),
   'sfld2':(f'struct {{\n\tA {a}\n\tB [{n+1}]{E}\n}}','{T}{{}}','len(%s.A)*10 + len(%s.B)'),
   'slc':  (f'[]{a}','{T}{{{{}}, {{}}}}','len(%s)*10 + len(%s[0])'),
   'mp':   (f'map[string]{a}','{T}{{"k": {{}}}}','len(%s["k"])'),
   'mpk':  (f'map[[{n}]int]{E}','{T}{{{{1}}: {0}}}','len(%s)'),
   'ptr':  (f'*{a}','{T}(new({a}))','len(%s)'),
   'fn':   (f'func() {a}','{T}(func() (r {a}) {{ return }})','len(%s())'),
   'fnp':  (f'func({a}) int','{T}(func(p {a}) int {{ return len(p) }})','%s('+a+'{})'),
   'ch':   (f'chan {a}','make({T}, {n})','cap(%s)'),
   'nest': (f'[{n}][2]{E}','{T}{{}}','len(%s)*10 + len(%s[0])'),
   'zero': (f'[0]{E}','{T}{{}}','len(%s)'),
   'sfn':  (f'struct {{\n\tF func({a}) {a}\n}}','{T}{{}}','reflect.TypeOf(%s).NumField()'),
   'anon': (f'struct {{\n\tIn struct{{ A {a} }}\n}}','{T}{{}}','len(%s.In.A)'),
  }[d]
DS=['arr','sarr','sfld2','slc','mp','mpk','ptr','fn','fnp','ch','nest','zero','sfn','anon']
CMP={'arr','sarr','sfld2','nest','zero','anon','ptr','ch'}
def val(d,n,T,E='int',zero='7'):
  t,v,rd=U(d,n,E); return v.replace('{0}',zero).replace('{a}',f'[{n}]{E}').replace('{T}',T).replace('{n}',str(n)).replace('{{','{').replace('}}','}')
def rd(d,n,z,E='int'):
  r=U(d,n,E)[2].replace('{n}',str(n)); return r.replace('%s',z)
def pv(d): return '%T' if d in ('ptr','fn','fnp','ch','sfn') else '%T %v'
chunks=[];calls=[];k=0;subs={}
def prints(I,z,d,n,E='int',tag=''):
  """uses of a value z whose type has the shared name"""
  L=[f'fmt.Printf("{I}{tag}.fmt {pv(d)}\\n", {z}'+(f', {z}' if ' ' in pv(d) else '')+')',
     f'show("{I}{tag}.read", {rd(d,n,z,E)})',
     f'step("{I}{tag}.str", func() string {{ t := reflect.TypeOf({z}); return t.String() + "," + t.Name() + "," + t.Kind().String() }})',
     f'step("{I}{tag}.lens", func() string {{ return arrays(reflect.TypeOf({z}), 0) }})']
  if d=='sfn': L.append(f'step("{I}{tag}.fld", func() string {{ return arrays(reflect.TypeOf({z}).Field(0).Type, 0) }})')
  if d in('sarr','sfld2'): L.append(f'step("{I}{tag}.fld", func() string {{ return arrays(reflect.TypeOf({z}).Field(0).Type, 0) + fmt.Sprintf("%+v", {z}) }})')
  return L
def add(kind,d,decls,uses):
  global k
  k+=1; pass
KN=['loc2','locpkg','loc3','locrec','tptype','tpfield','tpmeth','tppkg','fldtype','fldpkg','fldmeth','case','casefld','casem','case2','pkg3','pkgty','gentwo','locgen','shadow','closure','ifacem']
for kind in want:
 for d in DS:
  for n,m in ((2,3),(1,2)):
   k+=1; i=f'{KN.index(kind):02d}'; i=f'{int(i)*100+k%100:04d}' if 0 else f'{KN.index(kind)*28+DS.index(d)*2+(n==1)+1:04d}'; key=f'{i}.{kind}.{d}.{n}{m}'
   if i in ex: continue
   T=f'T{i}'; t=[f'// {key}']; us={}
   ty=lambda n,E='int',d=d: U(d,n,E)[0]
   def both(z1,z2,n1=n,n2=m):  # comparing the two types that share a name
     return [f'show("{key}.same", reflect.TypeOf({z1}) == reflect.TypeOf({z2}), any({z1}) == any({z2}))' if d in CMP else f'show("{key}.same", reflect.TypeOf({z1}) == reflect.TypeOf({z2}))']
   sw=lambda z,a,b,la,lb,tag: f'switch any({z}).(type) {{\ncase {a}:\n\tshow("{key}.sw{tag}", "{la}")\ncase {b}:\n\tshow("{key}.sw{tag}", "{lb}")\ndefault:\n\tshow("{key}.sw{tag}", "none")\n}}'
   if kind=='loc2':   # a local type of one name in two functions
     for q,l in (('a',n),('b',m)): t.append(f'func f{q}{i}() any {{\n\ttype {T} {ty(l)}\n\tz := {val(d,l,T)}\n\t'+'\n\t'.join(prints(key,'z',d,l,tag='.'+q))+f'\n\tif _, ok := any(z).({T}); ok {{\n\t\tshow("{key}.{q}.is", ok)\n\t}}\n\treturn z\n}}\n')
     us['x']=[f'p, q := fa{i}(), fb{i}()']+both('p','q')
   elif kind=='locpkg':  # beside the package's type
     t.append(f'type {T} {ty(n)}\n'); t.append(f'func fa{i}() any {{\n\tw := {val(d,n,T)}\n\ttype {T} {ty(m)}\n\tz := {val(d,m,T)}\n\t'+'\n\t'.join(prints(key,'z',d,m,tag='.l')+prints(key,'w',d,n,tag='.w'))+f'\n\t_, ok := any(w).({T})\n\tshow("{key}.is", ok)\n\treturn z\n}}\n')
     us['x']=[f'z := {val(d,n,T)}']+prints(key,'z',d,n,tag='.p')+[f'q := fa{i}()',f'_, ok := q.({T})',f'show("{key}.isp", ok, reflect.TypeOf(q) == reflect.TypeOf(z))']
   elif kind=='loc3':  # two blocks of one function, and a nested func
     us['x']=[f'var all []any',f'{{\n\ttype {T} {ty(n)}\n\tz := {val(d,n,T)}\n\t'+'\n\t'.join(prints(key,'z',d,n,tag='.b1'))+'\n\tall = append(all, z)\n}',f'{{\n\ttype {T} {ty(m)}\n\tz := {val(d,m,T)}\n\t'+'\n\t'.join(prints(key,'z',d,m,tag='.b2'))+'\n\tall = append(all, z)\n}',f'func() {{\n\ttype {T} {ty(m+1)}\n\tz := {val(d,m+1,T)}\n\t'+'\n\t'.join(prints(key,'z',d,m+1,tag='.b3'))+'\n\tall = append(all, z)\n}()',f'show("{key}.same", reflect.TypeOf(all[0]) == reflect.TypeOf(all[1]), reflect.TypeOf(all[1]) == reflect.TypeOf(all[2]))']
   elif kind=='locrec':  # local types in a method and in a function, one name, one generic function
     t.append(f'type H{i} struct{{ n int }}\n\nfunc (h H{i}) get() any {{\n\ttype {T} {ty(n)}\n\tz := {val(d,n,T)}\n\t'+'\n\t'.join(prints(key,'z',d,n,tag='.m'))+'\n\treturn z\n}\n'); t.append(f'func (h *H{i}) put() any {{\n\ttype {T} {ty(m)}\n\tz := {val(d,m,T)}\n\t'+'\n\t'.join(prints(key,'z',d,m,tag='.q'))+'\n\treturn z\n}\n')
     us['x']=[f'h := H{i}{{1}}','p, q := h.get(), h.put()']+both('p','q')
   elif kind=='locgen':  # a local type in a generic function, two instantiations
     t.append(f'func g{i}[V any](v V) any {{\n\ttype {T} struct {{\n\t\tv V\n\t\ta [{n}]V\n\t\tin {ty(m,"V").replace(chr(10),chr(10)+chr(9)*2)}\n\t}}\n\tz := {T}{{v: v}}\n\tshow("{key}.g", z.v, len(z.a))\n\treturn z\n}}\n')
     us['x']=[f'p, q, r := g{i}(1), g{i}("s"), g{i}(2)',f'show("{key}.same", reflect.TypeOf(p) == reflect.TypeOf(q), reflect.TypeOf(p) == reflect.TypeOf(r))',f'step("{key}.lens", func() string {{ return arrays(reflect.TypeOf(p).Field(1).Type, 0) + arrays(reflect.TypeOf(q).Field(2).Type, 0) }})']
   elif kind=='tptype':  # a type parameter named like the package's type
     t.append(f'type {T} {ty(n)}\n'); t.append(f'func g{i}[{T} any](v {T}, w [{m}]{T}) (r [{n}]{T}) {{\n\tr[0] = v\n\tz := struct{{ in {ty(m,T)} }}{{}}\n\tshow("{key}.g", v, w, len(w))\n\tstep("{key}.glens", func() string {{ return arrays(reflect.TypeOf(z.in), 0) }})\n\treturn r\n}}\n')
     us['x']=[f'z := {val(d,n,T)}','_ = z',f'r := g{i}(3, [{m}]int{{1}})',f'show("{key}.r", r)',f'q := g{i}(z, [{m}]{T}{{}})' if d not in('fn','fnp') else f'q := g{i}("s", [{m}]string{{}})',f'show("{key}.q", len(q))',f'fmt.Printf("{key}.qt %T\\n", q)']
   elif kind=='tpfield':  # a type parameter named like a field
     t.append(f'type S{i}[V{i} any] struct {{\n\tV{i} {ty(n,f"V{i}").replace(chr(10),chr(10)+chr(9))}\n\tb [{m}]V{i}\n}}\n'); t.append(f'func (s *S{i}[V{i}]) get(x V{i}) (V{i}, int) {{\n\ts.b[0] = x\n\treturn s.b[0], len(s.b)\n}}\n')
     us['x']=[f's := S{i}[int]{{}}',f'a, b := s.get(5)',f'show("{key}.get", a, b, s.b)',f'step("{key}.lens", func() string {{ return arrays(reflect.TypeOf(s.V{i}), 0) + arrays(reflect.TypeOf(s).Field(1).Type, 0) }})',f'fmt.Printf("{key}.t %T %T\\n", s, s.V{i})',f'u := S{i}[string]{{}}',f'show("{key}.u", reflect.TypeOf(u) == reflect.TypeOf(s), len(u.b))']
   elif kind=='tpmeth':  # a type parameter named like a method of the type and like another func
     t.append(f'type S{i}[M{i} any] struct {{\n\ta [{n}]M{i}\n\tin {ty(m,f"M{i}").replace(chr(10),chr(10)+chr(9))}\n}}\n'); t.append(f'func (s *S{i}[V]) M{i}(x V) [{n}]V {{\n\ts.a[0] = x\n\treturn s.a\n}}\n'); t.append(f'func M{i}[S{i} any](x S{i}) [{m}]S{i} {{ return [{m}]S{i}{{x}} }}\n')
     us['x']=[f's := S{i}[int]{{}}',f'show("{key}.m", s.M{i}(4), M{i}(5), M{i}("p"))',f'f := s.M{i}',f'show("{key}.v", f(6))',f'fmt.Printf("{key}.t %T %T\\n", s, s.in)',f'step("{key}.lens", func() string {{ return arrays(reflect.TypeOf(s.in), 0) }})']
   elif kind=='tppkg':  # a type parameter, a parameter and a local named like a package
     t.append(f'func g{i}[strings any](v strings, w {ty(n,"strings")}) (fmt [{m}]strings) {{\n\tfmt[0] = v\n\treturn\n}}\n'); t.append(f'func l{i}(reflect int, sort [{n}]int) [{m}]int {{\n\terrors := [{m}]int{{reflect}}\n\terrors[0] += len(sort)\n\treturn errors\n}}\n')
     us['x']=[f'show("{key}.g", g{i}(1, '+val(d,n,"("+ty(n)+")" if d in ("ptr","fn","fnp") else ty(n))+f'))',f'show("{key}.l", l{i}(2, [{n}]int{{}}))',f'sort := {val(d,n,"("+ty(n)+")" if d in ("ptr","fn","fnp") else ty(n))}',f'fmt.Printf("{key}.t {pv(d)}\\n", sort'+(', sort' if ' ' in pv(d) else '')+')']
   elif kind=='fldtype':  # a field named like its type
     t.append(f'type {T} {ty(n)}\n'); t.append(f'type S{i} struct {{\n\t{T} {T}\n\tP{i} [{m}]{T}\n\tq *{T}\n}}\n'); t.append(f'type P{i} [{m}]int\n'); t.append(f'func (s *S{i}) get({T} {T}) {T} {{\n\ts.{T} = {T}\n\treturn s.{T}\n}}\n')
     us['x']=[f'z := {val(d,n,T)}',f's := S{i}{{{T}: z}}']+prints(key,f's.{T}',d,n)+[f'show("{key}.get", {rd(d,n,f"s.get(z)")})',f'{T} := s.{T}',f'show("{key}.l", {rd(d,n,T)}, len(s.P{i}), s.q == nil, len(P{i}{{}}))',f'fmt.Printf("{key}.st %T %T\\n", s, s.P{i})']
   elif kind=='fldpkg':  # a field and a method named like a package the file uses
     t.append(f'type S{i} struct {{\n\tstrings strings.Builder\n\tfmt {ty(n).replace(chr(10),chr(10)+chr(9))}\n\treflect [{m}]int\n}}\n'); t.append(f'func (s *S{i}) errors() [{m}]int {{\n\ts.strings.WriteString(strings.Repeat("a", {m}))\n\treturn s.reflect\n}}\n')
     us['x']=[f's := S{i}{{fmt: {val(d,n,"("+ty(n)+")" if d in ("ptr","fn","fnp") else ty(n))}}}',f'show("{key}.e", s.errors(), s.strings.String(), {rd(d,n,"s.fmt")})']+prints(key,'s.fmt',d,n)
   elif kind=='fldmeth':  # a field named like a method of the embedded type
     t.append(f'type E{i} struct{{ n int }}\n\nfunc (e E{i}) X{i}() [{n}]int {{ return [{n}]int{{e.n}} }}\n\nfunc (e *E{i}) Y{i}() [{m}]int {{ return [{m}]int{{e.n}} }}\n'); t.append(f'type S{i} struct {{\n\tE{i}\n\tX{i} {ty(m).replace(chr(10),chr(10)+chr(9))}\n}}\n'); t.append(f'type R{i} struct {{\n\t*S{i}\n\tn string\n}}\n')
     us['x']=[f's := S{i}{{E{i}{{5}}, {val(d,m,"("+ty(m)+")" if d in ("ptr","fn","fnp") else ty(m))}}}',f'show("{key}.m", s.E{i}.X{i}(), s.Y{i}(), s.n, {rd(d,m,f"s.X{i}")})',f'r := R{i}{{&s, "r"}}',f'show("{key}.r", r.Y{i}(), {rd(d,m,f"r.X{i}")}, r.n, r.S{i}.n)',f'step("{key}.set", func() string {{ return fmt.Sprint(reflect.TypeOf(s).NumMethod(), reflect.TypeOf(&s).NumMethod(), reflect.TypeOf(r).NumMethod(), reflect.TypeOf(r).Method(0).Name[:1]) }})']+prints(key,f's.X{i}',d,m)
   elif kind in('case','case2'):  # types and funcs that differ only by case
     a,b=(f't{i}',f'T{i}') if kind=='case' else (f'tyPe{i}',f'tYpe{i}')
     t.append(f'type {a} {ty(n)}\n'); t.append(f'type {b} {ty(m)}\n'); t.append(f'func F{i}(p {a}) {a} {{ return p }}\n'); t.append(f'func f{i}(p {b}) {b} {{ return p }}\n'); t.append(f'var V{i} = [{n}]int{{1}}\n\nvar v{i} = [{m}]int{{2}}\n\nconst C{i}, c{i} = {n}, {m}\n')
     us['x']=[f'x, X := {val(d,n,a)}, {val(d,m,b)}',f'x, X = F{i}(x), f{i}(X)']+prints(key,'x',d,n,tag='.lo')+prints(key,'X',d,m,tag='.up')+both('x','X')+[f'show("{key}.v", V{i}, v{i}, C{i}, c{i}, [C{i}]int{{}}, [c{i}]int{{}})',sw('X',a,b,'lower','upper','X'),sw('x',a,b,'lower','upper','x')]
   elif kind=='casefld':  # fields that differ only by case, in one struct
     t.append(f'type S{i} struct {{\n\tab {ty(n).replace(chr(10),chr(10)+chr(9))}\n\tAb {ty(m).replace(chr(10),chr(10)+chr(9))}\n\taB, AB [{n}]int\n}}\n')
     w=lambda l: val(d,l,"("+ty(l)+")" if d in ("ptr","fn","fnp") else ty(l))
     us['x']=[f's := S{i}{{ab: {w(n)}, Ab: {w(m)}, aB: [{n}]int{{1}}, AB: [{n}]int{{2}}}}',f'show("{key}.v", s.aB, s.AB, {rd(d,n,"s.ab")}, {rd(d,m,"s.Ab")})',f'p, q := &s.ab, &s.Ab',f'show("{key}.p", {rd(d,n,"(*p)")}, {rd(d,m,"(*q)")})']+prints(key,'s.ab',d,n,tag='.lo')+prints(key,'s.Ab',d,m,tag='.up')+[f'show("{key}.n", reflect.TypeOf(s).Field(0).Name, reflect.TypeOf(s).Field(1).Name, reflect.TypeOf(s).NumField())']
   elif kind=='casem':  # methods that differ only by case, on a generic and a plain type
     for g,E in (('[V any]','V'),('','int')):
       R=f'S{i}'+('[V]' if g else 'p'); t.append(f'type S{i}{"" if g else "p"}{g} struct {{\n\tv {E}\n\tin {ty(n,E).replace(chr(10),chr(10)+chr(9))}\n}}\n'); t.append(f'func (s *{R}) Get{i}(x {E}) [{n}]{E} {{ return [{n}]{E}{{x}} }}\n\nfunc (s *{R}) get{i}(x {E}) (r [{m}]{E}) {{\n\tdefer nop()\n\tr[{m}-1] = x\n\treturn\n}}\n\nfunc (s {R}) gEt{i}() {ty(n,E)} {{ return s.in }}\n')
     us['g']=[f's := S{i}[int]{{v: 1}}',f'show("{key}.g", s.Get{i}(1), s.get{i}(2))',f'f, h := s.Get{i}, (*S{i}[int]).get{i}',f'show("{key}.gv", f(3), h(&s, 4))',f'fmt.Printf("{key}.gt %T\\n", s.gEt{i}())']
     us['p']=[f's := S{i}p{{v: 1}}',f'show("{key}.p", s.Get{i}(1), s.get{i}(2))',f'f, h := s.Get{i}, (*S{i}p).get{i}',f'show("{key}.pv", f(3), h(&s, 4), reflect.TypeOf(&s).NumMethod())',f'fmt.Printf("{key}.pt %T\\n", s.gEt{i}())',f'var j interface{{ Get{i}(int) [{n}]int; get{i}(int) [{m}]int }} = &s',f'show("{key}.pi", j.Get{i}(5), j.get{i}(6))']
   elif kind in('pkg3','pkgty'):  # one name in two packages
     X=f'N{i}'
     if kind=='pkg3':
       subs.setdefault('one',[]).append(f'func {X}(p [{n}]int) {ty(n)} {{\n\tvar r {ty(n)}\n\treturn r\n}}\n'); subs.setdefault('two',[]).append(f'type {X} {ty(m)}\n'); subs.setdefault('tri',[]).append(f'var {X} {ty(n)}\n\nvar {X}n = [{m}]int{{3}}\n')
       t.append(f'type {X} [{m+1}]int\n')
       us['x']=[f'a := one.{X}([{n}]int{{}})',f'fmt.Printf("{key}.a %T %T %T\\n", a, tri.{X}, one.{X})',f'z := {val(d,m,"two."+X)}']+prints(key,'z',d,m)+[f'show("{key}.l", len({X}{{}}), {X}{{1}}, tri.{X}n)',f'{X} := tri.{X}n',f'show("{key}.s", {X})',f'show("{key}.same", reflect.TypeOf(z) == reflect.TypeOf(a))']
     else:
       for p,l in (('one',n),('two',m)): subs.setdefault(p,[]).append(f'type {X} {ty(l)}\n\nfunc New{X}() (r {X}) {{ return }}\n\ntype G{X}[V any] struct {{\n\tv V\n\tA [{l}]V\n}}\n\nfunc (g *G{X}[V]) Put(v V) [{l}]V {{\n\tdefer func() {{}}()\n\tg.A[0] = v\n\treturn g.A\n}}\n')
       t.append(f'type E{i} struct {{\n\t{"b1 " if d=="ptr" else ""}one.{X}\n\tb two.{X}\n}}\n\ntype D{i} two.{X}\n'); 
       us['x']=[f'x, y := {val(d,n,"one."+X)}, {val(d,m,"two."+X)}']+prints(key,'x',d,n,tag='.one')+prints(key,'y',d,m,tag='.two')+both('x','y')+[sw('x','one.'+X,'two.'+X,'one','two','x'),sw('y','one.'+X,'two.'+X,'one','two','y'),f'show("{key}.new", {rd(d,n,"x")}, reflect.TypeOf(one.New{X}()) == reflect.TypeOf(x), reflect.TypeOf(two.New{X}()) == reflect.TypeOf(x))']
       if d!='ptr': us['e']=[f'e := E{i}{{{val(d,n,"one."+X)}, {val(d,m,"two."+X)}}}',f'show("{key}.e", {rd(d,n,f"e.{X}")}, {rd(d,m,"e.b")})',f'fmt.Printf("{key}.et %T %T %T\\n", e, e.{X}, D{i}(e.b))']
       us['g']=[f'var a one.G{X}[int]',f'var b two.G{X}[int]',f'show("{key}.g", a.Put(1), b.Put(2))',f'fmt.Printf("{key}.gt %T %T %v %v\\n", a, b, a, b)',f'f, h := a.Put, (*two.G{X}[int]).Put',f'show("{key}.gv", f(3), h(&b, 4))']
   elif kind=='gentwo':  # a generic type and its instantiations with types of one local name
     t.append(f'type G{i}[V any] struct {{\n\tv V\n\ta [{n}]V\n}}\n\nfunc (g *G{i}[V]) put(v V) [{m}]V {{\n\tg.v = v\n\treturn [{m}]V{{v}}\n}}\n')
     for q,l in (('a',n),('b',m)): t.append(f'func f{q}{i}() any {{\n\ttype {T} {ty(l)}\n\tvar g G{i}[{T}]\n\tr := g.put({val(d,l,T)})\n\tshow("{key}.{q}", len(r), {rd(d,l,"r[0]")}, {rd(d,l,"g.v")})\n\tfmt.Printf("{key}.{q}t %T %T\\n", g, r)\n\treturn g\n}}\n')
     us['x']=[f'p, q := fa{i}(), fb{i}()',f'show("{key}.same", reflect.TypeOf(p) == reflect.TypeOf(q))']
   elif kind=='shadow':  # a variable named like its own type, and like a func
     t.append(f'type {T} {ty(n)}\n\nfunc H{i}() [{m}]int {{ return [{m}]int{{1}} }}\n')
     us['x']=[f'H{i} := H{i}()',f'{T} := {val(d,n,T)}',f'show("{key}.h", H{i})']+prints(key,T,d,n)+[f'f := func({T} [{m}]int) int {{ return len({T}) }}',f'show("{key}.f", f(H{i}))']
   elif kind=='closure':  # a local of one name in nested scopes, two lengths, captured
     w=lambda l: val(d,l,"("+ty(l)+")" if d in ("ptr","fn","fnp") else ty(l))
     us['x']=[f'x{i} := {w(n)}',f'f := func() int {{ return {rd(d,n,f"x{i}")} }}',f'{{\n\tx{i} := {w(m)}\n\tg := func() int {{ return {rd(d,m,f"x{i}")} }}\n\tshow("{key}.in", g(), f())\n\tfmt.Printf("{key}.int %T\\n", x{i})\n}}',f'show("{key}.out", f())',f'if x{i} := {("("+w(m)+")")}; true {{\n\tdefer func() {{ show("{key}.d", {rd(d,m,f"x{i}")}) }}()\n}}']+prints(key,f'x{i}',d,n)
   elif kind=='ifacem':  # an interface method, a struct's method and a type of one name
     t.append(f'type {T} {ty(n)}\n\ntype I{i} interface{{ {T}([{m}]int) {T} }}\n\ntype S{i} struct{{ z {T} }}\n\nfunc (s *S{i}) {T}(p [{m}]int) {T} {{ return s.z }}\n\ntype R{i} struct {{\n\tz {T}\n\tw [{n}]int\n}}\n\nfunc (r R{i}) {T}(p [{m}]int) {T} {{\n\tdefer nop()\n\treturn r.z\n}}\n')
     us['x']=[f'z := {val(d,n,T)}',f'for q, j := range []I{i}{{&S{i}{{z}}, R{i}{{z: z}}, &R{i}{{z: z}}}} {{\n\tr := j.{T}([{m}]int{{}})\n\tshow("{key}."+fmt.Sprint(q), {rd(d,n,"r")}, reflect.TypeOf(j).NumMethod())\n\tfmt.Printf("{key}.t%d %T %T\\n", q, r, j)\n}}',f'f, h := I{i}.{T}, R{i}.{T}',f'a, b := f(&S{i}{{z}}, [{m}]int{{}}), h(R{i}{{z: z}}, [{m}]int{{}})',f'show("{key}.x", {rd(d,n,"a")}, {rd(d,n,"b")})',f'step("{key}.it", func() string {{ return reflect.TypeFor[I{i}]().Method(0).Type.String() }})']
   for u,l in us.items():
     if f'{i}{u}' in ex: continue
     b='\n'.join(l); t.append(f'func u{i}{u}() {{\n'+''.join(f'\t{z}\n' for z in b.split('\n'))+'}\n'); calls.append((f'{key}.{u}',f'u{i}{u}'))
   chunks.append('\n'.join(t))
write(out,name,chunks,calls)
for p in ('one','two','tri'):
  if p in subs:
    os.makedirs(f'{out}/{p}',exist_ok=True); open(f'{out}/{p}/{p}.go','w').write(f'package {p}\n\n'+'\n'.join(subs[p]))
import re
for f in os.listdir(out):
  if f.startswith('c') and f.endswith('.go'):
    s=open(f'{out}/{f}').read(); imp=[p for p in ('one','two','tri') if re.search(rf'\b{p}\.',s)]
    if imp: s=s.replace('import (\n','import (\n'+''.join(f'\t"example.com/{name}/{p}"\n' for p in imp),1)
    open(f'{out}/{f}','w').write(s)
print(name,'sets',len(chunks),'uses',len(calls))
