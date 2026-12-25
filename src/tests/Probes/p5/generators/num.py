# num.py SEED N DIR : N random functions over typed numbers: wrap-around, shifts, conversions, constants, compound assignment, order of calls
import random,sys
seed,N,D=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed)
I=['int','int8','int16','int32','int64','uint','uint8','uint16','uint32','uint64','uintptr','My8','MyU','My32']
U={'My8':'int8','MyU':'uint16','My32':'int32'}
F=['float32','float64','MyF']; U['MyF']='float32'
W={'int':64,'int8':8,'int16':16,'int32':32,'int64':64,'uint':64,'uint8':8,'uint16':16,'uint32':32,'uint64':64,'uintptr':64}
sg=lambda t: not U.get(t,t).startswith('u'); bits=lambda t:W[U.get(t,t)]
def rng(t): return (-(1<<bits(t)-1),(1<<bits(t)-1)-1) if sg(t) else (0,(1<<bits(t))-1)
def c(t):
    if t in F: return R.choice(['0.5','1','-2.25','3e9','1e-3','7','1e30','-0.0' if False else '0'])
    lo,hi=rng(t); return str(R.choice([0,1,2,3,7,hi,lo,hi-1,hi//2,R.randint(0,min(hi,300)),R.randint(lo,hi)]))
class G:
  def __init__(s): s.v={t:['v_%s'%t,'w_%s'%t] for t in I+F}; s.k=0; s.d=0
  def e(s,t,d=0):
    k=R.random()
    if d>3 or k<.25: return R.choice(s.v[t])
    if k<.33: return '(%s %s %s)'%(R.choice(s.v[t]),R.choice('+-*') if t in F else R.choice(['+','-','*','&','^','|']),c(t))
    if t in F:
      if k<.7: return '(%s %s %s)'%(s.e(t,d+1),R.choice('+-*'),s.e(t,d+1))
      if k<.8: return '%s(%s)'%(t,s.e(R.choice(F),d+1))
      if k<.9: return '%s(%s)'%(t,s.e(R.choice(I),d+1))
      return '(-%s)'%s.e(t,d+1)
    if k<.58: return '(%s %s %s)'%(s.e(t,d+1),R.choice(['+','-','*','&','|','^','&^']),R.choice([s.e(t,d+1),c(t)]))
    if k<.66: return '(%s %s (%s | 1))'%(s.e(t,d+1),R.choice('/%'),s.e(t,d+1))
    if k<.76:
      u=R.choice(I); q='(%s & %d)'%(s.e(u,d+1),R.choice([7,31,63,127 if bits(u)>8 else 63]));
      return '(%s %s %s)'%(s.e(t,d+1),R.choice(['<<','>>']),R.choice([q,q,str(R.choice([0,1,3,7,8,15,31,33,63,64,70]))]))
    if k<.90: return '%s(%s)'%(t,s.e(R.choice(I),d+1))
    if k<.95: return '(%s%s)'%(R.choice('-^'),s.e(t,d+1))
    s.k+=1
    if t in U: return '%s(%s)'%(t,s.e(U[t],d+1))
    return R.choice(['id(%d, %s)','minmax(%d, %s)'])%(s.k,s.e(t,d+1))
  def cond(s):
    t=R.choice(I+F); return '%s %s %s'%(s.e(t,2),R.choice(['<','<=','==','!=','>','>=']),s.e(t,2))
  def stmt(s):
    t=R.choice(I+I+F); k=R.randint(0,11); x=R.choice(s.v[t]); s.k+=1; n=s.k
    if k<=2: return '%s = %s'%(x,s.e(t))
    if k==3 and t in I: return '%s %s= %s'%(x,R.choice(['+','-','*','&','|','^','&^']),s.e(t,1))
    if k==4 and t in I: u=R.choice(I); return '%s %s= %s & %d'%(x,R.choice(['<<','>>']),s.e(u,2),R.choice([7,15,63]))
    if k==5 and t in I: return 'a_%s[ix(%d, int(%s))] %s= %s'%(t,n,s.e(R.choice(I),2),R.choice(['+','-','*','^','|']),s.e(t,2))
    if k==6 and t in I: return 'm_%s[%s] %s= %s'%(t,s.e(t,2),R.choice('+-*^'),s.e(t,2))
    if k==7: return 'if %s { %s = %s } else { %s-- }'%(s.cond(),x,s.e(t,2),x)
    if k==8: y=R.choice([q for q in s.v[t] if q!=x] ); return '%s, %s = %s, %s'%(x,y,s.e(t,2),s.e(t,2))
    if k==9 and t in I: return 'a_%s[ix(%d, 1)], a_%s[ix(%d, 2)] = %s, a_%s[ix(%d, 1)]'%(t,n,t,n+500,s.e(t,2),t,n+900)
    if k==10: return 'fmt.Println("s%d", %s, %s, %s)'%(n,s.e(t,1),s.e(R.choice(I),1),s.cond())
    return '%s%s'%(x,R.choice(['++','--']))
  def gen(s,i):
    o=['func f%d(p int64) {'%i]
    for t in I+F:
      o.append('\t%s, %s := %s(p), %s(%s)'%(*s.v[t],t,t,c(t)))
      if t in I: o.append('\ta_%s, m_%s := [4]%s{%s(p)}, map[%s]%s{}'%(t,t,t,t,t,t))
    for _ in range(25): o.append('\t'+s.stmt().replace('\n','\n\t'))
    for t in I+F: o.append('\tfmt.Println("%s", %s, %s%s)'%(t,*s.v[t],', a_%s, m_%s'%(t,t) if t in I else ''))
    return '\n'.join(o)+'\n}'
# float to integer conversions out of range are implementation specific: the generator never makes one
H='''package main

import "fmt"

type My8 int8
type MyU uint16
type My32 int32
type MyF float32
type ints interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

func id[T any](n int, v T) T { fmt.Println("id", n, v); return v }
func minmax[T ints](n int, v T) T {
	w := v*3 + 1
	return max(min(v, w), w>>1) ^ v<<2
}
func ix(n, v int) int { fmt.Println("ix", n, v&3); return v & 3 }

func main() {
	for i, f := range []func(int64){%s} {
		for _, p := range []int64{0, 1, -1, 200, -40000, 1 << 40, -1 << 63} {
			fmt.Println("== f", i, p)
			f(p)
		}
	}
}
'''
open(D+'/main.go','w').write(H.replace('%s',', '.join('f%d'%i for i in range(N))))
for b in range(0,N,10): open(D+'/g%d.go'%b,'w').write('package main\n\nimport "fmt"\n\n'+'\n\n'.join(G().gen(i) for i in range(b,min(N,b+10)))+'\n')
