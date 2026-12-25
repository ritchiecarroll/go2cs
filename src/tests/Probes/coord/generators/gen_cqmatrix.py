# gen_cpmatrix.py NAME SEED [COUNT]   random functions that copy, assign, swap, box and hand on values that hold arrays: generic over any, generic over
# ~[2]int, and with concrete types. Every function returns all its variables, and its caller prints them beside the arguments it still holds.
import io,os,random,sys
name,seed,count=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]) if len(sys.argv)>3 else 120
R=random.Random(name+str(seed))
class Mode:
    def __init__(s,kind,E,suffix):
        s.kind,s.E,s.suf=kind,E,suffix; g='[E]' if kind!='plain' else suffix
        s.T={'E':E,'P':'cell'+g,'T':'twin'+g,'N':'named'+g,'W':'[2]'+E,'Q':'pack'+g,'SP':'[]cell'+g,'SE':'[]'+E,'MP':'map[int]cell'+g,'PP':'*cell'+g,'PE':'*'+E,'PQ':'*pack'+g}
VAL=['E','P','T','N','W','Q']
class Fn:
    def __init__(s,m,i):
        s.m,s.i=m,i; s.n=0; s.calm=R.random()<.55; s.core=m.kind=='core' or (m.kind=='plain' and m.E=='[2]int')
        s.vars=[('e1','E'),('e2','E'),('e3','E'),('x','P'),('y','P'),('q','Q'),('w','W'),('sp','SP'),('m','MP'),('px','PP')]; s.logs=[]
        s.idx=[]
    def new(s): s.n+=1; return 'v%d'%s.n
    def of(s,t): return [v for v,k in s.vars if k==t]
    def ix(s): return R.choice(['0','1']+s.idx*2)
    # places of type t: (text, root, through a pointer, slice or map)
    def places(s,t):
        P=[(v,v,False) for v in s.of(t)]
        if t=='E':
            for v in s.of('P')+s.of('T')+s.of('N'): P.append((v+'.V',v,False))
            for v in s.of('W'): P.append(('%s[%s]'%(v,s.ix()),v,False))
            for v in s.of('Q'): P+=[(v+'.a.V',v,False),('%s.w[%s]'%(v,s.ix()),v,False)]
            for v in s.of('SP'): P.append(('%s[%s].V'%(v,s.ix()),v,True))
            for v in s.of('PP'): P.append((v+'.V',v,True))
            for v in s.of('PE'): P.append(('*'+v,v,True))
        elif t=='P':
            for v in s.of('Q'): P.append((v+'.a',v,False))
            for v in s.of('SP'): P.append(('%s[%s]'%(v,s.ix()),v,True))
            for v in s.of('PP'): P.append(('*'+v,v,True))
            for v in s.of('PQ'): P.append((v+'.a',v,True))
        elif t=='W':
            for v in s.of('Q'): P.append((v+'.w',v,False))
            for v in s.of('PQ'): P.append((v+'.w',v,True))
        elif t=='Q':
            for v in s.of('PQ'): P.append(('*'+v,v,True))
        return P
    def place(s,t,own=False):
        P=[p for p in s.places(t) if not own or not p[2]]
        return R.choice(P) if P else None
    def expr(s,t,d=0):
        T=s.m.T; r=R.random()
        if t in ('SP','SE','MP'):
            if t=='SP': return '%s{%s, %s}'%(T[t],s.expr('P',1),s.expr('P',1))
            if t=='SE': return '%s{%s, %s}'%(T[t],s.expr('E',1),s.expr('E',1))
            return '%s{1: %s, 2: %s}'%(T[t],s.expr('P',1),s.expr('P',1))
        if t=='P' and r<.08 and s.m.kind=='plain' and s.of('MP'): return '%s[%s]'%(R.choice(s.of('MP')),R.choice('12'))
        if t in ('P','T','N') and .08<=r<.22 and d<2:
            o=R.choice([k for k in ('P','T','N') if k!=t]); return '%s(%s)'%(T[t],s.expr(o,d+1))
        if not s.calm and r>.93 and d<1:
            if t=='P': return R.choice(['pass%s(%s, %s)','other%s(%s, %s)'])%(s.m.suf,s.expr('P',2),s.expr('P',2))
            if t=='E': return 'inner%s(%s)'%(s.m.suf,s.expr('P',2))
        p=s.place(t)
        if p and (r<.85 or d>=2): return p[0]
        if t=='E': return p[0]
        if t=='W': return '%s{%s, %s}'%(T[t],s.expr('E',d+1),s.expr('E',d+1))
        if t=='Q': return '%s{a: %s, w: %s, s: "%s"}'%(T[t],s.expr('P',d+1),s.expr('W',d+1),R.choice('abc'))
        return '%s{V: %s, n: %d}'%(T[t],s.expr('E',d+1),R.randrange(9))
    def stmt(s,ind,depth):
        t=R.choice(VAL+['E','P','P']); r=R.random(); tab='\t'*ind
        if r<.30 and depth==0:
            t=R.choice(VAL+['P','P','E','SP','SE','MP'] if R.random()<.4 else VAL+['P','P','E']); e=s.expr(t); v=s.new()
            f=R.random(); o=[tab+('%s := %s'%(v,e) if f<.7 else 'var %s = %s'%(v,e) if f<.85 else 'var %s %s = %s'%(v,s.m.T[t],e))]; s.vars.append((v,t)); return o
        if r<.62:
            p=s.place(t)
            if not p: return s.stmt(ind,depth)
            return [tab+'%s = %s'%(p[0],s.expr(t))]
        if r<.70:
            a,b=s.place(t),s.place(t)
            if not a or not b or a[0]==b[0] or a[1]==b[1]: return s.stmt(ind,depth)
            return [tab+'%s, %s = %s, %s'%(a[0],b[0],b[0],a[0])]
        if r<.75:
            u=R.choice(VAL); a,b=s.place(t,True),s.place(u,True)
            if not a or not b or a[1]==b[1]: return s.stmt(ind,depth)
            return [tab+'%s, %s = %s, %s'%(a[0],b[0],s.expr(t),s.expr(u))]
        if r<.80 and s.core:
            p=s.place('E'); base=p[0] if not p[0].startswith('*') else '(%s)'%p[0]
            return [tab+R.choice(['%s[%s] = %d','%s[%s] += %d'])%(base,s.ix(),R.randrange(10,99))]
        if r<.86 and depth<2:
            o=[tab+R.choice(['if c {','if !c {'])]; o+=s.block(ind+1,depth+1)
            if R.random()<.4: o+=[tab+'} else {']+s.block(ind+1,depth+1)
            return o+[tab+'}']
        if r<.91 and depth<2:
            i='i%d'%s.n; s.n+=1; s.idx.append(i); b=s.block(ind+1,depth+1); s.idx.remove(i)
            return [tab+'for %s := 0; %s < 2; %s++ {'%(i,i,i)]+b+[tab+'}']
        if r<.95 and depth<2:
            k=R.choice([('W','E'),('SP','P'),('SE','E')]); vs=s.of(k[0])
            if not vs: return s.stmt(ind,depth)
            src=R.choice(vs); v=s.new(); s.vars.append((v,k[1])); b=s.block(ind+1,depth+1); q=s.place(k[1]); s.vars.remove((v,k[1]))
            b.append('\t'*(ind+1)+'%s = %s'%((q if q[1]!=v else (('x','x',0) if k[1]=='P' else ('e1','e1',0)))[0],v)); return [tab+'for _, %s := range %s {'%(v,src)]+b+[tab+'}']
        if depth==0 and R.random()<.5:
            y=R.choice(VAL[:4]+['Q']); L=s.place(y,True); M=s.place(y,True); T=s.m.T[y]; v=s.new(); i='i%d'%s.n; s.n+=1
            if L and M and L[1]!=M[1]:
                k=R.randrange(9 if not s.calm else 2); t1=tab+'\t'; t2=t1+'\t'; z=s.place(y,True)[0]
                if k==0:
                    o=[tab+'%ss := make([]%s, 2)'%(v,T)] if y not in ('P','E') else [tab+'%ss := []%s{%s, %s}'%(v,T,s.expr(y,2),s.expr(y,2))]
                    if y in ('P','E'): s.vars.append((v+'s',{'P':'SP','E':'SE'}[y]))
                if k==0: return o+[tab+'for %s, %s := %s, 0; %s < 2; %s++ {'%(v,i,L[0],i,i),t1+'%ss[%s] = %s'%(v,i,v),t1+'%s = %s'%(L[0],M[0]),tab+'}']+([tab+'%s = %ss[1]'%(z,v)] if y not in ('P','E') else [])
                if k==1: return [tab+'%s := %s'%(v,L[0]),tab+'%s = %s'%(L[0],M[0]),tab+'if c {',t1+'%s = %s'%(M[0],v),tab+'}',tab+'%s = %s'%(z,v)]
                if k==2: return [tab+'func(p %s) {'%T,t1+'%s = %s'%(L[0],M[0]),t1+'%s = p'%z,tab+'}(%s)'%L[0]]
                if k==3: return [tab+'%s := make(chan %s, 2)'%(v,T),tab+'%s <- %s'%(v,L[0]),tab+'%s = %s'%(L[0],M[0]),tab+'%s <- %s'%(v,L[0]),tab+'%s = <-%s'%(M[0],v),tab+'%s = <-%s'%(z,v)]
                if k==4: return [tab+'var %s any = %s'%(v,L[0]),tab+'%s = %s'%(L[0],M[0]),tab+'%s = %s.(%s)'%(z,v,T)]
                if k==5: return [tab+'switch %s := any(%s).(type) {'%(v,L[0]),tab+'case %s:'%T,t1+'%s = %s'%(L[0],M[0]),t1+'%s = %s'%(z,v),tab+'}']
                if k==6: return [tab+'var %s []func() %s'%(v,T),tab+'for %s, u := 0, %s; %s < 3; %s++ {'%(i,L[0],i,i),t1+'%s = append(%s, func() %s { return u })'%(v,v,T),t1+'if %s == 1 {'%i,t2+'u = %s'%M[0],t1+'}',tab+'}',tab+'%s = %s[1]()'%(L[0],v),tab+'%s = %s[0]()'%(z,v)]
                if k==7: return [tab+'func() {',t1+'defer func(p %s) { %s = p }(%s)'%(T,z,L[0]),t1+'%s = %s'%(L[0],M[0]),tab+'}()']
                if k==8:
                    q=s.place('P',True)[0]; e=s.place('E',True)[0]; w=s.place('P',True)[0]
                    return [tab+'%s := %s.With'%(v,q),tab+'%s = %s'%(q,w),tab+'%s = %s(%s)'%(w,v,e)] if R.random()<.5 else [tab+'func() {',t1+'defer %s.Into(&%s)'%(q,w),t1+'%s = %s'%(q,s.place('P',True)[0]),tab+'}()']
        if s.calm: return s.stmt(ind,depth)
        r=R.random()
        if r<.25 and depth==0:
            k,pk=R.choice([('P','PP'),('E','PE'),('Q','PQ')]); p=s.place(k,True); v=s.new(); s.vars.append((v,pk)); return [tab+'%s := &%s'%(v,p[0])]
        if r<.45: return [tab+'func() {']+s.block(ind+1,2)+[tab+'}()']
        p=s.place('P',True)
        if r<.6: return [tab+'%s.Set(%s)'%(p[0],s.expr('E',2))]
        if r<.75: return [tab+'%s = %s.With(%s)'%(p[0],s.place('P',True)[0],s.expr('E',2))]
        if r<.9: return [tab+'change%s(&%s, %s)'%(s.m.suf,p[0],s.expr('E',2))]
        return [tab+'%s = (*%s).V'%(s.place('E')[0],R.choice(s.of('PP')))]
    def block(s,ind,depth):
        o=[]; keep=list(s.vars)
        for _ in range(R.randrange(1,4)): o+=s.stmt(ind,max(depth,1))
        if R.random()<.35:
            t=R.choice(VAL); v=s.new(); o.append('\t'*ind+'%s := %s'%(v,s.expr(t))); o+=s.stmt(ind,max(depth,1)); q=s.place(t); o.append('\t'*ind+('%s = %s'%(q[0],v) if q else '_ = %s'%v))
        s.vars=keep; return o
    def body(s):
        o=[]
        for _ in range(R.randrange(4,11)): o+=s.stmt(1,0)
        T=s.m.T; g=lambda t,f='%s': ', '.join(f%v for v in s.of(t))
        o.append('\treturn out%s{'%('[E]' if s.m.kind!='plain' else s.m.suf))
        for fld,t,f in (('es','E','%s'),('ps','P','%s'),('ts','T','%s'),('ns','N','%s'),('ws','W','%s'),('qs','Q','%s'),('ses','SE','%s'),('sps','SP','%s'),('ms','MP','%s')):
            if s.of(t): o.append('\t\t%s: []%s{%s},'%(fld,T[t],g(t,f)))
        o.append('\t\tps2: []%s{%s},'%(T['P'],g('PP','*%s')))
        if s.of('PE'): o.append('\t\tes2: []%s{%s},'%(T['E'],g('PE','*%s')))
        if s.of('PQ'): o.append('\t\tqs2: []%s{%s},'%(T['Q'],g('PQ','*%s')))
        return o+['\t}']
def types(m):
    g=m.suf if m.kind=='plain' else ('[E any]' ); T=m.T; E=m.E; h=m.suf if m.kind=='plain' else '[E]'
    return '''type cell%(g)s struct {
	V %(E)s
	n int
}
type twin%(g)s struct {
	V %(E)s
	n int
}
type named%(g)s cell%(h)s
type pack%(g)s struct {
	a cell%(h)s
	w [2]%(E)s
	s string
}
type out%(g)s struct {
	es, es2  []%(E)s
	ps, ps2  []cell%(h)s
	ts       []twin%(h)s
	ns       []named%(h)s
	ws       [][2]%(E)s
	qs, qs2  []pack%(h)s
	ses      [][]%(E)s
	sps      [][]cell%(h)s
	ms       []map[int]cell%(h)s
}

func (p *cell%(h)s) Set(e %(E)s) { p.V = e; p.n++ }
func (p cell%(h)s) With(e %(E)s) cell%(h)s { p.V = e; p.n += 10; return p }
func (p cell%(h)s) Into(q *cell%(h)s) { *q = p }
'''%dict(g=g,E=E,h=h)
def helpers(m):
    tp={'any':'[E any]','core':'[E ~[2]int]','plain':m.suf}[m.kind]; P=m.T['P']; E=m.E; s=m.suf
    f=lambda n: n+s+(tp if m.kind!='plain' else '')
    return '''func %s(a, b %s) %s { a = b; return a }
func %s(a, b %s) %s { c := a; a, b = b, a; _ = b; return c }
func %s(a %s) %s { return a.V }
func %s(p *%s, e %s) { p.V = e; p.n += 100 }
func %s(name string, v func(int) %s, f func(e1, e2, e3 %s, x, y %s, q %s, w %s, sp %s, m %s, px *%s, c bool) out%s) {
	for _, c := range []bool{false, true} {
		e1, e2, e3 := v(1), v(2), v(3)
		x, y := %s{V: v(4), n: 1}, %s{V: v(5), n: 2}
		q := %s{a: %s{V: v(6), n: 3}, w: %s{v(7), v(8)}, s: "q"}
		w := %s{v(9), v(10)}
		sp := %s{{V: v(11), n: 4}, {V: v(12), n: 5}}
		m := %s{1: {V: v(13), n: 6}, 2: {V: v(14), n: 7}}
		p := %s{V: v(15), n: 8}
		o := f(e1, e2, e3, x, y, q, w, sp, m, &p, c)
		fmt.Println(name, c, "OUT", o)
		fmt.Println(name, c, "ARGS", e1, e2, e3, x, y, q, w, sp, m, p)
	}
}
'''%(f('pass'),P,P,f('other'),P,P,f('inner'),P,E,f('change'),P,E,f('run'),E,E,P,m.T['Q'],m.T['W'],m.T['SP'],m.T['MP'],P,('[E]' if m.kind!='plain' else s),P,P,m.T['Q'],P,m.T['W'],m.T['W'],m.T['SP'],m.T['MP'],P)
any_,core=Mode('any','E',''),Mode('core','E','K'); pA,pR=Mode('plain','[2]int','A'),Mode('plain','rec','R')
o=['package main','','import "fmt"','','type rec struct {\n\tA [2]int\n\tS string\n}','type duo [2]int','type box struct{ r rec }','',types(any_),types(pA),types(pR),helpers(any_),helpers(core),helpers(pA),helpers(pR)]; calls=[]
inst={'any':['[2]int','rec','[2][2]int','int','string','duo','box'],'core':['[2]int','duo']}
maker={'[2]int':'vA','rec':'vR','[2][2]int':'vAA','int':'vI','string':'vS','duo':'vD','box':'vB'}
for i in range(count):
    m=R.choice([any_,any_,any_,core,core,pA,pR]); f=Fn(m,i); n='f%d'%i; T=m.T; tp={'any':'[E any]','core':'[E ~[2]int]','plain':''}[m.kind]; b=f.body()
    o.append('func %s%s(e1, e2, e3 %s, x, y %s, q %s, w %s, sp %s, m %s, px *%s, c bool) out%s {'%(n,tp,m.E,T['P'],T['Q'],T['W'],T['SP'],T['MP'],T['P'],'[E]' if m.kind!='plain' else m.suf)); o+=b; o.append('}\n')
    if m.kind=='plain': calls.append('\trun%s("%s", %s, %s)'%(m.suf,n,maker[m.E],n))
    else:
        for E in (R.sample(inst['any'],3)+['[2]int'] if m.kind=='any' else inst['core']): calls.append('\trun%s("%s %s", %s, %s[%s])'%(m.suf,n,E,maker[E],n,E))
o.append('''func vA(k int) [2]int     { return [2]int{k, k + 50} }
func vR(k int) rec        { return rec{[2]int{k, k + 50}, fmt.Sprint("r", k)} }
func vAA(k int) [2][2]int { return [2][2]int{{k, k + 50}, {k + 100, k + 150}} }
func vI(k int) int        { return k }
func vS(k int) string     { return fmt.Sprint("s", k) }
func vD(k int) duo        { return duo{k, k + 50} }
func vB(k int) box        { return box{vR(k)} }
''')
parts=[calls[i:i+40] for i in range(0,len(calls),40)]
for k,p in enumerate(parts): o+=['func part%d() {'%k]+p+['}\n']
o+=['func main() {']+['\tpart%d()'%k for k in range(len(parts))]+['}']
os.makedirs(name,exist_ok=True); io.open(name+'/main.go','w',encoding='utf-8',newline='\n').write('\n'.join(o)+'\n'); io.open(name+'/go.mod','w',newline='\n').write('module example.com/%s\n\ngo 1.23\n'%name)
