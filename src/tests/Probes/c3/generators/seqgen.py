#!/usr/bin/env python3
"""seqgen.py <first> <count> [checks]: random iterators and random loops over them (J627).
An iterator says what it does: before the first yield, when yield gave false, in its defers, at its end. A check uses one iterator
one to three times: in a range with a random body, called directly, through slices.Collect, iter.Pull and adapters, to the end or
stopped early. Writes sqg<seed> to the folder OUT names; a check that Go refuses is left out.
`local`: the iterator is a literal in the function that ranges over it, and both change one variable.
`pull`: functions whose literal only says `if !yield(x) { return }`, and loops over their calls, the library's own among them.
`bytes`, with `pull`: these iterators hold strings made from bytes, which they and the loops write.
`park`, with `pull`: functions that return an iterator wait before they do, and so do the loops (M:N twins, J709)."""
import os, random, re, subprocess, sys
HEAD = '''package main

import (
	"fmt"
	"iter"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

var _ = maps.Collect[int, int]
var _ = slices.Collect[int]
var _ sync.Mutex
var _ = strings.ToUpper
var _ = runtime.Gosched

type S struct {
	N int
	A [2]int
}
type P = *S
type Arr [2]int
type Tree[T any] struct {
	L, R *Tree[T]
	V    T
}

var out []string
var gb = []byte("abcd")

func say(xs ...any) { out = append(out, fmt.Sprint(xs...)) }
func nap()                  { time.Sleep(20 * time.Microsecond) }
func take(c chan int) int   { return <-c }
func mkint(i int) int       { return i }
func mkstr(i int) string    { return fmt.Sprint("s", i) }
func mkarr(i int) [2]int    { return [2]int{i, i + 1} }
func mknar(i int) Arr       { return Arr{i, i + 1} }
func mkany(i int) any {
	switch i % 4 {
	case 0:
		return i
	case 1:
		return fmt.Sprint("a", i)
	case 2:
		return [2]int{i, i}
	}
	return nil
}
func mkfn(i int) func() int { return func() int { i++; return i } }
func mkst(i int) S          { return S{i, [2]int{i, i}} }
func mkptr(i int) *S        { return &S{i, [2]int{i, i}} }
func sh(x any) string {
	if f, ok := x.(func() int); ok {
		if f == nil {
			return "nilf"
		}
		return fmt.Sprint("f", f())
	}
	if p, ok := x.(*S); ok {
		if p == nil {
			return "nil"
		}
		return fmt.Sprint("&", *p)
	}
	return fmt.Sprint(x)
}

func (t *Tree[T]) All() iter.Seq[T] { return func(yield func(T) bool) { t.push(yield) } }
func (t *Tree[T]) push(yield func(T) bool) bool {
	return t == nil || t.L.push(yield) && yield(t.V) && t.R.push(yield)
}
func (t *Tree[T]) Walk(yield func(T) bool) {
	if t == nil {
		return
	}
	for v := range t.L.Walk {
		if !yield(v) {
			return
		}
	}
	if !yield(t.V) {
		return
	}
	t.R.Walk(yield)
}
func grow[T any](lo, hi int, f func(int) T) *Tree[T] {
	if lo >= hi {
		return nil
	}
	m := (lo + hi) / 2
	return &Tree[T]{grow(lo, m, f), grow(m+1, hi, f), f(m)}
}
func each[T any](s []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range s {
			if !yield(v) {
				return
			}
		}
	}
}
func number[T any](q iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for v := range q {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}
func filter[T any](q iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		q(func(v T) bool { return !f(v) || yield(v) })
	}
}
func limit[T any](q iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		k := 0
		for v := range q {
			k++
			if !yield(v) || k >= n {
				return
			}
		}
	}
}
func check(name string, f func() string) {
	out = nil
	copy(gb, "abcd")
	r := "none"
	func() {
		defer func() {
			if e := recover(); e != nil {
				say("PANIC ", e)
			}
		}()
		r = f()
	}()
	fmt.Println(name, r, out)
}
'''
BYTES = 'bytes' in sys.argv  # with pull: the iterators hold strings made from bytes, which they and the loops write
PARK = 'park' in sys.argv  # with pull: functions that return an iterator wait before they do, and so do the loops' bodies
PULL = 'pull' in sys.argv  # iterators that J627 can write with yield return, and loops over their calls
LOCAL = 'local' in sys.argv  # the iterator is a literal in the function that ranges over it, and both change one variable
E_ = {'int': 'int', 'str': 'string', 'arr': '[2]int', 'nar': 'Arr', 'st': 'S', 'ptr': '*S', 'any': 'any', 'fn': 'func() int'}
class It:
    """one iterator: its declaration at package level and the expression that makes it"""
    lib = False  # in another package: no methods, whose types have unexported fields
    def __init__(s, r, n):
        s.r, s.n, s.e = r, n, r.choice(['int', 'int', 'int', 'str', 'arr', 'nar', 'nar', 'st', 'ptr'] + (['any', 'fn', 'fn', 'st', 'str', 'arr'] if PULL else [])); s.T = E_[s.e]; s.two = r.random() < .25; s.k = 0
        s.quiet = r.random() < .45  # the plain form that J627 is made for: no word when stopped
        s.build()
    def v(s, p): s.k += 1; return f'{p}{s.k}'
    def val(s, i): return f'mk{s.e}({i})'
    def sig(s): return f'func(int, {s.T}) bool' if s.two else f'func({s.T}) bool'
    def seq(s): return f'iter.Seq2[int, {s.T}]' if s.two else f'iter.Seq[{s.T}]'
    def y(s, x, i='7'): return f'yield({i}, {x})' if s.two else f'yield({x})'
    def give(s, x, i, loop, ret='return'):
        r = s.r; y = s.y(x, i); c = r.randrange(24)
        if s.quiet or c < 8: return [f'if !{y} {{', f'\t{ret}', '}']
        if c < 11: return [f'if !{y} {{', f'\tsay("stop", {i})', f'\t{ret}', '}']
        if c == 11 and loop: return [f'if !{y} {{', '\tbreak', '}']
        if c == 12 and loop: return [f'if {y} {{', '\tcontinue', '}', 'say("no")', ret]
        if c == 13: o = s.v('ok'); return [f'{o} := {y}', f'say("back", {o})', f'if !{o} {{', f'\t{ret}', '}']
        if c == 14: return [f'if {y} == false {{', f'\t{ret}', '}', f'say("more")']
        if c == 15: return [f'switch {y} {{', 'case false:', f'\t{ret}', 'default:', '\tstate++', '}']
        if c == 16: return [y]  # goes on after false
        if c == 17: return [f'if !{y} {{', f'\t{s.y(s.val(90), "90")}', f'\t{ret}', '}']
        if c == 18: return [f'if !{y} || state > 40 {{', f'\t{ret}', '}', 'state += 2']
        if c == 19: o = s.v('ok'); return [f'var {o} bool', f'if {o} = {y}; !{o} {{', '\tstate = 100', f'\t{ret}', '}']
        if c == 20: return [f'if !func() bool {{ return {y} }}() {{', f'\t{ret}', '}']
        if c == 21: f = s.v('g'); return [f'{f} := yield', f'if !{f}({(i + ", ") if s.two else ""}{x}) {{', f'\t{ret}', '}']
        if c == 22: return [f'if !{y} {{', '\tdefer say("late")', f'\t{ret}', '}']
        return [f'state++', f'if state%7 == 6 || !{y} {{', f'\t{ret}', '}']
    def extra(s, i):
        r = s.r
        if s.quiet and r.random() < .6: return []
        return r.choice([[], [], [f'say("at", {i})'], ['state++'], [f'if {i} == 3 {{', f'\tpanic(fmt.Sprint("it", {i}))', '}'], [f'if {i} == 2 {{', '\tcontinue', '}'] if '+' not in i and '7' not in i else [], ['runtime.Gosched()'], [f'state += {i}']])
    def body(s, d=0):
        r = s.r; c = r.randrange(16 if d == 0 else 7); i = s.v('i'); n = r.randrange(1, 6)
        ind = lambda l: ['\t' + x for x in l]
        if c < 3: return [f'for {i} := 0; {i} < {n}; {i}++ {{'] + ind(s.extra(i) + s.give(s.val(i), i, True)) + ['}']
        if c == 3: return [f'for {i} := range {n} {{'] + ind(s.extra(i) + s.give(s.val(i), i, True)) + ['}']
        if c == 4: x = s.v('x'); return [f'for {i}, {x} := range []{s.T}{{{", ".join(s.val(j) for j in range(n))}}} {{'] + ind([f'_ = {i}'] + s.give(x, i, True)) + ['}']
        if c == 5: return s.give(s.val(str(r.randrange(9))), str(r.randrange(9)), False) + s.give(s.val(5), '5', False)
        if c == 6: j = s.v('j'); return [f'for {i} := range 2 {{', f'\tfor {j} := range {r.randrange(1, 4)} {{'] + ind(ind(s.extra(j) + s.give(s.val(f'{i}*10+{j}'), f'{i}*10+{j}', True))) + ['\t}', '}']
        if c == 7:  # a variable of the iterator changes between yields
            x = s.v('x'); ch = {'int': f'{x} += 2', 'str': f'{x} += "z"', 'arr': f'{x}[0]++', 'nar': f'{x}[1]++', 'st': f'{x}.A[1]++', 'ptr': f'{x}.N++'}[s.e]
            return [f'{x} := {s.val(1)}', f'for {i} := range {n} {{', f'\t{ch}'] + ind(s.give(x, i, True)) + ['}']
        if c == 8: return ['for state < 6 {', '\tstate++'] + ind(s.give(s.val('state'), 'state', True)) + ['}']
        if c == 9 and not s.two: t = r.choice(['All()', 'All()', 'Walk']); x = s.v('x'); return [f'for {x} := range grow(0, {n}, mk{s.e}).{t} {{'] + ind(s.give(x, '1', True)) + ['}']
        if c == 10 and not s.two: return [r.choice([f'grow(0, {n}, mk{s.e}).push(yield)', f'grow(0, {n}, mk{s.e}).All()(yield)', f'each([]{s.T}{{{s.val(1)}, {s.val(2)}, {s.val(3)}}})(yield)'])]
        if c == 11:  # a recursive function literal
            f = s.v('rec'); return [f'var {f} func(n int) bool', f'{f} = func(n int) bool {{', f'\treturn n <= 0 || {s.y(s.val("n"), "n")} && {f}(n-1)' + (f' && {f}(n-2)' if r.random() < .5 else ''), '}', f'{f}({r.randrange(1, 5)})']
        if c == 12: return [f'for {i} := 0; {s.y(s.val(i), i)} && {i} < {n}; {i}++ {{', '\tstate++', '}']
        if c == 13: L = s.v('L'); j = s.v('j'); return [f'{L}:', f'for {i} := range 3 {{', f'\tfor {j} := range 3 {{', f'\t\tif !{s.y(s.val(f"{i}*3+{j}"), j)} {{', f'\t\t\tbreak {L}', '\t\t}', f'\t\tif {j} == {r.randrange(3)} {{', f'\t\t\tcontinue {L}', '\t\t}', '\t}', '}']
        if c == 14: return [f'for {i} := range {n} {{', f'\tfunc() {{', '\t\tdefer func() { state++ }()', f'\t\tif !{s.y(s.val(i), i)} {{', '\t\t\tstate = 99', '\t\t}', '\t}()', '\tif state >= 99 {', '\t\treturn', '\t}', '}']
        x = s.v('x')
        if s.two: return [f'for {i}, {x} := range number(each([]{s.T}{{{s.val(1)}, {s.val(4)}}})) {{'] + ind([f'_ = {i}'] + s.give(x, i, True)) + ['}']
        return [f'for {x} := range {r.choice(["limit", "filter"])}(each([]{s.T}{{{s.val(1)}, {s.val(4)}, {s.val(6)}}}), {"2" if r.random() < 0 else "ARG"}) {{'] + ind(s.give(x, '1', True)) + ['}']
    def pull(s):
        r = s.r; n = s.n; T = s.T; sig = s.sig(); seq = s.seq(); s.pre = []; s.touch = []
        y = lambda x, i='7', out='return': [f'if !{s.y(x, i)} {{', f'\t{out}', '}']
        ind = lambda l, k=1: ['\t' * k + x for x in l]
        def extra(i):
            o = [[], [], ['st++'], [f'say("at", {i}, st)'], ['func() {', f'\tif {i} == 1 {{', '\t\treturn', '\t}', '\tst++', '}()'], [f'switch {{', f'case {i} == 2:', '\tst += 2', '}'], ['runtime.Gosched()'], [f'if {i} == 4 {{', f'\tpanic(fmt.Sprint("it", {i}))', '}'], ['for v := range each([]int{1, 2}) {', '\tst += v', '}'], [f'if n > 9 {{', '\treturn', '}'], [f'var t any = {i}', 'if k, ok := t.(int); ok {', '\tst += k', '}'], ['bs := []byte("ab")', 'if string(bs) == "ab" {', '\tst++', '}'], ['bs := []byte("ab")', 's1 := string(bs)', 'if s1[0] == 97 && s1 != "q" {', '\tst++', '}']]
            return r.choice(o)
        def part(last):
            c = r.randrange(19); i = s.v('i'); m = r.randrange(1, 6); out = 'break' if last and r.random() < .5 else 'return'
            if BYTES and r.random() < .75:
                q = s.v('s'); B, t = r.choice([('bf', 'bf := []byte("abcd")'), ('bf', 'bf := gb'), ('gb', ''), ('bf[1:]', 'bf := gb[:]'), ('wd', ''), ('bf', 'var ba [4]byte\ncopy(ba[:], "abcd")\nbf := ba[:]')])
                w = r.choice([['gb[0]++'], ['gb[1] = 122'], [], ['copy(gb, "wxyz")']] + ([['bf[0]++'], ['bf[1] ^= 32']] if 'bf' in B else []))
                use = r.choice([[f'if {q} == "abcd" {{', '\tst++', '}'], [f'if {q} == "skip" {{', '\tcontinue', '}'], [f'st += int({q}[0])'], [f'switch {q} {{', 'case "bcd", "wxyz":', '\tst += 2', 'default:', '\tst += 3', '}'], [f'say({q} + "|")'], [f'if {q}[1] == 98 && len({q}) > 1 {{', '\tst += 5', '}']])
                aft = r.choice([[], [f'st += int({q}[1])'], [f'if {q} != "abcd" {{', '\tst += 7', '}'], [f'say("after", {q} + "!")']])
                v = s.val(f'int({q}[0])%9') if s.e != 'str' or r.random() < .4 else r.choice([q, f'{q} + "."', f'{q}[:1]'])
                head = f'for {i}, wd := range [][]byte{{gb, []byte("bcde")}} {{' if B == 'wd' else f'for {i} := range {m} {{'
                body = [f'{q} := string({B})'] + (w + use if r.random() < .5 else use + w) + y(v, i, out if not aft else 'return') + aft
                return ['{'] + ind((t.split('\n') if t else []) + [head] + ind([f'_ = {i}'] + body) + ['}']) + ['}'] if out == 'return' or aft else (t.split('\n') if t else []) + [head] + ind([f'_ = {i}'] + body) + ['}']
            if c < 3: return [f'for {i} := 0; {i} < {r.choice(["n", str(m)])}; {i}++ {{'] + ind(extra(i) + y(s.val(i), i, out)) + ['}']
            if c == 3: return [f'for {i} := range {m} {{'] + ind(extra(i) + y(s.val(i), i, out) + ['st++']) + ['}']
            if c == 4: x = s.v('x'); return [f'for {i}, {x} := range []{T}{{{", ".join(s.val(j) for j in range(m))}}} {{'] + ind([f'_ = {i}'] + y(x, i, out)) + ['}']
            if c == 5: x = s.v('x'); return [f'for {i}, {x} := range "aé世z" {{'] + ind(y(s.val(f'int({x})%50+{i}'), i, out)) + ['}']
            if c == 6: a, x = s.v('ar'), s.v('x'); return [f'{a} := [3]{T}{{{s.val(1)}, {s.val(2)}, {s.val(3)}}}', f'for {i}, {x} := range {a} {{'] + ind([f'{a}[2] = {s.val(8)}', f'_ = {i}'] + y(x, i, out)) + ['}']
            if c == 7: k, x = s.v('k'), s.v('x'); return [f'for {k}, {x} := range map[int]{T}{{{m}: {s.val(m)}}} {{'] + ind(y(x, k, out)) + ['}']
            if c == 8: j = s.v('j'); return [f'for {i} := range 2 {{', f'\tfor {j} := range {m} {{'] + ind(extra(j) + y(s.val(f'{i}*10+{j}'), j), 2) + ['\t}', '}']
            if c == 9:
                x = s.v('x'); ch = {'int': f'{x} += 2', 'str': f'{x} += "z"', 'arr': f'{x}[0]++', 'nar': f'{x}[1]++', 'st': f'{x}.A[1]++', 'ptr': f'{x}.N++', 'any': f'{x} = st', 'fn': f'{x} = func() int {{ return st }}'}[s.e]
                return [f'{x} := {s.val(1)}', f'for {i} := range {m} {{', f'\t{ch}'] + ind(y(x, i, out)) + ['}']
            if c == 10: return ['for {', '\tst++', '\tif st > 7 {', '\t\treturn' if last or r.random() < .5 else '\t\tbreak', '\t}'] + ind(y(s.val('st'), 'st', out)) + ['}']
            if c == 11: return ['switch n % 3 {', 'case 0:'] + ind(y(s.val(30), '30')) + ['case 1:'] + ind(y(s.val(31), '31') + ['fallthrough']) + ['default:'] + ind(y(s.val(32), '32')) + ['}']
            if c == 12: L, j = s.v('L'), s.v('j'); return [f'{L}:', f'for {i} := range 3 {{', f'\tfor {j} := range 3 {{', f'\t\tif {j} == {r.randrange(1, 3)} {{', f'\t\t\tcontinue {L}', '\t\t}'] + ind(y(s.val(f'{i}*3+{j}'), j), 2) + [f'\t\tif {i} == 2 {{', f'\t\t\tbreak {L}', '\t\t}', '\t}', '}']
            if c == 13 and s.e == 'fn': return [f'for {i} := range {m} {{'] + ind(y(f'func() int {{ {i} += 10; return {i} }}', i, out)) + ['}']
            if c == 14: f = s.v('f'); return [f'{f} := func(k int) {T} {{ st += k; return {s.val("st")} }}', f'for {i} := range {m} {{'] + ind(y(f'{f}({i})', i, out)) + ['}']
            if c == 15: q = s.v('G'); return [f'{i} := 0', f'{q}:', f'if {i} < {m} {{'] + ind(y(s.val(i), i) + [f'{i}++', f'goto {q}']) + ['}']
            if c == 16: return ['{', '\tn := st + 1', '\tst := n * 2'] + ind(y(s.val('n+st'), 'st')) + ['}']
            if c == 17: g = s.v('g'); return [f'{g} := []{T}{{{s.val(1)}, {s.val(2)}}}', f'for len({g}) > 0 {{', f'\tx := {g}[0]', f'\t{g} = {g}[1:]'] + ind(y('x', f'len({g})', out)) + ['}']
            return y(s.val(r.randrange(9)), str(r.randrange(9))) + extra('n') + y(s.val(5), '5')
        def lit(k):
            b = ['say("in")'] if r.random() < .2 else []
            c = r.choice([1, 1, 1, 2, 3])
            for j in range(c): b += part(j == c - 1)
            if r.random() < .25: b += [s.y(s.val(40), '40')]
            return [f'func(yield {sig}) {{'] + ind(b) + ['}']
        f = r.choice([0, 1, 2, 3, 4, 5, 8, 9, 10, 15]) if It.lib else r.randrange(16); s.form = f; fn = lambda head, pre, k=1: head + ' {\n' + '\n'.join('\t' + x for x in pre) + '\n}\n'
        ret0 = lambda l: [f'return {l[0]}'] + l[1:]
        def ret(l):
            if not PARK or r.random() < .2: return ret0(l)
            w = s.v('w'); return r.choice([['nap()'], [f'{w} := make(chan int, 1)', f'go func() {{ nap(); {w} <- 3 }}()', f'if take({w}) != 3 {{', '\treturn nil', '}'], [f'{w} := make(chan int)', f'go func() {{ {w} <- 3 }}()', f'if x, ok := <-{w}; !ok || x != 3 {{', '\tpanic("never")', '}'], [f'var {w} sync.WaitGroup', f'{w}.Add(1)', f'go func() {{ defer {w}.Done(); nap() }}()', f'{w}.Wait()'], ['select {', 'case <-time.After(time.Microsecond):', '}']]) + ret0(l)
        if f < 3: s.decl = fn(f'func it{n}(n int) {seq}', ['st := 0', '_ = st', '_ = n'] + ret(lit(1))); s.make = f'it{n}({r.randrange(5)})'
        elif f < 5: s.decl = fn(f'func it{n}(sp *int, n int) {seq}', ['st := 0', 'say("make")'] + ret([(l := lit(1))[0]] + ['\tst := *sp', '\t_, _ = st, n'] + l[1:-1] + ['\t*sp += st', '}'])); s.make = f'it{n}(&shared, {r.randrange(5)})'; s.decl = s.decl.replace('\tst := 0\n\tsay', '\tsay', 1); s.touch = ['shared++', 'shared += 3', 'say("sh", shared)']
        elif f == 5: s.decl = fn(f'func it{n}(ns ...int) {seq}', ret([(l := lit(1))[0]] + ['\tn, st := len(ns), 0', '\t_, _ = n, st', '\tfor _, v := range ns {', '\t\tst += v', '\t}'] + l[1:])); s.make = r.choice([f'it{n}(1, 2, 3)', f'it{n}()', f'it{n}([]int{{4, 5}}...)'])
        elif f == 6: s.decl = f'type h{n} struct{{ n, st int }}\n\n' + fn(f'func (h *h{n}) All() {seq}', ret([(l := lit(1))[0]] + ['\tn, st := h.n, h.st', '\t_, _ = n, st', '\th.st++'] + l[1:])); s.make = f'hv.All()'; s.pre = [f'hv := &h{n}{{n: {r.randrange(4)}}}', '_ = hv']; s.touch = ['hv.n++', 'say("h", hv.n, hv.st)']
        elif f == 7: s.decl = f'type h{n} struct{{ n, st int; a [2]int }}\n\n' + fn(f'func (h h{n}) Each() {seq}', ret([(l := lit(1))[0]] + ['\th.st++', '\th.a[1]++', '\tn, st := h.a[1], h.st', '\t_, _ = n, st', '\tsay("self", h)'] + l[1:])); s.make = 'hv.Each()'; s.pre = [f'hv := h{n}{{n: {r.randrange(4)}}}', '_ = hv']; s.touch = ['hv.n++', 'hv.a[1] += 5']
        elif f == 8: s.decl = fn(f'func it{n}[X any](x X, n int) {seq}', ['st := 1', '_, _, _ = st, x, n'] + ret(lit(1))); s.make = f'it{n}({r.choice(["3.5", chr(34) + "x" + chr(34), "[2]int{}"])}, {r.randrange(4)})'
        elif f == 9: s.decl = fn(f'func in{n}(n int) {seq}', ['st := 0', '_, _ = st, n'] + ret(lit(1))) + '\n' + fn(f'func it{n}(n int) {seq}', [f'say("out")', f'return in{n}(n + 1)']); s.make = f'it{n}({r.randrange(4)})'
        elif f == 10: s.decl = fn(f'func it{n}(n int) {seq}', ['st := 0', '_ = st', 'if n == 0 {', '\treturn nil', '}', 'if n == 1 {'] + ind(ret(lit(1))) + ['}', 'n += 2'] + ret(lit(2))); s.make = f'it{n}({r.choice([0, 1, 1, 2, 3])})'
        elif f == 11 and s.e not in ('any', 'fn'): s.decl = f'type h{n}[X any] struct{{ xs []X }}\n\n' + fn(f'func (h *h{n}[X]) All() iter.Seq2[int, X]', ['return func(yield func(int, X) bool) {', '\tfor i, x := range h.xs {', '\t\tif !yield(i, x) {', '\t\t\treturn', '\t\t}', '\t}', '}']); s.two = True; s.make = 'hv.All()'; s.pre = [f'hv := &h{n}[{T}]{{[]{T}{{{s.val(1)}, {s.val(2)}, {s.val(3)}}}}}', '_ = hv']; s.touch = [f'hv.xs[2] = {s.val(8)}', f'hv.xs = append(hv.xs, {s.val(7)})']
        else:  # the library's own
            s.decl = ''; s.pre = [f'sl := []{T}{{{s.val(1)}, {s.val(2)}, {s.val(3)}, {s.val(4)}}}', f'mp := map[int]{T}{{5: {s.val(5)}}}', '_, _ = sl, mp']; s.touch = [f'sl[2] = {s.val(8)}', f'sl = append(sl, {s.val(7)})', f'sl = sl[:2]', 'say(len(sl))', 'delete(mp, 5)']
            if s.two: s.make = r.choice(['slices.All(sl)', 'slices.Backward(sl)', 'maps.All(mp)'])
            elif s.e == 'int' and r.random() < .4: s.make = r.choice(['maps.Keys(mp)', 'slices.Values(slices.Sorted(maps.Keys(map[int]bool{3: true, 1: true, 2: false})))'])
            elif s.e == 'str' and r.random() < .7: s.make = r.choice(['strings.SplitSeq("a,b,,c", ",")', 'strings.FieldsSeq(" x  yy z ")', 'strings.Lines("l1\\nl2\\nl3")', 'strings.SplitAfterSeq("a-b-c", "-")', 'strings.SplitSeq("abc", "")', 'strings.FieldsFuncSeq("a1b2c", func(r rune) bool { return r < 58 })'])
            else: s.make = r.choice(['slices.Values(sl)', 'slices.Values(sl)', 'maps.Values(mp)', 'slices.Values(sl[1:3])'])
    def build(s):
        if PULL: return s.pull()
        r = s.r; b = []
        if not s.quiet and r.random() < .4: b.append('say("in")')
        if r.random() < (.12 if s.quiet else .35): b += r.choice([['defer say("cleanup")'], ['defer func() { state += 10 }()'], ['defer func() {', '\tif e := recover(); e != nil {', '\t\tsay("caught ", e)', '\t}', '}()'], ['defer func() {', '\tif e := recover(); e != nil {', '\t\tsay("again ", e)', '\t\tpanic(e)', '\t}', '}()'], ['defer func() { say("sees ", state) }()']])
        for _ in range(r.choice([1, 1, 1, 2, 3])): b += s.body()
        if not s.quiet and r.random() < .4: b.append('say("end")')
        t = '\n'.join(b); t = re.sub(r'limit\((.*?), ARG\)', r'limit(\1, 2)', t); t = re.sub(r'filter\((.*?), ARG\)', lambda m: f'filter({m[1]}, func(x {s.T}) bool {{ return sh(x) != sh({s.val(4)}) }})', t); b = t.split('\n')
        N, T, sig, seq = s.n, s.T, s.sig(), s.seq(); ind = lambda l, k=1: '\n'.join('\t' * k + x for x in l); state = 'state := 0'; f = r.randrange(11); s.form = f; s.pre = []
        if LOCAL:
            s.decl = ''; s.make = 'loc'; w = r.randrange(4)
            lit = [f'func(yield {sig}) {{'] + ['\t' + x for x in b] + ['}']
            if w == 0: s.pre = ['state := 0', f'var loc {seq}', f'loc = {lit[0]}'] + lit[1:]
            elif w == 1: s.pre = ['state := 0', f'loc := {seq}({lit[0]}'] + lit[1:-1] + ['})']
            elif w == 2: s.pre = ['state := 0', f'mk := func(lo int) {seq} {{', f'\treturn {lit[0]}'] + ['\t' + x for x in lit[1:]] + ['}', 'loc := mk(1)']
            else: s.pre = ['state := 0', f'type own struct{{ q {seq} }}', f'loc := own{{{lit[0]}'] + lit[1:-1] + ['}}.q']
            s.pre += ['_ = state']
            return
        if f < 3: s.decl = f'func it{N}() {seq} {{\n\treturn func(yield {sig}) {{\n\t\t{state}\n\t\t_ = state\n{ind(b, 2)}\n\t}}\n}}\n'; s.make = f'it{N}()'
        elif f == 3: s.decl = f'func it{N}() {seq} {{\n\t{state}\n\tsay("make")\n\treturn func(yield {sig}) {{\n\t\t_ = state\n{ind(b, 2)}\n\t}}\n}}\n'; s.make = f'it{N}()'
        elif f == 4: s.decl = f'type h{N} struct{{ state int }}\n\nfunc (h *h{N}) All() {seq} {{\n\treturn func(yield {sig}) {{\n\t\tstate := h.state\n\t\tdefer func() {{ h.state = state }}()\n{ind(b, 2)}\n\t}}\n}}\n'; s.make = f'(&h{N}{{}}).All()'
        elif f == 5: s.decl = f'type h{N} struct{{ n int }}\n\nfunc (h h{N}) Each(yield {sig}) {{\n\tstate := h.n\n\t_ = state\n{ind(b)}\n}}\n'; s.make = f'{seq}(h{N}{{1}}.Each)'
        elif f == 6: s.decl = f'func it{N}(yield {sig}) {{\n\t{state}\n\t_ = state\n{ind(b)}\n}}\n'; s.make = f'{seq}(it{N})'
        elif f == 7: s.decl = f'var it{N} {seq} = func(yield {sig}) {{\n\t{state}\n\t_ = state\n{ind(b)}\n}}\n'; s.make = f'it{N}'
        elif f == 8: s.decl = f'func it{N}() {seq} {{\n\tstate := 0\n\tf := func(yield {sig}) {{\n\t\t_ = state\n{ind(b, 2)}\n\t}}\n\tstate = 1\n\treturn f\n}}\n'; s.make = f'it{N}()'
        elif f == 9: s.decl = f'func it{N}(state int) (q {seq}) {{\n\tq = func(yield {sig}) {{\n\t\tstate := state\n\t\t_ = state\n{ind(b, 2)}\n\t}}\n\treturn\n}}\n'; s.make = f'it{N}({r.randrange(3)})'
        else: s.decl = f'func it{N}[X any](x X) {seq} {{\n\treturn func(yield {sig}) {{\n\t\t{state}\n\t\t_, _ = state, x\n{ind(b, 2)}\n\t}}\n}}\n'; s.make = f'it{N}("x")'

class Use:
    def __init__(s, r, it): s.r, s.it, s.k, s.fn = r, it, 0, 0
    def v(s, p): s.k += 1; return f'{p}{s.k}'
    def stmt(s, x, d, loops):
        r = s.r; e = s.it.e; c = r.randrange(27); w = f'n{r.choice([" == 2", " == 1", "%3 == 1", " > 3", " == 4"])}'
        if LOCAL and c in (0, 1, 24, 26): return r.choice([['state++'], ['state += 3', 'say("st", state)'], ['say("st", state)'], ['state = state*2 + 1'], ['defer func() { state++ }()', 'say("st", state)']])
        if PARK and c in (1, 2): return ['nap()']
        if BYTES and c in (1, 2, 3): return [r.choice(['gb[0]++', 'gb[1] = 120', 'copy(gb, "mnop")', 'say(string(gb))'])]
        if PULL and s.it.touch and c in (0, 24, 26): return [r.choice(s.it.touch)]
        if c < 4: return [f'say("x", sh({x}))']
        if c == 4: return [f'if {w} {{', '\tbreak', '}']
        if c == 5: return [f'if {w} {{', '\tcontinue', '}']
        if c == 6 and loops: return [f'if {w} {{', f'\t{r.choice(["break", "continue"])} {r.choice(loops)}', '}']
        if c == 7: return [f'if {w} {{', f'\treturn fmt.Sprint("ret", sh({x}), n)', '}']
        if c == 8: return [{'int': f'{x} += 5', 'str': f'{x} += "!"', 'arr': f'{x}[0] = 50', 'nar': f'{x}[1] = 55', 'st': f'{x}.A[1] = 60', 'ptr': f'{x}.N += 70', 'any': f'{x} = "new"', 'fn': f'{x} = func() int {{ return 9 }}'}[e], f'say("ch", sh({x}))']
        if c == 9: return [f'kept = append(kept, &{x})']
        if c == 10: return [f'fs = append(fs, func() string {{ n++; return sh({x}) }})']
        if c == 11: return [f'defer say("d", sh({x}))']
        if c == 12: return [f'defer func() {{ say("df", sh({x}), n) }}()']
        if c == 13: return [f'if {w} {{', f'\tpanic(fmt.Sprint("body", n))', '}']
        if c == 14: return [f'wg.Add(1)', f'go func() {{', '\tdefer wg.Done()', '\t<-gate', '\tmu.Lock()', f'\tgos += len(sh({x}))', '\tmu.Unlock()', '}()']
        if c == 15: return [f'switch {{', f'case {w}:', f'\t{r.choice(["break", "say(1)", "continue"])}', 'default:', '\tn += 10', '}']
        if c == 16 and d < 2: return s.loop(s.it, d + 1, loops)
        if c == 17: return [f'vals = append(vals, {x})']
        if c == 18: return [f'for range 2 {{', f'\tif {w} {{', '\t\tbreak', '\t}', '\tn++', '}']
        if c == 19: return [f'func() {{', '\tdefer func() { say("r", recover()) }()', f'\tif {w} {{', '\t\tpanic("inner")', '\t}', '}()']
        if c == 20: return [f'if {w} {{', '\tgoto done', '}']
        if c == 21: return [f'func() {{', f'\tfor range seq {{', '\t\tn++', '\t\treturn', '\t}', '}()']
        if c == 22: return [f'p := &{x}', f'say(sh(*p))']
        if c == 23: return [f'if {w} {{', '\truntime.Goexit()', '}'] if s.exit else ['n++']
        if c == 24: return [f'last = {x}']
        if c == 25: return ['select {', 'default:', f'\tsay("sel", sh({x}))', '}']
        return ['n++']
    def loop(s, it, d=0, loops=()):
        r = s.r; x, i = s.v('x'), s.v('i'); L = s.v('L'); two = it.two; c = r.randrange(10); src = 'seq' if r.random() < (.08 if PULL else .8) else it.make
        if not two and r.random() < (.06 if PULL else .15): src = r.choice([f'limit({src}, 2)', f'filter({src}, func({it.T}) bool {{ n++; return n%2 == 0 }})'])
        pre = []
        if c < 7: h = f'for {i}, {x} := range {src} {{' if two else f'for {x} := range {src} {{'
        elif c == 7: x = 'last'; h = f'for _, last = range {src} {{' if two else f'for last = range {src} {{'
        elif c == 8: x = 'arrs[1]'; h = f'for n, arrs[1] = range {src} {{' if two else f'for arrs[1] = range {src} {{'
        else: x = 'last'; h = f'for range {src} {{'
        b = ['n++'] + ([f'say("i", {i})'] if two and c < 7 else [])
        for _ in range(r.choice([1, 2, 2, 3])): b += s.stmt(x, d, [*loops, L])
        if c < 7 and not any(re.search(rf'\b{x}\b', l) for l in b): b.append(f'say("x", sh({x}))')
        used = any(re.search(rf'\b{L}\b', l) for l in b)
        return pre + ([f'{L}:'] if used else []) + [h] + ['\t' + l for l in b] + ['}'] + ([f'say("after", n)'] if r.random() < .5 else [])
    def other(s, it):
        r = s.r; c = r.randrange(9); k = r.randrange(1, 5)
        if it.e == 'arr' and r.random() < .95: c = r.choice([0, 2, 7]) if not it.two else -1
        if it.two:
            a = s.v('a'); nx, st = s.v('next'), s.v('stop')
            return ([f'say("coll", len(maps.Collect(seq)))'] if c < 0 else None) or r.choice([[f'seq(func(i int, x {it.T}) bool {{', '\tn++', '\tsay("call", i, sh(x))', f'\treturn n < {k}', '})'], [f'{nx}, {st} := iter.Pull2(seq)', f'for range {k} {{', f'\ti, x, ok := {nx}()', '\tsay("pull", i, sh(x), ok)', '}', f'{st}()', f'_, _, {a} := {nx}()', f'say("gone", {a})'], [f'say("coll", len(maps.Collect(seq)))']])
        if c < 2: return ['seq(func(x ' + it.T + ') bool {', '\tn++', '\tsay("call", sh(x))', f'\treturn n < {k}', '})']
        if c < 4: a = s.v('a'); return [f'{a} := slices.Collect(seq)', f'for _, x := range {a} {{', '\tsay("coll", sh(x))', '}']
        if c < 7: nx, st = s.v('next'), s.v('stop'); return [f'{nx}, {st} := iter.Pull(seq)', f'_ = {st}'] + ([f'defer {st}()'] if r.random() < .4 else []) + [f'for range {k} {{', f'\tx, ok := {nx}()', '\tsay("pull", sh(x), ok)', '\tif !ok {', '\t\tbreak', '\t}', '}'] + r.choice([[f'{st}()', f'_, gone := {nx}()', 'say("gone", gone)'], [f'{st}()', f'{st}()'], []])[0:3]
        if c == 7: return ['for i, x := range number(seq) {', '\tsay("num", i, sh(x))', f'\tif i == {k} {{', '\t\tbreak', '\t}', '}']
        nx, st = s.v('next'), s.v('stop'); return [f'{nx}, {st} := iter.Pull(seq)', 'for x := range seq {', f'\ty, ok := {nx}()', '\tsay("both", sh(x), sh(y), ok)', '\tif !ok {', '\t\tbreak', '\t}', '}', f'{st}()']
    def check(s, n):
        r = s.r; it = s.it; s.exit = r.random() < .06; b = []
        for _ in range(r.choice([1, 1, 2, 2, 3])): b += s.loop(it) if r.random() < .68 else s.other(it)
        pre = [f'seq := {it.make}', 'var n, gos int', 'var wg sync.WaitGroup', 'var mu sync.Mutex', 'gate := make(chan bool)', f'var last {it.T}', f'var arrs [2]{it.T}', f'var kept []*{it.T}', f'var vals []{it.T}', 'var fs []func() string']
        post = ['for _, f := range fs {', '\tsay("f", f())', '}', 'for _, p := range kept {', '\tsay("k", sh(*p))', '}', 'for _, v := range vals {', '\tsay("v", sh(v))', '}', 'close(gate)', 'wg.Wait()', 'say("z", sh(last), sh(arrs[1]), n, gos)']
        g = any('goto done' in l for l in b)
        if g: b = ['{'] + ['\t' + l for l in b] + ['}']  # no declaration between the goto and its label
        if g: b += ['done:']
        t = it.pre + (['shared := 1', '_ = shared'] if PULL else []) + pre + ['_, _, _, _ = seq, &wg, &mu, gate'] + b + post + ['return "end"']
        if s.exit:
            return f'func c{n}() (res string) {{\n\tfin := make(chan bool)\n\tgo func() {{\n\t\tdefer close(fin)\n\t\tdefer func() {{\n\t\t\tif e := recover(); e != nil {{\n\t\t\t\tsay("in go ", e)\n\t\t\t}}\n\t\t}}()\n\t\tres = b{n}()\n\t}}()\n\t<-fin\n\treturn res + "."\n}}\n\nfunc b{n}() string {{\n' + '\n'.join('\t' + l for l in t) + '\n}\n'
        return f'func c{n}() string {{\n' + '\n'.join('\t' + l for l in t) + '\n}\n'

def library(text):
    """the same text as package lib: what main names is exported"""
    return re.sub(r'\b(it|h)(\d+)\b', lambda m: {'it': 'It', 'h': 'H'}[m[1]] + m[2], text)
EXPORT = '''
func Say(xs ...any)  { say(xs...) }
func Out() []string  { return out }
func Clear()         { out = nil }
'''
ALIAS = '''func say(xs ...any) { lib.Say(xs...) }
'''

def main():
    first, count = int(sys.argv[1]), int(sys.argv[2]); N = int(sys.argv[3]) if len(sys.argv) > 3 and sys.argv[3].isdigit() else 30
    for seed in range(first, first + count):
        r = random.Random(seed); n = f'sqg{seed}'; d = os.path.join(os.environ['OUT'], n); os.makedirs(d, exist_ok=True); open(d + '/go.mod', 'w').write(f'module {n}\n\ngo 1.24\n')
        It.lib = PULL and seed % 3 == 0 and not BYTES
        its = [It(r, i) for i in range(N)]; cs = [it.decl + '\n' + Use(r, it).check(i) for i, it in enumerate(its)]
        LIB = seed % 3 == 0 and not BYTES
        if LIB:
            os.makedirs(d + '/lib', exist_ok=True); cs = [Use(r, it).check(i) for i, it in enumerate(its)]
            for i, it in enumerate(its): cs[i] = cs[i].replace(it.make, (library(it.make) if it.make.startswith('it') else it.make) if it.make[0] != '(' else '(&lib.H%d{}).All()' % i)
            cs = [re.sub(r'(?<![\w.])(It|H)(\d+)\b', r'lib.\1\2', re.sub(r'\bh(\d+)\{1\}', r'H\1{}', c)) for c in cs]
            head = HEAD.replace('import (\n', 'import (\n\t"%s/lib"\n' % n).replace('type S struct {\n\tN int\n\tA [2]int\n}', 'type S = lib.S').replace('type Arr [2]int', 'type Arr = lib.Arr').replace('var out []string\n\nfunc say(xs ...any) { out = append(out, fmt.Sprint(xs...)) }\n', ALIAS).replace('\tout = nil\n', '\tlib.Clear()\n').replace('fmt.Println(name, r, out)', 'fmt.Println(name, r, lib.Out())')
        else: head = HEAD
        def write(keep):
            if LIB: open(d + '/lib/main.go', 'w').write(HEAD.replace('package main', 'package lib') + EXPORT + '\n' + '\n'.join(f'//#{i}\n' + library(its[i].decl) for i in keep) + '\n//#end\n')
            put(keep)
        def put(keep): open(d + '/main.go', 'w').write(head + '\n' + '\n'.join(f'//#{i}\n' + cs[i] for i in keep) + '\n//#end\nfunc main() {\n' + ''.join(f'\tcheck("c{i}", c{i})\n' for i in keep) + '}\n')
        keep = list(range(N)); write(keep)
        for _ in range(6):
            p = subprocess.run(['go', 'vet', '-unreachable=false', '.'] if os.environ.get('VET') else ['go', 'build', '-gcflags=-e', '-o', '/dev/null', '.'], cwd=d, capture_output=True, text=True)
            if p.returncode == 0: break
            if os.environ.get('WHY'): print('\n'.join(l for l in p.stderr.split('\n')[:12]))
            bad = set()
            for f, l in re.findall(r'((?:lib/)?main\.go):(\d+):', p.stderr):
                src = open(f'{d}/{f}').read().split('\n'); k = int(l) - 1
                while k > 0 and not re.match(r'//#\d+', src[k]): k -= 1
                if k: bad.add(int(src[k][3:]))
            keep = [i for i in keep if i not in bad]; write(keep)
        print(n, len(keep), 'checks')
if __name__ == '__main__': main()
