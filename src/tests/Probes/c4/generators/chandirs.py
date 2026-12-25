# chandirs.py SEED CASES NAME: channel types with a direction in struct fields, arrays, maps, slices, pointers, interfaces and generic structs, nil or
# not, and every way two of them are compared: ==, as interface values, reflect.DeepEqual, a map key, a type switch, reflect. One line for a question.
import os,random,sys,subprocess,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
HEAD='''package main

import (
	"fmt"
	"reflect"
	"strings"
)

type S struct{ n int }
type RO <-chan int
type SO chan<- string
type BI chan int
type Box[T any] struct{ V T }

func ask(id string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(id, "PANIC", strings.SplitN(fmt.Sprint(r), "\\n", 2)[0])
		}
	}()
	fmt.Println(id, f())
}

func kind(v any) string {
	out := ""
	if _, ok := v.(chan int); ok {
		out += "chan int;"
	}
	if _, ok := v.(<-chan int); ok {
		out += "<-chan int;"
	}
	if _, ok := v.(chan<- int); ok {
		out += "chan<- int;"
	}
	if _, ok := v.(chan string); ok {
		out += "chan string;"
	}
	if _, ok := v.(<-chan string); ok {
		out += "<-chan string;"
	}
	if _, ok := v.(chan<- string); ok {
		out += "chan<- string;"
	}
	if _, ok := v.(<-chan struct{}); ok {
		out += "<-chan struct{};"
	}
	if _, ok := v.(chan struct{}); ok {
		out += "chan struct{};"
	}
	if _, ok := v.(RO); ok {
		out += "RO;"
	}
	if _, ok := v.(SO); ok {
		out += "SO;"
	}
	if _, ok := v.(BI); ok {
		out += "BI;"
	}
	return out
}

func id[T any](v T) T            { return v }
func eq[T comparable](a, b T) bool { return a == b }
func zero[T any]() T             { var z T; return z }
func box[T any](v T) any         { return v }
func field(v any, i int) any     { return reflect.ValueOf(v).Field(i).Interface() }
func set(p any, i int, v any)    { reflect.ValueOf(p).Elem().Field(i).Set(reflect.ValueOf(v)) }

var ci, cj = make(chan int, 1), make(chan int, 1)
var cs = make(chan string, 1)
var cz = make(chan struct{}, 1)
var cc = make(chan chan int, 1)
var cr = make(chan (<-chan int), 1)
'''
E=[('int','ci'),('int','cj'),('string','cs'),('struct{}','cz'),('chan int','cc'),('(<-chan int)','cr')]
def ct():
    if P(.15): return pick([('RO','RO(ci)'),('SO','SO(cs)'),('BI','BI(ci)')])
    e,v=pick(E); d=pick(['chan ','<-chan ','<-chan ','chan<- ','chan<- ']); return d+e,v
out=[HEAD]; asks=[]
def q(c,x): asks.append((c,x))
for c in range(N):
    F=[(f'F{i}',)+ct() for i in range(pick([1,1,2,3]))]; o=[(n,t,v) for n,t,v in F]
    extra=pick(['','\tN int\n','\tA any\n','\tT string\n','\tf <-chan int\n']); emb=P(.25)
    if emb: out.append(f'type Inner{c} struct {{\n'+''.join(f'\t{n} {t}\n' for n,t,_ in F)+'}\n'); out.append(f'type H{c} struct {{\n\tInner{c}\n{extra}}}\n')
    else: out.append(f'type H{c} struct {{\n'+''.join(f'\t{n} {t}\n' for n,t,_ in F)+extra+'}\n')
    H=f'H{c}'; L=lambda b: H+'{'+(f'Inner{c}: Inner{c}{{{b}}}' if emb else b)+'}'
    n,t,v=pick(F); T=f'({t})'; lit=lambda x: L(f'{n}: {x}')
    A=[f'*new({H})',f'{H}{{}}',f'zero[{H}]()',lit('nil'),lit(f'{T}(nil)'),lit(v),lit(f'{T}({v})'),f'id({lit(v)})',f'func() {H} {{ var h {H}; h.{n} = {v}; return h }}()',f'func() {H} {{ h := {lit(v)}; h.{n} = nil; return h }}()',f'reflect.New(reflect.TypeOf({H}{{}})).Elem().Interface().({H})',f'reflect.Zero(reflect.TypeOf({H}{{}})).Interface().({H})',f'[]{H}{{1: {{}}}}[0]',f'map[string]{H}{{}}["x"]',f'*(&{lit(v)})',f'any({lit("nil")}).({H})']
    U=[f'{T}(nil)',f'zero[{t}]()',f'{T}({v})',f'id[{t}]({v})',f'(*new({H})).{n}',f'{lit(v)}.{n}',f'[2]{t}{{}}[1]',f'[]{t}{{{v}, nil}}[1]',f'map[int]{t}{{1: {v}}}[1]',f'map[int]{t}{{}}[1]',f'*new({t})',f'Box[{t}]{{}}.V',f'Box[{t}]{{{v}}}.V',f'func() {t} {{ return nil }}()',f'func() {t} {{ return {v} }}()']
    path=f'field({"%s"}, 0)' if emb else '%s'; ix=[k for k,x in enumerate(F) if x[0]==n][0]
    fld=lambda a: f'field({(f"field({a}, 0)" if emb else a)}, {ix})'
    for _ in range(11):
        a,b,u,w=pick(A),pick(A),pick(U),pick(U); z=R.random()
        if P(.2):
            y=R.random()
            if y<.25: q(c,f'box({u}) == any({w})')
            elif y<.45: q(c,f'box({u}) == box({w})')
            elif y<.6: q(c,f'fmt.Sprintf("%T", box({u}))')
            elif y<.7: q(c,f'reflect.DeepEqual(box({u}), {w})')
            elif y<.8: q(c,f'box({a}) == any({b})')
            elif y<.9: q(c,f'map[any]int{{box({u}): 1}}[{w}]')
            else: q(c,f'reflect.TypeOf(box({u})) == reflect.TypeOf({w})')
            continue
        if z<.12: q(c,f'reflect.DeepEqual({a}, {b})')
        elif z<.18: q(c,f'reflect.DeepEqual(&[]{H}{{{a}}}, &[]{H}{{{b}}})')
        elif z<.24: q(c,f'{a} == {b}')
        elif z<.31: q(c,f'any({a}) == any({b})')
        elif z<.40: q(c,f'any({u}) == any({w})')
        elif z<.48: q(c,f'{fld(a)} == any({u})')
        elif z<.54: q(c,f'{fld(a)} == {fld(b)}')
        elif z<.59: q(c,f'reflect.DeepEqual({fld(a)}, any({u}))')
        elif z<.64: q(c,f'reflect.DeepEqual({u}, {w})')
        elif z<.69: q(c,f'map[any]int{{{u}: 1}}[{w}] + map[any]int{{{a}: 2}}[{b}]')
        elif z<.74: q(c,f'kind({pick([u,fld(a),"box("+u+")"])})')
        elif z<.79: q(c,f'fmt.Sprintf("%T %T", {u}, {fld(a)})')
        elif z<.83: q(c,f'reflect.TypeOf({u}) == reflect.TypeOf({w})')
        elif z<.87: q(c,f'reflect.TypeOf({u}) == reflect.TypeOf({H}{{}}).{"Field(0).Type." if emb else ""}Field({ix}).Type')
        elif z<.90: q(c,f'fmt.Sprint(reflect.TypeOf({u}).ChanDir(), reflect.ValueOf({u}).IsNil(), reflect.ValueOf({a}).IsZero())')
        elif z<.93: q(c,f'func() any {{ x, ok := any({u}).({t}); return fmt.Sprint(x == nil, ok) }}()')
        elif z<.95: q(c,f'func() any {{ x, ok := {fld(a)}.({t}); return fmt.Sprint(x == nil, ok) }}()')
        elif z<.97: q(c,f'eq({u}, {w})')
        elif z<.985: q(c,f'reflect.DeepEqual(map[string]{t}{{"a": {u}}}, map[string]{t}{{"a": {w}}})')
        else: q(c,f'reflect.DeepEqual(Box[{t}]{{{u}}}, Box[{t}]{{{w}}})')
keep=list(enumerate(asks)); os.makedirs(name,exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
for _ in range(10):
    s='\n'.join(out)+'\n'; base=s.count('\n'); s+=''.join(f'func q{i}() any {{ return {x} }}\n' for i,(c,x) in keep)+'\nfunc main() {\n'+''.join(f'\task("q{i}", q{i})\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:900])
    keep=k
