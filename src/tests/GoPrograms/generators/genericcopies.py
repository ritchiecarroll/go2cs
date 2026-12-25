import random,sys
seed=int(sys.argv[1]); nf=int(sys.argv[2]); R=random.Random(seed)
HEAD='''package main

import "fmt"

type S1[T ~[2]int] struct {
	A [2]T
	N int
	X T
}
type S2[T ~[2]int] struct {
	In S1[T]
	L  []T
	B  [2]S1[T]
}
type D1[T ~[2]int] S1[T]
type Em[T ~[2]int] struct {
	S1[T]
	K int
}
type Arr [2]int
type Arr3 [2]int

func (a Arr) String() string { return fmt.Sprintf("Arr<%d %d>", a[0], a[1]) }


func (s S1[T]) Show(n string)   { fmt.Println(n, "S1", s.A, s.N, s.X) }
func (s *S1[T]) Set(o S1[T])    { *s = o }
func (s S1[T]) With(x T) S1[T]  { s.X = x; s.A[1] = x; return s }
func (s S2[T]) Show(n string)   { fmt.Println(n, "S2", s.In.A, s.In.N, s.In.X, s.L, s.B) }
func (s *S2[T]) Set(o S2[T])    { *s = o }
func id[Q any](q Q) Q           { return q }
func two[Q any](q Q) (Q, Q)     { return q, q }
func swap[Q any](a, b *Q)       { *a, *b = *b, *a }
func keep[Q any](q Q) func() Q  { return func() Q { return q } }
func show(n string, a any)      { fmt.Println(n, a) }
'''
TY={'T':'T','S1':'S1[T]','S2':'S2[T]','A':'[2]T','AS':'[2]S1[T]','EM':'Em[T]'}
class G:
  def __init__(s): s.v=[];s.c=0;s.o=[];s.ind=1
  def w(s,t): s.o.append('\t'*s.ind+t)
  def new(s,ty): s.c+=1; n='%s%d'%(ty.lower(),s.c); return n
  def paths(s,ty,vs=None):
    # lvalue paths of type ty
    r=[]
    for n,t in (vs or s.v):
      r+=[p for p,q in s.sub(n,t) if q==ty]
    return r
  def sub(s,n,t,d=0):
    if t=='S2p': return s.sub(n+'.In','S1')+s.sub(n+'.B','AS')+[('(*'+n+')','S2')]
    out=[(n,t)]
    if t=='S1': out+=s.sub(n+'.A','A')+[(n+'.N','int')]+s.sub(n+'.X','T')
    if t=='EM': out+=s.sub(n+'.S1','S1')+[(n+'.K','int')]+s.sub(n+'.A','A')+[(n+'.N','int')]
    if t=='S2': out+=s.sub(n+'.In','S1')+s.sub(n+'.B','AS')
    if t=='A': out+=s.sub(n+'[0]','T')+s.sub(n+'[1]','T')
    if t=='AS': out+=s.sub(n+'[0]','S1')+s.sub(n+'[1]','S1')
    return out
  def mutate(s,n,t):
    c=[(p,q) for p,q in s.sub(n,t) if q in('T','int')]
    p,q=R.choice(c)
    s.w(R.choice(['mut(&%s)'%p,'%s[%d] += %d'%(p,R.randint(0,1),R.randint(10,90)),'%s[%d]++'%(p,R.randint(0,1))]) if q=='T' else '%s += %d'%(p,R.randint(1,9)))
  def rnd(s,ty):
    k=R.random(); ps=s.paths(ty)
    p=R.choice(ps)
    if k<.6: return p
    if k<.68: return 'id(%s)'%p
    if k<.74: return 'keep(%s)()'%p
    if k<.80: return 'func() %s { return %s }()'%(TY[ty],p)
    if k<.86: return 'any(%s).(%s)'%(p,TY[ty])
    if k<.90 and ty=='S1': return '%s.With(%s)'%(p,R.choice(s.paths('T')))
    if ty=='S1': return 'S1[T]{A: %s, N: %d, X: %s}'%(R.choice(s.paths('A')),R.randint(1,9),R.choice(s.paths('T')))
    if ty=='S2': return 'S2[T]{In: %s, B: %s}'%(R.choice(s.paths('S1')),R.choice(s.paths('AS')))
    if ty=='A': return '[2]T{%s, %s}'%(R.choice(s.paths('T')),R.choice(s.paths('T')))
    if ty=='AS': return '[2]S1[T]{%s, %s}'%(R.choice(s.paths('S1')),R.choice(s.paths('S1')))
    if ty=='EM': return 'Em[T]{%s, %d}'%(R.choice(s.paths('S1')),R.randint(1,9))
    return p
  def anyv(s): return R.choice([x for x in s.v if x[1]!='S2p'])
  def swp(s,d):
    t=R.choice(['T','T','S1','S1','A','AS']); ps=s.paths(t);
    if not ps: return s.stmt0(d)
    P=lambda: R.choice(ps)
    p,q,r=P(),P(),P(); n,nt=s.anyv(); k=R.randint(0,13); s.c+=1; c=s.c; ty=TY[t]
    if k<=1: s.w('%s, %s = %s, %s'%(p,q,q,p)); s.mutate(p,t)
    elif k==2: s.w('%s, %s, %s = %s, %s, %s'%(p,q,r,q,r,p)); s.mutate(q,t)
    elif k==3:
      o=R.choice(s.paths('S1')); s.w('ret, %s = %s, ret'%(o,o)); s.mutate(o,'S1'); s.w('show("sw%d", ret)'%c); s.mutate('ret','S1'); s.w('show("sx%d", %s)'%(c,o))
    elif k==4: s.w('sa%d, sb%d := %s, %s'%(c,c,p,q)); s.mutate(p,t); s.w('sa%d, sb%d = sb%d, sa%d'%(c,c,c,c)); s.mutate('sa%d'%c,t); s.w('show("sa%d", sa%d); show("sb%d", sb%d)'%(c,c,c,c))
    elif k==5:
      o=R.choice(s.paths('S1')); u=R.choice(s.paths('S1')); a=['%s'%o,'%s.X'%o]; b=[u,R.choice(s.paths('T'))]
      if R.random()<.5: a.reverse(); b.reverse()
      s.w('%s, %s = %s, %s'%(*a,*b)); s.mutate(u,'S1')
    elif k==6: s.w('mm%d := map[int]%s{1: %s}; var ok%d bool; %s, ok%d = mm%d[1]; _ = ok%d'%(c,ty,p,c,q,c,c,c)); s.mutate(q,t); s.w('show("mm%d", mm%d)'%(c,c)); s.w('mm%d[1], %s = %s, mm%d[1]'%(c,q,r,c)); s.mutate(q,t); s.mutate(r,t); s.w('show("mn%d", mm%d)'%(c,c))
    elif k==7: s.w('ss%d := []%s{%s, %s, %s}; ss%d[0], ss%d[2] = ss%d[2], ss%d[0]'%(c,ty,p,q,r,c,c,c,c)); s.mutate('ss%d[0]'%c,t); s.w('%s, ss%d[1] = ss%d[1], %s'%(p,c,c,p)); s.mutate('ss%d[1]'%c,t); s.mutate(p,t); s.w('show("ss%d", ss%d)'%(c,c))
    elif k==8: s.w('func() { %s, %s = %s, %s }()'%(p,q,q,p)); s.mutate(q,t)
    elif k==9: s.w('%s, %s = func() (a, b %s) { a, b = %s, %s; a, b = b, a; return }()'%(p,q,ty,p,q)); s.mutate(p,t)
    elif k==10: s.w('ra%d := [2]%s{%s, %s}; for _, %s = range ra%d {'%(c,ty,p,q,r,c)); s.ind+=1; s.mutate(r,t); s.ind-=1; s.w('}'); s.w('show("ra%d", ra%d)'%(c,c))
    elif k==11: s.w('ca%d := make(chan %s, 1); ca%d <- %s'%(c,ty,c,p)); s.mutate(p,t); s.w('%s = <-ca%d'%(q,c)); s.mutate(q,t)
    elif k==12: s.w('ia%d := any(%s); %s, _ = ia%d.(%s)'%(c,p,q,c,ty)); s.mutate(q,t); s.w('show("ia%d", ia%d)'%(c,c))
    elif k==13: s.w('pa%d, pb%d := &%s, &%s; *pa%d, *pb%d = *pb%d, *pa%d'%(c,c,p,q,c,c,c,c)); s.mutate(p,t); s.w('show("pb%d", *pb%d)'%(c,c))
  def stmt(s,d=0):
    if R.random()<.55: s.swp(d)
    else: s.stmt0(d)
  def stmt0(s,d=0):
    k=R.randint(0,30); n,t=s.anyv(); ty=TY[t]
    if k<=3:
      p,q=R.choice([x for x in s.sub(n,t) if x[1]!='int']); s.w('%s = %s'%(p,s.rnd(q)))
    elif k<=6: s.mutate(n,t)
    elif k==7 or k==8:
      m=s.new(t); s.w('%s := %s'%(m,s.rnd(t)));s.w('_ = %s'%m)
      if d==0: s.v.append((m,t))
    elif k==9:
      m=s.new(t); s.w('var %s %s = %s'%(m,ty,s.rnd(t)));s.w('_ = %s'%m)
      if R.random()<.5: s.w('func() { %s = %s }()'%(m,s.rnd(t)))
      if d==0: s.v.append((m,t))
    elif k==10:
      m=s.new(t); s.w('func(%s %s) {'%(m,ty)); s.ind+=1; s.mutate(m,t); s.mutate(n,t); s.w('show("fl%d", %s)'%(s.c,m)); s.ind-=1; s.w('}(%s)'%n)
    elif k==11:
      m=s.new('sl'); s.w('%s := []%s{%s, %s}'%(m,ty,s.rnd(t),s.rnd(t))); s.mutate(n,t); s.w('%s = append(%s, %s)'%(m,m,s.rnd(t))); s.mutate(m+'[0]',t); s.w('%s = %s[%d]'%(n,m,R.randint(0,2))); s.mutate(m+'[1]',t);s.mutate(m+'[2]',t); s.w('show("sl%d", %s)'%(s.c,m))
    elif k==12:
      m=s.new('m'); s.w('%s := map[string]%s{"a": %s}'%(m,ty,n)); s.mutate(n,t); s.w('%s["b"] = %s'%(m,n)); s.mutate(n,t); s.w('show("m%d", %s)'%(s.c,m)); s.w('%s = %s["%s"]'%(n,m,R.choice('ab'))); s.mutate(n,t); s.w('show("m%d", %s)'%(s.c,m))
    elif k==13:
      m=s.new('p'); s.w('%s := &%s'%(m,n)); q=s.new(t); s.w('%s := *%s'%(q,m)); s.w('*%s = %s'%(m,s.rnd(t))); s.mutate(n,t); s.w('show("p%d", %s)'%(s.c,q))
      s.w('%s = %s'%(n,q)); s.w('show("pp%d", *%s)'%(s.c,m))
    elif k==14:
      s.w('defer show("df%d", %s)'%(s.c,n)); s.c+=1; s.w('%s = %s'%(n,s.rnd(t))); s.mutate(n,t)
    elif k==15 and t in('S1','S2'):
      s.w('defer %s.Show("dm%d")'%(n,s.c)); s.c+=1; s.w('%s = %s'%(n,s.rnd(t))); s.mutate(n,t)
    elif k==16 and t in('S1','S2'):
      m=s.new('mv'); s.w('%s := %s.Show'%(m,n)); s.w('%s = %s'%(n,s.rnd(t))); s.mutate(n,t); s.w('%s("mv%d")'%(m,s.c))
    elif k==17:
      m=s.new('ch'); s.w('%s := make(chan %s, 2)'%(m,ty)); s.w('%s <- %s'%(m,n)); s.mutate(n,t); s.w('%s <- %s'%(m,n)); s.mutate(n,t); s.w('close(%s)'%m); s.w('for e := range %s {'%m); s.ind+=1; s.w('show("ch%d", e)'%s.c); s.ind-=1; s.w('}')
    elif k==18:
      m=s.new('i'); s.w('%s := any(%s)'%(m,n)); s.mutate(n,t); s.w('show("i%d", %s)'%(s.c,m)); s.w('if q, ok := %s.(%s); ok {'%(m,ty)); s.ind+=1; s.mutate('q',t); s.w('show("iq%d", %s)'%(s.c,m)); s.w('%s = q'%n); s.ind-=1; s.w('}')
    elif k==19:
      a=R.choice([x for x in s.v if x[1]==t]); s.w('%s, %s = %s, %s'%(n,a[0],a[0],s.rnd(t)) if a[0]!=n else '%s = %s'%(n,s.rnd(t)))
    elif k==20:
      ps=[p for p in s.paths('S1')]; a,b=R.choice(ps),R.choice(ps); s.w('swap(&%s, &%s)'%(a,b))
    elif k==21 and d==0:
      i=s.new('k'); s.w('for %s := 0; %s < 2; %s++ {'%(i,i,i)); s.ind+=1
      for _ in range(R.randint(1,3)): s.stmt(1)
      s.ind-=1; s.w('}')
    elif k==22:
      m=s.new('it'); s.w('for %s := (%s); %s.%s < 3; %s.%s++ {'%(m,'S1[T]{A: %s, X: %s}'%(R.choice(s.paths('A')),R.choice(s.paths('T'))),m,'N',m,'N')); s.ind+=1; s.mutate(m+'.A','A'); s.w('show("it%d", %s)'%(s.c,m)); s.w('defer func() { show("itd%d", %s) }()'%(s.c,m)); s.ind-=1; s.w('}')
    elif k==23:
      ps=s.paths('AS')
      if ps:
        p=R.choice(ps); m=s.new('e'); s.w('for i, %s := range %s {'%(m,p)); s.ind+=1; s.mutate(p+'[1-i]','S1'); s.mutate(m,'S1'); s.w('show("e%d", %s)'%(s.c,m)); s.ind-=1; s.w('}')
    elif k==24:
      m=s.new(t); q=s.new(t); s.w('%s, %s := two(%s)'%(m,q,n)); s.mutate(m,t); s.w('show("tw%d", %s)'%(s.c,q)); s.mutate(n,t); s.w('show("tx%d", %s)'%(s.c,m))
    elif k==25 and t in('S1','S2'):
      s.w('%s.Set(%s)'%(n,s.rnd(t))); s.mutate(n,t)
    elif k==26:
      m=s.new('g'); s.w('%s := keep(%s)'%(m,n)); s.mutate(n,t); q=s.new(t); s.w('%s := %s()'%(q,m)); s.mutate(q,t); s.w('show("kp%d", %s())'%(s.c,m))
    elif k==27:
      m=s.new('sg'); s.w('%s := func(a, b %s) (r %s) { r = a; a = b; %s; return }(%s, %s)'%(m,ty,ty,'_ = a',s.rnd(t),n)); s.mutate(n,t); s.w('show("sg%d", %s)'%(s.c,m))
    elif k==28 or k==29:
      p=R.choice(s.paths('T')); m=s.new('v'); s.w('%s := %s[:]'%(m,p)); s.w('%s = %s'%(p,s.rnd('T'))); s.w('%s[0] += 1000'%m); s.w('show("vs%d", %s)'%(s.c,m)); s.w('show("vp%d", %s)'%(s.c,p))
    elif k==30:
      p=R.choice(s.paths('T')); m=s.new('r'); s.w('for i, %s := range %s {'%(m,p)); s.ind+=1; s.w('%s[1-i] += 2000'%p); s.w('show("r%d", %s)'%(s.c,m)); s.ind-=1; s.w('}')
  def wrap(s,i,k,C):
    if k==0: return
    s.o.append('\nfunc f%d[T %s](v []T, mut func(*T)) S1[T] {'%(i,C)); a='S1[T]{[2]T{v[0], v[1]}, 1, v[2]}'
    if k==1: s.o.append('\tr := %s\n\tq := r.m%d(v, mut)\n\tshow("recv", r)\n\treturn q'%(a,i))
    if k==2: s.o.append('\tr := S2[T]{In: %s, L: v, B: [2]S1[T]{%s, %s}}\n\tq := r.m%d(v, mut)\n\tshow("recv", r)\n\treturn q'%(a,a,a,i))
    if k==3: s.o.append('\tr := %s\n\tg%d(v, mut, v[1], mut)\n\tq := g%d(v, mut, r, func(p *S1[T]) { mut(&p.A[0]); mut(&p.X); p.N++ })\n\tshow("arg", r)\n\tg%d(v, mut, S2[T]{In: r, L: v, B: [2]S1[T]{r, r}}, func(p *S2[T]) { mut(&p.B[1].A[1]); p.In.N++ })\n\treturn q'%(a,i,i,i))
    s.o.append('}')
  def fn(s,i):
    C='any' if 'T any' in HEAD else '~[2]int'
    kind=i%4
    if kind==1: s.o.append('func (rv S1[T]) m%d(v []T, mut func(*T)) (ret S1[T]) {'%i); s.v.append(('rv','S1'))
    elif kind==2: s.o.append('func (rp *S2[T]) m%d(v []T, mut func(*T)) (ret S1[T]) {'%i); s.v.append(('rp','S2p'))
    elif kind==3: s.o.append('func g%d[T %s, W any](v []T, mut func(*T), w W, mw func(*W)) (ret S1[T]) {'%(i,C)); s.w('w0 := w; mw(&w); w1 := w; w = w0; mw(&w1); show("w", w); show("w1", w1); wf := func(a W) W { w, a = a, w; mw(&w); return a }; show("wf", wf(w1)); show("w", w); show("w1", w1); ws := []W{w, w1}; w = ws[1]; mw(&ws[1]); show("ws", ws); show("w", w); for _, e := range ws { mw(&e); w, e = e, w; defer show("we", e) }')
    else: s.o.append('func f%d[T ~[2]int](v []T, mut func(*T)) (ret S1[T]) {'%i)
    for n,t,e in [('t0','T','v[0]'),('s0','S1','S1[T]{[2]T{v[1], v[2]}, 1, v[0]}'),('s1','S1','S1[T]{[2]T{v[2], v[0]}, 2, v[1]}')]:
      s.w('%s := %s'%(n,e)); s.v.append((n,t))
    s.w('d0 := S2[T]{In: s0, L: v, B: [2]S1[T]{s0, s1}}'); s.v.append(('d0','S2'))
    if R.random()<.5: s.w('em0 := Em[T]{s1, 4}'); s.v.append(('em0','EM'))
    if R.random()<.5: s.w('a0 := s1.A'); s.v.append(('a0','A'))
    if R.random()<.5: s.w('q0 := d0.B'); s.v.append(('q0','AS'))
    for _ in range(R.randint(4,10)): s.stmt()
    for n,t in s.v: s.w('show("%s", %s)'%(n,n if t!='S2p' else '*'+n))
    if R.random()<.5: s.w('defer func() { %s }()'%('ret.N += 5'))
    s.w('return s0'); s.o.append('}'); s.wrap(i,kind,C); return '\n'.join(s.o)
open(sys.argv[3]+'/main.go','w').write(HEAD+'''
func run(n string, f func()) {
	fmt.Println("==", n)
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic", n, r)
		}
	}()
	f()
}

func main() {
	ma := func(p *Arr) { p[1] += 100 }
	mb := func(p *Arr3) { p[0] += 100 }
	mu := func(p *[2]int) { p[0] += 100 }
'''+''.join('''	run("f%d Arr", func() { show("ret", f%d([]Arr{{1}, {2}, {3}}, ma)) })
	run("f%d Arr3", func() { show("ret", f%d([]Arr3{{1}, {2}, {3}}, mb)) })
	run("f%d [2]int", func() { show("ret", f%d([][2]int{{1}, {2}, {3}}, mu)) })
'''.replace('%d',str(i)) for i in range(nf))+'}\n')
for b in range(0,nf,10):
  open(sys.argv[3]+'/g%d.go'%b,'w').write('package main\n\n'+'\n\n'.join(G().fn(i) for i in range(b,min(nf,b+10)))+'\n')
