# gen_rmatrix.py OUTDIR SEED FUNCS: range over functions: nested, labelled, with break/continue/goto/return/defer/panic/recover out of the body, iterators that defer, recurse, panic, or go on after false; iter.Pull
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
class F:
    def __init__(s, n): s.n, s.k, s.lab, s.v = n, 0, 0, 0; s.kind = R.choice(['plain', 'plain', 'named', 'two', 'method', 'generic', 'closure', 'iter'])
    def K(s): s.k += 1; return s.k
    def it(s, d):       # (header with %s for the variables, names it gives)
        n = R.choice(['2', '3', 'n+1', '4']); s.v += 1; a, b = 'v%d' % s.v, 'w%d' % s.v
        one = lambda e: R.choice([('for %s := range %s' % (a, e), [a])] * 5 + [('for range %s' % e, []), ('for x = range %s' % e, ['x']), ('for arr[n&1] = range %s' % e, ['arr[n&1]'])])
        two = lambda e: R.choice([('for %s, %s := range %s' % (a, b, e), [a, b])] * 4 + [('for _, %s := range %s' % (b, e), [b]), ('for %s := range %s' % (a, e), [a]), ('for x, y = range %s' % e, ['x', 'y']), ('for x, m[n] = range %s' % e, ['x', 'm[n]'])])
        return R.choice([lambda: one('count(%s)' % n), lambda: one('count(%s)' % n), lambda: two('pairs(%s)' % n), lambda: two('pairs(%s)' % n), lambda: one('deferring(%s)' % n), lambda: one('nested(%s)' % n), lambda: one('tr(%s).walk' % n), lambda: two('tr(%s).each()' % n), lambda: one('gen[int](%s, 7, 8)' % n), lambda: one('filter(count(%s), func(q int) bool { return q != n })' % n), lambda: one('func(yield func(int) bool) { _ = yield(n) && yield(n+1) && yield(5) }'), lambda: two('slices.All([]int{4, n, 6})'), lambda: one('slices.Values(arr[:])'), lambda: one('maps.Keys(map[int]int{n: 1})'), lambda: one('%s' % n), lambda: two('arr'), lambda: one('late(%s)' % n) if R.random() < .5 else one('stubborn(%s)' % n), lambda: ('for range zero(%s)' % n, []), lambda: one('pulled(count(%s))' % n), lambda: one('panicky(%s)' % n) if R.random() < .4 else one('count(%s)' % n)])()
    def cond(s, vs): return R.choice(['n == %d' % R.randint(0, 2), 'x > %d' % R.randint(0, 4), '(x+n)%2 == 0', 'n > 0'] + ['%s == %d' % (v, R.randint(0, 3)) for v in vs] * 2 + ['%s+n > 2' % v for v in vs])
    def ret(s, vs):
        v = R.choice(vs + ['n', 'x', '7'])
        return {'plain': 'return %s' % v, 'method': 'return %s' % v, 'generic': 'return %s' % v, 'closure': 'return %s' % v, 'named': R.choice(['return', 'return %s' % v]), 'two': R.choice(['return %s, "r"' % v, 'return pair2(%s)' % v]), 'iter': 'return'}[s.kind]
    def body(s, d, vs, labs, inloop):       # statements
        o = []
        for _ in range(R.randint(1, 4 if d < 2 else 3)):
            k = s.K(); v = R.choice(vs) if vs else 'n'; r = R.random()
            if r < .2: o.append('t(%d, %s)' % (k, ', '.join(vs) if vs else 'x'))
            elif r < .28: o.append('x += %s' % v)
            elif r < .36 and inloop: o.append('if %s { %s }' % (s.cond(vs), R.choice(['break', 'continue'])))
            elif r < .46 and labs: l = R.choice(labs); o.append('if %s { %s %s }' % (s.cond(vs), R.choice(['break', 'continue']), l))
            elif r < .54: o.append('if %s { %s }' % (s.cond(vs), s.ret(vs)))
            elif r < .62: o.append(R.choice(['defer t(%d, %s)' % (k, v), 'defer func() { t(%d, x, %s) }()' % (k, v), 'defer func() { if r := recover(); r != nil { t(%d, r) } }()' % k, 'defer func() { x++; %s }()' % ('r1 += 10' if s.kind == 'named' else 't(%d)' % k)]))
            elif r < .65: o.append('if %s { panic(fmt.Sprint("p", %s)) }' % (s.cond(vs), v))
            elif r < .68: o.append('fs = append(fs, func() int { x++; return %s + x })' % v)
            elif r < .73: o.append('switch { case %s: t(%d); %s; case %s: t(%d); %s }' % (s.cond(vs), k, R.choice(['break', 'fallthrough']), s.cond(vs), k, 'break' if not inloop else R.choice(['continue', 'break'])))
            elif r < .77 and vs and re.match(r'v|w', vs[0]): o.append('%s += 2; t(%d, %s)' % (vs[0], k, vs[0]))
            elif r < .8: o.append('func() { %s }()' % '; '.join(['defer t(%d)' % k, s.loop(d + 1, vs, [], sub=True)])) if d < 3 else None
            elif r < .83: o.append('select { case c <- %s: t(%d, <-c); %s default: t(%d) }' % (v, k, 'break;' if R.random() < .4 else '', k))
            elif s.kind == 'iter' and r < .9: o.append('if !yield(%s) { return }' % v)
            elif d < 3: o.append(s.loop(d + 1, vs, labs))
        return '\n'.join(q for q in o if q) or 't(%d)' % s.K()
    def loop(s, d, vs, labs, sub=False):
        h, nv = s.it(d); l = ''; kind = s.kind
        if R.random() < .5: s.lab += 1; l = 'L%d' % s.lab
        if sub: s.kind = 'sub'; b = F.body(s, d, vs + nv, labs + ([l] if l else []), True) if 0 else s.sub(d, vs + nv, l)
        else: b = s.body(d, vs + nv, labs + ([l] if l else []), True)
        s.kind = kind
        if l and not re.search(r'\b(break|continue) %s\b' % l, b): b += '\nif x > 90 { break %s }' % l
        return '%s%s {\n%s\n}' % (l + ':\n' if l else '', h, b)
    def sub(s, d, vs, l):
        k = s.K(); return '\n'.join([ 't(%d, %s)' % (k, ', '.join(vs) or 'x'), 'if %s { return }' % s.cond(vs), 'defer t(%d, %s)' % (k + 500, vs[-1] if vs else 'n')])
    def func(s):
        b = '\n'.join(s.loop(0, [], []) for _ in range(R.randint(1, 3))); pre = 'x, y, arr, m, c := n, 0, [2]int{3, 1}, map[int]int{}, make(chan int, 1)\nvar fs []func() int\ndefer func() { for _, f := range fs { t(900, f()) }; t(901, x, y, arr, len(m)) }()\n_, _, _, _, _ = x, y, arr, m, c\n'; n = s.n
        return {'plain': 'func f%d(n int) int {\n%s%s\nreturn x\n}' % (n, pre, b), 'named': 'func f%d(n int) (r1 int) {\n%s%s\nr1 = x\nreturn\n}' % (n, pre, b), 'two': 'func f%d(n int) (int, string) {\n%s%s\nreturn x, "end"\n}' % (n, pre, b), 'method': 'func (tt tr) f%d(n int) int {\n%s%s\nreturn x + int(tt)\n}' % (n, pre, b), 'generic': 'func f%d[T any](n int, zz ...T) int {\n%s%s\nreturn x + len(zz)\n}' % (n, pre, b),
            'closure': 'func f%d(n int) int {\ng := func(n int) int {\n%s%s\nreturn x\n}\nreturn g(n) + g(n+1)\n}' % (n, pre, b), 'iter': 'func f%d(n int) iter.Seq[int] {\nreturn func(yield func(int) bool) {\n%s%s\n}\n}' % (n, pre, b)}[s.kind]
    def call(s): return {'method': 'one(tr(2).f%d(n))', 'generic': 'one(f%d(n, "a"))', 'two': 'one(f%d(n))', 'iter': 'drain(f%d(n))'}.get(s.kind, 'one(f%d(n))') % s.n
FS = []
for i in range(nf): f = F(i); FS.append((i, f.func(), f.call()))
SRC = '''package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

var out []string

func t(k int, vs ...any) { out = append(out, fmt.Sprint(k, vs)); if len(out) > 400 { panic("too long") } }

func one(vs ...any) { t(999, vs...) }

func drain(s iter.Seq[int]) {
	for v := range s {
		t(998, v)
		if v > 5 {
			break
		}
	}
	next, stop := iter.Pull(s)
	defer stop()
	a, ok := next()
	t(997, a, ok)
	a, ok = next()
	t(996, a, ok)
}

func pair2(k int) (int, string) { return k, "p" }

func count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func pairs(n int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < n && yield(i, i*i); i++ {
		}
	}
}

func zero(n int) func(func() bool) {
	return func(yield func() bool) {
		for range n {
			if !yield() {
				break
			}
		}
	}
}

func deferring(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer t(800, n)
		for i := range n {
			defer t(801, i)
			if !yield(i) {
				t(802)
				return
			}
		}
	}
}

func nested(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range count(n) {
			for a, b := range pairs(2) {
				if !yield(i + a + b) {
					return
				}
			}
		}
	}
}

func late(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		ok := true
		for i := 0; i < n && ok; i++ {
			ok = yield(i)
		}
		t(803, ok)
	}
}

func stubborn(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			yield(i)
		}
	}
}

func panicky(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer t(804)
		_ = yield(1) && yield(2)
		panic("iterator")
	}
}

func pulled(s iter.Seq[int]) iter.Seq[int] {
	return func(yield func(int) bool) {
		next, stop := iter.Pull(s)
		defer stop()
		for v, ok := next(); ok && yield(v+1); v, ok = next() {
		}
	}
}

func gen[T any](vs ...T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range vs {
			if !yield(v) {
				return
			}
		}
	}
}

func filter[T any](s iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

type tr int

func (r tr) walk(yield func(int) bool) { r.sub(yield) }

func (r tr) sub(yield func(int) bool) bool {
	return r <= 0 || (r - 1).sub(yield) && yield(int(r)) && (r-2).sub(yield)
}

func (r tr) each() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i := range int(r) {
			if !yield(i, "abc"[:i&3]) {
				return
			}
		}
	}
}

func run(k int, f func(n int)) {
	for n := range 3 {
		out = nil
		func() {
			defer func() {
				if r := recover(); r != nil {
					out = append(out, fmt.Sprint("PANIC ", r))
				}
			}()
			f(n)
		}()
		fmt.Println(k, n, out)
	}
}

'''.replace('func (r tr) each() iter.Seq2[int, string]', 'func (r tr) each() iter.Seq2[int, int]').replace('yield func(int, string) bool', 'yield func(int, int) bool').replace('yield(i, "abc"[:i&3])', 'yield(i, i&3)')
def write(fs):
    src = SRC + '\n\n'.join(x[1] for x in fs) + '\n\nfunc main() {\n' + ''.join('\trun(%d, func(n int) { %s })\n' % (x[0], x[2]) for x in fs) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(14):
    write(FS); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:110] for l in e.split('\n') if 'main.go' in l})[:14]))
    own = {}; cur = None
    for q, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func (?:\(tt tr\) )?f(\d+)[(\[]', l); cur = int(m.group(1)) if m else cur; own[q] = cur
    bad = {own[q] for q in lines}; FS = [x for x in FS if x[0] not in bad]
print(len(FS), 'functions after', rnd + 1, 'rounds', e[:300] if lines else '')
