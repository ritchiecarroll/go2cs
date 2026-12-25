import random, sys
seed = int(sys.argv[1]); nst = int(sys.argv[2]); reads = sys.argv[3] == 'r'; kinds_only = sys.argv[4].split(',') if len(sys.argv) > 4 else None
R = random.Random(seed)
ctr = [0]
def num():
    ctr[0] += 1
    return ctr[0] % 9 + 1
def leaf():
    c = R.random()
    if reads and c < 0.25: return 'total'
    if c < 0.75: return 'h(%d)' % num()
    return str(R.randint(1, 5))
def spread(d):
    arg = leaf() if d <= 0 or R.random() < 0.6 else E(d - 1)
    if R.random() < 0.2: return 'f(mk(%s).two())' % arg
    return 'f(g(%s))' % arg
def E(d):
    if d <= 0:
        return spread(0) if R.random() < 0.35 else leaf()
    c = R.random()
    if c < 0.22: return spread(d)
    if c < 0.34: return leaf()
    if c < 0.50: return 'k(%s, %s)' % (E(d - 1), E(d - 1))
    if c < 0.60: return '%s + %s' % (E(d - 1), E(d - 1))
    if c < 0.70: return 'b2i(%s)' % B(d - 1)
    if c < 0.75: return 'min(%s, %s)' % (E(d - 1), E(d - 1))
    if c < 0.80: return '[]int{%s, %s}[0]' % (E(d - 1), E(d - 1))
    if c < 0.85: return 'map[int]int{%s: %s, 100: %s}[100]' % (E(d - 1), E(d - 1), E(d - 1))
    if c < 0.89: return 'len(append([]int{%s}, %s))' % (E(d - 1), E(d - 1))
    if c < 0.92: return 'any(%s).(int)' % E(d - 1)
    if c < 0.95: return 'int(int64(%s))' % E(d - 1)
    if c < 0.98: return 'len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(%s)%%3 : 5+(%s)%%3])' % (E(d - 1), E(d - 1))
    return 'func(a, b int) int { return a - b }(%s, %s)' % (E(d - 1), E(d - 1))
def B(d):
    c = R.random()
    if d <= 0 or c < 0.25:
        return 'ok(%d)' % num() if R.random() < 0.5 else '%s == %s' % (E(0), E(0))
    if c < 0.45: return '%s == %s' % (E(d - 1), E(d - 1))
    if c < 0.55: return '%s < %s' % (E(d - 1), E(d - 1))
    if c < 0.75: return '%s && %s' % (B(d - 1), B(d - 1))
    if c < 0.92: return '%s || %s' % (B(d - 1), B(d - 1))
    return '!(%s)' % B(d - 1)
def has_spread(s): return 'g(' in s or '.two()' in s
def gen(fn, d):
    for _ in range(200):
        s = fn(d)
        if has_spread(s) and len(s) < 260: return s
    return fn(d)
KINDS = ['assign2', 'sprint', 'ret', 'if', 'ifinit', 'for', 'forcond', 'switchtag', 'switchtrue', 'defer', 'deferlit', 'idxstore', 'mapstore',
         'opassign', 'range', 'rangeint', 'send', 'struct', 'var2', 'commaok', 'assign3', 'exprstmt', 'incdec', 'elseif', 'retcall']
if kinds_only: KINDS = kinds_only
out = []
out.append('''package main

import (
	"fmt"
	"strings"
)

var tr []string
var total int

func note(s string) { tr = append(tr, s) }

func h(n int) int { note(fmt.Sprint("h", n)); total += n; return n }

func g(n int) (int, int) { note(fmt.Sprint("g", n)); return n, n + 1 }

func f(a, b int) int { note(fmt.Sprint("f", a)); return a + b }

func k(a, b int) int { note(fmt.Sprint("k", a)); return a + b }

func ok(n int) bool { note(fmt.Sprint("ok", n)); return n%2 == 1 }

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

type pair struct{ a, b int }

func (p pair) two() (int, int) { note("two"); return p.a, p.b }

func mk(n int) pair { note(fmt.Sprint("mk", n)); return pair{n, 1} }

func sum(s []int) int {
	t := 0
	for i, v := range s {
		t += (i + 1) * v
	}
	return t
}

func flush(name string, vs ...any) {
	fmt.Println(name, strings.Join(tr, ","), vs)
	tr = nil
	total = 0
}
''')
calls = []
for t in range(nst):
    kind = KINDS[t % len(KINDS)]
    d = R.choice([1, 2, 2, 3])
    name = 't%d' % t
    tag = '"%s %s"' % (name, kind)
    body = []
    pre = ''
    if kind == 'assign2':
        body = ['a, b := %s, %s' % (gen(E, d), E(d)), 'flush(%s, a, b)' % tag]
    elif kind == 'sprint':
        body = ['r := fmt.Sprint(%s, %s)' % (E(d), gen(E, d)), 'flush(%s, r)' % tag]
    elif kind == 'ret':
        pre = 'func r%d() (int, bool) { return %s, %s }\n\n' % (t, gen(E, d), B(d - 1))
        body = ['a, b := r%d()' % t, 'flush(%s, a, b)' % tag]
    elif kind == 'if':
        body = ['if %s {' % gen(B, d), '\tnote("then")', '} else {', '\tnote("else")', '}', 'flush(%s)' % tag]
    elif kind == 'ifinit':
        body = ['if x := %s; x < %s {' % (E(d - 1), gen(E, d)), '\tnote("then")', '}', 'flush(%s)' % tag]
    elif kind == 'for':
        body = ['for i := (%s) %% 2; i < 2 && (%s); i += 1 + 0*(%s) {' % (E(d - 1), gen(B, d - 1), gen(E, d - 1)), '\tnote("it")', '}', 'flush(%s)' % tag]
    elif kind == 'forcond':
        body = ['for n := 0; n < 2 && (%s); n++ {' % gen(B, d), '\tnote("it")', '}', 'flush(%s)' % tag]
    elif kind == 'switchtag':
        body = ['switch (%s) %% 3 {' % gen(E, d - 1), 'case (%s) %% 3:' % gen(E, d - 1), '\tnote("c1")', 'case (%s) %% 3, 7:' % E(d - 1), '\tnote("c2")', 'default:', '\tnote("d")', '}', 'flush(%s)' % tag]
    elif kind == 'switchtrue':
        body = ['switch {', 'case %s:' % gen(B, d), '\tnote("c1")', 'case %s:' % gen(B, d - 1), '\tnote("c2")', 'default:', '\tnote("d")', '}', 'flush(%s)' % tag]
    elif kind == 'defer':
        body = ['func() {', '\tdefer k(%s, %s)' % (E(d - 1), gen(E, d)), '\tnote("body")', '}()', 'flush(%s)' % tag]
    elif kind == 'deferlit':
        body = ['func() {', '\tdefer func(a, b int) { note(fmt.Sprint("d", a+b)) }(%s, %s)' % (gen(E, d), E(d - 1)), '\tnote("body")', '}()', 'flush(%s)' % tag]
    elif kind == 'idxstore':
        body = ['s := make([]int, 8)', 's[(%s)%%8] = %s' % (E(d - 1), gen(E, d)), 'flush(%s, sum(s))' % tag]
    elif kind == 'mapstore':
        body = ['m := map[int]int{}', 'm[%s] = %s' % (gen(E, d), E(d - 1)), 'flush(%s, m)' % tag]
    elif kind == 'opassign':
        body = ['x := 1', 'x += %s' % gen(E, d), 'flush(%s, x)' % tag]
    elif kind == 'range':
        body = ['for _, v := range []int{%s, %s} {' % (E(d - 1), gen(E, d)), '\tnote(fmt.Sprint("v", v))', '}', 'flush(%s)' % tag]
    elif kind == 'rangeint':
        body = ['for i := range (%s) %% 3 {' % gen(E, d), '\tnote(fmt.Sprint("i", i))', '}', 'flush(%s)' % tag]
    elif kind == 'send':
        body = ['ch := make(chan int, 1)', 'ch <- %s' % gen(E, d), 'flush(%s, <-ch)' % tag]
    elif kind == 'struct':
        body = ['p := pair{%s, %s}' % (E(d - 1), gen(E, d)), 'flush(%s, p.a, p.b)' % tag]
    elif kind == 'var2':
        body = ['var a, b = %s, %s' % (E(d), gen(E, d)), 'flush(%s, a, b)' % tag]
    elif kind == 'commaok':
        body = ['m := map[int]int{1: 2, 3: 4}', 'v, found := m[%s]' % gen(E, d), 'flush(%s, v, found)' % tag]
    elif kind == 'assign3':
        body = ['a, c, b := %s, %s, %s' % (E(d - 1), gen(B, d), gen(E, d - 1)), 'flush(%s, a, c, b)' % tag]
    elif kind == 'exprstmt':
        body = ['k(%s, %s)' % (gen(E, d), gen(E, d - 1)), 'flush(%s)' % tag]
    elif kind == 'incdec':
        body = ['s := make([]int, 8)', 's[(%s)%%8]++' % gen(E, d), 'flush(%s, sum(s))' % tag]
    elif kind == 'elseif':
        body = ['if %s {' % B(d - 1), '\tnote("then")', '} else if %s {' % gen(B, d), '\tnote("elif")', '}', 'flush(%s)' % tag]
    elif kind == 'retcall':
        pre = 'func r%d() int { return k(%s, %s) }\n\n' % (t, E(d - 1), gen(E, d))
        body = ['flush(%s, r%d())' % (tag, t)]
    out.append(pre + 'func %s() {\n\t%s\n}\n' % (name, '\n\t'.join(body)))
    calls.append(name + '()')
out.append('func main() {\n\t' + '\n\t'.join(calls) + '\n}\n')
print('\n'.join(out))
