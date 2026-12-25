import os,random,sys
# x78a: integer/duration expressions full of conversions to the operand's own type, shifts of constant sums, large constants of defined ints
r=random.Random(int(sys.argv[1])); N=int(sys.argv[2])
TY=['int','int8','uint8','int16','uint16','int32','uint32','int64','uint64','uint','Size','Tiny','Sh','Dur','time.Duration','F','float64']
VAR={t:('v'+t.replace('.','_')) for t in TY}
isf=lambda t:t in('F','float64')
def lit(t):
    if isf(t): return r.choice(['1.5','2','0.25','3'])
    return r.choice(['1','2','3','5','7','100'])
def ex(t,d):
    if d<=0:
        k=r.randrange(5)
        return VAR[t] if k<3 else lit(t) if k==3 else f'{t}({lit(t)})'
    k=r.randrange(12)
    a=lambda:ex(t,d-1)
    if k<4:
        op=r.choice(['+','-','*'] if isf(t) else ['+','-','*','&','|','^','&^'])
        return f'{a()} {op} {a()}'
    if k<8: return f'{t}({a()})'
    if k==8: return f'({a()})'
    if k==9: return f'-({a()})' if r.random()<.5 else f'-{t}({a()})'
    if k==10 and not isf(t): return f'{t}({a()}) {r.choice(["<<",">>"])} {r.choice(["n","1","2","uint(n)","(n + 1)"])}'
    if k==11 and not isf(t): return f'^{t}({a()})'
    return f'{t}({a()}) * {lit(t)}'
B={'int8':(-128,127),'uint8':(0,255),'int16':(-2**15,2**15-1),'uint16':(0,2**16-1),'Tiny':(0,255),'Sh':(-2**15,2**15-1),'int32':(-2**31,2**31-1),'uint32':(0,2**32-1),'int64':(-2**63,2**63-1),'int':(-2**63,2**63-1),'Size':(-2**63,2**63-1),'Dur':(-2**63,2**63-1),'uint64':(0,2**64-1)}
def cst():
    t=r.choice(list(B)); lo,hi=B[t]; m=r.randrange(1,hi//2); k=r.randrange(1,hi-m)
    sh=r.choice(['n','1','uint(n)','n + 2'])
    f=r.choice(['({t}({a}) + {t}({b})) << {s}','({t}({a}) + {t}({b})) >> {s}','{t}({a}) << {s}','any({t}({a}) + {t}({b}))','two({t}({a}) + {t}({b}), {t}({b}))','{t}({t}({a}) | {t}({b})) << {s}','any(c{u} | 1)','c{u} + {v}','any(c{u})','(c{u} - 1) << {s}','{t}(c{u}) >> {s}','[]any{{c{u} | 2, {t}(3)}}'])
    return f.format(t=t,a=m,b=k,s=sh,u=t,v=VAR[t])
s='package main\n\nimport (\n\t"fmt"\n\t"time"\n)\n\ntype (\n\tSize int\n\tTiny uint8\n\tSh int16\n\tDur int64\n\tF float64\n)\n\nconst (\n'+''.join(f'\tc{t} {t} = {hi//2+ (3 if hi<300 else 12345%hi)//2}\n' for t,(lo,hi) in B.items())+')\n\nfunc two[T any](a, b T) T { return a }\n\nfunc show(i int, v any) { fmt.Printf("%d %T %v\\n", i, v, v) }\n\nvar n = 3\n\n'
body=[]
for i in range(N):
    e=cst() if i%4==0 else ex(r.choice(TY),r.randrange(1,5)); body.append((i,e))
s+='func vars() ('+', '.join(f'{VAR[t]} {t}' for t in TY)+') {\n'+''.join(f'\t{VAR[t]} = {r.randrange(1,120)}\n' for t in TY)+'\treturn\n}\n\n'
P=[body[i:i+60] for i in range(0,N,60)]
for j,p in enumerate(P):
    s+=f'func p{j}() {{\n\t'+', '.join(VAR[t] for t in TY)+' := vars()\n\t'+', '.join('_' for t in TY)+' = '+', '.join(VAR[t] for t in TY)+'\n'
    for i,e in p:
        s+= f'\tshow({i}, {e})\n' if r.random()<.6 else f'\t{{\n\t\tx := {e}\n\t\tshow({i}, x)\n\t\tif y := {e}; y == x {{\n\t\t\tfmt.Print("=")\n\t\t}}\n\t}}\n'
    s+='}\n\n'
s+='func main() {\n'+''.join(f'\tp{j}()\n' for j in range(len(P)))+'}\n'
open(sys.argv[3]+'/main.go','w').write(s)

# Go refuses some lines (a constant that overflows, a division by a constant zero), so they come out until it builds.
import re,subprocess
for _ in range(15):
    said=''.join(subprocess.run(c,cwd=sys.argv[3],capture_output=True,text=True).stderr for c in (['go','vet','.'],['go','build','-gcflags=-e','-o',os.devnull,'.']))
    bad=sorted({int(n) for n in re.findall(r'main\.go:(\d+)',said)})
    if not bad: break
    L=open(sys.argv[3]+'/main.go',encoding='utf-8').read().split('\n')
    for n in bad:
        l=L[n-1].strip()
        if l.startswith('show('): L[n-1]=''
        elif l.startswith('x := '): L[n-1]='\t\tx := 0'; L[n+1]='\t\tif y := 0; y == x {'
        elif l.startswith('if y'): L[n-1]='\t\tif y := 0; y == x {'; L[n-3]='\t\tx := 0'
    open(sys.argv[3]+'/main.go','w',encoding='utf-8').write('\n'.join(L))
