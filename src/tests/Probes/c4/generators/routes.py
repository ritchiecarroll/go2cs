# routes.py SEED CASES NAME: one Go value made by two routes (literal, zero, generic code, a container, a call, reflect, an assertion ...) and compared: as an
# interface value, by DeepEqual, by type, as a map key, in a type switch, printed. One line for a question.
import os,random,subprocess,sys,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
HEAD='''package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type (
	Int   int
	Str   string
	Bytes []byte
	Arr   [2]int
	Sli   []int
	Map   map[string]int
	Ptr   *int
	Fun   func(int) int
	Cha   chan int
	St    struct {
		A int
		B string
	}
	Pt    struct{ P *int }
	Em    struct{ St }
	Nest  struct{ A [2]int; S []string; M map[string]int }
	Box[T any]        struct{ V T }
	Pair[K, V any]    struct { K K; V V }
	List[T any]       []T
	Namer interface{ Name() string }
	Rec   struct{ N *Rec; V int }
	Alias = map[string][]int
	AliasS = struct{ X int }
	GA[T any] = map[string]T
)

func (i Int) Name() string { return "Int" }
func (s St) Name() string  { return "St" }
func (p *Pt) Name() string { return "*Pt" }

var one, two = 1, 2
var pone, ptwo = &one, &two
var chn = make(chan int, 1)
var fn = func(i int) int { return i }
var sp = &St{1, "a"}
var bp = &Box[int]{3}
var err1 = errors.New("e")

type Hold[T any] struct {
	V  T
	S  []T
	M  map[string]T
	A  [2]T
	P  *T
	F  func() T
}

func (h Hold[T]) Get() T      { return h.V }
func (h *Hold[T]) Put(v T)    { h.V = v }
func (h Hold[T]) Zero() (z T) { return }
func id[T any](v T) T         { return v }
func toAny[T any](v T) any    { return v }
func ofAny[T any](v any) T    { return v.(T) }
func zero[T any]() T          { var z T; return z }
func newOf[T any]() T         { return *new(T) }
func first[T any](v ...T) T   { return v[0] }
func one2[T any](v T) (T, error) { return v, nil }
func viaSlice[T any](v T) T   { s := make([]T, 1, 3); s[0] = v; s = append(s, v); return s[1] }
func viaMap[T any](v T) T     { m := map[int]T{}; m[1] = v; return m[1] }
func viaChan[T any](v T) T    { c := make(chan T, 1); c <- v; return <-c }
func viaArr[T any](v T) T     { a := [3]T{1: v}; b := a; return b[1] }
func viaPtr[T any](v T) T     { p := new(T); *p = v; q := p; return *q }
func viaClo[T any](v T) T     { f := func() T { return v }; return f() }
func viaSwap[T any](v T) T    { var o T; o, v = v, o; return o }
func viaBox[T any](v T) T     { b := Box[T]{v}; c := &b; return c.V }
func viaHold[T any](v T) T    { h := &Hold[T]{}; h.Put(v); return h.Get() }
func viaRange[T any](v T) (o T) { for _, x := range []T{v} { o = x }; return }
func viaRefl[T any](v T) T    { return reflect.ValueOf(&v).Elem().Interface().(T) }
func viaDefer[T any](v T) (o T) { defer func() { o = v }(); return }
func same(a, b any) bool      { return a == b }
func typ(v any) reflect.Type  { return reflect.TypeOf(v) }
func key(a, b any) int        { return map[any]int{a: 1}[b] }
func is[T any](v any) bool    { _, ok := v.(T); return ok }
func sw(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case error:
		return "error"
	case Namer:
		return "Namer " + x.Name()
	case fmt.Stringer:
		return "Stringer"
	case int, string:
		return fmt.Sprint("basic ", x)
	case []int:
		return fmt.Sprint("[]int ", x == nil, len(x))
	case map[string]int:
		return fmt.Sprint("map ", x == nil, len(x))
	case *int:
		return fmt.Sprint("*int ", x == nil)
	case func(int) int:
		return fmt.Sprint("func ", x == nil)
	case chan int:
		return fmt.Sprint("chan ", x == nil)
	case [2]int:
		return fmt.Sprint("[2]int ", x)
	case []any:
		return "[]any"
	case struct{ X int }:
		return "struct X"
	}
	return "other"
}
func ask(id string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(id, "PANIC", strings.SplitN(fmt.Sprint(r), "\\n", 2)[0])
		}
	}()
	fmt.Println(id, f())
}

var _ io.Reader
var _ = maps.Clone[map[int]int]
var _ = slices.Clone[[]int]
'''
T={ # type: values
'int':['1','0'],'Int':['Int(1)','Int(0)'],'string':['"a"','""'],'Str':['Str("a")'],'float64':['1.5','0'],'bool':['true'],'byte':["byte('a')"],'uint8':['uint8(97)'],'rune':["'a'"],'complex128':['1i'],
'[]int':['[]int{1, 2}','[]int{}','[]int(nil)'],'Sli':['Sli{1, 2}','Sli(nil)'],'[]byte':['[]byte("ab")','[]byte(nil)'],'Bytes':['Bytes("ab")'],'[2]int':['[2]int{1, 2}','[2]int{}'],'Arr':['Arr{1, 2}','Arr{}'],'[2][2]int':['[2][2]int{{1}, {2}}'],
'map[string]int':['map[string]int{"a": 1}','map[string]int(nil)','map[string]int{}'],'Map':['Map{"a": 1}','Map(nil)'],'Alias':['Alias{"a": {1}}','Alias(nil)'],'GA[int]':['GA[int]{"a": 1}'],
'*int':['pone','(*int)(nil)'],'Ptr':['Ptr(pone)','Ptr(nil)'],'*St':['sp','(*St)(nil)'],'*Box[int]':['bp','(*Box[int])(nil)'],'**int':['&pone','(**int)(nil)'],'*[2]int':['&[2]int{1, 2}','(*[2]int)(nil)'],
'func(int) int':['fn','(func(int) int)(nil)'],'Fun':['Fun(fn)','Fun(nil)'],'chan int':['chn','(chan int)(nil)'],'Cha':['Cha(chn)','Cha(nil)'],'<-chan int':['(<-chan int)(chn)'],
'St':['St{1, "a"}','St{}'],'Pt':['Pt{pone}','Pt{}'],'*Pt':['&Pt{pone}','(*Pt)(nil)'],'Em':['Em{St{1, "a"}}'],'Nest':['Nest{[2]int{1}, []string{"a"}, map[string]int{"a": 1}}','Nest{}'],'Rec':['Rec{&Rec{nil, 1}, 2}','Rec{}'],
'Box[int]':['Box[int]{3}'],'Box[string]':['Box[string]{"b"}'],'Box[*St]':['Box[*St]{sp}'],'Box[[]int]':['Box[[]int]{[]int{1}}'],'Box[any]':['Box[any]{1}','Box[any]{}'],'Pair[string, int]':['Pair[string, int]{"a", 1}'],'Pair[Int, *int]':['Pair[Int, *int]{1, pone}'],'List[int]':['List[int]{1}','List[int](nil)'],
'struct{ X int }':['struct{ X int }{1}'],'AliasS':['AliasS{1}'],'struct{ St; Y *int }':['struct{ St; Y *int }{St{1, "a"}, pone}'],
'any':['any(1)','any(nil)','any("a")','any([2]int{1, 2})','any(sp)','any(Int(1))'],'error':['err1','error(nil)'],'Namer':['Namer(Int(1))','Namer(nil)','Namer(sp)','Namer(St{1, "a"})'],'[]any':['[]any{1, "a", nil}'],'[]Namer':['[]Namer{Int(1), nil}'],'map[any]int':['map[any]int{1: 1, "a": 2}'],'[]*int':['[]*int{pone, nil}'],'map[string]*St':['map[string]*St{"a": sp}'],'[]Box[int]':['[]Box[int]{{1}}'],'map[Int]St':['map[Int]St{1: {1, "a"}}']}
UNC=('[]','map','func','Sli','Bytes','Map','Alias','GA','Fun','Nest','Box[[]','List')
def cmpable(t): return not t.startswith(UNC) or t=='AliasS'
def route(t,v):
    z='0' if 0 else None; tt=f'({t})' if t[0] in '*<f' else t
    rs=[v,v,f'id[{t}]({v})',f'viaSlice[{t}]({v})',f'viaMap[{t}]({v})',f'viaChan[{t}]({v})',f'viaArr[{t}]({v})',f'viaPtr[{t}]({v})',f'viaClo[{t}]({v})',f'viaSwap[{t}]({v})',f'viaBox[{t}]({v})',f'viaHold[{t}]({v})',f'viaRange[{t}]({v})',f'viaDefer[{t}]({v})',f'first[{t}]({v})',
     f'[]{t}{{{v}}}[0]',f'map[string]{t}{{"a": {v}}}["a"]',f'[2]{t}{{{v}}}[0]',f'struct{{ F {t} }}{{{v}}}.F',f'func() {t} {{ return {v} }}()',f'func() {t} {{ x, _ := one2[{t}]({v}); return x }}()',f'func() {t} {{ var x {t}; x = {v}; y := &x; return *y }}()',
     f'func() {t} {{ var x, y {t}; x, y = {v}, x; _ = y; return x }}()',f'func() {t} {{ m := map[string]{t}{{"a": {v}}}; x, ok := m["a"]; _ = ok; return x }}()',f'slices.Clone([]{t}{{{v}}})[0]',f'append([]{t}(nil), {v})[0]',f'maps.Clone(map[int]{t}{{1: {v}}})[1]',f'Hold[{t}]{{V: {v}}}.Get()',f'(*Hold[{t}]).Get(&Hold[{t}]{{V: {v}}})',f'func() {t} {{ var c = make(chan {t}, 1); c <- {v}; x, ok := <-c; _ = ok; return x }}()',f'func() {t} {{ a := [2]{t}{{{v}}}; for _, x := range a {{ return x }}; panic(0) }}()']
    if t not in('any','error','Namer'): rs+=[f'viaRefl[{t}]({v})',f'ofAny[{t}]({v})',f'ofAny[{t}](toAny({v}))',f'any({v}).({t})',f'reflect.ValueOf({v}).Interface().({t})']
    return pick(rs)
def zeros(t):
    return pick([f'zero[{t}]()',f'newOf[{t}]()',f'*new({t})',f'Hold[{t}]{{}}.V',f'Hold[{t}]{{}}.Zero()',f'make([]{t}, 1)[0]',f'map[string]{t}{{}}["x"]',f'[2]{t}{{}}[1]',f'func() (x {t}) {{ return }}()',f'func() {t} {{ var x {t}; return x }}()',f'struct{{ F {t} }}{{}}.F',f'func() {t} {{ c := make(chan {t}); close(c); return <-c }}()']+([f'reflect.Zero(reflect.TypeFor[{t}]()).Interface().({t})',f'reflect.New(reflect.TypeFor[{t}]()).Elem().Interface().({t})'] if t not in('any','error','Namer') else []))
arrT=lambda t: '[2]' in t and t not in('Arr',)
asks=[]; K=list(T)
for c in range(N):
    t=pick(K); v=pick(T[t]); w=v if P(.75) else pick(T[t]); u=t if P(.8) else pick(K); arr=arrT(t) or arrT(u)
    if P(.3) and not arr: a,b,u=zeros(t),zeros(t) if P(.6) else route(t,v),t
    else: a=route(t,v); b=route(u,w if u==t else pick(T[u]))
    k=R.random()
    if k<.24: x=f'same({a}, {b})'
    elif k<.40: x=f'reflect.DeepEqual({a}, {b})'
    elif k<.52: x=f'typ({a}) == typ({b})'
    elif k<.62: x=f'key({a}, {b})'
    elif k<.72: x=f'sw({a})'
    elif k<.80: x=f'fmt.Sprintf("%T %T", {a}, {b})'
    elif k<.86: x=f'fmt.Sprintf("%v", {a})' if t[0] not in '*<c' and t not in('Fun','Cha','Ptr','func(int) int','Pt','any','Namer','error') and '*' not in t and t!='Rec' else f'is[{t}]({b})'
    elif k<.92: x=f'is[{u}]({a})'
    elif k<.96: x=f'reflect.DeepEqual([]{t}{{{a}}}, []{t}{{{route(t,w)}}})'
    else: x=f'reflect.DeepEqual(map[string]any{{"k": {a}}}, map[string]any{{"k": {b}}})'
    asks.append((f'{t} / {u}',x))
os.makedirs(name,exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); keep=list(enumerate(asks))
for _ in range(8):
    s=HEAD; base=s.count('\n'); s+=''.join(f'func q{i}() any {{ return {x} }} // {h}\n' for i,(h,x) in keep)+'\nfunc main() {\n'+''.join(f'\task("q{i}", q{i})\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:900])
    keep=k
print(name,len(keep),'questions of',N)
