# anygen.py SEED N NAME: every place where Go converts an untyped constant (or a typed one) to an interface
import random,sys,os
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice
C=['5','1+2',"'a'",'1.5','"s"','""','true','false','1<<3','-5','3/2','7%4',"'a'+1",'"a"+"b"','1i','1<<40','1<2','len("abc")','uInt','uFloat','uStr','uRune','uBool','uBig','tName','tLevel','tDur','uInt+1','-uInt','uInt*2','uStr+"x"','(5)','("p")','+3','^5','1/2.0','2*uFloat','iotaB','uFloat/2','!uBool','uInt == 5','0x10','1_000','1e3','`raw`','uRune+1',"'\\n'",'1<<uInt','math.MaxInt32','math.Pi','nil','Level(3)','Name("n")','uint8(200)','int64(7)','float32(1.5)','uInt<<2','~5'.replace('~','^'),'"a" < "b"','uCplx','3-1.0','10/4.0']
V=['num','text','flag','lvl','face','num+1','float','-num','num > 1','text+"x"','len(text)','Level(num)','[]int{1}','pt{1, 2}','&num == nil','errVal']
def c(): return R(C) if random.random()<.86 else R(V)
def k(): # a key: comparable, not nil
    while True:
        x=R(C)
        if x not in('nil',): return x
def k2():
    while True:
        x=k()
        return x
def stmt(i):
    f=R(FORMS); return f(i)
def F(*L): return list(L)
FORMS=[
lambda i:F('m := map[string]map[string]any{"a": {}}',f'm["a"]["b"] = {c()}',f'show({i}, m["a"]["b"])'),
lambda i:F('m := map[string][]any{"a": make([]any, 2)}',f'm["a"][1] = {c()}',f'show({i}, m["a"]...)'),
lambda i:F('m := map[any]any{}',f'm[{k()}] = {c()}',f'm[{k()}] = {c()}',f'showMap({i}, m)'),
lambda i:F('m := map[any]int{}',f'm[{k()}]++',f'm[{k()}] += 2',f'x := {k()}',f'_, ok := m[x]',f'show({i}, len(m), ok, m[{k()}])'),
lambda i:F(f'm := map[any]string{{{k()}: "first"}}',f'v, ok := m[{k()}]',f'delete(m, {k()})',f'show({i}, v, ok, len(m))'),
lambda i:F(f'm := map[string]any{{"a": {c()}, "b": {c()}}}',f'm["c"] = {c()}',f'show({i}, m["a"], m["b"], m["c"])'),
lambda i:F(f's := []any{{{c()}, {c()}, {c()}}}',f's[0] = {c()}',f'show({i}, s...)'),
lambda i:F(f's := [][]any{{{{{c()}}}, {{{c()}, {c()}}}}}',f's[1][0] = {c()}',f'show({i}, s[0][0], s[1][0], s[1][1])'),
lambda i:F(f'a := [3]any{{{c()}, 2: {c()}}}',f'a[1] = {c()}',f'show({i}, a[:]...)'),
lambda i:F(f'a := [...]any{{1: {c()}, {c()}}}',f'show({i}, a[:]...)'),
lambda i:F('var a [2][2]any',f'a[1][0] = {c()}',f'a[0] = [2]any{{{c()}, {c()}}}',f'show({i}, a[0][0], a[0][1], a[1][0], a[1][1])'),
lambda i:F(f'h := holder{{A: {c()}, B: {c()}}}',f'h.A = {c()}',f'show({i}, h.A, h.B)'),
lambda i:F(f'h := holder{{{c()}, {c()}, nil}}',f'h.M = map[string]any{{"k": {c()}}}',f'h.M["j"] = {c()}',f'show({i}, h.A, h.B, h.M["k"], h.M["j"])'),
lambda i:F(f'h := &outer{{holder: holder{{B: {c()}}}}}',f'h.A = {c()}',f'h.holder.B = {c()}',f'h.S = append(h.S, {c()}, {c()})',f'show({i}, h.A, h.B, h.S)'),
lambda i:F(f'h := []holder{{{{A: {c()}}}, {{B: {c()}}}}}',f'h[1].A = {c()}',f'show({i}, h[0].A, h[1].A, h[1].B)'),
lambda i:F(f'h := map[string]*holder{{"a": {{A: {c()}}}}}',f'h["a"].B = {c()}',f'show({i}, h["a"].A, h["a"].B)'),
lambda i:F(f'c := make(chan any, 3)',f'c <- {c()}',f'c <- {c()}',f'show({i}, <-c, <-c)'),
lambda i:F(f'c := make(chan any, 1)',f'select {{ case c <- {c()}: default: }}',f'show({i}, <-c)'),
lambda i:F(f'c := make(chan any)',f'go func(x any) {{ c <- x }}({c()})',f'show({i}, <-c)'),
lambda i:F(f'c := make(chan any)',f'go func(x, y any, z ...any) {{ c <- x; c <- y; c <- len(z) }}({c()}, {c()}, {c()}, {c()})',f'show({i}, <-c, <-c, <-c)'),
lambda i:F(f'c := make(chan any, 2)',f'go send(c, {c()})',f'show({i}, <-c)'),
lambda i:F(f'defer func(x any, y ...any) {{ show({i}, x, y) }}({c()}, {c()})'),
lambda i:F(f'defer show({i}, {c()}, {c()})'),
lambda i:F(f'func(x any, y int) {{ show({i}, x, y) }}({c()}, uInt)'),
lambda i:F(f'f := func(x any) any {{ if x == {R([x for x in C if x!="nil"])} {{ return {c()} }}; return {c()} }}',f'show({i}, f({c()}), f({c()}))'),
lambda i:F(f'f := func() (any, any) {{ return {c()}, {c()} }}',f'x, y := f()',f'show({i}, x, y)'),
lambda i:F(f'f := func() (r any, s any) {{ r = {c()}; defer func() {{ s = {c()} }}(); return r, {c()} }}',f'x, y := f()',f'show({i}, x, y)'),
lambda i:F(f'var x any = {c()}',f'x = {c()}',f'show({i}, x)'),
lambda i:F(f'var x, y any = {c()}, {c()}',f'x, y = y, {c()}',f'show({i}, x, y)'),
lambda i:F(f'var x any',f'p := &x',f'*p = {c()}',f'show({i}, x, *p)'),
lambda i:F(f'var x any',f'pp := []*any{{&x}}',f'*pp[0] = {c()}',f'show({i}, x)'),
lambda i:F(f'x := any({c()})',f'show({i}, x, any({c()}))'),
lambda i:F(f'var x any = {c()}',f'show({i}, x == {k()}, x != {k()}, x == any({k()}))'),
lambda i:F(f'switch x := any({c()}); x {{ case {k()}: show({i}, "one", x); default: show({i}, "none", x) }}') ,
lambda i:F(f'switch v := any({c()}).(type) {{',*[f'case {t}: show({i}, "{t}", v)' for t in ('int','rune','float64','string','bool','Level','complex128')],f'default: show({i}, "other", v) }}'),
lambda i:F(f'n, ok := any({c()}).(int)',f'show({i}, n, ok)'),
lambda i:F(f'x := pick(num > 1, {c()}, {c()})',f'show({i}, x)'),
lambda i:F(f'x := id[any]({c()})',f'show({i}, x)'),
lambda i:F(f'x := list[any]({c()}, {c()})',f'show({i}, x...)'),
lambda i:F(f'x := pair[any, any]{{{c()}, {c()}}}',f'x.B = {c()}',f'show({i}, x.A, x.B)'),
lambda i:F(f'x := pair[string, any]{{B: {c()}}}',f'y := &x',f'y.B = {c()}',f'show({i}, x.B)'),
lambda i:F(f'b := bag{{"a": {c()}}}',f'b["b"] = {c()}',f'b.set("c", {c()})',f'show({i}, b["a"], b["b"], b["c"])'),
lambda i:F(f'b := bags{{"a": {{"x": {c()}}}}}',f'b["a"]["y"] = {c()}',f'show({i}, b["a"]["x"], b["a"]["y"])'),
lambda i:F(f'b := items{{{c()}, {c()}}}',f'b = append(b, {c()})',f'b[0] = {c()}',f'show({i}, b...)'),
lambda i:F(f's := append([]any(nil), {c()}, {c()})',f's = append(s, {c()})',f'show({i}, s...)'),
lambda i:F(f's := append([][]any{{}}, []any{{{c()}}}, []any{{{c()}, {c()}}})',f'show({i}, s[0], s[1])'),
lambda i:F(f'show({i}, fmt.Sprint({c()}, {c()}), fmt.Sprintf("%v|%T", {c()}, {c()}))'),
lambda i:F(f'var s setter = &holder{{}}',f's.put({c()}, {c()})',f'show({i}, s.(*holder).A, s.(*holder).B)'),
lambda i:F(f'f := (*holder).put',f'h := &holder{{}}',f'f(h, {c()}, {c()})',f'g := h.put',f'show({i}, h.A, h.B)',f'g({c()}, {c()})',f'show({i}, h.A, h.B)'),
lambda i:F(f'x := struct{{ A any; B []any }}{{{c()}, []any{{{c()}}}}}',f'x.A = {c()}',f'x.B[0] = {c()}',f'show({i}, x.A, x.B)'),
lambda i:F(f'for _, x := range []any{{{c()}, {c()}}} {{ show({i}, x) }}'),
lambda i:F(f'for x := range seq({c()}, {c()}) {{ show({i}, x) }}'),
lambda i:F(f'var x any',f'for _, x = range []any{{{c()}}} {{ }}',f'show({i}, x)'),
lambda i:F(f'fs := map[string]func(any) any{{"k": func(x any) any {{ return []any{{x, {c()}}} }}}}',f'show({i}, fs["k"]({c()}))'),
lambda i:F(f'defer func() {{ show({i}, recover()) }}()',f'panic({R([x for x in C if x!="nil"])})'),
lambda i:F(f'var e fmt.Stringer = tLevel',f'var x any = e',f'show({i}, x, x == tLevel, any(e) == any({k()}))'),
lambda i:F(f'var m map[string]map[any][]any = map[string]map[any][]any{{"a": {{{k()}: {{{c()}}}}}}}',f'm["a"][{k2()}] = append(m["a"][{k()}], {c()}, {c()})',f'n := 0',f'for _, v := range m["a"] {{ n += len(v) }}',f'show({i}, len(m["a"]), n)'),
lambda i:F(f'x := []pair[any, any]{{{{{c()}, {c()}}}}}',f'x[0].A = {c()}',f'show({i}, x[0].A, x[0].B)'),
lambda i:F(f'x := context.WithValue(context.Background(), {k()}, {c()})',f'show({i}, x.Value({k()}))'),
lambda i:F('var l sync.Map',f'l.Store({k()}, {c()})',f'v, ok := l.Load({k()})',f'show({i}, v, ok)'),
]
src=r'''package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

type (
	Name  string
	Level int
	pt    struct{ x, y int }
	bag   map[string]any
	bags  map[string]map[string]any
	items []any
)

func (l Level) String() string  { return fmt.Sprint("level", int(l)) }
func (b bag) set(k string, v any) { b[k] = v }

type holder struct {
	A, B any
	M    map[string]any
}
type outer struct {
	holder
	S []any
}
type setter interface{ put(a, b any) }

func (h *holder) put(a, b any) { h.A, h.B = a, b }

type pair[K, V any] struct {
	A K
	B V
}

const (
	uInt           = 5
	uFloat         = 2.5
	uStr           = "untyped"
	uRune          = 'r'
	uBool          = true
	uBig           = 1 << 50
	uCplx          = 2i
	tName  Name    = "typed"
	tLevel Level   = 4
	tDur           = 3 * time.Second
)
const (
	iotaA = iota
	iotaB
)

var (
	num          = 2
	text         = "text"
	flag         = true
	lvl    Level = 9
	float        = 0.25
	face   any   = "face"
	errVal       = errors.New("err")
	_            = math.Pi
	_      context.Context
	_      sync.Map
)

func id[T any](x T) T           { return x }
func list[T any](xs ...T) []T   { return xs }
func pick(b bool, x, y any) any { if b { return x }; return y }
func send(c chan any, x any)    { c <- x }
func seq(xs ...any) func(func(any) bool) {
	return func(yield func(any) bool) {
		for _, x := range xs {
			if !yield(x) {
				return
			}
		}
	}
}

func one(v any) string {
	if s, ok := v.([]any); ok {
		var l []string
		for _, x := range s {
			l = append(l, one(x))
		}
		return "[" + strings.Join(l, ", ") + "]"
	}
	return fmt.Sprintf("%T %v", v, v)
}

func show(i int, vs ...any) {
	fmt.Print(i)
	for _, v := range vs {
		fmt.Print(" ", one(v), ";")
	}
	fmt.Println()
}

func showMap(i int, m map[any]any) {
	var l []string
	for k, v := range m {
		l = append(l, one(k)+"="+one(v))
	}
	sort.Strings(l)
	fmt.Println(i, l)
}

'''
import re
B=[]
for i in range(N): B.append(f'func t{i}() {{\n\t'+'\n\t'.join(stmt(i))+'\n}')
d=f'./{name}'; os.makedirs(d,exist_ok=True)
import subprocess
def write(B): open(d+'/main.go','w').write(src+'\n\n'.join(B)+'\n\nfunc main() {\n'+'\n'.join('\t'+re.match(r'func (t\d+)',b)[1]+'()' for b in B)+'\n}\n')
open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); write(B)
for _ in range(60): # drop what Go refuses (duplicate constant keys, overflow, mismatched constants)
    out=subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=d,capture_output=True,text=True).stderr
    bad={int(m) for m in re.findall(r'main\.go:(\d+):',out)}
    if not bad: break
    L=open(d+'/main.go').read().split('\n'); drop=set()
    for b in bad:
        j=b-1
        while j>=0 and not L[j].startswith('func t'): j-=1
        if j>=0: drop.add(re.match(r'func (t\d+)',L[j])[1])
    B=[b for b in B if re.match(r'func (t\d+)',b)[1] not in drop]; write(B)
    if not drop: print(out[:600]); break
print(name,len(B),'statements')
