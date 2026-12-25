# gen_wmatrix.py OUTDIR SEED FUNCS: random control flow: goto, labels, fallthrough, switch in every form, select with default, if chains with init, shadowed names, closures, returns from the depth
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
class G:
    def __init__(s, n): s.n, s.k, s.lab = n, 0, 0
    def K(s): s.k += 1; return s.k
    def var(s, sc): return R.choice(sc)
    def ex(s, sc, d=0):
        r = R.random()
        if d > 2 or r < .45: return s.var(sc)
        if r < .6: return str(R.randint(0, 7))
        if r < .9: return '(%s %s %s)' % (s.ex(sc, d + 1), R.choice(['+', '-', '*', '^', '&']), s.ex(sc, d + 1))
        return 'next(&cnt)'
    def cond(s, sc):
        r = R.random()
        if r < .7: return '%s %s %s' % (s.ex(sc, 1), R.choice(['<', '>', '==', '!=', '<=']), s.ex(sc, 1))
        return '%s%%%d == %d %s %s > %d' % (s.var(sc), R.randint(2, 4), R.randint(0, 2), R.choice(['&&', '||']), s.var(sc), R.randint(0, 9))
    def jump(s, sc, loops, breaks, fn):
        c = []
        if loops: c += ['continue', 'continue %s' % R.choice(loops)] if loops[-1] else []
        if breaks: c += ['break']
        c += ['break %s' % l for l in loops if l] + ['continue %s' % l for l in loops if l]
        if fn: c += ['return %s' % s.ex(sc)]
        else: c += ['return']
        c = [x for x in c if not x.endswith(' None')]
        for x in c:
            m = re.match(r'(break|continue) (L\w+)', x)
            if m: s.used.add(m.group(2))
        x = R.choice(c); m = re.match(r'(break|continue) (L\w+)', x)
        if m: s.need.add(m.group(2))
        return x
    def block(s, sc, d, loops, breaks, fn, n=None):
        sc = list(sc); L = []
        for _ in range(n or R.randint(1, 4)): L.append(s.stmt(sc, d, loops, breaks, fn))
        return '\n'.join(L)
    def stmt(s, sc, d, loops, breaks, fn):
        r = R.random(); k = s.K()
        if r < .02: return 'o(%d, cnt)' % k
        if r < .14: return 'o(%d, %s)' % (k, ', '.join(R.sample(sc, min(len(sc), 3))))
        if r < .26: v = s.var(sc); return R.choice(['%s = %s' % (v, s.ex(sc)), '%s += %s' % (v, s.ex(sc)), '%s++' % v, '%s, %s = %s, %s' % (v, s.var([x for x in sc if x != v] or ['g0']), s.ex(sc), s.ex(sc))])
        if r < .34:
            v = R.choice(['a', 'b', 'v', 'w', 'x']); e = s.ex(sc)
            if v in s.scope[-1]: return '%s = %s' % (v, e)
            s.scope[-1].add(v); sc.append(v) if v not in sc else None; return '%s := %s\n_ = %s' % (v, e, v)
        if d <= 0: return 'o(%d, %s)' % (k, s.ex(sc))
        def sub(extra, *a, **kw): s.scope.append(set(extra)); t = s.block(list(sc) + [e for e in extra if e not in sc], *a, **kw); s.scope.pop(); return t
        if r < .48:
            t = 'if %s {\n%s\n}' % (('%s := %s; ' % ('a', s.ex(sc)) if R.random() < .3 else '') + s.cond(sc + ['a'] if 0 else sc), sub([], d - 1, loops, breaks, fn))
            if ':=' in t.split('{')[0] and True: t = t.replace('if a := ', 'if a := ', 1); t = re.sub(r'^if a := (.*?); (.*?) \{', lambda m: 'if a := %s; a > 1 || %s {' % (m.group(1), m.group(2)), t, count=1, flags=re.S)
            for _ in range(R.randint(0, 2)): t += ' else if %s {\n%s\n}' % (s.cond(sc), sub([], d - 1, loops, breaks, fn))
            return t + (' else {\n%s\n}' % sub([], d - 1, loops, breaks, fn) if R.random() < .5 else '')
        if r < .62:
            l = 'L%d_%d' % (s.n, k); i = R.choice(['i', 'j', 'k0']); form = R.randrange(4)
            head = {0: 'for %s := 0; %s < %d; %s++' % (i, i, R.randint(1, 4), i), 1: 'for %s := range %d' % (i, R.randint(1, 4)), 2: 'for %s, c := range []int{%s}' % (i, ', '.join(str(R.randint(0, 9)) for _ in range(R.randint(1, 4)))), 3: 'for %s := %d; ; %s += 2' % (i, R.randint(0, 3), i)}[form]
            body = sub([i] + (['c'] if form == 2 else []), d - 1, loops + [l], True, fn); pre = 'if fuel--; fuel < 0 { return%s }\n' % (' -1' if fn else '') + ('if %s > 7 { break }\n' % i if form == 3 else '') + '_ = %s\n' % i + ('_ = c\n' if form == 2 else '')
            t = '%s {\n%s%s\n}' % (head, pre, body); return ('%s:\n' % l if l in s.need else '') + t
        if r < .80:
            form = R.randrange(4); n = R.randint(2, 4); l = 'L%d_%d' % (s.n, k); cs = []
            tag = {0: '%s & 3' % s.ex(sc, 1), 1: '', 2: 't := %s & 3; t' % s.ex(sc, 1), 3: 'true'}[form]; ex = ['t'] if form == 2 else []; dflt = R.randint(0, n) if R.random() < .7 else -1; vals = [0, 1, 2, 3]; R.shuffle(vals)
            for c in range(n):
                if c == dflt: lab = 'default'
                elif form in (0, 2):
                    if not vals: break
                    lab = 'case ' + ', '.join(str(vals.pop()) for _ in range(min(len(vals), R.choice([1, 1, 2]))))
                else: lab = 'case ' + s.cond(sc)
                cs.append([lab, sub(ex, d - 1, loops, True, fn)])
            for c in cs[:-1]:
                if R.random() < .3 and not (os.environ.get('NODF') and c[0] == 'default'): c[1] += ('\nif %s { break }' % s.cond(sc) if R.random() < .4 else '') + '\nfallthrough'
            return 'switch %s {\n%s\n}' % (tag, '\n'.join('%s:\n%s' % (a, b) for a, b in cs)) if not (form == 1) else 'switch {\n%s\n}' % '\n'.join('%s:\n%s' % (a, b) for a, b in cs)
        if r < .86:
            body = sub([], d - 1, loops, True, fn); return 'select {\ncase c := <-ch:\n\to(%d, c)\n%s\ndefault:\n%s\n}' % (k, body, sub([], d - 1, loops, True, fn))
        if r < .92:
            l = 'G%d_%d' % (s.n, k); s.scope.append(set()); b = s.block(list(sc), d - 1, [], False, fn, 2); s.scope.pop()
            return '{\ntry%d := 0\n%s:\ntry%d++\n{\n%s\n}\nif try%d < %d && (%s) {\ngoto %s\n}\n}' % (k, l, k, b, k, R.randint(2, 4), s.cond(sc), l)
        if r < .97: s.scope.append(set()); b = s.block(list(sc), d - 1, [], False, True, 2); s.scope.pop(); return 'o(%d, func() int {\n%s\nreturn %s\n}())' % (k, b, s.ex(sc))
        return '{\n%s\n}' % sub([], d - 1, loops, breaks, fn)
    def func(s):
        s.used, s.need, s.scope = set(), set(), [{'p', 'q', 'g0'}]
        b = '\n'.join(s.stmt(sc, 3, [], False, True) for sc in [['p', 'q', 'g0']] for _ in range(R.randint(3, 6)))
        return 'func f%d(o func(int, ...int), ch chan int, p, q int) int {\n\tg0, fuel, cnt := 1, 40, p\n\t_, _ = fuel, cnt\n%s\nreturn g0 + p + q\n}' % (s.n, b)
fn = [G(i).func() for i in range(nf)]
SRC = '''package main

import "fmt"

func next(p *int) int { *p++; return *p }

func run(n int, f func(func(int, ...int), chan int, int, int) int) {
	for p := range 4 {
		steps := 0
		ch := make(chan int, 2)
		ch <- p + 5
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(n, p, "ended", r)
				}
			}()
			r := f(func(k int, vs ...int) {
				if steps++; steps > 400 {
					panic("steps")
				}
				fmt.Println(n, p, k, vs)
			}, ch, p, 3-p)
			fmt.Println(n, p, "returns", r, len(ch))
		}()
	}
}

'''
def write(fns):
    ks = [int(re.search(r'func f(\d+)\(', x).group(1)) for x in fns]; src = SRC + '\n\n'.join(fns) + '\n\nfunc main() {\n' + ''.join('\trun(%d, f%d)\n' % (k, k) for k in ks) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(14):
    write(fn); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:100] for l in e.split('\n') if 'main.go' in l})[:12]))
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func f(\d+)\(', l); cur = m.group(1) if m else cur; own[i] = cur
    bad = {own[i] for i in lines}; fn = [x for x in fn if re.search(r'func f(\d+)\(', x).group(1) not in bad]
print(len(fn), 'functions after', rnd + 1, 'rounds', e[:300] if lines else '')
