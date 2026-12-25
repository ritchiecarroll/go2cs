# defgen.py SEED N NAME: deferred, spawned and plain calls with constants for every parameter type, and switches with fallthrough
import random,sys,os,re,subprocess
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice; P=lambda p: random.random()<p
num=['5','7%4','1<<3','cI','cI+1','cI*2','-cI','(3)','cI<<1','0x1F',"'a'","'a'+1",'cI|8','cI&^1','+cI','^0+9','10/3','tI-tI+2']
flo=num+['1.5','cF','cF*2','-cF','3/2.0','1e2','cF+cI']; strs=['"s"','"a"+"b"','""','cS','cS+"x"','`r`','"a"+cS+"b"']; bo=['true','!cB','1<2','cB','"a"<"b"','cI==5']
T={'int':num,'int8':num,'uint8':[x for x in num if '-' not in x],'uint16':[x for x in num if '-' not in x],'int32':num,'int64':num+['1<<40'],'uint64':[x for x in num if '-' not in x]+['1<<63'],'rune':num,'byte':[x for x in num if '-' not in x],'float32':flo,'float64':flo,'string':strs,'bool':bo,'any':flo+strs+bo+['nil','1i'],'Lv':num,'U8':[x for x in num if '-' not in x],'Nm':['"s"'],'Fl':flo,'complex128':flo+['1i','2+3i'],'fmt.Stringer':['Lv(3)','Lv(cI)','tL','nil'],'error':['nil'],'[]int':['nil','[]int{cI}'],'*int':['nil'],'func()':['nil'],'uintptr':['5','cI']}
ty=lambda: R(list(T)); A=[]; F=[]; calls=[]
def pick(t): 
    x=R(T[t]); return x if 'tI' not in x else ('3' if t!='int' else x)
def body(i):
    k=random.random(); ps=[ty() for _ in range(random.randint(0,2))]; v=ty() if P(.6) else None; kind=R(['func','lit','meth','pmeth','var','gen','field','iface'])
    sig=', '.join(f'p{j} {t}' for j,t in enumerate(ps)); sig+=(', ' if sig and v else '')+(f'v ...{v}' if v else '')
    show=f'show("{i}"'+''.join(f', p{j}' for j in range(len(ps)))+')'+(f'\n\tfor _, x := range v {{ show("{i}v", x) }}' if v else '')
    args=lambda: ', '.join([pick(t) for t in ps]+([pick(v) for _ in range(random.randint(0,3))] if v else []))
    if kind=='func': F.append(f'func f{i}({sig}) {{ {show} }}'); c=f'f{i}'
    elif kind=='meth': F.append(f'func (Lv) m{i}({sig}) {{ {show} }}'); c=f'Lv(1).m{i}'
    elif kind=='pmeth': F.append(f'func (r *Rc) m{i}({sig}) {{ {show} }}'); c=f'rc.m{i}'
    elif kind=='var': F.append(f'var f{i} = func({sig}) {{ {show} }}'); c=f'f{i}'
    elif kind=='gen': F.append(f'func f{i}[Q any]({"q Q"+(", " if sig else "")+sig}) {{ show("{i}q", q); {show} }}'); c=f'f{i}[{R(["int","any","string"])}]' ; q=c.split('[')[1][:-1]; a0=args; args=lambda: pick(q)+(', ' if ps or v else '')+a0(); args2=args
    elif kind=='field': F.append(f'type H{i} struct{{ f func({sig}) }}\n\nvar h{i} = H{i}{{func({sig}) {{ {show} }}}}'); c=f'h{i}.f'
    elif kind=='iface': F.append(f'type I{i} interface{{ m{i}({sig}) }}\ntype im{i} struct{{}}\n\nfunc (im{i}) m{i}({sig}) {{ {show} }}\n\nvar i{i} I{i} = im{i}{{}}'); c=f'i{i}.m{i}'
    else: c=f'func({sig}) {{ {show} }}'
    a=[args() for _ in range(3)]
    if kind=='pmeth': a=[re.sub(r'\bcF\b','2.5',re.sub(r'\bcI\b','5',x)) for x in a]
    if kind=='gen': a=[re.sub(r', $','',x) for x in a]
    return f'func t{i}() {{\n\tdefer {c}({a[0]})\n\tw.Add(1)\n\tgo func() {{ defer w.Done(); defer {c}({a[1]}) }}()\n\tw.Wait()\n\t{c}({a[2]})\n}}'
def sw(i):
    tag=R(['','n','s','any(n)']); L=[]; n=random.randint(2,6); d=random.randint(0,n) if P(.7) else -1; seen=set()
    def cond():
        if tag=='': return R([f'n > {random.randint(0,5)}',f'n == {random.randint(0,5)}',f'ask({random.randint(0,9)}, n%2 == 0)',f'ask({random.randint(0,9)}, n < 3)','s == "b"',f'ask(1, n > 2) && ask(2, n < 5)'])
        for _ in range(50):
            x=str(random.randint(0,7)) if tag!='s' else f'"{R("abcdefg")}"'
            if P(.25) and tag=='n': return f'num({random.randint(0,6)})'
            if x not in seen: seen.add(x); return x
        return 'num(9)' if tag!='s' else 'str("z")'
    cl=[('default' if j==d else 'case '+', '.join(cond() for _ in range(R([1,1,2])))) for j in range(n)]
    for j,c in enumerate(cl):
        L.append(c+':'); L.append(f'fmt.Print(" c{j}")')
        if P(.2): L.append(f'if n == {random.randint(0,5)} {{ break }}')
        if P(.15): L.append(f'if n == {random.randint(0,5)} {{ continue }}')
        if P(.1): L.append('n += 2')
        if j<n-1 and P(.5): L.append('fallthrough')
    ini=R(['','','n := n+1; ','fmt.Print(" i"); '])
    return f'func t{i}() {{\n\tfor n := range 7 {{\n\ts := string(rune(97 + n)); _ = s\n\tfmt.Print("{i} ", n, ":")\n\tswitch {ini}{tag} {{\n\t'+'\n\t'.join(L)+'\n\t}\n\tfmt.Println(" e", n)\n\t}\n}'
src='''package main

import (
	"fmt"
	"sync"
)

type (
	Lv int
	U8 uint8
	Nm string
	Fl float32
	Rc struct{ n int }
)

func (l Lv) String() string { return fmt.Sprint("Lv", int(l)) }

const (
	cI     = 5
	cF     = 2.5
	cS     = "c"
	cB     = true
	tI int = 6
	tL  Lv = 4
)

var rc = &Rc{}
var w sync.WaitGroup

func show(n string, vs ...any) {
	fmt.Print(n)
	for _, v := range vs {
		if f, ok := v.(func()); ok {
			fmt.Print(" func ", f == nil)
			continue
		}
		fmt.Printf(" %T=%v", v, v)
	}
	fmt.Println()
}
func ask(i int, b bool) bool { fmt.Print(" ?", i); return b }
func num(i int) int          { fmt.Print(" #", i); return i }
func str(s string) string    { fmt.Print(" $", s); return s }

'''
B=[]
for i in range(N):
    n0=len(F); b=body(i) if P(.6) else sw(i); B.append((i,b,F[n0:]))
d=f'./{name}'; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
def write(): open(d+'/main.go','w').write(src+'\n\n'.join('\n\n'.join(f+[b]) for _,b,f in B)+'\n\nfunc main() {\n'+'\n'.join(f'\tt{i}()' for i,_,_ in B)+'\n}\n')
write()
for _ in range(40):
    out=subprocess.run(['go','vet','.'],cwd=d,capture_output=True,text=True).stderr if False else subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=d,capture_output=True,text=True).stderr
    bad={int(m) for m in re.findall(r'main\.go:(\d+):',out)}
    if not bad:
        if out: print(out[:300])
        break
    L=open(d+'/main.go').read().split('\n'); drop=set()
    for x in bad:
        m=None
        for j in list(range(x-1,-1,-1)):
            m=re.match(r'func t(\d+)\(|func (?:\(.*?\) )?[fm](\d+)|var [fhi](\d+)|type [HI](\d+)|type im(\d+)',L[j])
            if m: break
        if m: drop.add(int(next(g for g in m.groups() if g)))
    if not drop: print(out[:300]); break
    B=[b for b in B if b[0] not in drop]; write()
print(name,len(B),'functions')
