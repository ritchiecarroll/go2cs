#!/usr/bin/env python3
"""initlate.py <first> <count>: package variables of 50 kinds among initializers that run code, read through an interface method
before, between and after (issue 105, the other direction). Each read is a line of its own, `reader variable = value`, and a panic
in it is caught, so two versions compare read by read (initlatecmp.py). Writes inl<seed> to the folder OUT names."""
import os, random, sys
# kind: (declaration, expression that shows it, needs a numbered variable of these kinds)
K = {'int': ('= {n}', '{}'), 'zint': (' int', '{}'), 'str': ('= "t{n}"', '{}+"|"'), 'arr': ('= [3]int{{{n}, 2, 3}}', '{}'), 'zarr': (' [3]int', '{}'), 'arr2': ('= [2][2]string{{{{"a"}}, {{"", "b"}}}}', '{}'), 'zarr2': (' [2][2]string', '{}'), 'zst': (' S', '{}'), 'st': ('= S{{N: {n}, A: [2]int{{1, {n}}}}}', '{}'), 'znam': (' Nam', '{}'),
 'cpy': ('= @A', '{}'), 'cpyst': ('= @S', '{}'), 'cpyaa': ('= @G', '{}'), 'cpyn': ('= @N', 'fmt.Sprint({0}, {0}.Sum())'), 'cpyi': ('= @I', '{}'), 'el': ('= @A[1]', '{}'), 'fld': ('= @S.A', '{}'), 'fldn': ('= @S.N', '{}'), 'cnv': ('= [2]int(@N)', '{}'), 'cnv2': ('= Nam(@S.A)', '{}'), 'arrof': ('= [2][3]int{{@A, {{1}}}}', '{}'), 'arrof0': ('= [1][3]int{{@A}}', '{}'), 'stof': ('= T{{In: @S}}', '{}'), 'stmix': ('= T{{In: @S, M: 4}}', '{}'), 'arrn': ('= [3]int{{@I}}', '{}'), 'arrnm': ('= [3]int{{@I, 7}}', '{}'),
 'addr': ('= &@A', '{}[1]'), 'addrs': ('= &@S', '{}.A'), 'addrf': ('= &@S.A', '{}[0]'), 'adrn': ('= &@I', '*{}'), 'ptrs': ('= []*S{{&@S}}', '{}[0].A'), 'ifp': (' Summer = &@N', '{}.Sum()'), 'ifv': (' any = @A', '{}'), 'ifz': (' any = [2]int{{}}', '{}'), 'sliof': ('= @A[:]', 'len({})'), 'slf': ('= []int{{@I, 2}}', '{}'), 'sl': ('= []int{{1, {n}}}', '{}'), 'mp': ('= map[string]int{{"k": {n}}}', 'len({})'), 'mk': ('= make([]int, 2)', 'len({})'), 'mkm': ('= make(map[int]int)', '{} == nil'), 'nw': ('= new([2]int)', '{} == nil'), 'nws': ('= &S{{N: {n}}}', '{}.A'), 'rex': ('= regexp.MustCompile("x{n}")', '{} == nil'), 'er': ('= errors.New("e{n}")', '{} == nil'), 'er2': ('= fmt.Errorf("e{n}")', '{} == nil'), 'fn': ('= func() int {{ return @I }}', '{} == nil'), 'byt': ('= []byte("b{n}")', 'string({})'), 'bx': ('= Box[[2]int]{{V: @N}}', '{}'), 'zbx': (' Box[int]', '{}'), 'gen': ('= id(@A)', '{}'), 'pureA': ('= mkA({n})', '{}'), 'pureS': ('= mkS({n})', '{}'), 'zmu': (' sync.Mutex', '{0}.TryLock() && func() bool {{ {0}.Unlock(); return true }}()'), 'atm': (' atomic.Int64', '{}.Load()'), 'cst': ('= K{n}', '{}')}
CLS = {'A': ['arr', 'zarr', 'cpy', 'arrn', 'arrnm', 'gen', 'pureA'], 'S': ['zst', 'st', 'cpyst', 'pureS'], 'G': ['arr2', 'zarr2', 'cpyaa'], 'N': ['znam', 'cpyn', 'cnv2'], 'I': ['int', 'zint', 'cpyi', 'el', 'fldn']}
COMMON = '''type S struct {
	N int
	A [2]int
}
type T struct {
	In S
	M  int
}
type Nam [2]int
type Box[E any] struct {
	V E
	W [2]E
}
type Summer interface{ Sum() int }
type Doer interface{ Do() int }

const (
	K0 = iota
	K1
	K2
	K3
	K4
	K5
	K6
	K7
	K8
	K9
)

func (n Nam) Sum() int         { return n[0] + n[1] }
func id[E any](x E) E          { return x }
func mkA(n int) [3]int         { return [3]int{n, n} }
func mkS(n int) S              { return S{A: [2]int{n, n}} }
func run(d Doer) int           { return d.Do() }
func say(who, name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(who, name, "= PANIC")
		}
	}()
	fmt.Println(who, name, "=", f())
}
func wait(f func() int) int {
	d := make(chan int)
	go func() { d <- f() }()
	return <-d
}
'''
def package(r, name, n, ext):
    files = [[] for _ in range(r.choice([1, 1, 2, 3]))]; vs = []; shows = []
    def put(s): files[r.randrange(len(files))].append(s)
    def pick(c, i):
        o = [v for v, k in vs if k in CLS[c]]
        return r.choice(o) if o else {'A': '[3]int{}', 'S': '(S{})', 'G': '[2][2]string{}', 'N': '(Nam{})', 'I': '3'}[c]
    w = r.randrange(0, 4); readers = 0; out = []
    for i in range(n):
        if i == w: out.append((f'w{i}', f'var w{i} = wait(func() int {{ return {i} }})', None)); continue
        if r.random() < .22:
            out.append((f'r{i}', f'var r{i} = run(rd{{"{name}.r{i}"}})', None)); continue
        if r.random() < .06: out.append((f'o{i}', f'var o{i} = run(wr{{{i}}})', None)); continue
        k = r.choice(list(K)); d, sh = K[k]; v = f'{k}{i}'; d = d.format(n=r.randrange(10)); bad = False
        while '@' in d:
            j = d.index('@'); c = d[j + 1]; x = pick(c, i)
            if x[0] in '[(3' and ('&@' in d or ('[1]' in d or '[:]' in d)): bad = True; break
            d = d[:j] + x + d[j + 2:]
        if bad: continue
        if ext and k in ('int', 'zint') and r.random() < .6: d = '= ' + r.choice(ext)
        vs.append((v, k)); out.append((v, f'var {v} {d.strip()}' if d.startswith('=') else f'var {v}{d}', sh.format(v)))
    if not any(o[0].startswith('w') and o[2] is None for o in out): out.insert(0, ('w', 'var w = wait(func() int { return 1 })', None))
    shows = [(v, s) for v, _, s in out if s]
    keep = r.random() < .6  # text order, or shuffled
    texts = [t for _, t, _ in out]
    for t in texts: put(t)
    if not keep:
        for f in files: r.shuffle(f)
    rd = 'type rd struct{ who string }\n\nfunc (x rd) Do() int {\n' + ''.join(f'\tsay(x.who, "{v}", func() any {{ return {s} }})\n' for v, s in shows) + '\treturn 1\n}\n'
    wa = [v for v, k in vs if k in CLS['A'] and k != 'gen']; ws = [v for v, k in vs if k in CLS['S']]
    wr = 'type wr struct{ n int }\n\nfunc (x wr) Do() int {\n\tsay("write", fmt.Sprint(x.n), func() any {\n' + ''.join(f'\t\t{v}[1] += 10\n' for v in r.sample(wa, min(2, len(wa)))) + ''.join(f'\t\t{v}.A[0] += 20\n' for v in r.sample(ws, min(2, len(ws)))) + '\t\treturn "done"\n\t})\n\treturn 1\n}\n'
    return files, shows, rd + '\n' + wr, [v for v, k in vs if k in CLS['I']], [v for v, k in vs if k in CLS['A']]
IMP = 'import (\n\t"errors"\n\t"fmt"\n\t"regexp"\n\t"sync"\n\t"sync/atomic"\n%s)\n\nvar _ = errors.New\nvar _ = fmt.Sprint\nvar _ = regexp.Compile\nvar _ sync.Mutex\nvar _ atomic.Int64\n\n'
for seed in range(int(sys.argv[1]), int(sys.argv[1]) + int(sys.argv[2])):
    r = random.Random(seed); n = f'inl{seed}'; d = os.path.join(os.environ['OUT'], n); os.makedirs(d + '/lib', exist_ok=True)
    open(d + '/go.mod', 'w').write(f'module {n}\n\ngo 1.24\n')
    f, sh, m, ints, arrs = package(r, 'lib', r.randrange(6, 16), [])
    exp = ''.join(f'func Get{i}() int {{ return {v} }}\n\nvar V{i} = {v}\n\nfunc P{i}() *int {{ return &{v} }}\n\n' for i, v in enumerate(ints[:3])) + ''.join(f'func Arr{i}() [3]int {{ return {v} }}\n\n' for i, v in enumerate(arrs[:2]))
    for k, t in enumerate(f): open(f'{d}/lib/f{k}.go', 'w').write('package lib\n\n' + IMP % '' + '\n'.join(t) + '\n')
    open(d + '/lib/z.go', 'w').write('package lib\n\n' + IMP % '' + COMMON + '\n' + m + '\n' + exp + 'func Show() { run(rd{"lib.main"}) }\n')
    ext = [x for i in range(len(ints[:3])) for x in (f'lib.Get{i}()', f'lib.V{i}', f'*lib.P{i}()')] + [f'lib.Arr{i}()[1]' for i in range(len(arrs[:2]))]
    f, sh, m, _, _ = package(r, 'main', r.randrange(8, 22), ext)
    for k, t in enumerate(f): open(f'{d}/f{k}.go', 'w').write('package main\n\n' + IMP % f'\n\t"{n}/lib"\n' + 'var _ = lib.Show\n\n' + '\n'.join(t) + '\n')
    open(d + '/z.go', 'w').write('package main\n\n' + IMP % f'\n\t"{n}/lib"\n' + COMMON + '\n' + m + '\nfunc main() {\n\tlib.Show()\n\trun(rd{"main.main"})\n}\n')
