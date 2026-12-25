# gen_smatrix.py OUTDIR SEED FUNCS: random operations on slices, arrays and maps that share storage; after each step what every one of them holds
import io, os, random, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); NA = bool(os.environ.get('NAMEDALL')); mod = os.path.basename(out.rstrip('/\\'))
E = {  # element type: (Go type, value from an int, show, mutate an element in place)
 'int': ('int', lambda n: str(n), None), 'byte': ('byte', lambda n: str(n % 200), None), 'str': ('string', lambda n: '"s%d"' % n, None),
 'st': ('S', lambda n: 'S{%d, [2]int{%d, 1}}' % (n, n + 1), '.A[1]++'), 'arr': ('[2]int', lambda n: '[2]int{%d, %d}' % (n, n + 1), '[1]++'), 'any': ('any', lambda n: ['any(%d)', 'any("a%d")', 'any([2]int{%d, 0})', 'any(S{%d, [2]int{}})'][n % 4] % n, None),
 'i32': ('int32', lambda n: str(n), None), 'my': ('My', lambda n: 'My(%d)' % n, None), 'bs': ('[]int', lambda n: '[]int{%d, %d}' % (n, n), '[0]++'), 'f': ('float64', lambda n: '%d.5' % n, None), 'pt': ('*int', lambda n: 'ptr(%d)' % n, None),
}
fn = []
for f in range(nf):
    ek = R.choice(list(E)); T, val, mut = E[ek]; L = []; vs = ['a', 'b', 'c']; n0 = R.randint(3, 7); v = lambda: val(R.randint(0, 99))
    named = NA or R.random() < .3; ST = 'L' + ek if named else '[]' + T; AT = 'X' + ek if NA else '[3]' + T; MT = 'M' + ek if NA else 'map[int]' + T
    L.append('\tr := make([]%s, %d, %d)' % (T, n0, n0 + R.randint(0, 3)))
    L += ['\tfor i := range r { r[i] = %s }' % ({'int': 'i', 'byte': 'byte(i)', 'str': 'fmt.Sprint(i)', 'st': 'S{i, [2]int{i, i}}', 'arr': '[2]int{i, -i}', 'any': 'i', 'i32': 'int32(i)', 'my': 'My(i)', 'bs': '[]int{i, -i}', 'f': 'float64(i) / 2', 'pt': 'ptr(i)'}[ek])]
    L.append('\tvar a, b, c %s = r, r[1:3], nil' % ST); L.append('\tvar x %s; var m = %s{}; var e %s' % (AT, MT, T)); L.append('\t_, _, _ = x, m, e')
    for s in range(R.randint(10, 24)):
        a, b = R.choice(vs), R.choice(vs); i, j, k = sorted(R.randint(0, 6) for _ in range(3)); o = R.randrange(34); g = lambda c, t: '\tif %s { %s }' % (c, t)
        if o < 4: t = '%s = append(%s, %s)' % (a, b, ', '.join(v() for _ in range(R.randint(1, 4))))
        elif o < 6: t = '%s = append(%s, %s...)' % (a, b, R.choice(vs))
        elif o < 9: t = g('len(%s) >= %d' % (b, j), '%s = %s[%d:%d]' % (a, b, i, j))
        elif o < 11: t = g('cap(%s) >= %d' % (b, k), '%s = %s[%d:%d:%d]' % (a, b, i, j, k))
        elif o < 13: t = g('cap(%s) >= %d' % (b, j), '%s = %s[%d:%d]' % (a, b, i, j))
        elif o < 14: t = 'o("copy", copy(%s, %s))' % (a, b)
        elif o < 15: t = g('len(%s) > %d' % (b, i), 'o("copy", copy(%s, %s[%d:]))' % (a, b, i))
        elif o < 18: t = g('len(%s) > %d' % (a, i), '%s[%d] = %s' % (a, i, v()))
        elif o < 19: t = g('len(%s) > %d && len(%s) > %d' % (a, j, b, i), '%s[%d], %s[%d] = %s[%d], %s[%d]' % (a, j, b, i, b, i, a, j))
        elif o < 20: t = g('len(%s) >= %d' % (a, j), '%s = append(%s[:%d], %s[%d:]...)' % (a, a, i, a, j))
        elif o < 21: t = g('len(%s) >= %d' % (a, i), '%s = slices.Insert(%s, %d, %s)' % (a, a, i, ', '.join(v() for _ in range(R.randint(1, 3)))))
        elif o < 22: t = g('len(%s) >= %d' % (a, j), '%s = slices.Delete(%s, %d, %d)' % (a, a, i, j))
        elif o < 23: t = R.choice(['%s = slices.Clip(%s)' % (a, a), '%s = slices.Clone(%s)' % (a, b), '%s = slices.Grow(%s, %d); %s = %s[:len(%s):len(%s)]' % (a, a, j, a, a, a, a), 'slices.Reverse(%s)' % a])
        elif o < 24: t = g('len(%s) >= 3' % b, 'x = [3]%s(%s)' % (T, b))
        elif o < 25: t = g('len(%s) >= 3' % b, 'p := (*[3]%s)(%s); p[%d] = %s; x = *p' % (T, b, R.randint(0, 2), v()))
        elif o < 26: t = '%s = x[%d:%d]' % (a, min(i, 3), max(min(i, 3), min(j, 3)))
        elif o < 27: t = 'y := x; y[%d] = %s; x, y = y, x; o("y", y)' % (R.randint(0, 2), v())
        elif o < 28: t = g('len(%s) > %d' % (a, i), 'm[%d] = %s[%d]' % (j, a, i))
        elif o < 29: t = g('len(%s) > %d' % (a, i), '%s[%d] = m[%d]' % (a, i, j))
        elif o < 30: t = R.choice(['clear(%s)' % a, 'delete(m, %d)' % j, 'clear(m)', 'for k := range m { if k > %d { delete(m, k) } }' % i])
        elif o < 31: t = 'for i, w := range %s { e = w; if i == %d { %s = append(%s, w); break } }' % (b, i, a, a)
        elif o < 32: t = 'for i := range %s { if i > 0 { %s[i-1] = %s[i] } }' % (a, a, a)
        elif o < 33 and mut: t = g('len(%s) > %d' % (a, i), '%s[%d]%s; e = %s[%d]; %s' % (a, i, mut, a, i, 'x[1]%s' % mut if ek != 'bs' else 'e = nil'))
        elif mut: t = g('len(%s) > %d' % (a, i), 'e = %s[%d]; q := &%s[%d]; (*q)%s' % (a, i, a, i, mut))
        else: t = g('len(%s) > %d' % (a, i), 'q := &%s[%d]; %s = append(%s, %s); *q = %s' % (a, i, a, a, v(), v()))
        L.append(t if t.startswith('\t') else '\t{ %s }' % t if ':=' in t and not t.startswith('for') else '\t' + t)
        L.append('\to("%d", len(a), cap(a), a, len(b), cap(b), b, len(c), cap(c), c, x, m, e)' % s)
    fn.append('func f%d(o func(string, ...any)) {\n%s\n}' % (f, '\n'.join(L)))
src = 'package main\n\nimport (\n\t"fmt"\n\t"slices"\n)\n\ntype S struct {\n\tN int\n\tA [2]int\n}\n\ntype My int32\n\n' + ''.join('type L%s []%s\n\ntype X%s [3]%s\n\ntype M%s map[int]%s\n\n' % (k, t[0], k, t[0], k, t[0]) for k, t in E.items()) + '''func ptr(n int) *int { return &n }

func show(v any) any {
	switch v := v.(type) {
	case *int:
		if v == nil {
			return "nil"
		}
		return *v
	case []*int:
		return ptrs(v)
	case Lpt:
		return ptrs(v)
	case [3]*int:
		return ptrs(v[:])
	case Xpt:
		return ptrs(v[:])
	case Mpt:
		return show(map[int]*int(v))
	case map[int]*int:
		r := map[int]any{}
		for k, p := range v {
			r[k] = show(p)
		}
		return r
	}
	return fmt.Sprintf("%#v", v)
}

func ptrs(v []*int) any {
	r := make([]any, len(v))
	for i, p := range v {
		r[i] = show(p)
	}
	return r
}

func run(n int, f func(func(string, ...any))) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic:", r)
		}
	}()
	f(func(s string, vs ...any) {
		fmt.Print(n, ".", s)
		for _, v := range vs {
			fmt.Print(" ", show(v))
		}
		fmt.Println()
	})
}

''' + '\n\n'.join(fn) + '\n\nfunc main() {\n' + ''.join('\trun(%d, f%d)\n' % (i, i) for i in range(nf)) + '}\n'
os.makedirs(out, exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src); print(nf, 'functions')
