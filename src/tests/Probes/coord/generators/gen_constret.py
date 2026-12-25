# gen_constret.py: func literals whose arms are constant expressions, over every number type, in several places. usage: gen_constret.py DIR SEED
import sys,random,os
d,seed=sys.argv[1],int(sys.argv[2]); r=random.Random(seed); os.makedirs(d,exist_ok=True)
ints=['int','int8','int16','int32','int64','uint','uint8','uint16','uint32','uint64','uintptr','byte','rune']
floats=['float32','float64']; cplx=['complex64','complex128']
named={'Cnt':'int','Tiny':'int8','Wide':'uint64','Dur':'int64','Ratio':'float64','Half':'float32','Cx':'complex128','Ch':'rune','Text':'string'}
iexpr=['1 + 2','(4)','7 / 2','7 % 4','1 << 3',"'a' + 1 - 'a'",'6 / 2.0','+5','3 * (2 + 1)','2.0','1e2','^0 + 9','10 - 3.0','kUn','kUn + 1','kFl * 2','8 >> 1','5 &^ 1','6 | 1','9 & 12','2 ^ 7','0x1F','0b11 + 1','0o17']
sexpr=['-(3)','-1 - 2','-7 / 2','-7 % 4','^3','-kUn']
fexpr=['1 / 2','1 / 2.0','3 / 2','7 % 4','1.5 + 1','(0.25)','1 << 2','-(3)','1e-3','kFl','kUn / 2','kFl / 3',"'a'",'2 * 3 / 4.0','0x1p-2','-0.0','10 / 4 * 2.5']
cexpr=['2i','1 + 2i','3','1 / 2.0','(1 + 1i) * 2','kFl','-1i',"'a' + 1i"]
sx=['"a" + "b"','("x")','kSt','kSt + "!"','""']
def exprs(t):
    b=named.get(t,t)
    if b=='string': return sx
    if b in floats: return fexpr
    if b in cplx: return cexpr
    e=list(iexpr)
    if not (b.startswith('u') or b=='byte'): e+=sexpr
    if b=='uintptr': e=[x for x in e if 'kFl' not in x]
    return e
types=ints+floats+cplx+['string']+list(named)
out=['package main','','import "fmt"','','const (','\tkUn = 5','\tkFl = 2.5 * 2','\tkSt = "s" + "t"',')','']
for n,b in named.items(): out.append('type %s %s'%(n,b))
out+=['','func (c Cnt) String() string { return fmt.Sprintf("Cnt<%d>", int(c)) }','func (x Dur) String() string { return fmt.Sprintf("Dur<%d>", int64(x)) }','',
'type holder[T any] struct{ f func() T }','','func call[T any](f func() T) T { return f() }','func pair[T, U any](f func() (T, U)) (T, U) { return f() }',
'func kind(v any) string {','\tswitch v.(type) {']
for t in ['int','int8','int16','int32','int64','uint','uint8','uint16','uint32','uint64','uintptr','float32','float64','complex64','complex128','string']+list(named): out.append('\tcase %s:\n\t\treturn "%s"'%(t,t))
out+=['\t}','\treturn "?"','}','','func show(name string, v any) { fmt.Printf("%s %T %v %s\\n", name, v, v, kind(v)) }','']
bodies=[]; k=0
for t in types:
    es=exprs(t); r.shuffle(es)
    for e in es[:9]:
        k+=1; e2=r.choice(exprs(t)); form=r.randrange(12); nm='"%s #%d"'%(t,k); L=[]
        if form==0: L=['f := func() %s { return %s }'%(t,e),'show(%s, f())'%nm,'m := map[any]int{f(): 1}','fmt.Println(m[%s(%s)])'%(t,e) if t not in('float32','Half') else 'fmt.Println(len(m))']
        elif form==1: L=['f := func(b bool) %s {'%t,'\tif b {','\t\treturn %s'%e,'\t}','\treturn %s'%e2,'}','show(%s, f(true))'%nm,'show(%s, f(false))'%nm]
        elif form==2: L=['show(%s, func() %s { return %s }())'%(nm,t,e)]
        elif form==3: L=['show(%s, call(func() %s { return %s }))'%(nm,t,e)]
        elif form==4: L=['h := holder[%s]{f: func() %s { return %s }}'%(t,t,e),'show(%s, h.f())'%nm]
        elif form==5: L=['a, b := pair(func() (%s, string) { return %s, "z" })'%(t,e),'show(%s, a)'%nm,'show(%s, b)'%nm]
        elif form==6: L=['fs := []func() %s{func() %s { return %s }, func() %s { return %s }}'%(t,t,e,t,e2),'for _, f := range fs {','\tshow(%s, f())'%nm,'}']
        elif form==7: L=['f := func() (v %s) { return %s }'%(t,e),'x := any(f())','show(%s, x)'%nm,'_, ok := x.(%s)'%t,'fmt.Println(ok)']
        elif form==8: L=['var f = func() %s { return %s }'%(t,e),'g := f','show(%s, g())'%nm,'fmt.Printf("%T\\n", g)']
        elif form==9: L=['f := func() func() %s { return func() %s { return %s } }'%(t,t,e),'show(%s, f()())'%nm,'fmt.Printf("%T\\n", f())']
        elif form==10: L=['c := make(chan any, 2)','go func() { c <- func() %s { return %s }() }()'%(t,e),'show(%s, <-c)'%nm]
        else: L=['f := func(n int) %s {'%t,'\tswitch n {','\tcase 0:','\t\treturn %s'%e,'\tcase 1:','\t\tvar z %s = %s'%(t,e2),'\t\treturn z','\t}','\treturn %s'%e2,'}','for i := range 3 {','\tshow(%s, f(i))'%nm,'}']
        bodies.append(L)
r.shuffle(bodies); parts=[bodies[i:i+12] for i in range(0,len(bodies),12)]
for i,p in enumerate(parts):
    out.append('func part%d() {'%i)
    for L in p:
        out.append('\t{'); out+=['\t\t'+x for x in L]; out.append('\t}')
    out+=['}','']
out.append('func main() {'); out+=['\tpart%d()'%i for i in range(len(parts))]; out.append('}')
open(os.path.join(d,'main.go'),'w',newline='\n').write('\n'.join(out)+'\n'); open(os.path.join(d,'go.mod'),'w',newline='\n').write('module example.com/%s\n\ngo 1.26\n'%os.path.basename(d))
print(len(bodies),'units')
