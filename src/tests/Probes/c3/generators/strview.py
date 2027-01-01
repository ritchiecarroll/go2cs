#!/usr/bin/env python3
"""strview.py <first> <count> [checks]: strings made from bytes, used only in the ways that let go2cs keep them as a view (an index, a
comparison, a concatenation, a switch), among random control flow in which the bytes are written through other names (J685).
`labels` adds a case label that writes the bytes of the tag, wrong up to 70c4ec9b7f; `nocap` leaves out what 1.26.12.3 cannot build.
Writes vpg<seed> to the folder OUT names. Each check is a function f<n>(b, w, ...), called with a fresh buffer."""
import os, random, sys
HEAD = '''package main

import (
	"fmt"
	"sync"
	"unicode/utf8"
	"unsafe"
)

var _ sync.Mutex
var _ = utf8.RuneCountInString
var _ unsafe.Pointer

type W struct {
	buf  []byte
	arr  *[4]byte
	n    int
	ch   chan int
	back chan int
	f    func() string
	q    *byte
	mu   sync.Mutex
}
type hold struct {
	a [4]byte
	k int
}

func (w *W) c() byte         { w.n++; return byte('A' + w.n%26) }
func (w *W) next() string    { w.buf[w.n%4] = w.c(); return "nx" }
func (w *W) num() int        { w.buf[1] = w.c(); return 1 }
func (w *W) nilch() chan int { w.buf[0] = w.c(); return nil }
func (w *W) own() chan int   { w.buf[1] = w.c(); return make(chan int, 1) }
func (w *W) ok() bool        { w.buf[0] = w.c(); return true }
func (w *W) fill() []byte    { w.buf[2] = w.c(); return w.buf }
func (w W) val() int         { w.buf[3] = byte('a' + w.n%26); return 2 }
func (h *hold) bytes() []byte { return h.a[:] }
func (h *hold) set(c byte)   { h.a[1] = c }
func (w *W) each(y func(int) bool) {
	for i := 0; i < 3; i++ {
		w.buf[i] = w.c()
		if !y(i) {
			return
		}
	}
}
func set[T any](p *T, x T) { *p = x }
func put(b []byte, c byte) { b[0] = c }
func pass(s string) string { return s }

func check(name string, f func(b []byte, w *W) string) {
	b := []byte("abcd")
	w := &W{buf: b, arr: (*[4]byte)(b), ch: make(chan int), back: make(chan int), q: &b[2]}
	w.f = w.next
	done := make(chan bool)
	go func() {
		for range w.ch {
			w.buf[0] = w.c()
			w.back <- w.n
		}
		close(done)
	}()
	defer func() {
		e := recover()
		close(w.ch)
		<-done
		if e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	fmt.Println(name, f(b, w), string(b))
}
'''
NOCAP = 'nocap' in sys.argv  # no string is read in a func literal or a loop that becomes one: 1.26.12.3 builds these
class Gen:
    def __init__(s, r): s.r = r; s.k = 0; s.calm = r.random() < .35; s.loop = 0; s.budget = r.randrange(6, 22); s.local = r.random() < .35; s.gotos = False; s.infn = 0
    def n(s, p): s.k += 1; return f'{p}{s.k}'
    def src(s):
        o = ['b', 'b', 'b', 'b[:]', 'b[1:]', 'b[:2]', 'b[1:3]', '(b)']
        if s.local: o += ['la[:]', 'la[1:]', 'hb', 'hb[:3]', 'lb']
        return s.r.choice(o)
    def cmp(s, sc):
        v = s.r.choice(sc); o = s.r.choice(['==', '!=', '<', '>', '<=', '>=']); t = s.r.choice(['"abcd"', '"bcd"', '"ab"', '"Bbcd"', '"b"', 'want', 'names[1]', 'hs.t'] + ([x for x in sc if x != v] or ['"bc"']) + ['string(b)'])
        if t == 'string(b)' and s.r.random() < .5: return f'{t} {o} {v}'
        return f'{v} {o} {t}' if s.r.random() < .7 else f'{t} {o} {v}'
    def read(s, sc):
        r = s.r; v = r.choice(sc); c = r.randrange(15)
        if c < 3: return [f'acc += {v} + "|"']
        if c == 3: return [f'acc += "(" + {v} + ")"']
        if c == 4: return [f'n = n*3 + int({v}[{r.choice(["0", "1", "len(" + v + ")-1"])}])']
        if c in (5, 6): return [f'if {s.cmp(sc)} {{', '\tn += 7', '} else {', '\tn++', '}']
        if c == 7: return [f'switch {v} {{', 'case "abcd", want:', '\tacc += "A"', 'case names[0], "bcd":', '\tacc += "B"'] + (['\tfallthrough'] if r.random() < .4 else []) + ['case "ab", "bc":', '\tacc += "C"', 'default:', f'\tacc += "D" + {v}', '}']
        if c == 8: x = s.n('x'); return [f'{x} := {v} + ""', *s.write(), f'acc += {x}']
        if c == 9: return [f'hit := {s.cmp(sc)} && {s.cmp(sc)}', 'if hit {', '\tacc += "h"', '}'] if r.random() < .5 and not s.hit() else [f'n += len({v})']
        if c == 10: return [f'marks[{v}[0]]++', f'n += marks[{v}[0]]']
        if c == 11: return [f'acc += {v} + {r.choice(sc)}']
        if c == 12: return [f'n += tab[{v}[1]%4]']
        if c == 13: return [f'acc = {v} + acc']
        return [f'num, acc = int({v}[0]), acc + {v}', 'n += num']
    def hit(s): return True
    def mixed(s, sc):  # read and write in one statement
        v = s.r.choice(sc)
        return [s.r.choice([f'acc += {v} + w.next()', f'acc += w.next() + {v}', f'if {v} == w.next() || {v} == "abcd" {{\n\tn += 2\n}}', f'if w.ok() && {v} != "abcd" {{\n\tacc += "m" + {v}\n}}', f'if {v} == "abcd" && w.ok() && {v} == "abcd" {{\n\tacc += "k"\n}}', f'n += int({v}[0]) + w.num() + int({v}[1])', f'n += w.num()*int({v}[1])', f'acc += fmt.Sprint({v}[0], w.num(), {v}[1])', f'w.buf[0], n = w.c(), n+int({v}[0])', f'n, w.buf[1] = n+int({v}[1]), w.c()', f'w.buf[0] = {v}[len({v})-1]', f'w.buf[0], w.buf[1] = {v}[1], {v}[0]', f'acc += pass({v} + "!") + w.next() + {v}', f'put(w.buf, {v}[1])', f'w.buf = append(w.buf[:0], {v}[1], {v}[0], {v}[1], {v}[0])', f'acc += string(b) + w.next() + string(b)', f'if string(b) == string(w.fill()) {{\n\tn += 3\n}}', (f'switch string(b) {{\ncase string(w.fill()):\n\tn += 4\ncase "abcd":\n\tn += 5\n}}' if 'labels' in sys.argv else f'if string(b) != {v} {{\n\tn += 4\n}}'), f'acc += string(b) + {v}', f'if want == {v} || w.num() > 5 || names[2] < {v} {{\n\tn++\n}}', f'n += utf8.RuneCountInString(string(b)) + w.num()', f'switch {{\ncase w.num() > 1:\ncase {v} == "abcd":\n\tacc += "s"\ncase {v}[0] > \'Z\':\n\tacc += "t"\n}}', f'switch w.num(); {v} {{\ncase "abcd":\n\tacc += "u"\ndefault:\n\tacc += "v"\n}}', f'if w.num(); {v} == "abcd" {{\n\tacc += "w"\n}}', f'n += map[bool]int{{{v} == "abcd": w.num()}}[true]', f'marks[{v}[0]] = w.num() + marks[{v}[1]]', f'rs := [2]bool{{{v} == "abcd", w.ok()}}\nacc += fmt.Sprint(rs, {v}[0])' if False else f'acc += fmt.Sprint([2]bool{{{v} == "abcd", w.ok()}}, {v}[0])'])]
    def write(s):
        r = s.r
        if s.calm and r.random() < .6: return [r.choice(['m["k"] = n', 'n += 2', 'la2[1] = byte(n)', 'hs.k = n', 'm["a"]++', 'hs.t = "ab"', 'free[0]++', 'acc += "."'])]
        o = ['w.buf[0] = w.c()', "w.buf[1] = 'q'", "al[0] = 'r'", 'al[1]++', 'w.next()', '_ = w.num()', 'w.val()', "w.arr[1] = 's'", "*w.arr = [4]byte{'t', 'u', 'v', 'w'}", "*w.q = 'x'", 'w.f()', 'nx()', 'copy(w.buf, "yz")', 'copy(w.buf[1:], w.buf)', "_ = append(w.buf[:1], 'k')", 'w.ch <- 1\n<-w.back', 'clear(w.buf[:1])', "for i := range al {\n\tal[i] = 'l'\n}", 'for i := range w.buf {\n\tw.buf[i]--\n}', "func() { al[0] = 'm' }()", "func() {\n\tdefer func() { al[1] = 'n' }()\n}()", "put(al, 'o')", "set(&al[0], 'p')", "(*(*[2]byte)(unsafe.Pointer(w.q)))[0] = 'j'", 'al[0], al[1] = al[1], al[0]', "defer put(al, 'e')", "w.mu.Lock()\nw.buf[0] = 'g'\nw.mu.Unlock()", 'for _, al[0] = range "xy" {\n}' if False else "for _, al[0] = range []byte{'1', '2'} {\n}", 'wp := &w.buf[0]\n*wp ^= 0x20' if False else '*&w.buf[0] ^= 0x20', "al[2] |= 1", 'var wg sync.WaitGroup\nwg.Add(1)\ngo func() { defer wg.Done(); al[0] = \'h\' }()\nwg.Wait()' if False else "func() {\n\tvar wg sync.WaitGroup\n\twg.Add(1)\n\tgo func() { defer wg.Done(); al[0] = 'h' }()\n\twg.Wait()\n}()"]
        if s.local: o += ["la[0] = 'L'", "la = [4]byte{'M', 'N', 'O', 'P'}", "lh.a[0] = 'Q'", "lh.set('R')", "lh = hold{}", "lp.a[1] = 'S'", "la[1]++", "lh.a = [4]byte{'T', 'U', 'V', 'W'}"]
        return r.choice(o).split('\n')
    def block(s, sc, depth, n):
        out = []; sc = list(sc); r = s.r
        for _ in range(n):
            s.budget -= 1
            if s.budget < 0: break
            c = r.random()
            if s.local and depth == 0 and sc and r.random() < .1: k = s.n('k'); out += [f"la, {k} := [4]byte{{'m', 'n', 'o', 'p'}}, {r.randrange(5)}", f'n += {k}']; out += s.read(sc); continue
            if not sc or c < .17: v = s.n('s'); out += [f'{v} := string({s.src()})']; sc.append(v); out.append(f'n += len({v})')
            elif c < .42: out += s.read(sc)
            elif c < .6: out += s.write()
            elif c < .69: out += '\n'.join(s.mixed(sc)).split('\n')
            elif depth < 3: out += s.control(sc, depth)
            else: out += s.read(sc)
            if out[-1].startswith(('break', 'continue', 'return', 'goto', 'panic')): break
        return out
    def sub(s, sc, depth, lo=1, hi=4): return ['\t' + l for l in s.block(sc, depth + 1, s.r.randrange(lo, hi))]
    def jump(s, lab):
        r = s.r; o = ['break', 'continue'] if s.loop else []
        if lab: o += [f'break {lab}', f'continue {lab}']
        return [f'if n%{r.choice([2, 3, 5])} == {r.choice([0, 1])} {{'] + (['\t' + l for l in s.write()] if r.random() < .5 else []) + ['\t' + r.choice(o), '}'] if o else []
    def p6(s, sc, depth):
        r = s.r; c = r.randrange(6); v = r.choice(sc); i = s.n('i'); w = ['\t\t' + l for l in s.write()]
        if c == 0: return [f'for {i} := 0; {i} < 3; {i}++ {{', f'\tif n%{r.choice([2, 3, 4])} != {r.choice([0, 1])} {{', *w, '\t\t' + r.choice(['break', 'continue']), '\t}'] + (['\treturn acc + "out" + fmt.Sprint(n)'] if not s.infn else ['\tbreak']) + ['}', f'acc += {v} + "p"']
        if c == 1: L = s.n('L'); return [f'{L}:', f'for {i} := range 3 {{', '\tfor {', f'\t\tif n%2 == {r.choice([0, 1])} {{', *['\t' + l for l in w], f'\t\t\t{r.choice(["break", "continue"])} {L}', '\t\t}'] + (['\t\treturn acc + "deep" + fmt.Sprint(n)'] if not s.infn else [f'\t\tbreak {L}']) + ['\t}', '}', f'if {v} == "abcd" {{', '\tacc += "q"', '}', f'n += {i} + int({v}[0])' if False else f'n += int({v}[0])']
        if c == 2: return [f'switch n % 2 {{', 'case 0:', *w, '\tif n > 1 {', '\t\tbreak', '\t}'] + (['\treturn acc + "sw" + fmt.Sprint(n)'] if not s.infn else ['\tn++']) + ['default:', f'\tacc += {v} + "e"', '}', f'acc += {v} + "f"']
        if c == 3: k = s.n('v'); q = s.n('q'); return [f'{q} := make(chan int, 1)', 'select {', f'case {"w.nilch()"} <- {r.choice(["1", "w.num()", "int(" + v + "[1])"])}:', f'case {q} <- int({v}[0])*3 + int({v}[1]):', '}', f'{k} := <-{q}', f'n += {k}']
        if c == 4: q, d = s.n('q'), s.n('d'); return [f'{q}, {d} := make(chan int), make(chan int)', f'go func() {{', f'\t<-{q}', "\tal[0] = 'K'", f'\tclose({d})', '}()', f'close({q})', f'<-{d}' if r.random() < .6 else f'for range {d} {{\n}}', f'acc += {v} + "c"']
        x = s.n('x'); return [f'select {{', f'case {x} := <-w.nilch():', f'\tn += {x}', 'default:', f'\tacc += {v} + "n"', '}']
    def control(s, sc, depth):
        r = s.r; c = r.randrange(17)
        if r.random() < .22: return '\n'.join(s.p6(sc, depth)).split('\n')
        if c == 0: return [f'if {s.cmp(sc)} {{'] + s.sub(sc, depth) + ['}']
        if c == 1: return [f'if n%2 == {r.randrange(2)} {{'] + s.sub(sc, depth) + ['} else {'] + s.sub(sc, depth) + ['}']
        if c == 2: return ['if n%2 == 0 {'] + s.sub(sc, depth) + ['\treturn acc + "early" + fmt.Sprint(n)', '}'] if not s.infn else s.read(sc)
        if c in (3, 4, 5, 6, 7, 8, 9):
            lab = s.n('L') if r.random() < .5 else ''; i = s.n('i'); s.loop += 1
            h = r.choice([x for x in [f'for {i} := 0; {i} < 3; {i}++ {{', f'for {i} := range 3 {{', f'for {i} := range w.each {{', f'for {i} := range []int{{1, 2}} {{', f'for {i}, x{i} := range w.buf {{\n\tn += int(x{i})', f'for {i}, x{i} := range names {{\n\tacc += x{i}', f'for {i} := range gen(w, 3) {{', f'for {i} := 0; {i} < 2 && {s.cmp(sc)}; {i}, _ = {i}+1, w.num() {{', f'for {i} := 0; {i} < 3; {i}, w.buf[0] = {i}+1, w.c() {{', f'for {i} := 0; {i} < 3 && w.ok(); {i}++ {{'] if not (NOCAP and 'w.each' in x)])
            body = s.sub(sc, depth, 1, 4) + ['\t' + l for l in s.jump(lab)] + s.sub(sc, depth, 1, 3)
            # a string of an earlier turn, read after this turn's write
            if r.random() < .35: v = s.n('s'); body = [f'\t{v} := string({s.src()})'] + body + ['\t' + l for l in s.read([v])]
            s.loop -= 1; used = lab and any(f' {lab}' in l for l in body)
            return ([f'{lab}:'] if used else []) + h.split('\n') + [f'\tn += {i}'] + body + ['}']
        if c == 10:
            ls = ['switch n % 4 {']
            for k in range(3): ls += [f'case {k}:'] + s.sub(sc, depth, 1, 3) + (['\tfallthrough'] if r.random() < .5 and k < 2 and not ls[-1].strip().startswith(('break', 'continue', 'return')) else [])
            return ls + (['default:'] + s.sub(sc, depth, 1, 3) if r.random() < .6 else []) + ['}']
        if c == 11: v = s.n('s'); return [f'switch {v} := string({s.src()}); {v} {{', 'case "abcd":'] + s.sub(sc + [v], depth, 1, 3) + ['default:', f'\tacc += {v} + "d"'] + s.sub(sc + [v], depth, 1, 3) + ['}']
        if c == 12: v = s.n('s'); return [f'if {v} := string({s.src()}); {v} != "zz" {{'] + s.sub(sc + [v], depth) + [f'\tacc += {v} + "i"', '}']
        if c == 13:
            k = s.n('v'); return ['select {', 'case w.ch <- 1:', '\t<-w.back'] + s.sub(sc, depth, 1, 3) + ['}'] if r.random() < .6 else ['select {', f'case {k} := <-w.back:', f'\tn += {k}', 'default:'] + s.sub(sc, depth, 1, 3) + ['}']
        if c == 14:
            s.infn += 1; l, s.loop = s.loop, 0; f = s.n('fn'); body = s.sub([], depth, 2, 5); s.infn -= 1; s.loop = l
            return [f'{f} := func() {{'] + body + ['}', *s.write(), f'{f}()']
        if c == 15: v = r.choice(sc); return [f'defer func() {{ n += int({v}[0]); w.n += n }}()'] if r.random() < .3 and not NOCAP else ['{'] + s.sub(sc, depth) + ['}']
        g = s.n('G'); v = r.choice(sc)
        if s.loop or depth or s.infn: return s.read(sc)
        t = s.n('t'); return [f'{t} := 0', f'{g}:', f'acc += {v} + "g"', *s.write(), f'if {t}++; {t} < 3 {{', f'\tgoto {g}', '}']

def check(r, n):
    g = Gen(r); body = g.block([], 0, 9)
    if any('goto' in l for l in body):  # a goto may not jump over a declaration
        body = [l for l in body]
    pre = ['al := b', 'nx := w.next', 'var acc string', 'var n, num int', 'want := "abcd"', 'names := []string{"abcd", "bcd", "ab"}', 'm := map[string]int{}', 'marks := map[byte]int{}', 'tab := [4]int{3, 5, 7, 11}', 'var la2 [4]byte', 'var free [2]int', 'var hs struct {', '\tt string', '\tk int', '}', '_, _, _, _, _, _, _, _, _, _ = al, nx, num, want, names, m, marks, tab, la2, free', '_ = hs']
    if g.local: pre += ["la := [4]byte{'a', 'b', 'c', 'd'}", "lh := hold{a: la}", 'lp := &lh', 'hb := lh.bytes()', 'lb := la[:]', '_, _, _ = lp, hb, lb']
    return f'func f{n}(b []byte, w *W) string {{\n' + '\n'.join('\t' + l for l in pre + body) + '\n\treturn acc + fmt.Sprint(" ", n, len(m), la2[1], free[0], hs.k)\n}\n'
GEN = '''func gen(w *W, k int) chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for i := 0; i < k; i++ {
			w.buf[3] = byte('0' + i)
			c <- i
		}
	}()
	return c
}
'''
GEN = '''func gen(w *W, k int) chan int {
	c := make(chan int, k)
	for i := 0; i < k; i++ {
		c <- i
	}
	close(c)
	return c
}
'''
def main():
    import subprocess
    for seed in range(int(sys.argv[1]), int(sys.argv[1]) + int(sys.argv[2])):
        r = random.Random(seed); N = int(sys.argv[3]) if len(sys.argv) > 3 and sys.argv[3].isdigit() else 40; n = f'vpg{seed}'; d = os.path.join(os.environ['OUT'], n); os.makedirs(d, exist_ok=True)
        open(d + '/go.mod', 'w').write(f'module {n}\n\ngo 1.24\n'); fs = [check(r, i) for i in range(N)]
        def write(keep): open(d + '/main.go', 'w').write(HEAD + GEN + '\n' + '\n'.join(fs[i] for i in keep) + '\nfunc main() {\n' + ''.join(f'\tcheck("c{i}", f{i})\n' for i in keep) + '}\n')
        keep = list(range(N)); write(keep)
        for _ in range(4):  # a check that Go refuses is left out
            p = subprocess.run(['go', 'build', '-gcflags=-e', '-o', '/dev/null', '.'], cwd=d, capture_output=True, text=True)
            if p.returncode == 0: break
            src = open(d + '/main.go').read().split('\n'); import re
            bad = set()
            for l in re.findall(r'main\.go:(\d+):', p.stderr):
                k = int(l) - 1
                while k > 0 and not src[k].startswith('func f'): k -= 1
                bad.add(int(re.match(r'func f(\d+)', src[k])[1]))
            if os.environ.get('WHY'): print(p.stderr[:600])
            keep = [i for i in keep if i not in bad]; write(keep)
        print(n, len(keep), 'checks')
if __name__ == '__main__': main()
