# gen_xmatrix.py OUTDIR SEED FUNCS: nested calls with a trace, in every statement position. Only what Go specifies: the order of calls, receives and && ||; no variable that a call of the same statement changes
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
class G:
    def __init__(s, n): s.n, s.k = n, 0
    def K(s): s.k += 1; return s.k
    def e(s, t, d=0):      # an expression of type t; every call leaves its number in the trace
        k = s.K(); r = R.random(); sub = lambda u: s.e(u, d + 1); deep = d > 2
        if t == 'int':
            if deep or r < .22: return R.choice(['i(%d)' % k, 'i(%d)' % k, str(k % 9), 'n', 'len(sl)'])
            return R.choice([lambda: 'i(%d, %s)' % (k, sub('int')), lambda: '(%s %s %s)' % (sub('int'), R.choice(['+', '-', '*', '|', '&']), sub('int')), lambda: 'add(%s, %s)' % (sub('int'), sub('int')), lambda: '%s.get(%s)' % (sub('st'), sub('int')), lambda: '%s.A' % sub('st'), lambda: '%s[%s & 1]' % (sub('sl'), sub('int')), lambda: 'len(%s)' % sub('str'),
                lambda: '%s[%s]' % (sub('map'), sub('str')), lambda: 'int(%s)' % sub('f'), lambda: '(func() int { return %s }())' % sub('int'), lambda: '%s.(int)' % 'any(%s)' % sub('int') if 0 else 'any(%s).(int)' % sub('int'), lambda: '(<-ch(%s))' % sub('int'), lambda: 'two(%s)[%s & 1]' % (sub('int'), sub('int')), lambda: '(*ptr(%s))' % sub('int'), lambda: 'vs(%s, %s, %s)' % (sub('int'), sub('int'), sub('int')), lambda: 'vs(pair(%s))' % sub('int'), lambda: '(-%s)' % sub('int'), lambda: '%s.next(%s).A' % (sub('ps'), sub('int')), lambda: 'gen[int](%s, %s)' % (sub('int'), sub('int')), lambda: '%s(%s)' % (sub('fn'), sub('int')), lambda: 'min(%s, %s)' % (sub('int'), sub('int')), lambda: 'cap(%s)' % sub('sl')])()
        if t == 'str':
            if deep or r < .3: return R.choice(['str(%d)' % k, '"q"', 'st0.B'])
            return R.choice([lambda: 'str(%d, %s)' % (k, sub('str')), lambda: '%s + %s' % (sub('str'), sub('str')), lambda: 'fmt.Sprint(%s, %s)' % (sub('int'), sub('str')), lambda: '%s.B' % sub('st'), lambda: '%s[:len(%s)*0]' % (sub('str'), sub('str')), lambda: 'string(%s)' % 'append([]byte(%s), %s...)' % sub('str') if 0 else 'string(append([]byte(%s), %s...))' % (sub('str'), sub('str')), lambda: '%s.String()' % sub('st')])()
        if t == 'bool':
            if deep or r < .2: return R.choice(['b(%d)' % k, 'n > 2'])
            return R.choice([lambda: 'b(%d, %s)' % (k, sub('bool')), lambda: '(%s %s %s)' % (sub('int'), R.choice(['<', '>', '==', '!=']), sub('int')), lambda: '(%s && %s)' % (sub('bool'), sub('bool')), lambda: '(%s || %s)' % (sub('bool'), sub('bool')), lambda: '!%s' % sub('bool'), lambda: '(%s == %s)' % (sub('str'), sub('str')), lambda: '(%s == %s)' % (sub('st'), sub('st')), lambda: '(any(%s) == any(%s))' % (sub('int'), sub('str'))])()
        if t == 'st':
            if deep or r < .3: return R.choice(['mk(%d)' % k, 'st0', '(*ps0)'])
            return R.choice([lambda: 'mk(%d, %s)' % (k, sub('int')), lambda: 'mk(%s)' % sub('int'), lambda: '(S{A: %s, B: %s})' % (sub('int'), sub('str')), lambda: '(S{%s, %s})' % (sub('int'), sub('str')), lambda: '(*%s)' % sub('ps'), lambda: '%s.with(%s)' % (sub('st'), sub('int')), lambda: '([]S{%s, %s}[%s & 1])' % (sub('st'), sub('st'), sub('int')), lambda: 'gen[S](%s, %s)' % (sub('st'), sub('st'))])().replace('**', '*')
        if t == 'ps': return R.choice([lambda: 'pmk(%d)' % k, lambda: 'pmk(%s)' % s.e('int', d + 1), lambda: '%s.next(%s)' % (s.e('ps', d + 1), s.e('int', d + 1)), lambda: '(&S{%s, %s})' % (s.e('int', d + 1), s.e('str', d + 1))])() if not deep else 'pmk(%d)' % k
        if t == 'sl': return R.choice([lambda: '([]int{%s, %s})' % (s.e('int', d + 1), s.e('int', d + 1)), lambda: 'append([]int{%s}, %s, %s)' % tuple(s.e('int', d + 1) for _ in range(3)), lambda: 'two(%s)[:]' % s.e('int', d + 1), lambda: '([]int{1: %s, 0: %s})' % (s.e('int', d + 1), s.e('int', d + 1))])() if not deep else 'two(%d)' % k
        if t == 'map': return '(map[string]int{%s: %s, "m": %s})' % (s.e('str', d + 1), s.e('int', d + 1), s.e('int', d + 1)) if not deep else '(map[string]int{"m": %d})' % k
        if t == 'f': return 'float64(%s)' % s.e('int', d + 1) if R.random() < .5 else '(%s / 2.0)' % ('float64(%s)' % s.e('int', d + 1))
        if t == 'fn': return R.choice(['fun(%s)' % s.e('int', d + 1), 'mk(%s).get' % s.e('int', d + 1), 'fun(%d)' % k])
    def stmt(s):
        I, S, B = lambda: s.e('int'), lambda: s.e('str'), lambda: s.e('bool'); k = s.K()
        return R.choice([lambda: 'x = %s' % I(), lambda: 'x, y = %s, %s' % (I(), I()), lambda: 'x += %s' % I(), lambda: 'z := %s\n_ = z' % R.choice([I, S, B])() if 0 else '{ z := %s; o(%d, z) }' % (R.choice([I, S, B])(), k), lambda: 'a[%s & 3] = %s' % (I(), I()), lambda: 'a[%s & 3], a[%s & 3] = %s, %s' % (I(), I(), I(), I()), lambda: 'a[%s & 3] += %s' % (I(), I()), lambda: 'a[%s & 3]++' % I(),
            lambda: 'm[%s] = %s' % (S(), I()), lambda: 'm[%s] += %s' % (S(), I()), lambda: 'pmk(%s).A = %s' % (I(), I()), lambda: 'pmk(%s).A, m[%s] = %s, %s' % (I(), S(), I(), I()), lambda: '*ptr(%s) = %s' % (I(), I()), lambda: 'x, m[%s] = pair(%s)' % (S(), I()), lambda: 'a[%s & 3], pmk(%s).A = pair(%s)' % (I(), I(), I()), lambda: 'if %s { o(%d) } else if %s { o(%d) }' % (B(), k, B(), k + 1), lambda: 'if v, w := %s, %s; v > w { o(%d, v) }' % (I(), I(), k),
            lambda: 'for j := %s & 1; j < 2 && %s; j++ { o(%d, j) }' % (I(), B(), k), lambda: 'for q, v := range %s { o(%d, q, v) }' % (s.e('sl'), k), lambda: 'switch %s { case %s: o(%d); case %s, %s: o(%d); default: o(%d) }' % (I(), I(), k, I(), I(), k + 1, k + 2), lambda: 'switch { case %s: o(%d); case %s: o(%d) }' % (B(), k, B(), k + 1), lambda: 'switch v := any(%s).(type) { case int: o(%d, v); default: o(%d, v) }' % (R.choice([I, S])(), k, k + 1),
            lambda: 'o(%d, %s, %s)' % (k, I(), S()), lambda: 'func() { defer o(%d, %s, %s); o(%d, %s) }()' % (k, I(), S(), k + 1, I()), lambda: 'func() { defer %s.show(%s); o(%d) }()' % (s.e('st'), I(), k), lambda: 'cb <- %s; o(%d, <-cb)' % (I(), k), lambda: 'chb(%s) <- %s' % (I(), I()), lambda: 'select { case cb <- %s: o(%d, <-cb); default: o(%d) }' % (I(), k, k + 1), lambda: 'select { case v := <-ch(%s): o(%d, v) }' % (I(), k), lambda: 'st0 = %s' % s.e('st'), lambda: 'st0.A, st0.B = %s, %s' % (I(), S()), lambda: 'sl = append(sl[:0], %s, %s)' % (I(), I()), lambda: 'sl = append(sl[:0], %s...)' % s.e('sl'), lambda: 'copy(a[%s & 3:], %s)' % (I(), s.e('sl')),
            lambda: 'delete(m, %s)' % S(), lambda: 'if v, ok := m[%s]; ok && %s { o(%d, v) }' % (S(), B(), k), lambda: 'nest := [2][2]int{{%s, %s}, {%s}}; o(%d, nest)' % (I(), I(), I(), k) if 0 else 'o(%d, [2][2]int{{%s, %s}, {%s}})' % (k, I(), I(), I()), lambda: 'o(%d, struct{ P, Q int }{%s, %s})' % (k, I(), I()), lambda: 'go func(v int) { cb <- v }(%s); o(%d, <-cb)' % (I(), k), lambda: 'mk(%s).show(%s)' % (I(), I())])()
    def func(s):
        b = '\n'.join(s.stmt() for _ in range(R.randint(3, 6))); ret = R.choice([lambda: 'return %s, %s' % (s.e('int'), s.e('str')), lambda: 'return multi(%s, %s)' % (s.e('int'), s.e('str'))])()
        return 'func f%d(n int) (int, string) {\n\tx, y, a, m, st0, ps0, sl, cb := 0, 1, []int{1, 2, 3, 4}, map[string]int{"q": 1}, S{n, "z"}, &S{7, "p"}, []int{5, 6}, make(chan int, 1)\n\t_, _, _, _, _, _, _, _ = x, y, a, m, st0, ps0, sl, cb\n%s\no(0, x, y, a, len(m), st0, *ps0, sl)\n%s\n}' % (s.n, b, ret)
fn = [G(i).func() for i in range(nf)]; gv = []
for j in range(60): g = G(9000 + j); t = R.choice(['int', 'str', 'bool', 'sl', 'st']); gv.append('var g%d = %s' % (j, re.sub(r'\bn\b', '3', g.e(t)).replace('st0.B', '"z"').replace('st0', 'S{1, "z"}').replace('*ps0', 'S{2, "y"}').replace('len(sl)', '2')))
SRC = '''package main

import "fmt"

type S struct {
	A int
	B string
}

var tr []int

func t(k int) { tr = append(tr, k) }

func i(k int, more ...int) int { t(k); return k%7 + len(more) }

func add(a, b int) int { t(1000 + a&15); return a + b }

func b(k int, more ...bool) bool { t(k); return k%3 != 0 }

func str(k int, more ...string) string { t(k); return fmt.Sprint("s", k%5) }

func mk(k int, more ...int) S { t(k & 1023); return S{k & 15, "m"} }

func pmk(k int) *S { t(k & 1023); return &S{k & 15, "pm"} }

func ptr(k int) *int { t(2000 + k&15); k &= 15; return &k }

func two(k int) [2]intSlice { t(3000 + k&15); return [2]intSlice{} }

func fun(k int) func(int) int { t(4000 + k&15); return func(a int) int { t(4100 + a&15); return a&7 + 1 } }

func vs(v ...int) int { t(5000 + len(v)); return len(v) }

func pair(k int) (int, int) { t(6000 + k&15); return k & 7, k&7 + 1 }

func multi(a int, s string) (int, string) { t(7000 + a&15); return a, s + "!" }

func ch(k int) chan int { t(8000 + k&15); c := make(chan int, 1); c <- k & 7; return c }

func chb(k int) chan int { t(8100 + k&15); return make(chan int, 1) }

func gen[T any](a, b T) T { t(9000); return b }

func (s S) get(k int) int { t(100 + k&15); return s.A + k&7 }

func (s S) with(k int) S { t(200 + k&15); s.A = k & 15; return s }

func (s S) show(k int) { t(300 + k&15); fmt.Println("show", s, k) }

func (s S) String() string { return fmt.Sprint("S", s.A, s.B) }

func (s *S) next(k int) *S { t(400 + k&15); return &S{s.A + 1, "n"} }

func o(k int, vs ...any) { fmt.Println("o", k, vs, tr); tr = nil }

func run(n int, f func(int) (int, string)) {
	for p := range 3 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(n, p, "panic", r, tr)
					tr = nil
				}
			}()
			a, s := f(p)
			fmt.Println(n, p, "returns", a, s, tr)
			tr = nil
		}()
	}
}

'''.replace('func two(k int) [2]intSlice { t(3000 + k&15); return [2]intSlice{} }', 'func two(k int) []int { t(3000 + k&15); return []int{k & 7, 9} }')
def write(fns, gs):
    ks = [int(re.search(r'func f(\d+)\(', x).group(1)) for x in fns]; names = [re.match(r'var (g\d+)', g).group(1) for g in gs]
    src = SRC + '\n\n'.join(gs) + '\n\n' + '\n\n'.join(fns) + '\n\nfunc main() {\n\tfmt.Println("package", tr)\n\ttr = nil\n' + ''.join('\tfmt.Println(%s)\n' % g for g in names) + ''.join('\trun(%d, f%d)\n' % (k, k) for k in ks) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(14):
    write(fn, gv); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:110] for l in e.split('\n') if 'main.go' in l})[:14]))
    own = {}; cur = None
    for q, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func (f\d+)\(|var (g\d+) ', l); cur = (m.group(1) or m.group(2)) if m else cur; own[q] = cur
    bad = {own[q] for q in lines}; fn = [x for x in fn if re.search(r'func (f\d+)\(', x).group(1) not in bad]; gv = [g for g in gv if re.match(r'var (g\d+)', g).group(1) not in bad]
print(len(fn), 'functions,', len(gv), 'package variables after', rnd + 1, 'rounds', e[:300] if lines else '')
