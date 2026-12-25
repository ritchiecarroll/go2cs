# gen_dmatrix.py OUTDIR SEED FUNCS: random nests of defer, panic, recover, return, Goexit, named results, loops and calls; a trace of every step
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
SIG = [('(a int)', ['a'], ['int']), ('(a int, s string)', ['a', 's'], ['int', 'string']), ('(a int, err error)', ['a', 'err'], ['int', 'error']), ('(s string, err error)', ['s', 'err'], ['string', 'error']), ('(int, string)', None, ['int', 'string']), ('int', None, ['int']), ('(int, error)', None, ['int', 'error']), ('', [], [])]
sig = {}
class G:
    def __init__(s, n): s.n, s.k = n, 0; s.res = R.choice(SIG); sig[n] = s.res
    def step(s): s.k += 1; return s.k
    def val(s, t):
        return R.choice({'int': ['1', 'p', 'p*2', 'x', 'x+1', '-7', 'len(q)'], 'string': ['"v"', 'q', 'q+"z"', 'fmt.Sprint(x)'], 'error': ['nil', 'E1', 'MyErr{x}', 'fmt.Errorf("w%d: %w", x, E1)', '&PtrErr{p}']}[t])
    def boom(s):
        return R.choice(['panic("s%d")' % s.step(), 'panic(E1)', 'panic(MyErr{x})', 'panic(&PtrErr{p})', 'panic(x)', 'panic(nil)', '{ var nm map[string]int; nm[q] = 1 }', '_ = arr[x+9]', '{ var np *PtrErr; x = np.N }', 'x = p / zero', 'x = any(q).(int)', '_ = any(x).(fmt.Stringer)', '_ = arr[p:zero]', 'close(nilch)', 'panic(fmt.Sprintf("f%v", x))', '_ = make([]int, zero-1)'])
    def rets(s, cur, named):
        if cur == 'main': r, t = s.res[1], s.res[2]
        else: r, t = None, cur
        if not t: return 'return'
        if r and R.random() < .45: return 'return'
        return 'return ' + ', '.join(s.val(k) for k in t)
    def rec(s):
        k = s.step()
        return R.choice(['if r := recover(); r != nil { o(%d, r); x++ }' % k, 'o(%d, recover())' % k, '{ r := recover(); o(%d, r, recover()) }' % k, 'helper(o, %d)' % k, 'if r := recover(); r != nil { o(%d, r); panic(fmt.Sprint("re", r)) }' % k, 'func() { o(%d, recover()) }()' % k, 'defer func() { o(%d, recover()) }()' % k, 'if e, ok := recover().(error); ok { var re runtime.Error; o(%d, e, errors.As(e, &re), errors.Is(e, E1)) }' % k])
    def assign(s):
        named = s.res[1]; k = s.step()
        c = ['x += %d' % k, 'x *= 2', 'q += "%d"' % k, 'p--', 'o(%d, x, p, q)' % k]
        if named: c += ['%s = %s' % (n, s.val(t)) for n, t in zip(named, s.res[2])] * 2 + ['o(%d, %s)' % (k, ', '.join(named))]
        return R.choice(c)
    def call(s):
        if not sig or s.n == 0: return s.assign()
        m = R.choice([m for m in sig if m < s.n] or [None])
        if m is None: return s.assign()
        t = sig[m][2]; k = s.step(); a = 'f%d(o, %s, %s)' % (m, s.val('int') if R.random() < .5 else 'p-1', s.val('string'))
        if not t: return a
        v = ['v%d' % i for i in range(len(t))]; return '{ %s := %s; o(%d, %s) }' % (', '.join(v), a, k, ', '.join(v))
    def defer(s, d, cur):
        r = R.random(); k = s.step()
        if r < .12: return 'defer o(%d, x, q)' % k
        if r < .2: return 'defer helper(o, %d)' % k
        if r < .27: return 'defer func(y int, z string) { o(%d, x, y, q, z) }(x, q)' % k
        if r < .32: return 'defer add(&x, x)()'
        if r < .37: return 'defer (&T{o, %d}).done(x)' % k
        if r < .41: return 'defer T{o, %d}.val(q)' % k
        body = s.block(d + 1, [], R.randint(1, 3), True); return 'defer func() {\n%s\n}()' % body
    def stmt(s, d, cur, indefer, loop):
        r = R.random()
        if r < .30: return s.assign()
        if r < .50: return s.defer(d, cur) if d < 4 else s.assign()
        if r < .60 and indefer: return s.rec()
        if r < .66: return 'if x %% %d == %d { %s }' % (R.randint(2, 4), R.randint(0, 1), R.choice([s.boom(), s.rets(cur, 0), s.boom()]))
        if r < .74 and d < 4: return 'for i := range %d {\nx += i\n%s\n}' % (R.randint(1, 3), s.block(d + 1, cur, R.randint(1, 3), indefer, True))
        if r < .80 and d < 4:
            return R.choice(['func() {\n%s\n}()', 'func() {\ndefer func() { o(-1, recover()) }()\n%s\n}()', 'gor(o, func() {\n%s\n})']) % s.block(d + 1, [], R.randint(1, 4), False)
        if r < .88: return s.call()
        if r < .92 and loop: return 'if x > %d { %s }' % (R.randint(0, 9), R.choice(['break', 'continue']))
        if r < .95: return 'if p > %d { %s }' % (R.randint(0, 2), 'runtime.Goexit()' if R.random() < .25 else s.boom())
        return s.assign()
    def block(s, d, cur, n, indefer, loop=False):
        L = [s.stmt(d, cur, indefer, loop) for _ in range(n)]
        if indefer and R.random() < .6: L.insert(R.randint(0, len(L)), s.rec())
        return '\n'.join(L)
    def func(s):
        b = '\n'.join(s.stmt(1, 'main', False, False) for _ in range(R.randint(3, 7)))
        end = R.choice([s.rets('main', 1), s.rets('main', 1), s.boom() + '\n' + s.rets('main', 1)])
        return 'func f%d(o func(int, ...any), p int, q string) %s {\n\tx, arr, zero := p, []int{1, 2, 3}, 0\n\tvar nilch chan int\n\t_, _, _, _ = x, arr, zero, nilch\n%s\n%s\n}' % (s.n, s.res[0], b, end)
fn = [(i, G(i).func()) for i in range(nf)]
SRC = '''package main

import (
	"errors"
	"fmt"
	"regexp"
	"runtime"
)

var E1 = errors.New("e1")

type MyErr struct{ N int }

func (e MyErr) Error() string { return fmt.Sprint("my", e.N) }

type PtrErr struct{ N int }

func (e *PtrErr) Error() string { return fmt.Sprint("ptr", e.N) }

type T struct {
	o func(int, ...any)
	k int
}

func (t *T) done(x int) { t.o(t.k, "done", x, recover()) }

func (t T) val(q string) { t.o(t.k, "val", q) }

func add(p *int, by int) func() { return func() { *p += by } }

func helper(o func(int, ...any), k int) { o(k, "helper", recover()) }

func gor(o func(int, ...any), f func()) {
	done := make(chan bool)
	go func() {
		ended := false
		defer func() { o(-2, "ended", ended, recover()); done <- true }()
		f()
		ended = true
	}()
	<-done
}

var addr = regexp.MustCompile("0x[0-9a-f]+")

var steps int

func run(n, p int, f func(func(int, ...any), int, string) string) {
	steps = 0
	done := make(chan bool)
	go func() {
		ok := false
		defer func() {
			r := recover()
			if re, is := r.(runtime.Error); is && !ok {
				fmt.Println(n, p, "runtime:", addr.ReplaceAllString(re.Error(), "PTR"))
			} else if !ok {
				fmt.Printf("%d %d ended by %T %v\\n", n, p, r, r)
			}
			done <- true
		}()
		s := f(func(k int, vs ...any) {
			if steps++; steps < 60 {
				fmt.Println(n, p, k, addr.ReplaceAllString(fmt.Sprintf("%v", vs), "PTR"))
			} else if steps > 4000 {
				runtime.Goexit()
			}
		}, p, "q")
		ok = true
		fmt.Println(n, p, "returns", s)
	}()
	<-done
}

'''
def write(fns):
    calls = []
    for i, f in fns:
        t = sig[i][2]; c = 'f%d(o, p, q)' % i
        calls.append('\tfor p := range 4 {\n\t\trun(%d, p, func(o func(int, ...any), p int, q string) string { %s })\n\t}' % (i, 'return fmt.Sprint(%s)' % c if len(t) == 1 else c + '; return ""' if not t else 'v0, v1 := %s; return fmt.Sprint(v0, ",", v1)' % c))
    src = SRC + '\n\n'.join(f for _, f in fns) + '\n\nfunc main() {\n' + '\n'.join(calls) + '\n}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(12):
    write(fn); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True).stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:90] for l in e.split('\n') if 'main.go' in l})[:10]))
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func f(\d+)\(', l); cur = int(m.group(1)) if m else (None if l.startswith('func main') else cur); own[i] = cur
    bad = {own[i] for i in lines} - {None}; fn = [(i, f) for i, f in fn if i not in bad]
    for i in bad: sig.pop(i, None)
print(len(fn), 'functions after', rnd + 1, 'rounds', e[:200] if lines else '')
