# gen_kmatrix.py OUTDIR SEED BLOCKS: constant declarations (iota, implied repetition, typed, untyped, defined types, big, float, rune, string, complex, bool, local, shadowed) and their uses: any, typed variables, arithmetic with variables, shifts, array sizes, indices, case labels, map keys, conversions, comparisons, len
import io, os, random, re, subprocess, sys
from fractions import Fraction
out, seed, nb = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
IT = ['int', 'int8', 'int16', 'int32', 'int64', 'uint', 'uint8', 'uint16', 'uint32', 'uint64', 'uintptr', 'rune', 'byte', 'Kind', 'Flag', 'Size', 'Wide', 'Tiny', 'time.Duration']
FT = ['float32', 'float64', 'Ratio']; ST = ['string', 'Name']
ALL = {}   # name -> (class, typed type or '')
def iexp(iota, d=0):
    r = R.random(); own = [k for k, v in ALL.items() if v[0] == 'i' and not v[1]]
    if d > 2 or r < .3: return R.choice(['iota'] * 3 + ['1', '2', '3', '10', '0x1F', '0b101', "'a'", '1_000'] + ([R.choice(own)] if own else [])) if iota else R.choice(['1', '7', '100', '255', '1 << 20', "'z'", '0o17', '1e3', '3.0'] + ([R.choice(own)] if own else []))
    op = R.choice(['+', '-', '*', '<<', '|', '&', '^', '&^', '/', '%', '>>', '+', '*'])
    a, b = iexp(iota, d + 1), iexp(iota, d + 1)
    if op in ('<<', '>>'): b = R.choice(['iota', '(iota * 10)', '2', '3', '(3 * iota)', '30', '40']) if iota else R.choice(['1', '4', '12', '33', '60'])
    if op in ('/', '%'): b = R.choice(['3', '7', '(iota + 1)' if iota else '5'])
    return '(%s %s %s)' % (a, op, b) if R.random() < .8 else R.choice(['-', '^', '+']) + '(%s)' % a
def fexp(d=0):
    own = [k for k, v in ALL.items() if v[0] in 'fi' and not v[1]]
    if d > 2 or R.random() < .4: return R.choice(['1.5', '0.1', '3', '1e-3', '2.5e10', '1.0', 'math.Pi', '7.0 / 2', '1 / 3.0'] + ([R.choice(own)] if own else []))
    return '(%s %s %s)' % (fexp(d + 1), R.choice('+-*/'), fexp(d + 1))
def sexp(d=0):
    own = [k for k, v in ALL.items() if v[0] == 's' and not v[1]]
    if d > 1 or R.random() < .5: return R.choice(['"abc"', '"é日"', '`r\\n`', '""', '"\\x00\\xff"', '"tab\\t"'] + ([R.choice(own)] if own else []))
    return '%s + %s' % (sexp(d + 1), sexp(d + 1))
decl, n = [], 0
def block(local):
    global n
    form = R.choice(['iota', 'iota', 'iota', 'plain', 'float', 'string', 'bool', 'one', 'big', 'complex']); ls = []; names = []
    def nm(c, t): 
        global n
        n += 1; x = R.choice(['c', 'C', 'Max', 'k']) + str(n); names.append((x, c, t)); return x
    if form == 'iota':
        t = R.choice([''] * 3 + IT); k = R.randint(3, 7); two = R.random() < .2
        for i in range(k):
            if R.random() < .1: ls.append('_'); 
            elif i == 0 or R.random() < .25: 
                if i and R.random() < .3: t = R.choice(['', R.choice(IT)])
                ls.append('%s%s = %s' % (', '.join([nm('i', t)] + ([nm('i', t)] if two else [])), (' ' + t) if t else '', ', '.join([iexp(True)] + ([iexp(True)] if two else []))))
            else: ls.append(', '.join([nm('i', t)] + ([nm('i', t)] if two else [])))
        if ls[0] == '_': ls[0] = '_%s = %s' % ((' ' + t) if t else '', iexp(True))
    elif form in ('plain', 'one'):
        for _ in range(1 if form == 'one' else R.randint(2, 4)): t = R.choice(['', '', R.choice(IT)]); ls.append('%s%s = %s' % (nm('i', t), (' ' + t) if t else '', iexp(False)))
    elif form == 'float':
        for _ in range(R.randint(1, 4)): t = R.choice(['', '', R.choice(FT)]); ls.append('%s%s = %s' % (nm('f', t), (' ' + t) if t else '', fexp()))
    elif form == 'string':
        for _ in range(R.randint(1, 4)): t = R.choice(['', '', R.choice(ST)]); ls.append('%s%s = %s' % (nm('s', t), (' ' + t) if t else '', sexp()))
    elif form == 'bool': own = [k for k, v in ALL.items() if v[0] == 'i' and not v[1]] or ['4']; ls.append('%s = %s %s %s' % (nm('b', ''), R.choice(own), R.choice(['<', '>=', '==', '!=']), iexp(False)))
    elif form == 'complex': ls.append('%s = %s + %si' % (nm('c', ''), fexp(1), R.choice(['2', '0.5'])))
    else: ls.append('%s = 1 << %d' % (nm('B', ''), R.choice([62, 63, 64, 80, 100, 200]))); x = names[-1][0]; ls.append('%s = %s >> %d' % (nm('h', ''), x, R.choice([60, 90, 190, 199]))); ls.append('%s = %s / (%s / %d)' % (nm('h', ''), x, x, R.choice([3, 1000, 65536])))
    return 'const (\n%s\n)' % '\n'.join('\t' + l for l in ls) if len(ls) > 1 or R.random() < .3 else 'const %s' % ls[0], names
bodies = []
def uses(names, k):
    o = []
    for x, c, t in names:
        T = t or {'i': 'int', 'f': 'float64', 's': 'string', 'b': 'bool', 'c': 'complex128'}.get(c)
        if c == 'h': o += ['p(%d, vi+%s, vf*%s, []any{%s, %s + 1, -%s}, %s > 5, uint64(%s), gen(%s), map[int]string{%s: "m"}[%s], tab[%s&7], float32(%s))' % (k, x, x, x, x, x, x, x, x, x, x, x, x), '{ var v int64 = %s; var w uint8 = %s & 0xff; p(%d, v, w, v == %s) }' % (x, x, k, x)]; continue
        if c == 'B': o.append('p(%d, float64(%s), %s > 0, float32(%s)/2)' % (k, x, x, x)); continue
        o.append('p(%d, %s)' % (k, x))
        if c == 'i':
            V = R.choice(IT); W = t or R.choice(IT)
            o += R.sample(['{ var v %s = %s; p(%d, v, v+1, v == %s) }' % (W, x, k, x), 'p(%d, vi+%s, vi*%s, vi&%s)' % (k, x if not t else 'int(%s)' % x, x if not t else 'int(%s)' % x, x if not t else 'int(%s)' % x), 'p(%d, 1<<(%s&31), vi<<(%s&7), vu>>(%s&15))' % (k, x, x, x),
                'switch vi { case int(%s): p(%d, "case"); default: p(%d, "default") }' % (x, k, k), '{ var a [%s & 7]int; p(%d, len(a)) }' % (x, k), 'p(%d, tab[%s&7])' % (k, x), 'p(%d, map[any]int{%s: 5}[%s], map[%s]string{%s: "m"}[%s])' % (k, x, x, T, x, x), 'p(%d, float64(%s), float32(%s)/3, int64(%s)*2)' % (k, x, x, x),
                'p(%d, []any{%s, -%s, ^%s, %s + 1, %s * 2, %s / 2})' % (k, x, x, x, x, x, x), 'p(%d, vf*%s)' % (k, x if not t else 'float64(%s)' % x), 'p(%d, %s > 3, %s == 7, vi > %s)' % (k, x, x, x if not t else 'int(%s)' % x), 'p(%d, struct{ F %s; A any }{%s, %s})' % (k, W, x, x), 'p(%d, uint64(%s)>>1, uint8(%s&0x7f))' % (k, x, x), 'p(%d, []any{%s})' % (k, x),
                'p(%d, gen(%s), gen2(%s, %s))' % (k, x, x, x), 'p(%d, fmt.Sprint(%s), fmt.Sprintf("%%x|%%5d|%%v", %s, %s, %s))' % (k, x, x, x, x), 'ch <- any(%s); p(%d, <-ch)' % (x, k), 'p(%d, func() any { return %s }(), func() %s { return %s }())' % (k, x, W, x), 'p(%d, min(%s, 3), max(vi, %s))' % (k, x, x if not t else 'int(%s)' % x), 'vi = %s; vi += %s; vi <<= %s & 3; p(%d, vi); vi = 6' % (('%s' if not t else 'int(%s)') % x, ('%s' if not t else 'int(%s)') % x, x, k)], R.randint(4, 8))
        elif c == 'f': o += R.sample(['p(%d, vf+%s, vf32*%s)' % (k, ('%s' if not t else 'float64(%s)') % x, ('%s' if not t else 'float32(%s)') % x), 'p(%d, float32(%s), %s*2, %s/3, -%s)' % (k, x, x, x, x), 'p(%d, %s > 1, vf < float64(%s))' % (k, x, x), 'p(%d, gen(%s), []any{%s, %s + 1})' % (k, x, x, x), 'p(%d, fmt.Sprintf("%%.3f|%%g|%%v", %s, %s, %s))' % (k, x, x, x), 'p(%d, math.Sqrt(math.Abs(float64(%s))), complex(float64(%s), 1))' % (k, x, x)], 4)
        elif c == 's': o += R.sample(['p(%d, len(%s), %s + "!", vs + string(%s))' % (k, x, x, x), 'for i, r := range %s { p(%d, i, r) }' % (x, k), 'p(%d, []byte(%s), []rune(%s))' % (k, x, x), 'p(%d, %s == "abc", %s < "b", vs == string(%s))' % (k, x, x, x), '{ var a [len(%s)]int; p(%d, len(a)) }' % (x, k), 'p(%d, []any{%s, %s + %s}, gen(%s))' % (k, x, x, x, x), 'switch vs { case string(%s): p(%d, "same"); default: p(%d, "other") }' % (x, k, k)], 4)
        else: o += ['p(%d, %s, gen(%s), []any{%s})' % (k, x, x, x)]
    return o
for i in range(nb):
    b, names = block(False); decl.append((i, b)); 
    for x, c, t in names: ALL[x] = (c, t)
    bodies.append((i, uses(names, i)))
loc = []
for i in range(nb // 2):
    save = dict(ALL); b, names = block(True)
    if R.random() < .3: b = 'iota := 5\n_ = iota\n' + b if 'iota' not in b else b
    loc.append((i + 10000, [b] + uses(names, i + 10000))); ALL.clear(); ALL.update(save)
HEAD = '''package main

import (
	"fmt"
	"math"
	"time"
)

type Kind uint8
type Flag uint32
type Size int
type Wide int64
type Tiny int8
type Ratio float64
type Name string

func (k Kind) String() string { return fmt.Sprintf("Kind(%d)", uint8(k)) }

var vi, vu, vf, vf32, vs = 6, uint32(77), 2.5, float32(1.25), "abc"
var tab = [8]string{"a", "b", "c", "d", "e", "f", "g", "h"}
var ch = make(chan any, 1)

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func gen2[T comparable](a, b T) bool { return a == b }

func p(k int, vs ...any) {
	fmt.Print(k)
	for _, v := range vs {
		if l, ok := v.([]any); ok {
			for _, e := range l {
				fmt.Printf(" %T=%v", e, e)
			}
			continue
		}
		fmt.Printf(" %T=%v", v, v)
	}
	fmt.Println()
}

var _ = math.Pi
var _ time.Duration

'''
def write():
    src = HEAD + '\n\n'.join(b for _, b in decl) + '\n\n' + '\n\n'.join('func f%d() {\n%s\n}' % (i, '\n'.join('\t' + l for l in ls)) for i, ls in bodies + loc) + '\n\nfunc main() {\n' + ''.join('\tf%d()\n' % i for i, _ in bodies + loc) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
def fixl(l):
    v = '3' if '"' not in l and '`' not in l else '"x"'
    if '=' not in l: return re.sub(r'^(\s*)(\w+)(, \w+)?.*', lambda m: m.group(1) + m.group(2) + (m.group(3) or '') + ' = 3' + (', 4' if m.group(3) else ''), l)
    return re.sub(r'= .*', '= ' + v + (', ' + v if re.match(r'\s*(const )?\w+, \w+', l) else ''), l)
lost = 0
for rnd in range(60):
    write(); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    bad = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not bad: break
    L = io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'); dead = {L[q - 1] for q in bad}
    if rnd == 0: print(len(bad), 'lines refused:', '; '.join(sorted({re.sub(r'\w*\d+\w*', '#', re.sub(r'.*?go:\d+:\d+: ', '', l))[:64] for l in e.split('\n') if 'main.go' in l})[:10]))
    ch = 0
    for i, (k, b) in enumerate(decl):
        ls = b.split('\n'); m = [l for l in ls if l in dead]
        if m: decl[i] = (k, '\n'.join(fixl(l) if l in dead else l for l in ls)); ch += 1
    for lst in (bodies, loc):
        for i, (k, ls) in enumerate(lst):
            new = []
            for l in ls:
                if '\t' + l in dead: ch += 1; lost += 1; continue
                if l.startswith(('const', 'iota')) and any(('\t' + s) in dead or s in dead for s in l.split('\n')): l = '\n'.join(fixl(s) if (s in dead or '\t' + s in dead) else s for s in l.split('\n')); ch += 1
                new.append(l)
            lst[i] = (k, new)
    if not ch: print('stuck:', e[:600]); break
print(len(decl) + len(loc), 'blocks, lines lost', lost, 'after', rnd + 1, 'rounds')
