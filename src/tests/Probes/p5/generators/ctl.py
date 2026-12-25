# ctl.py SEED N DIR : N random functions of nested control flow, shadowing, closures, defers, panics; every step logs
import random,sys
seed,N,D=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed)
class F:
  def __init__(s,i): s.i=i;s.c=0;s.o=[];s.ind=1;s.sc=[['a','b','r']];s.lab=[];s.loops=0;s.st=0
  def w(s,t): s.o.append('\t'*s.ind+t)
  def n(s,p='v'): s.c+=1; return '%s%d'%(p,s.c)
  def vs(s): return [x for q in s.sc for x in q]
  def v(s): return R.choice(s.vs())
  def e(s,d=0):
    k=R.random()
    if k<.4: return s.v()
    if k<.55: return str(R.randint(-3,9))
    if k<.7 and d<2: return '(%s %s %s)'%(s.e(d+1),R.choice(['+','-','*','&','|','^','&^']),s.e(d+1))
    if k<.78 and d<2: return '(%s %% %d)'%(s.e(d+1),R.randint(2,7))
    if k<.86 and d<2: return 'tr(%d, %s)'%(s.next(),s.e(d+1))
    if k<.9 and d<2: return 'func() int { %s %s; return %s }()'%(s.v(),R.choice(['++','--']),s.v())
    if k<.95 and d<2: return 'pick(%s, %s, %s)'%(s.cond(d+1),s.e(d+1),s.e(d+1))
    return s.v()
  def next(s): s.c+=1; return s.c
  def cond(s,d=0):
    k=R.random()
    if k<.6: return '%s %s %s'%(s.e(d+1),R.choice(['<','>','==','!=','<=','>=']),s.e(d+1))
    if k<.8 and d<2: return '(%s) %s (%s)'%(s.cond(d+1),R.choice(['&&','||']),s.cond(d+1))
    if d<2: return '!(%s)'%s.cond(d+1)
    return '%s > 1'%s.v()
  def block(s,d,n=None):
    s.ind+=1; s.sc.append([])
    for _ in range(n or R.randint(1,4)): s.stmt(d+1)
    s.sc.pop(); s.ind-=1
  def jump(s):
    if not s.lab: return
    j=R.choice(s.lab);
    kinds=['break','continue'] if j[1]=='for' else ['break']
    k=R.choice(kinds)
    t='%s %s'%(k,j[0]) if j[0] and (R.random()<.6 or j is not s.lab[-1] or True) else k
    if not j[0]:
      # unlabelled: only the innermost
      if j is not s.lab[-1]: return
    if j[0]: j[2][0]=True
    s.w('if %s {'%s.cond()); s.ind+=1; s.w('lg("j%d")'%s.next()); s.w(t); s.ind-=1; s.w('}')
  def stmt(s,d):
    s.st+=1; k=R.randint(0,30)
    if d>4 or s.st>60: k=R.randint(0,9)
    if k<=1: s.w('%s %s %s'%(s.v(),R.choice(['=','+=','-=','^=','|=']),s.e()))
    elif k==2: s.w('lg("p%d", %s, %s)'%(s.next(),s.v(),s.e()))
    elif k==3: v=s.n(); s.w('%s := %s'%(v,s.e())); s.w('_ = %s'%v); s.sc[-1].append(v)
    elif k==4:
      v=s.v()
      if v in s.sc[-1] or v=='r': s.w('%s++'%v)
      else: s.w('%s := %s + 1'%(v,v)); s.w('%s++; _ = %s'%(v,v)); s.sc[-1].append(v) # shadow
    elif k==5: s.jump()
    elif k==6: a,b=s.v(),s.v(); s.w('%s, %s = %s, %s'%(a,b,s.e(),s.e())) if a!=b else s.w('%s--'%a)
    elif k==7: s.w('defer lg("d%d", %s)'%(s.next(),s.v()))
    elif k==8: s.w('fs = append(fs, func() int { %s += %d; return %s })'%(s.v(),R.randint(1,5),s.v()))
    elif k==9:
      s.w('if %s {'%s.cond()); s.ind+=1; s.w(R.choice(['return %s'%s.e(),'panic(fmt.Sprint("x", %s))'%s.v(),'r = %s; return'%s.e()])); s.ind-=1; s.w('}')
    elif k<=13:
      init='%s := %s; '%((v:=s.n()),s.e()) if R.random()<.4 else ''; s.sc.append([v] if init else [])
      s.w('if %s%s {'%(init,s.cond())); s.w('\t_ = '+v if init else ''); s.block(d)
      if R.random()<.5:
        if R.random()<.4:
          s.w('} else if %s {'%s.cond()); s.block(d)
        s.w('} else {'); s.block(d)
      s.w('}'); s.sc.pop()
    elif k<=19:
      L=s.n('L') if R.random()<.5 else None; u=[False]; pos=len(s.o); ind=s.ind; i=s.n('i'); q=R.randint(0,7); f=s.n('g')
      s.w('%s := 0'%f); s.sc[-1].append(f)
      if q<=1: h='for %s := 0; %s < %d; %s++ {'%(i,i,R.randint(1,4),i)
      elif q==2: h='for %s := range %d {'%(i,R.randint(0,4))
      elif q==3: h='for %s, w%s := range []int{%s, %s, %s} {'%(i,i,s.e(),s.e(),s.e())
      elif q==4: h='for %s := range seq(%d) {'%(i,R.randint(1,4))
      elif q==5: h='for %s, w%s := range "a\\u00e9z" {'%(i,i)
      elif q==6: h='for %s, w%s := %s, 5; %s < w%s; %s, w%s = %s+1, w%s-1 {'%(i,i,R.randint(0,2),i,i,i,i,i,i)
      else: h='for %s {'%s.cond(); i=None
      s.lab.append((L,'for',u)); pos=len(s.o); s.w(h); s.ind+=1; s.w('if %s++; %s > 6 {'%(f,f)); s.w('\tbreak'); s.w('}'); s.w('tick()'); s.ind-=1
      s.sc.append([i] if i else []);
      if q in(3,6): s.sc[-1].append('w'+i)
      if q==5: s.o[-4]+=' _ = w%s;'%i if False else ''; s.ind+=1; s.w('lg("rn", int(w%s))'%i); s.ind-=1
      if i: s.ind+=1; s.w('_ = %s'%i+('+w%s'%i if q in(3,6) else '')); s.ind-=1
      s.block(d,R.randint(2,5)); s.sc.pop(); s.w('}'); s.lab.pop()
      if L and u[0]: s.o.insert(pos,'\t'*(ind-1)+L+':')
    elif k<=23:
      L=s.n('S') if R.random()<.5 else None; u=[False]; pos=len(s.o); ind=s.ind
      s.lab.append((L,'switch',u)); q=R.random(); nc=R.randint(1,4); df=R.randint(0,nc+1)
      if q<.5: s.w('switch %s {'%s.e()); cs=['case %s:'%', '.join(map(str,x)) for x in [[4*j-2,4*j-1] for j in range(nc)]];
      elif q<.8: s.w('switch {'); cs=['case %s:'%s.cond() for j in range(nc)]
      else: s.w('switch q := any(pick(%s, 1, 0)); t := q.(type) {'%s.cond()) if False else s.w('switch t := mixed(%s).(type) {'%s.e()); cs=['case int:','case string, bool:','case nil:','case []int:'][:nc]
      if df<=nc: cs.insert(df,'default:')
      for j,c in enumerate(cs):
        s.w(c)
        if q>=.8: s.w('\tlg("ty", t)')
        s.block(d)
        if q<.8 and j<len(cs)-1 and R.random()<.25: s.w('\tfallthrough')
      s.w('}'); s.lab.pop()
      if L and u[0]: s.o.insert(pos,'\t'*(ind-1)+L+':')
    elif k==24:
      sv=s.lab; s.lab=[]; s.w('func() {'); s.ind+=1; s.w('defer func() { if x := recover(); x != nil { lg("rc%d", x); %s++ } }()'%(s.next(),s.v())); s.ind-=1
      s.fn=True; keep=len(s.o); s.block(d);
      for z in range(keep,len(s.o)):
        t=s.o[z].strip()
        if t.startswith('return ') and '}' not in t: s.o[z]=s.o[z][:len(s.o[z])-len(t)]+'return'
        elif t.startswith('r = ') and t.endswith('; return'): pass
      s.w('}()'); s.lab=sv
    elif k==25: s.w('{'); s.block(d); s.w('}')
    elif k==26: s.w('defer func() { %s += %d; r ^= %s; if x := recover(); x != nil { lg("dr%d", x, r) } }()'%(s.v(),R.randint(1,4),s.v(),s.next()))
    elif k==27: a=s.v(); s.w('p%d := &%s; *p%d += %s; lg("pt%d", *p%d, %s)'%(s.next(),a,s.c,s.v(),s.c,s.c,a))
    elif k==28: s.w('for _, f := range fs { lg("f%d", f()) }'%s.next())
    elif k==29: s.w('m[%s] += %s; lg("m%d", len(m), m[%s])'%(s.e(),s.e(),s.next(),s.v()))
    elif k==30: a=s.v(); s.w('sl = append(sl[:len(sl)/2], %s, %s); lg("s%d", sl, len(sl))'%(s.e(),a,s.next()))
  def gen(s):
    s.ind=1; body=[]
    for _ in range(R.randint(5,9)): s.stmt(0)
    return 'func f%d(a, b int) (r int) {\n\tvar fs []func() int; m := map[int]int{}; sl := []int{a, b}\n\tdefer func() { if x := recover(); x != nil { lg("top", x); r += 1000 } }()\n%s\n\tfor _, f := range fs { r += f() }\n\t_, _ = m, sl\n\treturn r\n}'%(s.i,'\n'.join(s.o))
H='''package main

import (
	"fmt"
	"iter"
)

var ticks int

func tick() {
	if ticks++; ticks > 400 {
		panic("ticks")
	}
}
func lg(n string, a ...any) { fmt.Println(append([]any{n}, a...)...) }
func tr(n, v int) int       { fmt.Println("t", n, v); return v }
func pick(c bool, x, y int) int {
	if c {
		return x
	}
	return y
}
func mixed(n int) any { return []any{n, "s", nil, []int{n}, 2.5, n > 0}[((n%6)+6)%6] }
func seq(n int) iter.Seq[int] {
	return func(y func(int) bool) {
		defer lg("seq end")
		for i := range n {
			if !y(i) {
				lg("seq stop", i)
				return
			}
		}
	}
}

func main() {
	fs := []func(a, b int) int{%s}
	for i, f := range fs {
		for _, p := range [][2]int{{0, 0}, {1, 2}, {-3, 5}, {7, -1}} {
			ticks = 0
			fmt.Println("== f", i, p)
			fmt.Println("ret", f(p[0], p[1]))
		}
	}
}
'''
fs=[F(i).gen() for i in range(N)]
open(D+'/main.go','w').write(H.replace('%s',', '.join('f%d'%i for i in range(N))))
for b in range(0,N,10): open(D+'/g%d.go'%b,'w').write('package main\n\nimport "fmt"\n\nvar _ = fmt.Sprint\n\n'+'\n\n'.join(fs[b:b+10])+'\n')
