#!/usr/bin/env python3
"""copygen.py <first> <count> [checks] [all]: a value that is an array, or has one at some depth, goes through one to three hands and is changed afterwards.
Writes cpg<seed> to the folder OUT names. Each check is a function of its own, c<n>, and prints every holder after each change.
`all` adds the four hands that differ in 1.26.12.3 (KNOWN below)."""
import os, random, sys
LIB = '''package lib

type P struct {
	N int
	V [3]int
}
type Arr [2]int
type Box[T any] struct {
	V T
	N int
}
type Any struct{ I any }

func (a Arr) Sum() int       { return a[0] + a[1] }
func (p P) Get() P           { return p }
func (p *P) Set(i, x int)    { p.V[i] = x }
func Pass(x P) P             { return x }
func Two(x P) (P, error)     { return x, nil }
func Hold[T any](x T) Box[T] { return Box[T]{V: x} }
func (b Box[T]) Get() T      { return b.V }
func Keep(x any) Any         { return Any{x} }
'''
DECL = '''type Shower interface{ Show() string }
type A3 [3]int
type M22 [2][2]int
type In struct {
	K int
	A [2]int
}
type S struct {
	Name string
	A    [3]int
}
type Deep struct {
	In In
	L  [2]In
	P  *int
}
type Emb struct {
	In
	Z int
}
type G[T any] struct {
	V [2]T
	N int
}
type Row struct{ C [2][2]int }
type OfAny struct{ I any }

func (a A3) Show() string   { return fmt.Sprint(a) }
func (a M22) Show() string  { return fmt.Sprint(a) }
func (a In) Show() string   { return fmt.Sprint(a) }
func (a S) Show() string    { return fmt.Sprint(a) }
func (a Row) Show() string  { return fmt.Sprint(a) }
func (a A3) Get() A3        { return a }
func (a M22) Get() M22      { return a }
func (a In) Get() In        { return a }
func (a S) Get() S          { return a }
func (a Row) Get() Row      { return a }
func (g G[T]) Get() G[T]    { return g }
func (a *A3) Put(x int)     { a[1] = x }
func (a *S) Put(x int)      { a.A[1] = x }

func id[T any](x T) T                       { return x }
func twice[T any](x T) (T, T)               { return x, x }
func va[T any](xs ...T) []T                 { return xs }
func vaAny(xs ...any) []any                 { return xs }
func viaAny[T any](x T) T                   { return any(x).(T) }
func named[T any](x T) (r T)                { r = x; return }
func okp[T any](x T) (T, bool)              { return x, true }
func seq[T any](x T) iter.Seq[T]            { return func(y func(T) bool) { y(x) } }
func later[T any](x T) func() T             { return func() T { return x } }
func ptr[T any](x T) *T                     { return &x }
type Stack[T any] struct{ s []T }

func (s *Stack[T]) Push(v T) { s.s = append(s.s, v) }
func (s *Stack[T]) Pop() T   { v := s.s[len(s.s)-1]; s.s = s.s[:len(s.s)-1]; return v }
func (s *Stack[T]) Top() T   { return s.s[len(s.s)-1] }

type Node[T any] struct {
	V    T
	Next *Node[T]
}

func (n *Node[T]) Add(v T) *Node[T] { return &Node[T]{v, n} }

type Opt[T any] struct {
	v  T
	ok bool
}

func (o Opt[T]) With(v T) Opt[T] { o.v, o.ok = v, true; return o }
func (o Opt[T]) Or(d T) T {
	if o.ok {
		return o.v
	}
	return d
}

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T) { s[v] = struct{}{} }
func (s Set[T]) One() (r T) {
	for v := range s {
		return v
	}
	return
}

type Err[T any] struct{ V T }

func (e Err[T]) Error() string { return fmt.Sprint(e.V) }

type key int

type Ge[T any] struct{ F T }

func (g Ge[T]) Val() T { return g.F }

func spoil[T any](v T, f func(*T))  { f(&v) }
func conv[T any](v T, f func(T) T) T { f(v); return v }
func (a A3) Spoil()                 { a[0], a[1] = -1, -1 }
func (a M22) Spoil()                { a[0][1], a[1] = -1, [2]int{} }
func (a In) Spoil()                 { a.A[0] = -1; a.K = -1 }
func (a S) Spoil()                  { a.A[1] = -1; a.A = [3]int{} }
func (a Row) Spoil()                { a.C[0][0] = -1 }
func (g G[T]) Spoil()               { g.V[1] = g.V[0]; g.N = -1 }
func (a A3) Note(p *A3)             { *p = a; a[0] = -2 }
func (a M22) Note(p *M22)           { *p = a; a[1][1] = -2 }
func (a In) Note(p *In)             { *p = a; a.A[1] = -2 }
func (a S) Note(p *S)               { *p = a; a.A[1] = -2 }
func (a Row) Note(p *Row)           { *p = a; a.C[0][0] = -2 }
func (g G[T]) Note(p *G[T])         { *p = g; g.V[0] = g.V[1] }
func (a A3) NoteAt(p *A3, c, d chan bool)     { <-c; *p = a; close(d) }
func (a M22) NoteAt(p *M22, c, d chan bool)   { <-c; *p = a; close(d) }
func (a In) NoteAt(p *In, c, d chan bool)     { <-c; *p = a; close(d) }
func (a S) NoteAt(p *S, c, d chan bool)       { <-c; *p = a; close(d) }
func (a Row) NoteAt(p *Row, c, d chan bool)   { <-c; *p = a; close(d) }
func (g G[T]) NoteAt(p *G[T], c, d chan bool) { <-c; *p = g; close(d) }

func pairOf[T any](x T) [2]T                 { return [2]T{x, x} }
func note[T any](x T, p *T)                  { *p = x }
func iff[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}
func apply[T, U any](s []T, f func(T) U) (r []U) {
	for _, v := range s {
		r = append(r, f(v))
	}
	return
}
func fold[T any](s []T, f func(a, b T) T) (r T) {
	for _, v := range s {
		r = f(r, v)
	}
	return
}
func chk(name string, f func(func(...any))) {
	n := 0
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	f(func(xs ...any) { n++; fmt.Println(append([]any{fmt.Sprint(name, ".", n)}, xs...)...) })
}
'''
# type: (literal, int places, comparable, has Get, has Show)
T = {'[3]int': ('[3]int{1, 2, 3}', ['[0]', '[2]'], 1, 0, 0), 'A3': ('A3{1, 2, 3}', ['[1]'], 1, 1, 1), 'M22': ('M22{{1, 2}, {3, 4}}', ['[0][1]', '[1][0]'], 1, 1, 1), '[2][2]int': ('[2][2]int{{1, 2}, {3, 4}}', ['[1][1]'], 1, 0, 0),
     'In': ('In{1, [2]int{2, 3}}', ['.A[0]'], 1, 1, 1), 'S': ('S{"s", [3]int{1, 2, 3}}', ['.A[1]'], 1, 1, 1), 'Deep': ('Deep{In: In{1, [2]int{2, 3}}, L: [2]In{{4, [2]int{5, 6}}}}', ['.In.A[1]', '.L[0].A[1]', '.L[1].K'], 1, 0, 0),
     'Emb': ('Emb{In{1, [2]int{2, 3}}, 4}', ['.A[1]', '.In.A[0]'], 1, 0, 0), 'G[int]': ('G[int]{[2]int{1, 2}, 3}', ['.V[1]'], 1, 1, 0), 'G[[2]int]': ('G[[2]int]{[2][2]int{{1, 2}, {3, 4}}, 5}', ['.V[1][0]'], 1, 1, 0), 'Row': ('Row{[2][2]int{{1, 2}, {3, 4}}}', ['.C[0][0]'], 1, 1, 1),
     'lib.P': ('lib.P{1, [3]int{2, 3, 4}}', ['.V[2]'], 1, 0, 0), 'lib.Arr': ('lib.Arr{1, 2}', ['[1]'], 1, 0, 0), 'lib.Box[[2]int]': ('lib.Box[[2]int]{[2]int{1, 2}, 3}', ['.V[0]'], 1, 0, 0), '[2]S': ('[2]S{{"a", [3]int{1}}, {"b", [3]int{2}}}', ['[1].A[0]'], 1, 0, 0),
     'struct{ A [2]int }': ('struct{ A [2]int }{[2]int{1, 2}}', ['.A[1]'], 1, 0, 0), '[1]G[In]': ('[1]G[In]{{[2]In{{1, [2]int{2, 3}}}, 4}}', ['[0].V[0].A[1]'], 1, 0, 0)}
# hand: (statements, the expression that reads it again, needs)   {x} input expression, {T} type, {k} a fresh suffix, {m} a change of x for hands that wait
H = {
 'var': ('h{k} := {x}', 'h{k}', ''), 'any': ('var h{k} any = {x}', 'h{k}.({T})', ''), 'anyok': ('var i{k} any = {x}\nh{k}, _ := i{k}.({T})', 'h{k}', ''), 'switch': ('var h{k} {T}\nswitch v := any({x}).(type) {{\ncase {T}:\n\th{k} = v\n}}', 'h{k}', ''),
 'switchkeep': ('var i{k} any = {x}\nvar h{k} any\nswitch v := i{k}.(type) {{\ncase {T}:\n\th{k} = v\n}}', 'h{k}.({T})', ''), 'any2': ('var i{k} any = {x}\nh{k} := i{k}', 'h{k}.({T})', ''), 'anyfield': ('h{k} := OfAny{{{x}}}', 'h{k}.I.({T})', ''), 'libany': ('h{k} := lib.Keep({x})', 'h{k}.I.({T})', ''),
 'show': ('var h{k} Shower = {x}', 'h{k}.({T})', 'show'), 'ifaceget': ('var h{k} interface{{ Get() {T} }} = {x}', 'h{k}.Get()', 'get'),
 'chan': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nh{k} := <-ch{k}', 'h{k}', ''), 'chanlate': ('ch{k} := make(chan {T}, 2)\nch{k} <- {x}\n{m}\nh{k} := <-ch{k}', 'h{k}', ''), 'chanany': ('ch{k} := make(chan any, 1)\nch{k} <- {x}\n{m}\nh{k} := <-ch{k}', 'h{k}.({T})', ''),
 'select': ('ch{k} := make(chan {T}, 1)\nselect {{\ncase ch{k} <- {x}:\n}}\n{m}\nvar h{k} {T}\nselect {{\ncase h{k} = <-ch{k}:\n}}', 'h{k}', ''), 'selany': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nvar h{k} any\nselect {{\ncase v, ok := <-ch{k}:\n\tif ok {{\n\t\th{k} = v\n\t}}\n}}', 'h{k}.({T})', ''), 'chanok': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nh{k}, _ := <-ch{k}', 'h{k}', ''),
 'rangech': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nclose(ch{k})\nvar h{k} {T}\nfor v := range ch{k} {{\n\th{k} = v\n}}', 'h{k}', ''),
 'mapval': ('h{k} := map[int]{T}{{1: {x}}}', 'h{k}[1]', ''), 'mapset': ('h{k} := map[string]{T}{{}}\nh{k}["a"] = {x}', 'h{k}["a"]', ''), 'mapok': ('mm{k} := map[int]{T}{{1: {x}}}\nh{k}, _ := mm{k}[1]', 'h{k}', ''), 'mapany': ('h{k} := map[int]any{{}}\nh{k}[1] = {x}', 'h{k}[1].({T})', ''),
 'mapkey': ('h{k} := map[{T}]int{{{x}: 7}}', 'func() (r {T}) {{\n\tfor r = range h{k} {{\n\t}}\n\treturn\n}}()', 'cmp'), 'mapkeyset': ('h{k} := map[{T}]int{{}}\nh{k}[{x}]++', 'func() {T} {{\n\tfor r := range h{k} {{\n\t\treturn r\n\t}}\n\tpanic("empty")\n}}()', 'cmp'), 'mapkeyany': ('h{k} := map[any]int{{{x}: 7}}', 'func() {T} {{\n\tfor r := range h{k} {{\n\t\treturn r.({T})\n\t}}\n\tpanic("empty")\n}}()', 'cmp'), 'maprange': ('var h{k} {T}\nfor _, v := range map[int]{T}{{1: {x}}} {{\n\th{k} = v\n}}', 'h{k}', ''),
 'closure': ('h{k} := func() {T} {{ return {x} }}', 'h{k}()', ''), 'later': ('h{k} := later({x})', 'h{k}()', ''), 'iife': ('h{k} := func(v {T}) {T} {{ return v }}({x})', 'h{k}', ''), 'defer': ('var h{k} {T}\nfunc() {{\n\tdefer func(v {T}) {{ h{k} = v }}({x})\n\t{m}\n}}()', 'h{k}', ''), 'deferany': ('var h{k} any\nfunc() {{\n\tdefer func(v any) {{ h{k} = v }}({x})\n\t{m}\n}}()', 'h{k}.({T})', ''),
 'go': ('d{k} := make(chan bool)\nc{k} := make(chan bool)\nvar h{k} {T}\ngo func(v {T}) {{ <-c{k}; h{k} = v; close(d{k}) }}({x})\n{m}\nclose(c{k})\n<-d{k}', 'h{k}', ''),
 'methval': ('h{k} := ({x}).Get', 'h{k}()', 'get'), 'methexpr': ('h{k} := ({T}).Get({x})', 'h{k}', 'get'), 'get': ('h{k} := ({x}).Get()', 'h{k}', 'get'),
 'va': ('h{k} := va({x}, {x})', 'h{k}[1]', ''), 'vaspread': ('s{k} := []{T}{{{x}}}\nh{k} := va(s{k}...)', 'h{k}[0]', ''), 'vaany': ('h{k} := vaAny(1, {x})', 'h{k}[1].({T})', ''), 'id': ('h{k} := id({x})', 'h{k}', ''), 'viaany': ('h{k} := viaAny({x})', 'h{k}', ''), 'twice': ('h{k}, g{k} := twice({x})\n_ = g{k}', 'h{k}', ''), 'named': ('h{k} := named({x})', 'h{k}', ''), 'okp': ('h{k}, _ := okp({x})', 'h{k}', ''), 'ptr': ('h{k} := ptr({x})', '*h{k}', ''), 'hold': ('h{k} := lib.Hold({x})', 'h{k}.Get()', ''), 'hold2': ('h{k} := lib.Hold({x})', 'h{k}.V', ''),
 'append': ('var h{k} []{T}\nh{k} = append(h{k}, {x})', 'h{k}[0]', ''), 'appendany': ('h{k} := append([]any{{}}, {x})', 'h{k}[0].({T})', ''), 'copy': ('s{k} := []{T}{{{x}}}\nh{k} := make([]{T}, 1)\ncopy(h{k}, s{k})', 'h{k}[0]', ''), 'clone': ('h{k} := slices.Clone([]{T}{{{x}}})', 'h{k}[0]', ''), 'sliceset': ('h{k} := make([]{T}, 2)\nh{k}[1] = {x}', 'h{k}[1]', ''), 'slicelit': ('h{k} := []{T}{{{x}, {x}}}', 'h{k}[1]', ''), 'anyslice': ('h{k} := []any{{{x}}}', 'h{k}[0].({T})', ''), 'appspread': ('s{k} := []{T}{{{x}}}\nh{k} := append([]{T}(nil), s{k}...)', 'h{k}[0]', ''),
 'range': ('var h{k} {T}\nfor _, v := range []{T}{{{x}}} {{\n\th{k} = v\n}}', 'h{k}', ''), 'rangefn': ('var fs{k} []func() {T}\nss{k} := []{T}{{{x}}}\nfor _, v := range ss{k} {{\n\tfs{k} = append(fs{k}, func() {T} {{ return v }})\n}}\nh{k} := fs{k}[0]\nss{k}[0] = {T}{{}}', 'h{k}()', ''), 'rangearr': ('ar{k} := [2]{T}{{{x}, {x}}}\nvar h{k} {T}\nfor i, v := range ar{k} {{\n\tar{k}[1] = {T}{{}}\n\tif i == 1 {{\n\t\th{k} = v\n\t}}\n}}', 'h{k}', ''), 'seq': ('var h{k} {T}\nfor v := range seq({x}) {{\n\th{k} = v\n}}', 'h{k}', ''),
 'arr': ('h{k} := [2]{T}{{1: {x}}}', 'h{k}[1]', ''), 'field': ('h{k} := struct {{\n\tF {T}\n\tN int\n}}{{F: {x}}}', 'h{k}.F', ''), 'fieldset': ('var h{k} struct{{ F {T} }}\nh{k}.F = {x}', 'h{k}.F', ''), 'box': ('h{k} := lib.Box[{T}]{{V: {x}}}', 'h{k}.V', ''), 'boxptr': ('h{k} := &lib.Box[{T}]{{}}\nh{k}.V = {x}', 'h{k}.V', ''), 'deref': ('p{k} := new({T})\n*p{k} = {x}\nh{k} := *p{k}\n*p{k} = {T}{{}}', 'h{k}', ''), 'swap': ('h{k}, g{k} := {T}{{}}, {x}\nh{k}, g{k} = g{k}, h{k}', 'h{k}', ''), 'par': ('h{k}, g{k} := {x}, {x}\n_ = g{k}', 'h{k}', ''),
 'reflect': ('h{k} := reflect.ValueOf({x})', 'h{k}.Interface().({T})', ''), 'reflectset': ('var h{k} {T}\nreflect.ValueOf(&h{k}).Elem().Set(reflect.ValueOf({x}))', 'h{k}', ''), 'reflectnew': ('h{k} := reflect.New(reflect.TypeOf({x}))\nh{k}.Elem().Set(reflect.ValueOf({x}))', 'h{k}.Elem().Interface().({T})', ''), 'reflectapp': ('h{k} := reflect.Append(reflect.ValueOf([]{T}{{}}), reflect.ValueOf({x}))', 'h{k}.Index(0).Interface().({T})', ''), 'reflectcall': ('h{k} := reflect.ValueOf(func(v {T}) {T} {{ return v }}).Call([]reflect.Value{{reflect.ValueOf({x})}})[0]', 'h{k}.Interface().({T})', ''), 'reflectmap': ('h{k} := map[int]{T}{{}}\nreflect.ValueOf(h{k}).SetMapIndex(reflect.ValueOf(1), reflect.ValueOf({x}))', 'h{k}[1]', ''),
 'atomic': ('var h{k} atomic.Value\nh{k}.Store({x})', 'h{k}.Load().({T})', ''), 'syncmap': ('var h{k} sync.Map\nh{k}.Store(1, {x})', 'func() {T} {{ v, _ := h{k}.Load(1); return v.({T}) }}()', ''), 'min': ('h{k} := slices.Insert([]{T}{{{T}{{}}}}, 1, {x})', 'h{k}[1]', ''), 'result': ('h{k} := func() (r {T}) {{\n\tr = {x}\n\tdefer func() {{ _ = r }}()\n\treturn r\n}}()', 'h{k}', ''), 'resdefer': ('h{k} := func() (r {T}) {{\n\tv := {x}\n\tdefer func() {{ v = {T}{{}} }}()\n\treturn v\n}}()', 'h{k}', '')}

H.update({
 'rngfield': ('var h{k} struct{{ F {T} }}\nsf{k} := []{T}{{{x}}}\nfor _, h{k}.F = range sf{k} {{\n}}\nsf{k}[0] = {T}{{}}', 'h{k}.F', ''), 'rngelem': ('h{k} := make([]{T}, 1)\nse{k} := []{T}{{{x}}}\nfor _, h{k}[0] = range se{k} {{\n}}\nse{k}[0] = {T}{{}}', 'h{k}[0]', ''), 'rngvar': ('var h{k} {T}\nsv{k} := []{T}{{{x}}}\nfor _, h{k} = range sv{k} {{\n}}\nsv{k}[0] = {T}{{}}', 'h{k}', ''), 'rngmapel': ('h{k} := map[int]{T}{{}}\nsm{k} := []{T}{{{x}}}\nfor _, h{k}[3] = range sm{k} {{\n}}\nsm{k}[0] = {T}{{}}', 'h{k}[3]', ''), 'rngptr': ('h{k} := new({T})\nmp{k} := map[int]{T}{{1: {x}}}\nfor _, *h{k} = range mp{k} {{\n}}', '*h{k}', ''), 'rngseqvar': ('var h{k} {T}\nfor h{k} = range seq({x}) {{\n}}', 'h{k}', ''), 'rngchvar': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nclose(ch{k})\nvar h{k} {T}\nfor h{k} = range ch{k} {{\n\tbreak\n}}', 'h{k}', ''), 'rngarrel': ('var h{k} [2]{T}\nsa{k} := []{T}{{{x}, {x}}}\nfor i := range sa{k} {{\n\th{k}[i] = sa{k}[i]\n}}\nsa{k}[1] = {T}{{}}', 'h{k}[1]', ''),
 'mod': ('h{k} := func(v {T}) {T} {{\n\tr := v\n\tv = {T}{{}}\n\treturn r\n}}({x})', 'h{k}', ''), 'convarr': ('c{k} := ({x}).Get()\nh{k} := struct{{ F {T} }}{{c{k}}}\nc{k} = {T}{{}}', 'h{k}.F', 'get'), 'note': ('var h{k} {T}\nfunc() {{\n\tdefer note({x}, &h{k})\n\t{m}\n}}()', 'h{k}', ''), 'notego': ('var h{k} {T}\nd{k} := make(chan bool)\nc{k} := make(chan bool)\ngo func(f func() {T}) {{ <-c{k}; h{k} = f(); close(d{k}) }}(({x}).Get)\n{m}\nclose(c{k})\n<-d{k}', 'h{k}', 'get'),
 'stack': ('h{k} := &Stack[{T}]{{}}\nh{k}.Push({x})\nh{k}.Push({T}{{}})\nh{k}.Pop()', 'h{k}.Top()', ''), 'stackpop': ('t{k} := &Stack[{T}]{{}}\nt{k}.Push({x})\nh{k} := t{k}.Pop()\nt{k}.Push({T}{{}})', 'h{k}', ''), 'node': ('h{k} := (*Node[{T}])(nil).Add({x}).Add({x})', 'h{k}.Next.V', ''), 'opt': ('h{k} := Opt[{T}]{{}}.With({x})', 'h{k}.Or({T}{{}})', ''), 'set': ('h{k} := Set[{T}]{{}}\nh{k}.Add({x})', 'h{k}.One()', 'cmp'), 'arrgen': ('h{k} := pairOf({x})', 'h{k}[1]', ''), 'gmap': ('h{k} := apply([]{T}{{{x}}}, func(v {T}) {T} {{ return v }})', 'h{k}[0]', ''), 'gmapany': ('h{k} := apply([]{T}{{{x}}}, func(v {T}) any {{ return v }})', 'h{k}[0].({T})', ''), 'reduce': ('h{k} := fold([]{T}{{{T}{{}}, {x}}}, func(a, b {T}) {T} {{ return b }})', 'h{k}', ''), 'cond': ('h{k} := iff(true, {x}, {T}{{}})', 'h{k}', ''),
 'swapel': ('h{k} := []{T}{{{T}{{}}, {x}}}\nh{k}[0], h{k}[1] = h{k}[1], h{k}[0]', 'h{k}[0]', ''), 'swaparr': ('h{k} := [2]{T}{{1: {x}}}\nh{k}[0], h{k}[1] = h{k}[1], h{k}[0]\nh{k}[1] = {T}{{}}', 'h{k}[0]', ''), 'swapmap': ('h{k} := map[int]{T}{{1: {x}}}\nh{k}[2], h{k}[1] = h{k}[1], h{k}[2]', 'h{k}[2]', ''), 'swapptr': ('pa{k}, pb{k} := new({T}), new({T})\n*pa{k} = {x}\n*pa{k}, *pb{k} = *pb{k}, *pa{k}\n*pa{k} = {T}{{}}', '*pb{k}', ''), 'swapfield': ('var h{k} struct{{ F, G {T} }}\nh{k}.G = {x}\nh{k}.F, h{k}.G = h{k}.G, h{k}.F', 'h{k}.F', ''), 'rowcopy': ('h{k} := [3]{T}{{{x}}}\nh{k}[1] = h{k}[0]\nh{k}[2] = h{k}[1]\nh{k}[1] = {T}{{}}', 'h{k}[2]', ''), 'whole': ('a{k} := [2]{T}{{{x}, {x}}}\nh{k} := a{k}\na{k}[1] = {T}{{}}', 'h{k}[1]', ''), 'wholeany': ('a{k} := [2]{T}{{{x}, {x}}}\nvar h{k} any = a{k}\na{k}[1] = {T}{{}}', 'h{k}.([2]{T})[1]', ''), 'anyarr': ('h{k} := [2]any{{{x}, {x}}}\ng{k} := h{k}\nh{k}[0] = nil\n_ = g{k}', 'g{k}[0].({T})', ''),
 'appself': ('h{k} := []{T}{{{x}}}\nh{k} = append(h{k}, h{k}[0])\nh{k}[0] = {T}{{}}', 'h{k}[1]', ''), 'appover': ('h{k} := make([]{T}, 2, 4)\nh{k}[0] = {x}\nh{k} = append(h{k}[:1], h{k}[0:]...)\nh{k}[0] = {T}{{}}', 'h{k}[1]', ''), 'copyover': ('h{k} := []{T}{{{x}, {{}}, {{}}}}\ncopy(h{k}[1:], h{k})\nh{k}[0] = {T}{{}}', 'h{k}[1]', ''), 'insert': ('h{k} := slices.Insert([]{T}{{{{}}, {{}}}}, 1, {x}, {x})', 'h{k}[2]', ''), 'reverse': ('h{k} := []{T}{{{{}}, {x}}}\nslices.Reverse(h{k})', 'h{k}[0]', ''), 'concat': ('sc{k} := []{T}{{{x}}}\nh{k} := slices.Concat(sc{k}, sc{k})\nsc{k}[0] = {T}{{}}', 'h{k}[1]', ''), 'repeat': ('h{k} := slices.Repeat([]{T}{{{x}}}, 2)\nh{k}[0] = {T}{{}}', 'h{k}[1]', ''), 'collect': ('h{k} := slices.Collect(slices.Values([]{T}{{{x}}}))', 'h{k}[0]', ''), 'mapsclone': ('mc{k} := map[int]{T}{{1: {x}}}\nh{k} := maps.Clone(mc{k})\nmc{k}[1] = {T}{{}}', 'h{k}[1]', ''), 'mapscoll': ('h{k} := maps.Collect(maps.All(map[int]{T}{{1: {x}}}))', 'h{k}[1]', ''), 'mapsvals': ('h{k} := slices.Collect(maps.Values(map[int]{T}{{1: {x}}}))', 'h{k}[0]', ''), 'pull': ('nx{k}, st{k} := iter.Pull(seq({x}))\nh{k}, _ := nx{k}()\nst{k}()', 'h{k}', ''), 'sortf': ('h{k} := []{T}{{{{}}, {x}}}\nsort.SliceStable(h{k}, func(i, j int) bool {{ return i > j }})\nslices.SortStableFunc(h{k}, func(a, b {T}) int {{ return len(fmt.Sprint(b)) - len(fmt.Sprint(a)) }})', 'h{k}[len(h{k})-1]', ''),
 'list': ('h{k} := list.New()\nh{k}.PushBack({x})', 'h{k}.Front().Value.({T})', ''), 'context': ('h{k} := context.WithValue(context.Background(), key(1), {x})', 'h{k}.Value(key(1)).({T})', ''), 'aptr': ('var h{k} atomic.Pointer[{T}]\nh{k}.Store(ptr({x}))', '*h{k}.Load()', ''), 'once': ('o{k} := {x}\nh{k} := sync.OnceValue(func() {T} {{ return o{k} }})\nh{k}()\no{k} = {T}{{}}', 'h{k}()', ''), 'pool': ('var q{k} sync.Pool\nq{k}.New = func() any {{ return {x} }}\nh{k} := q{k}.Get()', 'h{k}.({T})', ''), 'errval': ('var e{k} error = Err[{T}]{{{x}}}\nvar h{k} Err[{T}]\nerrors.As(fmt.Errorf("w: %w", e{k}), &h{k})', 'h{k}.V', ''), 'errkeep': ('h{k} := errors.Join(Err[{T}]{{{x}}})', 'func() {T} {{ var e Err[{T}]; errors.As(h{k}, &e); return e.V }}()', ''), 'panicv': ('var h{k} any\nfunc() {{\n\tdefer func() {{ h{k} = recover() }}()\n\tpanic({x})\n}}()', 'h{k}.({T})', ''),
 'rvelem': ('o{k} := {x}\nh{k} := reflect.ValueOf(&o{k}).Elem().Interface()\no{k} = {T}{{}}', 'h{k}.({T})', ''), 'rvindex': ('o{k} := []{T}{{{x}}}\nh{k} := reflect.ValueOf(o{k}).Index(0).Interface()\no{k}[0] = {T}{{}}', 'h{k}.({T})', ''), 'rvfield': ('o{k} := struct{{ F {T} }}{{{x}}}\nh{k} := reflect.ValueOf(o{k}).Field(0)\no{k}.F = {T}{{}}', 'h{k}.Interface().({T})', ''), 'rvcopy': ('o{k} := []{T}{{{x}}}\nh{k} := make([]{T}, 1)\nreflect.Copy(reflect.ValueOf(h{k}), reflect.ValueOf(o{k}))\no{k}[0] = {T}{{}}', 'h{k}[0]', ''), 'rvmap': ('h{k} := reflect.ValueOf(map[int]{T}{{1: {x}}}).MapIndex(reflect.ValueOf(1))', 'h{k}.Interface().({T})', ''), 'rvmk': ('h{k} := reflect.MakeFunc(reflect.TypeOf(func({T}) {T} {{ panic(0) }}), func(a []reflect.Value) []reflect.Value {{ return a }}).Interface().(func({T}) {T})({x})', 'h{k}', ''), 'rvsend': ('ch{k} := make(chan {T}, 1)\nreflect.ValueOf(ch{k}).Send(reflect.ValueOf({x}))\n{m}\nh{k} := <-ch{k}', 'h{k}', ''), 'rvrange': ('var h{k} {T}\nfor _, v := range reflect.ValueOf([]{T}{{{x}}}).Seq2() {{\n\th{k} = v.Interface().({T})\n}}', 'h{k}', ''), 'rvswap': ('h{k} := []{T}{{{{}}, {x}}}\nreflect.Swapper(h{k})(0, 1)\nh{k}[1] = {T}{{}}', 'h{k}[0]', ''), 'rvsetany': ('var h{k} any\nreflect.ValueOf(&h{k}).Elem().Set(reflect.ValueOf({x}))', 'h{k}.({T})', ''), 'rvzero': ('h{k} := reflect.New(reflect.TypeFor[struct{{ F {T} }}]()).Elem()\nh{k}.Field(0).Set(reflect.ValueOf({x}))', 'h{k}.Field(0).Interface().({T})', ''),
 'label': ('var h{k} {T}\nL{k}:\nfor {{\n\tswitch v := {x}; {{\n\tcase true:\n\t\th{k} = v\n\t\tv = {T}{{}}\n\t\tbreak L{k}\n\t}}\n}}', 'h{k}', ''), 'ifinit': ('var h{k} {T}\nif v := {x}; true {{\n\th{k} = v\n\tv = {T}{{}}\n}}', 'h{k}', ''), 'forinit': ('var h{k} {T}\nfor i, v := 0, {x}; i < 2; i++ {{\n\tif i == 1 {{\n\t\th{k} = v\n\t}}\n}}', 'h{k}', ''), 'nestfn': ('h{k} := func(v {T}) func() {T} {{\n\treturn func() {T} {{ w := v; v = {T}{{}}; return w }}\n}}({x})()', 'h{k}', ''), 'structany': ('h{k} := struct{{ F any }}{{{x}}}\ng{k} := h{k}\nh{k}.F = nil', 'g{k}.F.({T})', ''), 'ptrfield': ('o{k} := &struct{{ F {T} }}{{{x}}}\nh{k} := *o{k}\no{k}.F = {T}{{}}', 'h{k}.F', ''), 'nested2': ('h{k} := map[string]map[int][]{T}{{"a": {{1: {{{x}}}}}}}', 'h{k}["a"][1][0]', ''), 'chstruct': ('ch{k} := make(chan struct{{ F {T} }}, 1)\nch{k} <- struct{{ F {T} }}{{{x}}}\nh{k} := (<-ch{k}).F', 'h{k}', ''), 'anyany': ('var i{k} any = {x}\nvar j{k} any = [1]any{{i{k}}}\nh{k} := j{k}.([1]any)[0]', 'h{k}.({T})', ''),
})

H.update({
 'cal': ('h{k} := func(v {T}) {T} {{\n\to := v\n\t{c}\n\treturn o\n}}({x})', 'h{k}', ''), 'calret': ('g{k} := func(v {T}) {T} {{\n\t{c}\n\treturn v\n}}({x})\n_ = g{k}\nh{k} := {x}', 'h{k}', ''), 'calany': ('var i{k} any = {x}\nfunc(v any) {{\n\tv2 := v.({T})\n\t{c2}\n\t_ = v2\n}}(i{k})', 'i{k}.({T})', ''), 'calasserted': ('var i{k} any = {x}\nfunc(v {T}) {{\n\t{c}\n\t_ = v\n}}(i{k}.({T}))', 'i{k}.({T})', ''),
 'recv': ('h{k} := {x}\nh{k}.Spoil()', 'h{k}', 'get'), 'recvany': ('var h{k} interface{{ Spoil() }} = {x}\nh{k}.Spoil()\nh{k}.Spoil()', 'h{k}.({T})', 'get'), 'recvval': ('o{k} := {x}\nf{k} := o{k}.Spoil\nf{k}()\nf{k}()\nh{k} := o{k}', 'h{k}', 'get'), 'recvexpr': ('h{k} := {x}\n({T}).Spoil(h{k})', 'h{k}', 'get'), 'recvptr': ('h{k} := ptr({x})\nh{k}.Spoil()\n(*h{k}).Spoil()', '*h{k}', 'get'), 'recvel': ('h{k} := []{T}{{{x}}}\nh{k}[0].Spoil()', 'h{k}[0]', 'get'), 'recvmap': ('h{k} := map[int]{T}{{1: {x}}}\nh{k}[1].Spoil()', 'h{k}[1]', 'get'), 'recvdefer': ('h{k} := {x}\nfunc() {{ defer h{k}.Spoil() }}()', 'h{k}', 'get'), 'recvwait': ('o{k} := {x}\nvar h{k} {T}\nfunc() {{\n\tdefer o{k}.Note(&h{k})\n\to{k} = {T}{{}}\n}}()', 'h{k}', 'get'), 'recvgo': ('o{k} := {x}\nvar h{k} {T}\nc{k}, d{k} := make(chan bool), make(chan bool)\ngo o{k}.NoteAt(&h{k}, c{k}, d{k})\no{k} = {T}{{}}\nclose(c{k})\n<-d{k}', 'h{k}', 'get'), 'recvchain': ('h{k} := {x}\n_ = h{k}.Get().Get()\ng{k} := h{k}.Get()\ng{k}.Spoil()', 'h{k}', 'get'),
 'rngmut': ('h{k} := []{T}{{{x}}}\nfor _, v := range h{k} {{\n\t{c}\n\t_ = v\n}}', 'h{k}[0]', ''), 'rngmutmap': ('h{k} := map[int]{T}{{1: {x}}}\nfor _, v := range h{k} {{\n\t{c}\n\t_ = v\n}}', 'h{k}[1]', ''), 'rngmutkey': ('h{k} := map[{T}]bool{{{x}: true}}\nfor v := range h{k} {{\n\t{c}\n\t_ = v\n}}', 'func() (r {T}) {{\n\tfor v := range h{k} {{\n\t\tr = v\n\t}}\n\treturn\n}}()', 'cmp'), 'rngmutarr': ('h{k} := [2]{T}{{{x}, {x}}}\nfor _, v := range h{k} {{\n\t{c}\n\t_ = v\n}}', 'h{k}[1]', ''), 'rngptrarr': ('h{k} := &[2]{T}{{{x}, {x}}}\nfor _, v := range h{k} {{\n\t{c}\n\t_ = v\n}}', 'h{k}[1]', ''), 'rngany': ('h{k} := []any{{{x}}}\nfor _, a := range h{k} {{\n\tv := a.({T})\n\t{c}\n\t_ = v\n}}', 'h{k}[0].({T})', ''), 'rngseqmut': ('h{k} := []{T}{{{x}}}\nfor v := range slices.Values(h{k}) {{\n\t{c}\n\t_ = v\n}}', 'h{k}[0]', ''), 'rngfunc': ('h{k} := {x}\nfor v := range seq(h{k}) {{\n\t{c}\n\t_ = v\n}}', 'h{k}', ''),
 'swmut': ('var h{k} any = {x}\nswitch v := h{k}.(type) {{\ncase {T}:\n\t{c}\n\t_ = v\n}}', 'h{k}.({T})', ''), 'swmulti': ('var h{k} any = {x}\nswitch v := h{k}.(type) {{\ncase string:\ncase {T}, int:\n\tw := v.({T})\n\t_ = w\n}}', 'h{k}.({T})', ''), 'okmut': ('var h{k} any = {x}\nif v, ok := h{k}.({T}); ok {{\n\t{c}\n\t_ = v\n}}', 'h{k}.({T})', ''), 'mapokmut': ('h{k} := map[string]{T}{{"a": {x}}}\nif v, ok := h{k}["a"]; ok {{\n\t{c}\n\t_ = v\n}}', 'h{k}["a"]', ''), 'chmut': ('h{k} := {x}\nch{k} := make(chan {T}, 1)\nch{k} <- h{k}\nselect {{\ncase v := <-ch{k}:\n\t{c}\n\t_ = v\n}}', 'h{k}', ''), 'vamut': ('h{k} := {x}\nfunc(vs ...{T}) {{\n\tv := vs[0]\n\t{c}\n\tvs[0] = v\n}}(h{k})', 'h{k}', ''), 'vaalias': ('h{k} := {x}\nfor _, v := range va(h{k}, h{k}) {{\n\t{c}\n\t_ = v\n}}', 'h{k}', ''), 'genmut': ('h{k} := {x}\nspoil(h{k}, func(p *{T}) {{\n\tv := *p\n\t{c}\n\t*p = v\n}})', 'h{k}', ''), 'genmap': ('h{k} := []{T}{{{x}}}\napply(h{k}, func(v {T}) int {{\n\t{c}\n\treturn 0\n}})', 'h{k}[0]', ''), 'sortmut': ('h{k} := []{T}{{{x}, {x}}}\nslices.SortFunc(h{k}, func(v, w {T}) int {{\n\t{c}\n\treturn 0\n}})', 'h{k}[0]', ''), 'idxmut': ('h{k} := []{T}{{{x}}}\nslices.IndexFunc(h{k}, func(v {T}) bool {{\n\t{c}\n\treturn false\n}})', 'h{k}[0]', ''), 'deferclos': ('h{k} := func() (r {T}) {{\n\tv := {x}\n\tr = v\n\tdefer func(v {T}) {{ {c}; _ = v }}(v)\n\treturn\n}}()', 'h{k}', ''), 'goroutines': ('h{k} := {x}\nvar wg{k} sync.WaitGroup\nfor range 3 {{\n\twg{k}.Add(1)\n\tgo func(v {T}) {{\n\t\tdefer wg{k}.Done()\n\t\t{c}\n\t\t_ = v\n\t}}(h{k})\n}}\nwg{k}.Wait()', 'h{k}', ''), 'smrange': ('var h{k} sync.Map\nh{k}.Store(1, {x})\nh{k}.Range(func(_, a any) bool {{\n\tv := a.({T})\n\t{c}\n\t_ = v\n\treturn true\n}})', 'func() {T} {{ v, _ := h{k}.Load(1); return v.({T}) }}()', ''), 'callcb': ('h{k} := {x}\nreflect.ValueOf(func(v {T}) {{ {c}; _ = v }}).Call([]reflect.Value{{reflect.ValueOf(h{k})}})', 'h{k}', ''), 'embget': ('h{k} := struct {{\n\tGe[{T}]\n\tM int\n}}{{Ge[{T}]{{{x}}}, 1}}\ng{k} := h{k}.Val()\n_ = g{k}', 'h{k}.Val()', ''), 'embptr': ('h{k} := struct{{ *Ge[{T}] }}{{&Ge[{T}]{{{x}}}}}\ng{k} := *h{k}.Ge\ng{k}.F = {T}{{}}', 'h{k}.Val()', ''), 'funcfield': ('h{k} := struct{{ f func({T}) {T} }}{{func(v {T}) {T} {{ {c}; return v }}}}\no{k} := {x}\n_ = h{k}.f(o{k})', 'o{k}', ''), 'curry': ('h{k} := func(v {T}) func(int) {T} {{\n\treturn func(int) {T} {{\n\t\to := v\n\t\t{c}\n\t\treturn o\n\t}}\n}}({x})\ng{k} := h{k}(0)', 'g{k}', ''), 'recur': ('var f{k} func(n int, v {T}) {T}\nf{k} = func(n int, v {T}) {T} {{\n\tif n == 0 {{\n\t\treturn v\n\t}}\n\to := v\n\t{c}\n\tf{k}(0, v)\n\treturn f{k}(n-1, o)\n}}\nh{k} := f{k}(2, {x})', 'h{k}', ''), 'tuplemut': ('h{k}, g{k} := twice({x})\nfunc(v {T}) {{ {c}; _ = v }}(g{k})\ng{k} = {T}{{}}', 'h{k}', ''), 'constr': ('h{k} := conv({x}, func(v {T}) {T} {{\n\t{c}\n\treturn v\n}})', 'h{k}', ''),
})

T.update({
 'B3': ('B3{1, 2, 3}', ['[1]'], 1, 0, 0), 'SB': ('SB{"s", [3]int{1, 2, 3}}', ['.A[1]'], 1, 0, 0), 'AL': ('AL{1, 2}', ['[1]'], 1, 0, 0), '[2]string': ('[2]string{"a", "b"}', ['[1]|"s%d"'], 1, 0, 0), '[2]any': ('[2]any{1, [2]int{2, 3}}', ['[0]', '[1]|[2]int{%d}'], 1, 0, 0), '[2][]int': ('[2][]int{{1}, {2}}', ['[1]|[]int{%d}'], 0, 0, 0), '[2]Shower': ('[2]Shower{A3{1}, In{2, [2]int{3}}}', ['[0]|A3{%d}'], 1, 0, 0),
 'Blank': ('Blank{A: [2]int{1, 2}}', ['.A[1]'], 1, 0, 0), 'Tail': ('Tail{A: [2]int{1, 2}}', ['.A[1]'], 1, 0, 0), 'Mid': ('Mid{N: 1, A: [2]int{1, 2}}', ['.A[1]'], 1, 0, 0), '[2]Mid': ('[2]Mid{{N: 1, A: [2]int{1, 2}}}', ['[0].A[1]', '[1].A[0]'], 1, 0, 0), '[3]bool': ('[3]bool{true}', ['[1]|%d%%2 == 0', '[2]|true'], 1, 0, 0), '[4]byte': ('[4]byte{1, 2, 3, 4}', ['[2]'], 1, 0, 0), '[2]float64': ('[2]float64{1.5, 2}', ['[0]|%d.5'], 1, 0, 0), '[1]int': ('[1]int{1}', ['[0]'], 1, 0, 0),
 'EmbP': ('EmbP{&In{1, [2]int{2, 3}}, [2]int{4, 5}}', ['.B[1]'], 0, 0, 0), 'EmbL': ('EmbL{lib.P{1, [3]int{2, 3, 4}}, 5}', ['.V[1]', '.P.V[2]'], 1, 0, 0), 'EmbG': ('EmbG{Ge[[2]int]{[2]int{1, 2}}, 3}', ['.F[1]', '.Ge.F[0]'], 1, 0, 0), 'Tree': ('Tree{[2]int{1, 2}, []Tree{{V: [2]int{3, 4}}}}', ['.V[1]'], 0, 0, 0), 'L4': ('L4{[1]L3{{L2{[2]L1{{[2]int{1, 2}}, {[2]int{3, 4}}}}}}}', ['.X[0].Y.Z[1].W[0]'], 1, 0, 0), 'G[G[[2]int]]': ('G[G[[2]int]]{[2]G[[2]int]{{[2][2]int{{1, 2}}, 3}, {[2][2]int{{5}}, 6}}, 4}', ['.V[0].V[0][1]'], 1, 0, 0), 'Two[[2]int, A3]': ('Two[[2]int, A3]{[2]int{1, 2}, A3{3, 4, 5}}', ['.K[0]', '.V[2]'], 1, 0, 0), 'OfAny2': ('OfAny2{[2]int{1, 2}, [2]int{3, 4}}', ['.I|[2]int{%d}', '.A[0]'], 1, 0, 0), 'FnS': ('FnS{nil, [2]int{1, 2}}', ['.A[0]'], 0, 0, 0), '[2]struct{ A [1]string }': ('[2]struct{ A [1]string }{{[1]string{"q"}}}', ['[1].A[0]|"s%d"'], 1, 0, 0), 'MixP': ('MixP{new(int), "s", [2]string{"a", "b"}, [2][2]bool{}}', ['.S[0]|"s%d"', '.B[1][1]|true'], 0, 0, 0), '[2]Row': ('[2]Row{{[2][2]int{{1, 2}, {3, 4}}}}', ['[0].C[1][1]', '[1].C[0]|[2]int{%d}'], 1, 0, 0),
})
DECL += """type B3 A3
type SB S
type AL = [2]int
type Blank struct {
	_ int
	A [2]int
	_ string
}
type Tail struct {
	A [2]int
	E struct{}
}
type Mid struct {
	N int
	E struct{}
	A [2]int
}
type EmbP struct {
	*In
	B [2]int
}
type EmbL struct {
	lib.P
	Z int
}
type EmbG struct {
	Ge[[2]int]
	Z int
}
type Tree struct {
	V    [2]int
	Kids []Tree
}
type L1 struct{ W [2]int }
type L2 struct{ Z [2]L1 }
type L3 struct{ Y L2 }
type L4 struct{ X [1]L3 }
type Two[K, V any] struct {
	K K
	V V
}
type OfAny2 struct {
	I any
	A [2]int
}
type FnS struct {
	F func()
	A [2]int
}
type MixP struct {
	P *int
	S string2
	B [2][2]bool
}

func (m MixP) String() string { return fmt.Sprint(m.S, m.B) }
func (e EmbP) String() string { return fmt.Sprint(*e.In, e.B) }

func anyOf[T any](x T) any             { return x }
func anyErr[T any](x T) (any, error)   { return x, nil }
func pairAny(a, b any) [2]any          { return [2]any{a, b} }
func conc[T any](x T) (T, int)         { return x, 1 }
func fwd[T any](x T) (any, any)        { return conc(x) }
func takeAny(p *any, a any)            { *p = a }
func gconv[T, U any](x T, f func(T) U) U { return f(x) }
"""
DECL = DECL.replace("	P *int\n	S string2\n", "	P *int\n	N string\n	S [2]string\n")
H.update({
 'tupany': ('var h{k} any\nvar n{k} int\nh{k}, n{k} = conc({x})\n_ = n{k}', 'h{k}.({T})', ''), 'mapokany': ('mm{k} := map[int]{T}{{1: {x}}}\nvar h{k} any\nvar ok{k} bool\nh{k}, ok{k} = mm{k}[1]\n_ = ok{k}', 'h{k}.({T})', ''), 'chokany': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nvar h{k} any\nvar ok{k} bool\nh{k}, ok{k} = <-ch{k}\n_ = ok{k}', 'h{k}.({T})', ''), 'asokany': ('var i{k} any = {x}\nvar h{k} any\nvar ok{k} bool\nh{k}, ok{k} = i{k}.({T})\n_ = ok{k}', 'h{k}.({T})', ''), 'selinto': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nvar h{k} any\nselect {{\ncase h{k} = <-ch{k}:\n}}', 'h{k}.({T})', ''), 'selintook': ('ch{k} := make(chan {T}, 1)\nch{k} <- {x}\nvar h{k} any\nvar ok{k} bool\nselect {{\ncase h{k}, ok{k} = <-ch{k}:\n}}\n_ = ok{k}', 'h{k}.({T})', ''), 'selsend': ('ch{k} := make(chan any, 1)\nselect {{\ncase ch{k} <- {x}:\n}}\n{m}\nh{k} := <-ch{k}', 'h{k}.({T})', ''),
 'retany': ('h{k} := func() any {{ return {x} }}()', 'h{k}.({T})', ''), 'retanyv': ('h{k} := func() (r any) {{ r = {x}; return }}()', 'h{k}.({T})', ''), 'reterr': ('h{k}, _ := func() (any, error) {{ return {x}, nil }}()', 'h{k}.({T})', ''), 'fwd': ('h{k}, _ := fwd({x})', 'h{k}.({T})', ''), 'anyof': ('h{k} := anyOf({x})', 'h{k}.({T})', ''), 'anyerr': ('h{k}, _ := anyErr({x})', 'h{k}.({T})', ''), 'spread': ('h{k} := pairAny(conc({x}))', 'h{k}[0].({T})', ''), 'spreaddef': ('var h{k} [2]any\nfunc() {{\n\tdefer func(a, b any) {{ h{k}[0] = a }}(conc({x}))\n\t{m}\n}}()', 'h{k}[0].({T})', ''), 'goany': ('var h{k} any\nc{k}, d{k} := make(chan bool), make(chan bool)\ngo func(a any) {{ <-c{k}; h{k} = a; close(d{k}) }}({x})\n{m}\nclose(c{k})\n<-d{k}', 'h{k}.({T})', ''), 'defvar': ('var h{k} any\nfunc() {{\n\tdefer takeAny(&h{k}, {x})\n\t{m}\n}}()', 'h{k}.({T})', ''), 'twoany': ('var h{k}, g{k} any = {x}, {x}\nh{k}, g{k} = g{k}, h{k}\n_ = g{k}', 'h{k}.({T})', ''), 'setany': ('var h{k} any\nh{k} = {x}', 'h{k}.({T})', ''), 'ptrany': ('h{k} := new(any)\n*h{k} = {x}', '(*h{k}).({T})', ''), 'arrany': ('var h{k} [2]any\nh{k}[1] = {x}', 'h{k}[1].({T})', ''), 'fieldany': ('var h{k} OfAny\nh{k}.I = {x}', 'h{k}.I.({T})', ''), 'keyedany': ('h{k} := map[string]any{{"a": {x}}}', 'h{k}["a"].({T})', ''), 'nestlit': ('h{k} := []map[string][]any{{{{"a": {{{x}}}}}}}', 'h{k}[0]["a"][0].({T})', ''), 'structlitany': ('h{k} := []struct{{ I any }}{{{{{x}}}}}', 'h{k}[0].I.({T})', ''), 'convany': ('h{k} := any({x})', 'h{k}.({T})', ''), 'convcomp': ('h{k} := (interface{{}})({x})', 'h{k}.({T})', ''), 'gconv': ('h{k} := gconv({x}, func(v {T}) any {{ return v }})', 'h{k}.({T})', ''), 'optany': ('h{k} := Opt[any]{{}}.With({x})', 'h{k}.Or(nil).({T})', ''), 'stackany': ('h{k} := &Stack[any]{{}}\nh{k}.Push({x})', 'h{k}.Top().({T})', ''), 'boxany': ('h{k} := lib.Box[any]{{V: {x}}}', 'h{k}.V.({T})', ''), 'holdany': ('h{k} := lib.Hold[any]({x})', 'h{k}.Get().({T})', ''), 'idany': ('h{k} := id[any]({x})', 'h{k}.({T})', ''), 'vaanyg': ('h{k} := va[any](1, {x})', 'h{k}[1].({T})', ''), 'insany': ('h{k} := slices.Insert([]any{{1}}, 0, any({x}))', 'h{k}[0].({T})', ''), 'yieldany': ('var h{k} any\nfunc(y func(any) bool) {{ y({x}) }}(func(a any) bool {{ h{k} = a; return true }})', 'h{k}.({T})', ''), 'caseany': ('var h{k} any\nswitch {{\ncase any({x}) == any(nil):\ndefault:\n\th{k} = {x}\n}}', 'h{k}.({T})', 'cmp'), 'closany': ('h{k} := func() func() any {{ v := {x}; return func() any {{ return v }} }}()', 'h{k}().({T})', ''), 'closanymut': ('v{k} := {x}\nf{k} := func() any {{ return v{k} }}\nh{k} := f{k}()\nv{k} = {T}{{}}', 'h{k}.({T})', ''), 'anyptr': ('p{k} := ptr({x})\nvar h{k} any = *p{k}\n*p{k} = {T}{{}}', 'h{k}.({T})', ''), 'anyel': ('s{k} := []{T}{{{x}}}\nvar h{k} any = s{k}[0]\ns{k}[0] = {T}{{}}', 'h{k}.({T})', ''), 'anymapel': ('s{k} := map[int]*{T}{{1: ptr({x})}}\nh{k} := OfAny{{*s{k}[1]}}\n*s{k}[1] = {T}{{}}', 'h{k}.I.({T})', ''), 'errany': ('h{k} := Err[any]{{{x}}}', 'h{k}.V.({T})', ''), 'nodeany': ('h{k} := (*Node[any])(nil).Add({x})', 'h{k}.V.({T})', ''), 'twogen': ('h{k} := Two[any, {T}]{{{x}, {x}}}', 'h{k}.K.({T})', ''), 'twogenv': ('h{k} := Two[any, {T}]{{{x}, {x}}}', 'h{k}.V', ''), 'rngany3': ('s{k} := [2]{T}{{{x}, {x}}}\nvar h{k} []any\nfor _, v := range s{k} {{\n\th{k} = append(h{k}, v)\n}}\ns{k}[1] = {T}{{}}', 'h{k}[1].({T})', ''), 'localtype': ('type loc{k} struct {{\n\tN int\n\tF {T}\n}}\no{k} := loc{k}{{1, {x}}}\nh{k} := o{k}\no{k}.F = {T}{{}}', 'h{k}.F', ''), 'localany': ('type loc{k} struct{{ F [1]{T} }}\nvar h{k} any = loc{k}{{[1]{T}{{{x}}}}}', 'h{k}.(loc{k}).F[0]', ''),
})

KNOWN = ('rvmk', 'pull', 'set', 'convcomp')  # reflect.MakeFunc, the zero of a type parameter (two), interface{}(x): differ in 1.26.12.3
ALL = 'all' in sys.argv
NEW = set(list(H)[list(H).index('tupany'):])

def check(r, n):
    global C
    t = r.choice(list(T)[17:] if r.random() < .75 else list(T)); lit, places, cmp, get, show = T[t]
    ok = [h for h in H if (ALL or h not in KNOWN) and not (H[h][2] == 'get' and not get or H[h][2] == 'show' and not show)]
    out = [f'x := {lit}']; w = [0]
    def change(v):
        w[0] += 1; p, _, f = r.choice(places).partition('|'); n = 100 + w[0]; return f'{v}{p} = ' + ((f % n if '%d' in f else f) if f else str(n))
    extra = ''; m = r.random()
    if m < .15: out.append('px := &x'); alias = 'px'
    else: alias = 'x'
    if m > .9 and t == 'A3': out.append('sx := x[:]')
    new = [h for h in ok if h in NEW]
    hands = [r.choice(new if r.random() < .7 else ok) for _ in range(r.choice([1, 1, 2, 2, 3]))]
    cur, reads = 'x', []
    for k, h in enumerate(hands):
        st, rd, _ = H[h]
        out += st.format(x=cur, T=t, k=k, m=change(alias) if '{m}' in st else '', c=change('v') if '{c}' in st else '', c2=change('v2') if '{c2}' in st else '').split('\n'); rd = rd.format(T=t, k=k); reads.append(rd)
        if r.random() < .6: cur = rd
        else: out.append(f'y{k} := {rd}'); cur = f'y{k}'; reads.append(cur)
    say = 'say(' + ', '.join(['x'] + reads) + ')'
    out += [say, change(alias), say]
    if m > .9 and t == 'A3': out += ['sx[0] = 55', say]
    out += [f'z := {cur}', change('z'), say.replace('say(', 'say(z, ')]
    for v in reads:
        if v[0] == 'y' or v[0] == 'h' and v[1:].isdigit(): out += [change(v), say.replace('say(', 'say(z, ')]
    out += [f'x = {t}{{}}', say.replace('say(', 'say(z, ')]
    if t in ('A3', 'S'): out += [f'z.Put(77)', say.replace('say(', 'say(z, ')]
    return f'// {t}: {" ".join(hands)}\nfunc c{n}(say func(...any)) {{\n' + '\n'.join('\t' + l for l in out) + '\n}\n'

def main():
    first, count = int(sys.argv[1]), int(sys.argv[2]); N = int(sys.argv[3]) if len(sys.argv) > 3 and sys.argv[3] != 'all' else 24
    for seed in range(first, first + count):
        r = random.Random(seed); n = f'cpg{seed}'; d = os.path.join(os.environ['OUT'], n); os.makedirs(d + '/lib', exist_ok=True)
        open(d + '/go.mod', 'w').write(f'module {n}\n\ngo 1.24\n'); open(d + '/lib/lib.go', 'w').write(LIB)
        imps = ['container/list', 'context', 'errors', 'fmt', 'iter', 'maps', 'reflect', 'slices', 'sort', 'sync', 'sync/atomic']
        open(d + '/main.go', 'w').write('package main\n\nimport (\n' + ''.join(f'\t"{i}"\n' for i in imps) + f'\n\t"{n}/lib"\n)\n\nvar _ = slices.Clone[[]int]\nvar _ = list.New\nvar _ context.Context\nvar _ = errors.New\nvar _ = maps.Clone[map[int]int]\nvar _ = sort.Ints\nvar _ sync.Map\nvar _ atomic.Value\nvar _ iter.Seq[int]\nvar _ = reflect.TypeOf[int]\nvar _ lib.P\n\n'.replace('reflect.TypeOf[int]', 'reflect.TypeOf') + DECL + '\n' + '\n'.join(check(r, i) for i in range(N)) + '\nfunc main() {\n' + ''.join(f'\tchk("c{i}", c{i})\n' for i in range(N)) + '}\n')
if __name__ == '__main__': main()
