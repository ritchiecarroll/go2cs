# tparam.py SEED CASES NAME: generic functions and types over slices, maps, channels, pointers, funcs, arrays and numbers, called with plain and defined
# types; each also written out plainly beside it. One line for a case: what the generic one gives.
import os,random,subprocess,sys,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
HEAD='''package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

type (
	Ints  []int
	Names []string
	M     map[string]int
	MF    map[float64]int
	C     chan int
	F     func(int) int
	P     *int
	Num   int8
	Flt   float32
	Cpx   complex128
	Txt   string
	Raw   []byte
	Row   [3]int
	Rec   struct { A int; B []int; C [2]string }
	Tree[T any] struct { L, R *Tree[T]; V T }
	Set[T comparable] map[T]struct{}
	Vec[T any] []T
)
type Number interface { ~int | ~int8 | ~int16 | ~uint8 | ~uint32 | ~int64 | ~float32 | ~float64 }
type Integer interface { ~int | ~int8 | ~int16 | ~uint8 | ~uint32 | ~int64 }
type Nilable interface { ~[]int | ~map[string]int | ~chan int | ~*int }

func (v Vec[T]) Len() int            { return len(v) }
func (v *Vec[T]) Push(x ...T) *Vec[T] { *v = append(*v, x...); return v }
func (t *Tree[T]) Put(v T, less func(a, b T) bool) *Tree[T] {
	if t == nil { return &Tree[T]{V: v} }
	if less(v, t.V) { t.L = t.L.Put(v, less) } else { t.R = t.R.Put(v, less) }
	return t
}
func (t *Tree[T]) Walk(f func(T) bool) bool { return t == nil || t.L.Walk(f) && f(t.V) && t.R.Walk(f) }
func (s Set[T]) Add(v T) bool        { _, ok := s[v]; s[v] = struct{}{}; return !ok }

func sum[S ~[]E, E Number](s S) (t E)             { for _, x := range s { t += x }; return }
func div[T Number](a, b T) T                      { return a / b }
func shl[T Integer](a T, n int) T                 { return a << n >> 1 }
func neg[T Number](a T) (T, T)                    { return -a, a*a - 1 }
func half[T ~float32 | ~float64](a T) T           { return a/3 + 1<<3 }
func conv[A, B Number](a A) B                     { return B(a) }
func re[T ~complex64 | ~complex128](c T) (float64, T) { return real(complex128(c)), c * c }
func isNil[T Nilable](v T) bool                   { return v == nil }
func grow[S ~[]E, E any](s S, x E, n int) S       { s = append(s, x); s = append(s, make(S, n)...); return s[:len(s)-1] }
func cut[S ~[]E, E any](s S, i, j int) (S, int, int) { t := s[i:j:j]; t = append(t, s[0]); return t, len(t), len(s) }
func app[S ~[]E, E Number](s S) S                  { return append(s, 1, 2, E(len(s))) }
func mapOf[M ~map[K]V, K cmp.Ordered, V any](m M) (ks []K) { for k := range m { ks = append(ks, k) }; slices.Sort(ks); return }
func inc[M ~map[K]V, K comparable, V Number](m M, k K) (V, V) { o := m[k]; m[k]++; m[k] *= 3; return o, m[k] }
func pass[C ~chan T, T any](c C, v T) (T, int, bool) { c <- v; n := len(c); x, ok := <-c; return x, n, ok }
func call[F ~func(A) B, A, B any](f F, a A) (b B) { defer func() { if recover() != nil { b = *new(B) } }(); return f(a) }
func deref[Q ~*T, T any](p Q, v T) (T, T)         { o := *p; *p = v; return o, *p }
func at[A ~[3]E, E any](a A, i int, v E) (A, A)   { b := a; b[i] = v; return a, b }
func str[T ~string | ~[]byte](s T) (int, string, byte) { return len(s), string(s[1:]), s[0] }
func runes[T ~string](s T) (out []rune)           { for _, r := range s { out = append(out, r) }; return }
func eq[T comparable](a, b T) (bool, bool)        { return a == b, any(a) == any(b) }
func mm[T cmp.Ordered](a, b, c T) (T, T, int)     { return min(a, b, c), max(a, b, c), cmp.Compare(a, b) }
func kind[T any](v T) string {
	switch x := any(v).(type) {
	case int, int8: return "small"
	case []int: return fmt.Sprint("ints", len(x))
	case map[string]int: return "map"
	case fmt.Stringer, error: return "iface"
	case func(int) int: return "func"
	case interface{ Len() int }: return fmt.Sprint("Len", x.Len())
	}
	return fmt.Sprintf("%T", v)
}
func ptr[T any](v T) *T                           { return &v }
func swap[T any](a, b *T)                         { *a, *b = *b, *a }
func filter[S ~[]E, E any](s S, f func(E) bool) (o S) { for _, x := range s { if f(x) { o = append(o, x) } }; return }
func fold[T, U any](s []T, u U, f func(U, T) U) U { for _, x := range s { u = f(u, x) }; return u }
func clr[T ~[]int | ~map[string]int](v T) int     { clear(v); return len(v) }
func ask(id string, f func() any) {
	defer func() { if r := recover(); r != nil { fmt.Println(id, "PANIC", strings.SplitN(fmt.Sprint(r), "\\n", 2)[0]) } }()
	fmt.Println(id, f())
}
func all(v ...any) any { return fmt.Sprintf(strings.Repeat("%v ", len(v)), v...) }

var _ = math.Pi
var _ = sort.Ints
'''
n=lambda a=-9,b=99: str(R.randint(a,b)); num=lambda: pick(['int','Num','int8','uint8','int16','uint32','int64','float32','float64','Flt'])
def lit(t,small=True):
    if t in('uint8','uint32'): return f'{t}({n(1,100)})'
    if t in('float32','float64','Flt'): return f'{t}({pick(["1.5","0.1","-2.25","1e10","3","7"])})'
    return f'{t}({n(-60,60)})'
sl=lambda t: '{'+', '.join(lit(t) for _ in range(R.randint(1,4)))+'}'; it=lambda: pick(['int','Num','int8','uint8','int16','uint32','int64'])
def case():
    t=num(); u=num(); i=it(); sg=pick(['int','Num','int8','int16','int64'])
    return pick([lambda:f'all(sum([]{t}{sl(t)}))',lambda:f'all(sum(Vec[{t}]{sl(t)}))',lambda:f'all(div({lit(t)}, {lit(t)}))',lambda:f'all(shl({lit(i)}, {n(0,9)}))',lambda:f'all(neg({lit(t)}))',lambda:f'all(half({pick(["float32","float64","Flt"])}({n(-9,9)}.5)))',
     lambda:f'all(conv[{i}, {u if u not in("uint8","uint32") else "int64"}]({lit(i)}))',lambda:f'all(conv[{i}, {it()}]({lit(i)}))',lambda:f'all(re({pick(["complex64(1+2i)","Cpx(2-1i)","complex128(3i)"])}))',
     lambda:f'all(isNil({pick(["Ints(nil)","[]int{}","M(nil)","M{}","C(nil)","make(C)","P(nil)","P(new(int))","map[string]int(nil)","(*int)(nil)","(func(int) int)(nil)"])}))',
     lambda:f'all(grow({pick(["Ints","[]int","Vec[int]"])}{sl("int")}, {n()}, {n(0,3)}))',lambda:f'all(cut(Ints{{1, 2, 3, 4, {n()}}}, {n(0,2)}, {n(2,4)}))',lambda:f'all(app({pick(["[]int8{3}","Ints{4}","[]int(nil)"])}))',
     lambda:f'all(mapOf({pick(["M{%s: 1, %s: 2}"%(chr(34)+"b"+chr(34),chr(34)+"a"+chr(34)),"map[int]string{3: %s, -1: %s}"%(chr(34)*2,chr(34)*2),"MF{1.5: 1, -2: 3}"])}))',lambda:f'func() any {{ m := M{{"a": {n()}}}; return all(all(inc(m, {pick([chr(34)+"a"+chr(34),chr(34)+"b"+chr(34)])})), m) }}()',lambda:f'func() any {{ m := map[Num]{t}{{1: {lit(t)}}}; return all(all(inc(m, 1)), all(inc(m, 2)), m) }}()',
     lambda:f'all(pass(make({pick(["C","chan int"])}, 1), {n()}))',lambda:f'all(call(F(func(i int) int {{ return {n(1,99)} / i }}), {n(0,3)}))',lambda:f'func() any {{ x := {n()}; return all(all(deref({pick(["P(&x)","&x"])}, {n()})), x) }}()',lambda:f'all(at({pick(["Row{1, 2, 3}","[3]int{4, 5, 6}"])}, {n(0,3)}, {n()}))',lambda:f'all(at([3]string{{"x"}}, {n(0,2)}, "y"))',
     lambda:f'all(str({pick(["Txt(%s)"%(chr(34)+"héj"+chr(34)),"Raw(%s)"%(chr(34)+"raw"+chr(34)),chr(34)+"ab"+chr(34),"[]byte{65, 66}"])}))',lambda:f'all(runes({pick(["Txt(%s)"%(chr(34)+"aé世"+chr(34)),chr(34)+chr(92)+"xffb"+chr(34)])}))',
     lambda:f'all(eq({pick(["1.5, 1.5","math.NaN(), math.NaN()","Row{1}, Row{1}","any(1), any(int8(1))","[2]string{}, [2]string{}","Txt(%s), %s"%(chr(34)+"a"+chr(34),chr(34)+"a"+chr(34)),"new(int), new(int)","struct{ A any }{1}, struct{ A any }{1}","error(nil), nil"])}))',
     lambda:f'all(mm({lit(t)}, {lit(t)}, {lit(t)}))',lambda:'all(mm(math.NaN(), 1, 2))',lambda:f'all(mm("b", {pick([chr(34)+"a"+chr(34),chr(34)*2])}, "c"))',
     lambda:f'all(kind({pick(["1","Num(1)","Ints{1}","[]int{1}","M{}","map[string]int{}","F(nil)","(func(int) int)(nil)","Vec[int]{1, 2}","&Vec[string]{}","Set[int]{}","Tree[Row]{}","Rec{}","error(nil)","struct{ X int }{}","[]Vec[int]{}","map[Txt]*Rec{}"])}))',
     lambda:f'func() any {{ var t *Tree[{t}]; for _, x := range []{t}{sl(t)} {{ t = t.Put(x, func(a, b {t}) bool {{ return a {pick("<>")} b }}) }}; s := ""; t.Walk(func(x {t}) bool {{ s += fmt.Sprint(x, " "); return len(s) < 20 }}); return s }}()',
     lambda:f'func() any {{ s := Set[{pick(["any","Row","[2]Num","Txt"])}]{{}}; return all(len(s)) }}()',lambda:f'func() any {{ s := Set[any]{{}}; return all(s.Add({lit(t)}), s.Add({lit(u)}), s.Add({lit(t)}), len(s)) }}()',
     lambda:f'func() any {{ var v Vec[{t}]; v.Push({lit(t)}).Push({lit(t)}, {lit(t)}); w := v; w.Push(1); w[0] = 2; return all(v, w, v.Len()) }}()',lambda:f'func() any {{ a, b := {pick(["Row{1}, Row{2}","Rec{A: 1, B: []int{1}}, Rec{A: 2}","[]int{1}, []int(nil)","any(1), any(%s)"%(chr(34)+"x"+chr(34)),"ptr(1), ptr(2)"])}; c := a; swap(&a, &b); swap(&b, &c); return all(kind(a), fmt.Sprint(a) == fmt.Sprint(b), fmt.Sprint(b) == fmt.Sprint(c)) }}()',
     lambda:f'all(filter({pick(["Ints","[]int","Vec[int]"])}{sl("int")}, func(i int) bool {{ return i%2 == {pick("01")} }}))',lambda:f'all(fold([]{t}{sl(t)}, "", func(s string, x {t}) string {{ return fmt.Sprint(x, s) }}))',lambda:f'all(clr({pick(["Ints{1, 2}","M{%s: 1}"%(chr(34)+"a"+chr(34)),"[]int(nil)"])}))',
     lambda:f'all(fold(Vec[Row]{{{{1}}, {{2, 3}}}}, Row{{}}, func(a, b Row) Row {{ a[1] += b[0]; return a }}))'])()
keep=[(i,case()) for i in range(N)]
os.makedirs(name,exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
for _ in range(8):
    s=HEAD; base=s.count('\n'); s+=''.join(f'func q{i}() any {{ return {x} }} // t\n' for i,x in keep)+'\nfunc main() {\n'+''.join(f'\task("q{i}", q{i})\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:900])
    keep=k
print(name,len(keep),'cases of',N)
