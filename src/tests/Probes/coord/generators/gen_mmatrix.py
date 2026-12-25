# gen_mmatrix.py OUTDIR SEED FUNCS: random operations on maps of many key and value types; what they hold after each step
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
K = {  # key type: (Go type, values)
 'int': ('int', ['0', '1', '2', '-3', 'n0', 'n1+1']), 'str': ('string', ['""', '"a"', '"b"', '"a"+"b"', 's0', 's0[:1]']), 'st': ('KS', ['KS{}', 'KS{1, "x"}', 'KS{A: 1}', 'KS{S: "x"}', 'ks']), 'arr': ('[2]int', ['[2]int{}', '[2]int{1, 2}', 'ka', '[2]int{n0, 2}']),
 'any': ('any', ['1', 'int8(1)', '1.0', '"1"', 'nil', 'true', '[2]int{1, 2}', 'KS{1, "x"}', 'My(1)', "'1'", 'n0', 'pn', 'ka', '1i', 'uint(1)', 'struct{ X int }{1}']), 'flt': ('float64', ['0', '1', '1.5', '2.5', '-1.5', 'negz', 'inf']), 'bool': ('bool', ['true', 'false', 'n0 > 0']),
 'my': ('My', ['0', '1', 'My(n1)', '-1']), 'ptr': ('*int', ['pn', 'nil', 'pn']), 'ifc': ('fmt.Stringer', ['My(1)', 'My(2)', 'KS{1, "x"}', 'nil']), 'cpl': ('complex128', ['0', '1i', '2+1i', 'complex(negz, 0)']), 'run': ('rune', ["'a'", "'b'", '0', "'a'+1"]),
 'nst': ('KN', ['KN{}', 'KN{K: KS{1, "x"}}', 'KN{I: 1}', 'KN{I: "x"}', 'KN{A: [2]string{"p", "q"}}']), 'chn': ('chan int', ['ch', 'nil', 'ch']), 'err': ('error', ['E1', 'E2', 'nil', 'E1']),
}
V = {  # value type: (Go type, values, operations on m[k])
 'int': ('int', ['5', 'n1', '-7'], ['%s++', '%s += 3', '%s *= 2', '%s -= n0', '%s <<= 1']), 'str': ('string', ['"v"', 's0'], ['%s += "+"']), 'sl': ('[]int', ['[]int{1}', 'nil', 'sl'], ['%s = append(%s, 9)', '%s = append(%s, n0, n1)', '%s = %s[:len(%s)/2]']),
 'st': ('KS', ['KS{7, "y"}', 'ks'], ['o("f", %s.A, %s.S)']), 'mp': ('map[string]int', ['map[string]int{"i": 1}', 'nil', 'mi'], ['if %s != nil { %s["j"]++ }', 'delete(%s, "i")', 'o("l", len(%s))', '%s["w"] = 4']), 'any': ('any', ['1', '"z"', 'nil', '[]int{1}', 'KS{2, "a"}'], ['switch v := %s.(type) { case int: o("int", v); case string: o("str", v); case nil: o("nil"); default: o("other", v) }']),
 'ptr': ('*KS', ['&KS{8, "p"}', '&ks', 'nil'], ['if %s != nil { %s.A++ }', 'if p := %s; p != nil { p.S += "!" }']), 'arr': ('[2]int', ['[2]int{1, 2}', 'ka'], ['o("e", %s[1])', 'c := %s; c[0] = 99; o("c", c)']), 'fn': ('func() int', ['func() int { return 3 }', 'func() int { n0++; return n0 }'], ['if %s != nil { o("r", %s()) }']),
 'flt': ('float64', ['1.5', 'nan', '2'], ['%s += 0.25', '%s /= 2']), 'mk': ('map[KS][]int', ['map[KS][]int{ks: {1}}', '{}'], ['if %s != nil { %s[ks] = append(%s[ks], 1) }', 'o("n", len(%s[ks]))']), 'my': ('My', ['3', 'My(n0)'], ['%s++', 'o("g", %s.String())']), 'bool': ('bool', ['true'], ['%s = !%s', 'if %s { o("yes") }']),
}
fn = []
for f in range(nf):
    k, v = R.choice(list(K)), R.choice(list(V)); KT, KV = K[k]; VT, VV, OPS = V[v]; named = R.random() < .3; MT = 'map[%s]%s' % (KT, VT); T = 'Mt%d' % f if named else MT
    kv = lambda: R.choice(KV); vv = lambda: R.choice([x for x in VV if x != '{}']); L = []
    uniq = []; [uniq.append(x) for x in R.sample(KV, min(len(KV), R.randint(0, 3))) if x not in uniq]
    if k in ('any', 'ifc', 'err', 'ptr', 'chn'): L.append('m := %s{}' % T); L += ['m[%s] = %s' % (x, vv()) for x in uniq]
    else: L.append('m := %s{}' % T); L += ['m[%s] = %s' % (x, vv()) for x in uniq]
    L += ['var z %s' % T, 'm2 := m', 'h := struct{ M %s; N int }{m, 1}' % T, '_, _, _ = z, m2, h']
    for s in range(R.randint(8, 18)):
        x = R.choice(['m', 'm', 'm', 'm2', 'h.M', 'z']); a = '%s[%s]' % (x, kv()); r = R.random()
        if x == 'z' and r < .5: L.append('if z == nil { z = %s{} }' % T) if R.random() < .7 else None
        if r < .28: t = '%s = %s' % (a, vv())
        elif r < .5: op = R.choice(OPS); t = op.replace('%s', a)
        elif r < .6: t = 'if v, ok := %s; ok { o("ok", v) } else { o("no", v) }' % a
        elif r < .68: t = 'delete(%s, %s)' % (x, kv())
        elif r < .73: t = '_, ok := %s; o("has", ok)' % a
        elif r < .77: t = 'z = maps.Clone(%s)' % x
        elif r < .80: t = 'n := 0; for range %s { n++ }; o("n", n)' % x
        elif r < .84: t = 'n := 0; for kk, vv := range %s { n += len(fmt.Sprint(kk, vv)); delete(%s, kk) }; o("n", n > 0)' % (x, x) if v not in ('fn', 'ptr') and k not in ('ptr', 'chn', 'ifc') else 'clear(%s)' % x
        elif r < .87: t = 'if %s == nil { %s = %s{} }' % (x, x, T)
        elif r < .90: t = '%s, %s = %s, %s' % (a, '%s[%s]' % (x, kv()), '%s[%s]' % (x, kv()), a)
        elif r < .93: t = 'x := any(%s); _, ok := x.(%s); o("is", ok)' % (x, MT)
        elif r < .96 and k == 'any': t = 'func() { defer func() { o("rec", fmt.Sprint(recover())) }(); %s = %s }()' % ('m[%s]' % R.choice(['[]int{1}', 'map[int]int{}', 'func() {}', 'struct{ F []int }{}', '[1]any{[]int{}}']), vv())
        else: t = 'func() { defer func() { o("rec", fmt.Sprint(recover())) }(); var q %s; o("len", len(q)); q[%s] = %s }()' % (T, kv(), vv())
        L.append('{ %s }' % t if ':=' in t and not t.startswith(('for', 'if', 'func', 'switch')) else t)
        L.append('o("%d", len(m), m, len(z), z, len(h.M))' % s)
    fn.append(('type Mt%d %s\n\n' % (f, MT) if named else '') + 'func f%d(o func(string, ...any)) {\n\tn0, n1, s0, ks, ka, sl, mi := 1, 2, "ab", KS{1, "x"}, [2]int{1, 2}, []int{4, 5}, map[string]int{"i": 7}\n\tpn, pm, ch := &n0, &n1, make(chan int)\n\tnan, negz, inf := math.NaN(), math.Copysign(0, -1), math.Inf(1)\n\t_, _, _, _, _, _, _, _, _, _, _, _, _ = n0, n1, s0, ks, ka, sl, mi, pn, pm, ch, nan, negz, inf\n\t%s\n}' % (f, '\n\t'.join(L)))
SRC = '''package main

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
)

type KS struct {
	A int
	S string
}

func (k KS) String() string { return fmt.Sprint("KS", k.A, k.S) }

type KN struct {
	K KS
	I any
	A [2]string
}

type My int

func (m My) String() string { return fmt.Sprintf("My%d", int(m)) }

var E1, E2 = errors.New("e1"), errors.New("e2")

var addr = regexp.MustCompile("0x[0-9a-f]+")

func run(n int, f func(func(string, ...any))) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic:", addr.ReplaceAllString(fmt.Sprint(r), "PTR"))
		}
	}()
	f(func(s string, vs ...any) {
		fmt.Println(n, s, addr.ReplaceAllString(fmt.Sprintf("%v", vs), "PTR"))
	})
}

var _ = maps.Clone[map[int]int]

'''
def write(fns):
    ks = [int(re.search(r'func f(\d+)\(', f).group(1)) for f in fns]; src = SRC + '\n\n'.join(fns) + '\n\nfunc main() {\n' + ''.join('\trun(%d, f%d)\n' % (i, i) for i in ks) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(9):
    write(fn); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True).stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:90] for l in e.split('\n') if 'main.go' in l})[:8]))
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func f(\d+)\(', l); cur = m.group(1) if m else cur; own[i] = cur
    bad = {own[i] for i in lines}; fn = [f for f in fn if re.search(r'func f(\d+)\(', f).group(1) not in bad]
print(len(fn), 'functions after', rnd + 1, 'rounds')
