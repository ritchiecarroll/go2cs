# gen_o2matrix.py OUTDIR SEED FUNCS: as gen_omatrix, but with ONLY the parentheses Go needs (precedence is tested); arithmetic of every width over variables, fields, elements, map values and pointers: binary and compound operators, shifts, unary, ++, conversions, constants mixed in, comparisons, min/max; panics of division and shift caught
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
INT = {'int8': (8, 1), 'int16': (16, 1), 'int32': (32, 1), 'int64': (64, 1), 'int': (64, 1), 'uint8': (8, 0), 'uint16': (16, 0), 'uint32': (32, 0), 'uint64': (64, 0), 'uint': (64, 0), 'uintptr': (64, 0), 'D8': (8, 1), 'D16': (16, 0), 'D32': (32, 1), 'D64': (64, 0), 'Du8': (8, 0), 'Dint': (64, 1), 'rune': (32, 1), 'byte': (8, 0)}
FLT = ['float32', 'float64', 'DF32', 'DF64']; CPX = ['complex64', 'complex128']
def rng(t):
    b, s = INT[t]; return (-(1 << (b - 1)), (1 << (b - 1)) - 1) if s else (0, (1 << b) - 1)
def lit(t):
    lo, hi = rng(t); v = R.choice([0, 1, 2, 3, 5, 7, 10, hi, hi - 1, lo, lo + 1, hi // 2, hi // 3, -1, -3, R.randint(lo, hi), R.randint(0, 100)]); v = min(max(v, lo), hi); return v
def spell(v): return R.choice([str(v)] * 5 + (['0x%x' % v, '0b' + bin(v)[2:] if 0 <= v < 256 else str(v), '0o%o' % v] if v >= 0 else ['(%d)' % v]) + (["'%s'" % chr(v)] if 48 <= v < 91 else []))
PR = {'*': 5, '/': 5, '%': 5, '<<': 5, '>>': 5, '&': 5, '&^': 5, '+': 4, '-': 4, '|': 4, '^': 4, '==': 3, '!=': 3, '<': 3, '<=': 3, '>': 3, '>=': 3, '&&': 2, '||': 1}
class E(str):
    def __new__(c, t, p=9): x = str.__new__(c, t); x.p = p; return x
def pr(x): return getattr(x, 'p', 9)
def bi(a, op, b):
    p = PR[op]; keep = R.random() < .12
    l = '(%s)' % a if pr(a) < p or keep else str(a); r = '(%s)' % b if pr(b) <= p or (str(b)[:1] in '+-^&' ) else str(b)
    return E('%s %s %s' % (l, op, r), p)
def un(op, a): return E('%s%s' % (op, '(%s)' % a if pr(a) < 8 or str(a)[:1] in '+-^&' else a), 8)
class F:
    def __init__(s, n):
        s.n = n; s.vars = {}; s.k = 0; b = []
        for i in range(R.randint(3, 6)):
            t = R.choice(list(INT)); v = lit(t); s.vars['v%d' % i] = t; b.append('var v%d %s = %d' % (i, t, v) if v >= 0 or R.random() < .5 else 'v%d := %s(%d)' % (i, t, v))
        for i in range(R.randint(0, 2)):
            t = R.choice(FLT); s.vars['w%d' % i] = t; b.append('var w%d %s = %s' % (i, t, R.choice(['1.5', '-0.1', '3', '1e10', '0.3', '16777217', '1e-7', '123456.789'])))
        if R.random() < .3: t = R.choice(CPX); s.vars['z'] = t; b.append('var z %s = 1.5 - 2i' % t)
        s.t1, s.t2, s.t3 = R.choice(list(INT)), R.choice(list(INT)), R.choice(list(INT))
        b.append('st := struct { A %s; B [3]%s; C *%s }{%d, [3]%s{1, 2, %d}, new(%s)}; sl := []%s{%d, 9}; m := map[%s]%s{1: %d}; _, _, _ = st, sl, m' % (s.t1, s.t2, s.t3, lit(s.t1), s.t2, lit(s.t2), s.t3, s.t2, lit(s.t2), s.t3, s.t1, lit(s.t1)))
        s.lv = dict(s.vars); s.lv.update({'st.A': s.t1, 'st.B[i&1]': s.t2, '*st.C': s.t3, 'sl[i&1]': s.t2, 'm[%s(i)]' % s.t3: s.t1, 'st.B[2]': s.t2})
        b += [s.stmt() for _ in range(R.randint(4, 9))]; s.body = '\n'.join(b)
    def of(s, t): return [k for k, v in s.lv.items() if v == t]
    def e(s, t, d=0):
        r = R.random(); c = s.of(t)
        if t in CPX:
            return R.choice(c) if c and (d > 2 or r < .4) else R.choice(['(1 + 2i)', '%s(complex(1.5, 2))' % t, '3']) if d > 2 or r < .55 else bi(s.e(t, d + 1), R.choice('+-*'), s.e(t, d + 1)) if r < .9 else un('-', s.e(t, d + 1))
        if t in FLT:
            if d > 2 or r < .35: return R.choice(c) if c and R.random() < .75 else '%s(%s)' % (t, R.choice(['0.1', '2', '1e3', '-7.25']))
            if r < .75: return bi(s.e(t, d + 1), R.choice('+-*/'), R.choice([s.e(t, d + 1), '2', '0.5', '3']))
            if r < .85: return un('-', s.e(t, d + 1))
            return '%s(%s)' % (t, s.e(R.choice([x for x in list(INT) + FLT if s.of(x)] or ['int8']), d + 1))
        if d > 2 or r < .28: return R.choice(c) if c and R.random() < .7 else '%s(%s)' % (t, spell(lit(t)))
        if r < .62: op = R.choice(['+', '-', '*', '+', '-', '*', '&', '|', '^', '&^', '/', '%']); return bi(s.e(t, d + 1), op, R.choice([s.e(t, d + 1), s.e(t, d + 1), spell(R.choice([1, 2, 3, 7, 13, 100, rng(t)[1]]))]))
        if r < .72: return bi(s.e(t, d + 1), R.choice(['<<', '>>']), s.count(d))
        if r < .79: return un(R.choice(['-', '^', '^', '-', '+']), s.e(t, d + 1))
        if r < .82: return '%s(%s, %s)' % (R.choice(['min', 'max']), s.e(t, d + 1), s.e(t, d + 1))
        if r < .85: return 'id(%s)' % s.e(t, d + 1)
        o = R.choice(list(INT) + [t] * 9); return '%s(%s)' % (t, s.e(o, d + 1))
    def count(s, d):
        u = R.choice([x for x in INT if s.of(x)] or ['int']); return R.choice(['%d' % R.choice([0, 1, 3, 7, 8, 15, 31, 32, 33, 63]), bi(s.e(u, d + 1), '&', str(R.choice([7, 15, 31, 63, 127]))), bi(s.e(u, d + 1), '%', str(R.choice([5, 9, 70]))), 'uint(%s)' % s.e(u, d + 1), 'i'])
    def cond(s):
        t = R.choice(list(INT) + FLT[:2]); c1 = bi(s.e(t, 1), R.choice(['<', '<=', '>', '>=', '==', '!=']), s.e(t, 1))
        if R.random() < .5: return c1
        t2 = R.choice(list(INT)); c2 = bi(s.e(t2, 2), R.choice(['<', '>', '==', '!=']), s.e(t2, 2)); c3 = bi(c1, R.choice(['&&', '||']), c2)
        return c3 if R.random() < .6 else bi(c3, R.choice(['&&', '||']), E('i > 1', 3)) if R.random() < .7 else E('!(%s)' % c3)
    def stmt(s):
        s.k += 1; x = R.choice(list(s.lv)); t = s.lv[x]; r = R.random(); p = 'p(%d, %s)' % (s.k, x)
        if t in CPX: return '%s %s %s; %s' % (x, R.choice(['=', '+=', '-=', '*=']), s.e(t), p)
        if t in FLT: return '%s %s %s; %s' % (x, R.choice(['=', '+=', '-=', '*=', '/=']), R.choice([s.e(t), s.e(t), '2', '0.1']), p) if r < .85 else '%s%s; %s' % (x, R.choice(['++', '--']), p)
        if r < .3: return '%s = %s; %s' % (x, s.e(t), p)
        if r < .55: return '%s %s %s; %s' % (x, R.choice(['+=', '-=', '*=', '/=', '%=', '&=', '|=', '^=', '&^=']), R.choice([s.e(t), s.e(t), '1', '3', str(min(rng(t)[1], 200))]), p)
        if r < .68: return '%s %s %s; %s' % (x, R.choice(['<<=', '>>=']), s.count(1), p)
        if r < .75: return '%s%s; %s' % (x, R.choice(['++', '--']), p)
        if r < .82: return 'if %s { %s = %s }; %s' % (s.cond(), x, s.e(t), p)
        if r < .88: y = R.choice([k for k, v in s.lv.items() if v not in CPX]); return '%s, %s = %s, %s; %s; p(%d, %s)' % (x, y, s.e(t), s.e(s.lv[y]), p, s.k, y) if x != y else p
        if r < .94: return 'p(%d, %s, %s)' % (s.k, s.e(R.choice(list(INT))), s.cond())
        return 'for j := range 3 { %s %s %s(j) + %s }; %s' % (x, R.choice(['+=', '*=', '^=', '=']), t, s.e(t, 1), p)
fs = [(i, F(i).body) for i in range(nf)]
SRC = '''package main

import (
	"fmt"
	"math"
)

type D8 int8
type D16 uint16
type D32 int32
type D64 uint64
type Du8 uint8
type Dint int
type DF32 float32
type DF64 float64

func id[T any](v T) T { return v }

var h uint64
var lines int

func p(k int, vs ...any) {
	for _, v := range vs {
		s := fmt.Sprintf("%T %v", v, v)
		switch f := v.(type) {
		case float32:
			s = fmt.Sprintf("f32 %08x", math.Float32bits(f))
		case float64:
			s = fmt.Sprintf("f64 %016x", math.Float64bits(f))
		case DF32:
			s = fmt.Sprintf("d32 %08x", math.Float32bits(float32(f)))
		case DF64:
			s = fmt.Sprintf("d64 %016x", math.Float64bits(float64(f)))
		}
		fmt.Print(" ", k, ":", s)
	}
}

func run(k int, f func(i int)) {
	for i := range 4 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Print(" PANIC ", r)
				}
			}()
			fmt.Print(k, ".", i)
			f(i)
		}()
		fmt.Println()
	}
}

'''
def write(fs):
    src = SRC + '\n\n'.join('func f%d(i int) {\n%s\n%s\n}' % (k, b, '_ = i') for k, b in fs) + '\n\nfunc main() {\n' + ''.join('\trun(%d, f%d)\n' % (k, k) for k, _ in fs) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
drop = 0
for rnd in range(40):
    write(fs); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    bad = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not bad: break
    if rnd == 0: print(len(bad), 'lines refused:', '; '.join(sorted({re.sub(r'\d+', '#', re.sub(r'.*?go:\d+:\d+: ', '', l))[:70] for l in e.split('\n') if 'main.go' in l})[:9]))
    L = io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'); own = {}; cur = None
    for q, l in enumerate(L, 1):
        m = re.match(r'func f(\d+)\(i int\)', l); cur = (int(m.group(1)), q) if m else cur; own[q] = cur
    dead = {}
    for q in bad:
        if own[q]: dead.setdefault(own[q][0], set()).add(q - own[q][1] - 1)
    nfs = []
    for k, b in fs:
        ls = b.split('\n')
        if k in dead:
            keep = [l for j, l in enumerate(ls) if j not in dead[k]]; drop += len(ls) - len(keep); un = re.findall(r'declared and not used: (\w+)', e); keep += ['_ = %s' % u for u in set(un) if re.search(r'(?m)^(var )?%s\b' % u, '\n'.join(keep)) and '_ = %s' % u not in keep]; ls = keep
        nfs.append((k, '\n'.join(ls)))
    fs = nfs
print(len(fs), 'functions,', sum(b.count('\n') for _, b in fs), 'lines, dropped', drop, 'after', rnd + 1, 'rounds', e[:400] if bad else '')
