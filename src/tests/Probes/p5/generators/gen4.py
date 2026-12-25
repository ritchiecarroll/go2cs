import random,sys
R=random; R.seed(int(sys.argv[1])); N=int(sys.argv[2])
TS=['int','string','[]byte','[]int','[3]int','P','*P','map[string]int','any','bool','E','rune','L','[]P','[2]P','func(int) int','I','Q[int]','Q[string]','error']
STR=['"a"','"héy"','""','"a\\x80b"','"世界!"','`x\\n`','"zz"']
class G:
    def __init__(s): s.sc=[{}]; s.k=0; s.dep=0; s.loop=0
    def vs(s,t): return [n for d in s.sc for n,x in d.items() if x==t]
    def name(s): s.k+=1; return f'v{s.k}'
    def v(s,t):
        c=s.vs(t); return R.choice(c) if c else None
    def ex(s,t,d=2):
        c=s.vs(t)
        if c and (d<=0 or R.random()<.45): return R.choice(c)
        e=lambda x:s.ex(x,d-1)
        lo=d<=0
        O={
        'int':[lambda:str(R.randint(-3,9))]+([] if lo else [lambda:f'({e("int")} {R.choice("+-*&|^")} {e("int")})',lambda:f'len({e(R.choice(["string","[]byte","[]int","map[string]int","L"]))})',lambda:f'cap({e("[]int")}[:0:0])',lambda:f'at({e("[]int")}, {e("int")})',lambda:f'{e("[3]int")}[u({e("int")})%3]',lambda:f'{e("P")}.X',lambda:f'{e("P")}.A[1]',lambda:f'{e("*P")}.X',lambda:f'{e("*P")}.Inc({e("int")})',lambda:f'{e("P")}.Sum()',lambda:f'{e("map[string]int")}[{e("string")}]',lambda:f'{e("func(int) int")}({e("int")})',lambda:f'int({e("rune")})',lambda:f'{e("E")}.N',lambda:f'{e("E")}.Sum()',lambda:f'{e("I")}.Sum()',lambda:f'{e("Q[int]")}.V',lambda:f'copy({e("[]int")}, {e("[]int")})',lambda:f'{e("L")}.Len()',lambda:f'func() int {{ if x, ok := {e("any")}.(int); ok {{ return x }}; return -1 }}()']),
        'string':[lambda:R.choice(STR)]+([] if lo else [lambda:f'({e("string")} + {e("string")})',lambda:f'string({e("[]byte")})',lambda:f'string({e("rune")})',lambda:f'sl({e("string")}, {e("int")}, {e("int")})',lambda:f'{e("P")}.S',lambda:f'fmt.Sprint({e(R.choice(TS[:9]))})',lambda:f'fmt.Sprintf("%v|%+v|%T", {e("P")}, {e("E")}, {e("any")})',lambda:f'{e("E")}.S',lambda:f'{e("Q[string]")}.Get()',lambda:f'fmt.Sprintf("%q %x", {e("string")}, {e("[]byte")})']),
        '[]byte':[lambda:f'[]byte({R.choice(STR)})']+([] if lo else [lambda:f'append({e("[]byte")}, {e("string")}...)',lambda:f'append({e("[]byte")}, byte(id({e("int")})))',lambda:f'[]byte({e("string")})']),
        '[]int':[lambda:'[]int{%s}'%', '.join(str(R.randint(0,9)) for _ in range(R.randint(1,4)))]+([] if lo else [lambda:f'append({e("[]int")}, {e("int")}, {e("int")})',lambda:f'append({e("[]int")}, {e("[]int")}...)',lambda:f'ss({e("[]int")}, {e("int")}, {e("int")})',lambda:f'{e("*P")}.L',lambda:f'[]int({e("L")})',lambda:f'append([]int(nil), {e("[]int")}...)',lambda:f'{e("P")}.L']),
        '[3]int':[lambda:'[3]int{%d, 2: %d}'%(R.randint(0,9),R.randint(0,9))]+([] if lo else [lambda:f'[3]int{{{e("int")}, {e("int")}, {e("int")}}}',lambda:f'rot({e("[3]int")})']),
        'P':[lambda:f'P{{X: {R.randint(0,9)}, S: {R.choice(STR)}}}']+([] if lo else [lambda:f'P{{{e("int")}, [2]int{{{e("int")}, 1}}, {e("string")}, {e("[]int")}}}',lambda:f'(*{e("*P")})',lambda:f'{e("P")}.With({e("int")})',lambda:f'{e("E")}.P',lambda:f'{e("[2]P")}[u({e("int")})%2]']),
        '*P':[lambda:f'(&P{{X: {R.randint(0,9)}, L: []int{{1, 2}}}})']+([] if lo else [lambda:f'np({e("P")})',lambda:f'{e("*P")}.Self()',lambda:f'&{e("E")}.P' if 0 else f'np({e("E")}.P)']),
        'map[string]int':[lambda:'map[string]int{"a": %d, "zz": %d}'%(R.randint(0,9),R.randint(0,9))],
        'any':[lambda:R.choice(['any(nil)','any(3)','any("a")'])]+([] if lo else [lambda:f'any({e(R.choice(["int","string","[3]int","E","rune","bool","Q[int]"]))})']),
        'bool':[lambda:R.choice(['true','false'])]+([] if lo else [lambda:f'({e("int")} {R.choice(["<","==",">=","!="])} {e("int")})',lambda:f'({e("string")} {R.choice(["<","==",">"])} {e("string")})',lambda:f'({e("[3]int")} == {e("[3]int")})',lambda:f'({e("any")} == {e("any")})',lambda:f'({e("Q[int]")} == {e("Q[int]")})',lambda:f'({e("*P")} == {e("*P")})',lambda:f'(!{e("bool")} {R.choice(["&&","||"])} {e("bool")})',lambda:f'({e("[]int")} == nil)',lambda:f'({e("[2]int") if 0 else e("P")+".A"} == {e("P")}.A)',lambda:f'errors.Is({e("error")}, errA)']),
        'E':[lambda:f'E{{P: P{{X: {R.randint(0,9)}}}, N: {R.randint(0,9)}}}']+([] if lo else [lambda:f'E{{{e("P")}, {e("int")}}}']),
        'rune':[lambda:R.choice(["'a'","'世'","rune(-1)","rune(0x10FFFF)"])]+([] if lo else [lambda:f'rune({e("int")} & 0x3ff)',lambda:f'({e("rune")} + 1)']),
        'L':[lambda:f'L{{{R.randint(0,9)}, 5}}']+([] if lo else [lambda:f'L({e("[]int")})',lambda:f'append({e("L")}, {e("int")})']),
        '[]P':[lambda:'[]P{{X: 1}, {S: "q"}}']+([] if lo else [lambda:f'append({e("[]P")}, {e("P")})']),
        '[2]P':[lambda:'[2]P{1: {X: 4}}']+([] if lo else [lambda:f'[2]P{{{e("P")}, {e("P")}}}']),
        'func(int) int':[lambda:f'func(q int) int {{ return q*2 - 1 }}']+([] if lo else [lambda:f'{e("*P")}.Inc',lambda:f'adder({e("int")})']),
        'I':[lambda:f'I(P{{X: {R.randint(0,9)}}})']+([] if lo else [lambda:f'I({e("P")})',lambda:f'I({e("*P")})',lambda:f'I({e("E")})',lambda:f'I({e("L")})']),
        'Q[int]':[lambda:f'Q[int]{{V: {R.randint(0,9)}}}']+([] if lo else [lambda:f'mk({e("int")}, {e("string")})',lambda:f'{e("Q[int]")}.Set({e("int")})']),
        'Q[string]':[lambda:f'Q[string]{{V: {R.choice(STR)}}}']+([] if lo else [lambda:f'mk({e("string")}, "k")']),
        'error':[lambda:R.choice(['errA','error(nil)'])]+([] if lo else [lambda:f'fmt.Errorf("w%d: %w", {e("int")}, errA)',lambda:f'errors.Join(errA, errors.New({e("string")}))']),
        }
        return R.choice(O[t])()
    def lv(s):
        O=[]
        for t,f in [('int',lambda n:n),('[3]int',lambda n:f'{n}[u({s.ex("int",1)})%3]'),('P',lambda n:R.choice([f'{n}.X',f'{n}.A[u({s.ex("int",1)})%2]'])),('*P',lambda n:R.choice([f'{n}.X',f'{n}.A[0]',f'({n}).A[1]'])),('map[string]int',lambda n:f'{n}[{s.ex("string",1)}]'),('E',lambda n:R.choice([f'{n}.N',f'{n}.X',f'{n}.P.A[1]'])),('[2]P',lambda n:f'{n}[u({s.ex("int",1)})%2].A[1]'),('[]P',lambda n:f'{n}[0].X'),('Q[int]',lambda n:f'{n}.V'),('[]int',lambda n:f'*pt({n}, {s.ex("int",1)})'),('L',lambda n:f'*pt([]int({n}), {s.ex("int",1)})')]:
            n=s.v(t)
            if n: O.append(f(n))
        return R.choice(O) if O else None
    def st(s,d,ind):
        T='\t'*ind; k=R.random(); L=[]
        def blk(x=1,pre=()):
            s.sc.append(dict(pre)); r=[]
            for _ in range(R.randint(1,3)): r+=s.st(d-1,ind+1)
            u=[n for n in s.sc.pop() ]
            if u: r.append('\t'*(ind+1)+'use('+', '.join(u)+')')
            return r
        if k<.28 or d<=0:
            if R.random()<.5:
                t=R.choice(TS); e=s.ex(t); n=s.name(); s.sc[-1][n]=t
                return [T+(f'{n} := {e}' if t not in('any','I','error','func(int) int') or R.random()<0 else f'var {n} {t} = {e}')]
            l=s.lv()
            if l:
                r=R.random()
                if r<.3: return [T+f'{l} {R.choice(["+=","-=","*=","^="])} {s.ex("int")}']
                if r<.4: return [T+f'{l}++']
                if r<.6:
                    m=s.lv(); return [T+f'{l}, {m} = {m}, {s.ex("int")}']
                return [T+f'{l} = {s.ex("int")}']
        if k<.36:
            t=R.choice([x for x in TS]); n=s.v(t)
            if n: return [T+f'{n} = {s.ex(t)}']
        if k<.46: return [T+f'if id({s.ex("bool")}) {{']+blk()+[T+'} else {']+blk()+[T+'}']
        if k<.56 and s.loop<2:
            s.loop+=1; i,x=s.name(),s.name(); c=R.random()
            if c<.2: h,p=f'for {i} := range {R.randint(1,4)} {{',{i:'int'}
            elif c<.35: h,p=f'for {i} := 0; {i} < {R.randint(1,4)}; {i}++ {{',{};
            elif c<.5: h,p=f'for {i}, {x} := range id({s.ex("string")}) {{',{i:'int',x:'rune'}
            elif c<.65: h,p=f'for {i}, {x} := range lim({s.ex("[]int")}) {{',{i:'int',x:'int'}
            elif c<.8: h,p=f'for {i}, {x} := range id({s.ex("[3]int")}) {{',{i:'int',x:'int'}
            else: h,p=f'for {i}, {x} := range id([2]P{{{s.ex("P")}, {s.ex("P")}}}) {{',{i:'int',x:'P'}
            b=blk(pre=p);
            if R.random()<.4: b.insert(0,'\t'*(ind+1)+f'if id({s.ex("bool",1) }) {{ {R.choice(["break","continue"])} }}')
            s.loop-=1
            return [T+h]+b+[T+'}']
        if k<.64:
            r=[T+f'switch id({s.ex("int")}) & 3 {{']
            for c in ['case 0, 1:','case 2:','default:']:
                r+=[T+c]+blk()
                if c!='default:' and R.random()<.3: r.append(T+'\tfallthrough')
            return r+[T+'}']
        if k<.70:
            x=s.name(); r=[T+f'switch {x} := any({s.ex("any")}).(type) {{']
            for c,t in [('case int:','int'),('case string:','string'),('case [3]int:','[3]int'),('case E:','E'),('default:','any')]: r+=[T+c]+blk(pre={x:t})
            return r+[T+'}']
        if k<.78:
            n=s.name(); r=[T+f'{n} := func(q int) (r int) {{',T+'\tdefer func() { if x := recover(); x != nil { r = -7; fmt.Print("[", x, "]") } }()']
            sv,s.loop=s.loop,2; r+=blk(pre={'q':'int','r':'int'}); s.loop=sv
            r+=[T+f'\treturn q + 1',T+'}']; s.sc[-1][n]='func(int) int'; r.append(T+f'fmt.Print({n}({s.ex("int")}), " ")');
            return r
        if k<.84 and s.loop==0: return [T+f'defer fmt.Print("d", {s.ex(R.choice(["int","string","P","[3]int"]))}, " ")']
        if k<.88 and s.loop==0: return [T+'defer func() {']+blk()+[T+'}()']
        return [T+f'fmt.Print({s.ex(R.choice(TS[:9]+["bool","E","rune","L","[]P","[2]P","Q[int]","error"]) ,2)}, " ")'.replace('fmt.Print(','show(').replace(', " ")',')')]
def func(i):
    g=G(); g.sc=[{'a':'int','s':'string','p':'P','l':'[]int'}]; L=[]
    for t in R.sample(TS,4):
        n=g.name(); L.append(f'\tvar {n} {t} = {g.ex(t,1)}'); g.sc[0][n]=t
    for _ in range(R.randint(4,7)): L+=g.st(3,1)
    vs=list(g.sc[0]); L.append('\tuse('+', '.join(vs)+')'); sh=[n for n in vs if g.sc[0][n] not in('func(int) int',)]
    L.append('\tshow('+', '.join(sh)+')')
    return f'func f{i}(a int, s string, p P, l []int) {{\n'+'\n'.join(L)+'\n}\n'
print('''package main
import ("errors"; "fmt"; "os"; "strings")
type P struct { X int; A [2]int; S string; L []int }
type E struct { P; N int }
type I interface { Sum() int }
type L []int
type Q[T comparable] struct { V T; K string }
var errA = errors.New("A")
func (p *P) Inc(d int) int { p.X += d; p.A[0]++; return p.X }
func (p P) Sum() int { p.X++; return p.X + p.A[0]*10 + p.A[1]*100 + len(p.L) }
func (p P) With(x int) P { p.X = x; p.A[1] = x; return p }
func (p *P) Self() *P { return p }
func (l L) Len() int { return len(l) }
func (l L) Sum() int { t := 0; for _, x := range l { t += x }; return t }
func (q Q[T]) Get() T { return q.V }
func (q Q[T]) Set(v T) Q[T] { q.V = v; return q }
func mk[T comparable](v T, k string) Q[T] { return Q[T]{v, k} }
func np(p P) *P { return &p }
func adder(n int) func(int) int { return func(x int) int { n += x; return n } }
func u(i int) uint { return uint(i) & 0xffff }
func at(l []int, i int) int { if len(l) == 0 { return 0 }; return l[u(i)%uint(len(l))] }
var zero int
func id[T any](x T) T { return x }
func pt(l []int, i int) *int { if len(l) == 0 { zero = 0; return &zero }; return &l[u(i)%uint(len(l))] }
func ss(l []int, i, j int) []int { if len(l) == 0 { return l }; n := uint(len(l)); a := u(i)%n; b := a + u(j)%(n-a+1); if b > 40 { b = a }; return l[a:b] }
func sl(s string, i, j int) string { n := uint(len(s)); a := u(i)%(n+1); b := a + u(j)%(n-a+1); return s[a:b] }
func rot(a [3]int) [3]int { a[0], a[1], a[2] = a[1], a[2], a[0]; return a }
func lim(l []int) []int { return l[:min(len(l), 3)] }
func use(...any) {}
var out strings.Builder
func show(a ...any) { for _, x := range a { if p, ok := x.(*P); ok { if p == nil { fmt.Print("nil ") } else { fmt.Printf("&%+v ", *p) }; continue }; if p, ok := x.(I); ok { if q, ok := p.(*P); ok { fmt.Printf("I&%+v ", *q); continue } }; t := fmt.Sprintf("%T:%+v", x, x); if len(t) > 300 { t = t[:300] }; fmt.Print(t, " ") } }
func call(i int, f func()) { defer func() { if r := recover(); r != nil { fmt.Print("PANIC ", r) }; fmt.Println() }(); fmt.Print("f", i, " "); f() }
var _ = os.Args
''')
calls=[]
for i in range(N):
    print(func(i));
    for a in ('0, "", P{}, nil','5, "héb", P{X: 2, L: []int{7, 8}}, append(make([]int, 0, 9), 4, 5, 6)','-2, "a\\xffz", P{S: "k", A: [2]int{3, 4}}, []int{1, 2, 3}'): calls.append(f'call({i}, func() {{ f{i}({a}) }})')
for k in range(0,len(calls),200): print(f'func m{k}() {{\n'+'\n'.join(calls[k:k+200])+'\n}')
print('func main() { '+'; '.join(f'm{k}()' for k in range(0,len(calls),200))+' }')
