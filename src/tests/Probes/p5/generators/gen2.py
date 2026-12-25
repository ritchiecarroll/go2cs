import random,sys
random.seed(int(sys.argv[1]))
# constants b1.. ; expressions in go constant arithmetic, value computed here exactly
B=[1,3,8,30,31,32,33,62,63]
types={'uint8':8,'uint16':16,'uint32':32,'uint64':64,'uint':64,'uintptr':64,'int':-64,'int64':-64,'int32':-32,'U8':8,'U32':32,'U64':64,'UP':64,'UI':64,'I64':-64,'int8':-8,'float64':0,'F64':0}
def fits(v,t):
    b=types[t]
    if b==0: return abs(v)<(1<<53) or bin(abs(v)).count('1')<20
    return 0<=v<(1<<b) if b>0 else -(1<<(-b-1))<=v<(1<<(-b-1))
def atom(d):
    k=random.random()
    if k<.55 or d==0:
        b=random.choice(B); return f'1<<b{b}',1<<b,5
    if k<.7:
        c=random.choice([1,2,3,5,7,0x55]); return str(c),c,9
    if k<.8:
        b=random.choice(B[:3]); return f'b{b}',b,9
    l,v,p=expr(d-1); return f'({l})',v,9
def expr(d):
    if random.random()<.15:
        l,v,p=expr(d-1) if d>0 else atom(0)
        o=random.choice('-^'); return f'{o}({l})',(-v if o=='-' else ~v),6
    op=random.choice(['+','-','*','*','/','%','|','^','&','&^','<<','>>','+','-'])
    p={'+':4,'-':4,'|':4,'^':4}.get(op,5)
    a,av,ap=atom(d);
    if ap<p: a=f'({a})'
    if op in('<<','>>'):
        n=random.choice([1,2,8,28]+B); s=str(n) if random.random()<.5 or n not in B else f'b{n}'
        v=av<<n if op=='<<' else av>>n
        return f'{a} {op} {s}',v,5
    b,bv,bp=atom(d)
    if bp<=p: b=f'({b})'
    if op in '/%' and bv<=0: return expr(d)
    if op in '/%' and av<0: return expr(d)
    v={'+':av+bv,'-':av-bv,'*':av*bv,'/':av//bv if bv else 0,'%':av%bv if bv else 0,'|':av|bv,'^':av^bv,'&':av&bv,'&^':av&~bv}[op]
    if abs(v)>=1<<200: return expr(d)
    return f'{a} {op} {b}',v,p
out=['package main','import "fmt"','const (']+[f'b{b} = {b}' for b in B]+[')','type U8 uint8','type U32 uint32','type U64 uint64','type UP uintptr','type UI uint','type I64 int64','type F64 float64','type S[T any] struct{ F T }']
calls=[]
n=0
while n<2500:
    e,v,p=expr(random.choice([0,1,1,2]))
    ts=[t for t in types if fits(v,t)]
    if not ts: continue
    if '<<' not in e or 'b' not in e: continue
    t=random.choice(ts); f=random.randrange(12)
    if types[t]==0 and f in(1,2,3,7,11): f=random.choice([0,4,5,6,8,9,10])
    if types[t]==0 and v==0: continue
    par=e if p>5 else f'({e})'
    n+=1
    F=[f'var v {t} = {e}\n fmt.Println(v)',
       f'x := {t}(n); fmt.Println({par} ^ x, x + {par}, x & {par}, x &^ {par})',
       f'var v {t} = {par} >> n; fmt.Println(v)',
       f'var v {t} = {par} << n; fmt.Println(v)',
       f'fmt.Printf("%T %v\\n", {t}({e}), {t}({e}))',
       f'a := [3]{t}{{1: {e}}}; a[2] = {e}; fmt.Println(a)',
       f'fmt.Println(func() {t} {{ return {e} }}())',
       f'x := {t}(n); x += {e}; x ^= {e}; fmt.Println(x, x == {e}, x > {par})',
       f'fmt.Println(func(p {t}, q ...{t}) any {{ return []any{{p, q}} }}({e}, {e}, {e}))',
       f's := S[{t}]{{{e}}}; m := map[{t}]{t}{{{e}: {e}}}; fmt.Println(s, m)',
       f'c := make(chan {t}, 1); c <- {e}; fmt.Println(<-c)',
       f'const k {t} = {e}; x := {t}(n); fmt.Println(k, x | k, []{t}{{{e}, k}})']
    out.append(f'func f{n}(n uint) {{ // {e}\n {F[f]}\n}}'); calls.append(f'fmt.Print("f{n} "); f{n}(2)')
for i in range(0,n,100): out.append(f'func g{i}() {{\n'+'\n'.join(calls[i:i+100])+'\n}')
out.append('func main() {\n'+'\n'.join(f'g{i}()' for i in range(0,n,100))+'\n}')
print('\n'.join(out))
