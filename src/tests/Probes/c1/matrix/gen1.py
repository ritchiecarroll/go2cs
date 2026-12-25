# gen1.py shapes EXCL OUTDIR NAME : one method name on two receivers x what it declares x how it is used
import sys; sys.path.insert(0,__import__('os').path.dirname(__import__('os').path.abspath(__file__))); from lib import *
want,ex,out,name=sys.argv[1].split(','),excluded(sys.argv[2]),sys.argv[3],sys.argv[4]
# decl: params, results, body, args ({n} length, {E} element in the method, {e} at the use)
D={
 'res':   ('','[{n}]{E}','var x [{n}]{E}; x[{n}-1] = r.v; return x',''),
 'par':   ('p [{n}]{E}','{E}','return p[{n}-1]','[{n}]{e}{{1: 8}}'),
 'parres':('p [{n}]{E}','[{n}]{E}','p[0] = r.v; return p','[{n}]{e}{{1: 8}}'),
 'fnpar': ('f func([{n}]{E}) int','int','return f(r.a)','func(p [{n}]{e}) int {{ return len(p)*10 + p[0] }}'),
 'fnres': ('','func() [{n}]{E}','return func() [{n}]{E} {{ return r.a }}',''),
 'fnmix': ('f func() [{n}]{E}','[{n}]{E}','return f()','func() (p [{n}]{e}) {{ p[1] = 6; return }}'),
 'ptrres':('','*[{n}]{E}','return &r.a',''),
 'ptrpar':('p *[{n}]{E}','int','p[0] = r.v; return len(p)','new([{n}]{e})'),
 'slc':   ('p [][{n}]{E}','[][{n}]{E}','return append(p, r.a)','[][{n}]{e}{{{{1: 3}}}}'),
 'mp':    ('p map[string][{n}]{E}','map[string][{n}]{E}','p["z"] = r.a; return p','map[string][{n}]{e}{{"a": {{1: 2}}}}'),
 'local': ('','string','var l [{n}]{E}; l[0] = r.v; return fmt.Sprintf("%T %v", l, l)',''),
 'multi': ('x {E}','([{n}]{E}, error)','r.a[1] = x; return r.a, nil','5'),
 'vari':  ('ps ...[{n}]{E}','int','return len(ps)*100 + len(ps[0])','[{n}]{e}{{}}, [{n}]{e}{{}}'),
 'ch':    ('c chan [{n}]{E}','<-chan [{n}]{E}','c <- r.a; return c','make(chan [{n}]{e}, 2)'),
 'zero':  ('p [0]{E}','([0]{E}, [1]{E})','return p, [1]{E}{{r.v}}','[0]{e}{{}}'),
 'nest':  ('p [{n}][2]{E}','[2][{n}]{E}','return [2][{n}]{E}{{r.a, {{p[0][1]}}}}','[{n}][2]{e}{{{{4, 5}}}}'),
 'iface': ('p any','any','return [{n}]any{{p, r.v}}','[{n}]{e}{{1: 1}}'),
 'fnfn':  ('f func(func([{n}]{E}) {E}) {E}','func([{n}]{E}) {E}','return func(p [{n}]{E}) {E} {{ return f(func(q [{n}]{E}) {E} {{ return q[1] }}) }}','func(g func([{n}]{e}) {e}) {e} {{ return g([{n}]{e}{{1: 9}}) }}'),
}
MODES={'refref':('ref','ref'),'boxbox':('box','box'),'boxref':('box','ref'),'valval':('val','val'),'valbox':('val','box')}
# shape: for each of the two: (type text, receiver, E, type at the use, init at the use)
def shape(s,i):
  A,B,O=f'A{i}',f'B{i}',f'O{i}'
  ga=f'type {A}[V any] struct {{\n\tv V\n\ta [2]V\n}}\n'; gb=f'type {B}[V any] struct {{\n\tw string\n\tv V\n\ta [3]V\n}}\n'; nb=f'type {B} struct {{\n\tv int\n\ta [3]int\n}}\n'; na=f'type {A} struct {{\n\tv int\n\ta [2]int\n}}\n'
  a=(ga,f'{A}[V]','V',f'{A}[int]',f'{A}[int]{{v: 1, a: [2]int{{3, 4}}}}'); b=(gb,f'{B}[V]','V',f'{B}[int]',f'{B}[int]{{v: 2, a: [3]int{{5, 6, 7}}}}')
  nA=(na,A,'int',A,f'{A}{{1, [2]int{{3, 4}}}}'); nB=(nb,B,'int',B,f'{B}{{2, [3]int{{5, 6, 7}}}}')
  if s=='gg': return a,b
  if s=='gn': return a,nB
  if s=='nn': return nA,nB
  if s=='arity': return a,(f'type {B}[K comparable, V any] struct {{\n\tk K\n\tv V\n\ta [3]V\n}}\n',f'{B}[K, V]','V',f'{B}[string, int]',f'{B}[string, int]{{"k", 2, [3]int{{5, 6, 7}}}}')
  if s=='embg': return (ga+f'\ntype {O}[V any] struct {{\n\t{A}[V]\n\tn int\n}}\n',a[1],'V',f'{O}[int]',f'{O}[int]{{{a[4]}, 9}}'),b
  if s=='embn': return (ga+f'\ntype {O} struct {{\n\tn int\n\t{A}[int]\n}}\n',a[1],'V',O,f'{O}{{9, {a[4]}}}'),b
  if s=='embp': return (ga+f'\ntype {O}[V any] struct {{\n\t*{A}[V]\n}}\n',a[1],'V',f'{O}[int]',f'{O}[int]{{&{a[4]}}}'),b
  if s=='emb2': return (ga+f'\ntype N{i} struct {{\n\t{A}[int]\n}}\n\ntype {O} struct {{\n\tN{i}\n\tB{i}x int\n}}\n',a[1],'V',O,f'{O}{{N{i}{{{a[4]}}}, 9}}'),nB
  if s=='func': return a,b
  if s=='defd': return (f'type T{i}[V any] struct {{\n\tv V\n\ta [2]V\n}}\n\ntype {A} T{i}[int]\n',A,'int',A,f'{A}{{1, [2]int{{3, 4}}}}'),(f'type {B} T{i}[string]\n',B,'string',B,f'{B}{{"s", [2]string{{"x", "y"}}}}')
def body_split(b):
  # one statement a line, not inside braces
  r=[];d=0;c=''
  for ch in b:
    if ch=='{': d+=1
    if ch=='}': d-=1
    if ch==';' and d==0: r.append(c); c=''
    else: c+=ch
  return r+[c]
chunks=[];calls=[];k=0
for s in want:
 for m,(ma,mb) in MODES.items():
  for d,(ps,rs,body,args) in D.items():
   k+=1; i=f'{["gg","gn","nn","arity","embg","embn","embp","emb2","func","defd"].index(s)}{k:03d}'; key=f'{i}.{s}.{m}.{d}'
   if i in ex: continue
   sh=shape(s,i); M=f'M{i}'; nr=2 if rs.startswith('(') else 1; t=[f'// {key}']; us=[]
   for q,(x,md) in enumerate(zip(sh,(ma,mb))):
    n=2 if (q==0 or s=='defd') else 3; f=lambda z,E=x[2],e=('string' if x[2]=='string' else 'int'): z.format(n=n,E=E,e=e)
    if x[2]=='string' and d in ('par','parres','fnpar','slc','mp','multi','nest','iface','fnfn','fnmix'):
      sa={'par':'[2]string{1: "q"}','parres':'[2]string{1: "q"}','fnpar':'func(p [2]string) int { return len(p)*10 + len(p[0]) }','slc':'[][2]string{{1: "q"}}','mp':'map[string][2]string{"a": {1: "q"}}','multi':'"m"','nest':'[2][2]string{{"4", "5"}}','iface':'[2]string{1: "q"}','fnfn':'func(g func([2]string) string) string { return g([2]string{1: "9"}) }','fnmix':'func() (p [2]string) { p[1] = "6"; return }'}[d]
    else: sa=f(args)
    pre={'box':'defer nop(); ','ref':'','val':''}[md]; free=s=='func' and q==1; rp=('' if md=='val' else '*')+x[1]
    head=f'func {M}[V any](r {rp}{", " if ps else ""}{f(ps)}) {f(rs)}' if free else f'func (r {rp}) {M}({f(ps)}) {f(rs)}'
    t.append(x[0]); t.append(f'{head} {{\n\thit("{x[1][0]}")\n'+''.join(f'\t{z.strip()}\n' for z in [(pre.strip('; '))] if z)+''.join(f'\t{z.strip()}\n' for z in body_split(f(body)))+'}\n')
    us.append((x,md,sa,free,f(ps),f(rs)))
   lhs='g, h' if nr==2 else 'g'; res='g, h' if nr==2 else 'g'
   def use(u,lines):
    if f'{i}{u}' in ex: return
    t.append(f'func u{i}{u}() {{\n'+''.join(f'\t{z}\n' for l in lines for z in l.split('\n'))+'}\n'); calls.append((f'{key}.{u}',f'u{i}{u}'))
   U={u:[] for u in ('call','mval','mexp','ifac','defr','gort','refl','fmtv')}
   for q,(x,md,sa,free,ps1,rs1) in enumerate(us):
    y='xy'[q]; amp='' if md=='val' else '&'; c=(lambda: f'{M}({amp}{y}{", " if sa else ""}{sa})') if free else (lambda: f'{y}.{M}({sa})')
    fv=f'{M}[int]' if free else f'{y}.{M}'; fc=(f'f{y}({amp}{y}{", " if sa else ""}{sa})' if free else f'f{y}({sa})')
    T=x[3]; me=f'{M}[int]' if free else (f'{T}.{M}' if md=='val' else f'(*{T}).{M}'); mc=f'f{y}({amp}{y}{", " if sa else ""}{sa})'; ini=f'{y} := {x[4]}'
    I=f'{key}'; g=lambda z: z.replace('g',f'g{y}').replace('h',f'h{y}')
    def add(u,*l): U[u]+=list(l)
    add('call',ini,f'{g(lhs)} := {c()}',f'show("{I}.call.{y}", {g(res)}, {y}.a, <-hits)')
    add('mval',ini,f'f{y} := {fv}',f'{g(lhs)} := {fc}',f'show("{I}.mval.{y}", {g(res)}, {y}.a)')
    add('mexp',ini,f'f{y} := {me}',f'{g(lhs)} := {mc}',f'show("{I}.mexp.{y}", {g(res)}, {y}.a)')
    if not free:
     add('ifac',ini,f'var i{y} interface{{ {M}({ps1.replace("V","int") if x[2]=="V" else ps1}) {rs1.replace("V","int") if x[2]=="V" else rs1} }} = &{y}',f'{g(lhs)} := i{y}.{M}({sa})',f'show("{I}.ifac.{y}", {g(res)}, {y}.a, fmt.Sprintf("%T", i{y}))',f'_, ok{y} := any({y}).(interface{{ {M}({ps1.replace("V","int") if x[2]=="V" else ps1}) {rs1.replace("V","int") if x[2]=="V" else rs1} }})',f'show("{I}.ifac.{y}.ok", ok{y})')
    add('defr',ini,f'func() {{ defer {c()}; {y}.a[1] = {y}.a[0] }}()',f'show("{I}.defr.{y}", <-hits, {y}.a)')
    add('gort',ini,f'go {c()}',f'show("{I}.gort.{y}", <-hits)')
    add('refl',ini,f'_ = {y}',f'step("{I}.refl.{y}.type", func() string {{ return reflect.TypeOf({fv}).String() }})',f'step("{I}.refl.{y}.lens", func() string {{ return arrays(reflect.TypeOf({fv}), 0) }})',f'step("{I}.refl.{y}.expr", func() string {{ return reflect.TypeOf({me}).String() + arrays(reflect.TypeOf({me}), 0) }})')
    if not free: add('refl',f'step("{I}.refl.{y}.set", func() string {{ t := reflect.TypeOf(&{y}); return fmt.Sprint(t.NumMethod(), t.Elem().NumMethod(), t.Method(0).Name) }})',f'step("{I}.refl.{y}.meth", func() string {{ return arrays(reflect.TypeOf(&{y}).Method(0).Type, 0) }})',f'step("{I}.refl.{y}.mbyn", func() string {{ return arrays(reflect.ValueOf(&{y}).MethodByName("{M}").Type(), 0) }})')
    pv=f'fmt.Printf("{I}.fmtv.{y} %T %v %T\\n", {y}, {y}, {fv})' if s!='embp' or q else f'fmt.Printf("{I}.fmtv.{y} %T %T\\n", {y}, {fv})'
    add('fmtv',ini,pv)
   for u,l in U.items(): use(u,l)
   chunks.append('\n'.join(t))
write(out,name,chunks,calls); print(name,'sets',len(chunks),'uses',len(calls))
