# gen_lmatrix.py OUTDIR GOVERSION: loops x clause forms x bodies: per-iteration variables, captures, addresses, jumps. GOVERSION 1.26 or 1.21.
import io, os, re, sys
out, gov = sys.argv[1], sys.argv[2]; mod = os.path.basename(out.rstrip('/\\'))
K = {  # name: (var, init, cond, post, V, MUT, type, has methods)
 'int': ('i', 'i := 0', 'i < 4', 'i++', 'i', 'i++', 'int', 0),
 'u8': ('i', 'i := uint8(251)', 'i > 250', 'i++', 'int(i)', 'i++', 'uint8', 0),
 'nam': ('i', 'i := N(0)', 'i < 4', 'i++', 'i.Get()', 'i.Inc()', 'N', 1),
 'flt': ('i', 'i := 0.5', 'i < 4', 'i += 1', 'int(i*10)', 'i += 0.5', 'float64', 0),
 'st': ('s', 's := mk(0)', 's.n < 4', 's.n++', 's.n', 's.Inc()', 'S', 1),
 'sta': ('s', 's := mk(0)', 's.a[1] < 4', 's.a[1]++', 's.a[1]', 's.a[1]++', 'S', 1),
 'ptr': ('q', 'q := mkp(0)', 'q.n < 4', 'q.n++', 'q.n', 'q = mkp(q.n + 1)', '*S', 1),
 'it': ('it', 'it := mk(0)', 'it.Next()', '', 'it.n', 'it.Inc()', 'S', 1),
 'itp': ('it', 'it := mkp(0)', 'it.Next()', '', 'it.n', 'it.Inc()', '*S', 1),
 'nod': ('e', 'e := list()', 'e != nil', 'e = e.next', 'nodeV(e)', 'nodeInc(e)', '*Node', 0),
 'arr': ('a', 'a := arr0()', 'a[0] < 4', 'a[0]++', 'a[0]', 'a[0]++', '[3]int', 0),
 'sl': ('xs', 'xs := list3()', 'len(xs) > 0', 'xs = xs[1:]', 'sum(xs)', 'inc0(xs)', '[]int', 0),
 'str': ('s', 's := "abcd"', 's != ""', 's = s[1:]', 'len(s)', 's += "z"', 'string', 0),
 'any': ('x', 'x := any(0)', 'x.(int) < 4', 'x = x.(int) + 1', 'x.(int)', 'x = x.(int) + 1', 'any', 0),
 'two': ('i', 'i, j := 0, 9', 'i < j', 'i, j = i+1, j-2', 'i*100+j', 'i, j = i+1, j-1', 'int', 0),
 'mp': ('m', 'm := map0()', 'len(m) < 4', 'm = grow(m)', 'len(m)', 'm = grow(m)', 'map[int]int', 0),
}
R = {  # ranges: (var, before, clause, V, MUT, type, has methods)
 'rint': ('i', '', 'i := range 4', 'i', 'i++', 'int', 0),
 'rn': ('i', '', 'i := range N(4)', 'i.Get()', 'i.Inc()', 'N', 1),
 'rsl': ('x', 'ys := list3()', 'i, x := range ys', 'i*10+x', 'x++', 'int', 0),
 'rslw': ('x', 'ys := list3()', 'i, x := range ys', 'i*10+x', 'ys[(i+1)%3] += 5; x++', 'int', 0),
 'rarr': ('x', 'b := arr3()', 'i, x := range b', 'i*10+x', 'b[(i+1)%3] += 5', 'int', 0),
 'rparr': ('x', 'b := arr3()', 'i, x := range &b', 'i*10+x', 'b[(i+1)%3] += 5', 'int', 0),
 'rstr': ('r', '', 'i, r := range "aé日z"', 'i*1000+int(r)', 'r++', 'rune', 0),
 'rmap': ('x', '', 'k, x := range map[string]int{"ab": 3}', 'len(k)*10+x', 'x++', 'int', 0),
 'rch': ('x', '', 'x := range ch3()', 'x', 'x++', 'int', 0),
 'rfn': ('x', '', 'i, x := range seq2()', 'i*10+x', 'x++', 'int', 0),
 'rst': ('s', 'ss := []S{mk(1), mk(2), mk(3)}', '_, s := range ss', 's.n', 's.Inc()', 'S', 1),
 'rps': ('s', '', '_, s := range []*S{mkp(1), mkp(2)}', 's.n', 's.Inc()', '*S', 1),
 'rars': ('a', '', '_, a := range [][3]int{{1, 2, 3}, {4, 5, 6}}', 'a[0]', 'a[0]++', '[3]int', 0),
 'rany': ('x', '', '_, x := range []any{1, 2, 3}', 'x.(int)', 'x = x.(int) + 1', 'any', 0),
 'rkey': ('i', 'ys := list3()', 'i := range ys', 'i', 'i++', 'int', 0),
 'rasg': ('x', 'var i, x int', 'i, x = range list3()', 'i*10+x', 'x++', 'int', 0),
 'rfld': ('x', 'var t struct{ i, x int }; x := 0; _ = x', 't.i, t.x = range list3()', 't.i*10+t.x', 't.x++', 'int', 0),
}
G = 'g++; if g > 9 { out = append(out, -9); break }'
def bodies(v, V, M, T, meth, two):
    dr = lambda s: re.sub(r'\b%s\b' % v, '(*p)', s)
    sh = 'i, j := i, j' if two else '%s := %s' % (v, v)
    B = {  # name: (decls, body, epilogue, label before the loop, label after it)
     'plain': ('', 'out = append(out, %s)' % V, '', '', ''),
     'mut': ('', 'if (%s)%%2 == 0 { %s }; out = append(out, %s)' % (V, M, V), '', '', ''),
     'cl': ('F', 'fs = append(fs, func() int { return %s })' % V, 'F', '', ''),
     'clmut': ('F', 'fs = append(fs, func() int { %s; return %s })' % (M, V), 'F', '', ''),
     'clnow': ('', 'func() { %s }(); out = append(out, %s)' % (M, V), '', '', ''),
     'addr': ('P', 'ps = append(ps, &%s)' % v, 'P', '', ''),
     'addrm': ('', 'p := &%s; _ = p; %s; out = append(out, %s)' % (v, dr(M), V), '', '', ''),
     'defer': ('', 'func() { defer func() { out = append(out, %s) }(); %s }()' % (V, M), '', '', ''),
     'go': ('', 'c := make(chan int); go func() { c <- %s }(); out = append(out, <-c)' % V, '', '', ''),
     'gol': ('W', 'wg.Add(1); go func() { defer wg.Done(); <-start; mu.Lock(); tot += %s; mu.Unlock() }()' % V, 'W', '', ''),
     'cont': ('', 'if (%s)%%2 == 1 { out = append(out, -1); continue }; out = append(out, %s)' % (V, V), '', '', ''),
     'contm': ('F', 'if (%s)%%2 == 1 { %s; continue }; fs = append(fs, func() int { return %s })' % (V, M, V), 'F', '', ''),
     'lcont': ('', 'for kk := 0; kk < 3; kk++ { if kk == 1 { continue outer }; out = append(out, %s, kk) }' % V, '', 'outer:', ''),
     'lbrk': ('F', 'for kk := range 3 { fs = append(fs, func() int { return %s + kk }); if (%s)+kk == 4 { break outer } }' % (V, V), 'F', 'outer:', ''),
     'sw': ('', 'switch { case (%s)%%4 == 1: break; case (%s)%%4 == 2: continue; default: out = append(out, %s) }; out = append(out, -2)' % (V, V, V), '', '', ''),
     'sel': ('', 'select { case <-never: out = append(out, -3); default: out = append(out, %s) }' % V, '', '', ''),
     'shad': ('F', '%s; fs = append(fs, func() int { return %s }); %s' % (sh, V, M), 'F', '', ''),
     'clb': ('F', 'fs = append(fs, func() int { %s; return %s }, func() int { return %s })' % (M, V, V), 'F', '', ''),
     'take': ('', 'out = append(out, take_%%s(%s), %s)' % (v, V), '', '', ''),
     'store': ('S', 'vs = append(vs, %s); %s' % (v, M), 'S', '', ''),
     'goto': ('F', 'fs = append(fs, func() int { return %s }); if (%s)%%4 == 2 { goto done }' % (V, V), 'F', '', 'done:'),
     'box': ('X', 'as = append(as, %s); %s' % (v, M), 'X', '', ''),
     'rec': ('', 'func() { defer func() { if rr := recover(); rr != nil { out = append(out, %s) } }(); %s; panic(1) }()' % (V, M), '', '', ''),
     'ifi': ('', 'if %s := %s; %s > 1 { %s; out = append(out, %s) } else { out = append(out, %s+50) }' % (v, v, V, M, V, V) if not two else 'out = append(out, i-j)', '', '', ''),
    }
    if meth:
        B['mv'] = ('F', 'fs = append(fs, %s.Get)' % v, 'F', '', '')
        B['mvp'] = ('', 'h := %s.Inc; h(); out = append(out, %s)' % (v, V), '', '', '')
        B['mvl'] = ('H', 'hs = append(hs, %s.Inc); fs = append(fs, func() int { return %s })' % (v, V), 'H', '', '')
        B['dmv'] = ('', 'func() { defer %s.Inc() }(); out = append(out, %s)' % (v, V), '', '', '')
    return B
DECL = {'': '', 'F': 'var fs []func() int', 'P': 'var ps []*%s', 'S': 'var vs []%s', 'X': 'var as []any', 'W': 'var wg sync.WaitGroup; var mu sync.Mutex; start := make(chan int); tot := 0', 'H': 'var fs []func() int; var hs []func()'}
EPI = {'': '', 'F': 'for _, f := range fs { out = append(out, f(), f()) }', 'W': 'close(start); wg.Wait(); out = append(out, tot)', 'X': 'out = append(out, len(fmt.Sprint(as)))',
 'H': 'for _, h := range hs { h() }; for _, f := range fs { out = append(out, f()) }'}
fn = []; runs = []; helpers = []
def add(name, k, v, T, V, B, pre, loop, tail_post):
    for b, (d, body, epi, lab, after) in B.items():
        nm = 'l_%s_%s' % (name, b)
        if '%s' in body: body = body % k
        L = ['func %s() string {' % nm, '\tvar out []int; g := 0; _ = g']
        dd = DECL[d]
        if dd: L.append('\t' + (dd % T if '%s' in dd else dd))
        if pre: L.append('\t' + pre)
        if lab: L.append(lab)
        L.append('\t' + loop.replace('@BODY@', G + '; ' + body + ('; ' + tail_post if tail_post else '')))
        if after: L.append(after)
        if epi == 'P': L.append('\tfor _, p := range ps { out = append(out, %s) }' % re.sub(r'\b%s\b' % v, '(*p)', V) if '*100' not in V and '*10+' not in V and '*1000' not in V and 'len(k)' not in V else '\tfor _, p := range ps { out = append(out, int(*p)) }')
        elif epi == 'S': L.append('\tfor _, w := range vs { out = append(out, %s) }' % re.sub(r'\b%s\b' % v, 'w', V) if '*100' not in V and '*10+' not in V and '*1000' not in V and 'len(k)' not in V else '\tfor _, w := range vs { out = append(out, int(w)) }')
        elif epi: L.append('\t' + EPI[epi])
        elif after: L.append('\t_ = out')
        L += ['\treturn fmt.Sprint(out)', '}', '']
        fn.append('\n'.join(L)); runs.append((nm, name + '/' + b))
for k, (v, init, cond, post, V, M, T, meth) in K.items():
    two = k == 'two'; B = bodies(v, V, M, T, meth, two); dr = lambda s: re.sub(r'\b%s\b' % v, '(*p)', s)
    if two: helpers.append('func take_two(i int) int { i++; return i }')
    else:
        helpers.append('func take_%s(%s %s) int { %s; return %s }' % (k, v, T, M, V))
        helpers.append('func cp_%s(p *%s) bool { return %s }' % (k, T, dr(cond)))
        if post: helpers.append('func pp_%s(p *%s) { %s }' % (k, T, dr(post)))
    forms = {'std': ('', 'for %s; %s; %s { @BODY@ }' % (init, cond, post), ''), 'noi': (init, 'for ; %s; %s { @BODY@ }' % (cond, post), ''),
             'nop': ('', 'for %s; %s; { @BODY@ }' % (init, cond), post), 'bare': (init, 'for { if !(%s) { break }; @BODY@ }' % cond, post),
             'whl': (init, 'for %s { @BODY@ }' % cond, post),
             'ccl': ('', 'for %s; func() bool { return %s }(); %s { @BODY@ }' % (init, cond, post), '')}
    if post: forms['pcl'] = ('', 'for %s; %s; func() { %s }() { @BODY@ }' % (init, cond, post), '')
    if not two:
        forms['cad'] = ('', 'for %s; cp_%s(&%s); %s { @BODY@ }' % (init, k, v, post), '')
        if post: forms['pad'] = ('', 'for %s; %s; pp_%s(&%s) { @BODY@ }' % (init, cond, k, v), '')
        if post: forms['bad'] = ('', 'for %s; cp_%s(&%s); pp_%s(&%s) { @BODY@ }' % (init, k, v, k, v), '')
    for f, (pre, loop, tail) in forms.items(): add('%s_%s' % (k, f), k, v, T, V, B, pre, loop, tail)
for k, (v, pre, clause, V, M, T, meth) in R.items():
    B = bodies(v, V, M, T, meth, False)
    if k == 'rfld':
        for x in ('shad', 'take', 'store', 'box', 'ifi', 'addr', 'addrm'): B.pop(x, None)
    if k in ('rslw', 'rarr', 'rparr', 'rsl', 'rmap', 'rfn', 'rasg', 'rstr'): helpers.append('func take_%s(%s %s) int { %s++; return int(%s) }' % (k, v, T, v, v))
    elif k != 'rfld': helpers.append('func take_%s(%s %s) int { %s; return %s }' % (k, v, T, M, V))
    use = ' '.join('_ = %s;' % w for w in ('i', 'k') if re.match(r'%s, ' % w, clause))
    add(k, k, v, T, V, B, pre, 'for %s { %s @BODY@ }' % (clause, use), '')
src = '''package main

import (
	"fmt"
	"iter"
	"sync"
)

type N int

func (n N) Get() int { return int(n) }

func (n *N) Inc() { *n++ }

type S struct {
	n int
	a [3]int
}

func (s S) Get() int { s.n += 100; return s.n + s.a[1] }

func (s *S) Inc() { s.n++; s.a[1]++ }

func (s *S) Next() bool { s.n++; s.a[2] += 2; return s.n < 5 }

type Node struct {
	v    int
	next *Node
}

func mk(n int) S { return S{n: n, a: [3]int{n, n, n}} }

func mkp(n int) *S { s := mk(n); return &s }

func list() *Node { return &Node{1, &Node{2, &Node{3, nil}}} }

func nodeV(e *Node) int {
	if e == nil {
		return -5
	}
	return e.v
}

func nodeInc(e *Node) {
	if e != nil {
		e.v += 10
	}
}

func arr0() [3]int { return [3]int{} }

func arr3() [3]int { return [3]int{1, 2, 3} }

func list3() []int { return []int{1, 2, 3} }

func sum(xs []int) (n int) {
	for _, x := range xs {
		n += x
	}
	return
}

func inc0(xs []int) {
	if len(xs) > 0 {
		xs[0]++
	}
}

func map0() map[int]int { return map[int]int{} }

func grow(m map[int]int) map[int]int {
	r := map[int]int{len(m): 1}
	for k := range m {
		r[k] = 1
	}
	return r
}

func ch3() chan int {
	c := make(chan int, 3)
	c <- 1
	c <- 2
	c <- 3
	close(c)
	return c
}

func seq2() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < 3; i++ {
			if !yield(i, i+1) {
				return
			}
		}
	}
}

var never chan int

var _ = sync.OnceFunc

func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

'''
src += '\n\n'.join(helpers) + '\n\n' + '\n'.join(fn)
CH = 200
for c in range(0, len(runs), CH): src += '\nfunc runs%d() {\n' % (c // CH) + ''.join('\trun("%s", %s)\n' % (l, n) for n, l in runs[c:c + CH]) + '}\n'
src += '\nfunc main() {\n' + ''.join('\truns%d()\n' % (c // CH) for c in range(0, len(runs), CH)) + '}\n'
os.makedirs(out, exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo %s\n' % (mod, gov))
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
print(len(runs), 'cases')
