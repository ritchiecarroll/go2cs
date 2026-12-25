# gen_amatrix.py OUTDIR SEED CASES: calls: variadic and plain, through every kind of callee and argument, with stores through the parameter seen (or not) by the caller
import io, os, random, re, subprocess, sys
out, seed, nc = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
E = {'dstr': ('Str', ['"a"', 's2', '"xy"'], 'x + "!"'), 'dbool': ('Bl', ['true', 'false', 'n > 2'], '!x'), 'i64': ('int64', ['1', '1<<40', 'int64(n)'], 'x + 1'), 'dur': ('Dur', ['5', 'Dur(n)', '1500'], 'x * 2'), 'rune': ('rune', ["'a'", '66', 'rune(n)'], 'x + 1'), 'cpl': ('complex64', ['1', '2i', '1+1i'], 'x * 2'), 'int': ('int', ['1', 'n', 'n+1', '-3'], 'x + 100'), 'str': ('string', ['"a"', 's', 's+"b"'], 'x + "!"'), 'byte': ('byte', ["'c'", '7', 'byte(n)'], 'x + 1'), 'any': ('any', ['1', '"z"', 'nil', 'n', 'st', '&st', '[]int{n}'], '[2]any{x, 0}'), 'st': ('St', ['St{1, "x"}', 'st', 'St{}'], 'St{x.A + 100, x.B + "!"}'),
 'arr': ('[2]int', ['[2]int{1, 2}', 'ar', '[2]int{n}'], '[2]int{x[1], 99}'), 'ptr': ('*St', ['&st', 'nil', '&St{5, "p"}', 'ps'], '&St{77, "new"}'), 'err': ('error', ['nil', 'E1', 'MyE(n)'], 'fmt.Errorf("w %v", x)'), 'fn': ('func(int) int', ['twice', 'nil', 'func(a int) int { return a + n }'], 'twice'), 'my': ('My', ['3', 'My(n)', 'my'], 'x * 2'),
 'sl': ('[]int', ['nil', '[]int{n, 1}', 'is'], 'append(x, 9)'), 'mp': ('map[string]int', ['nil', 'map[string]int{"k": n}'], 'map[string]int{"new": 1}'), 'flt': ('float64', ['1.5', 'float64(n)', '2'], 'x / 2'), 'ifc': ('fmt.Stringer', ['My(4)', 'nil', 'St{2, "i"}'], 'My(8)')}
SHOW = {'fn': 'len(%s)', 'ptr': 'ders(%s)'}
def show(k, v): return SHOW[k] % v if k in SHOW else v
funcs, cases = [], []
for i in range(nc):
    k = R.choice(list(E)); T, V, nw = E[k]; vv = lambda n=1: ', '.join(R.choice(V) for _ in range(n)); L = []; named = R.random() < .25; ST = 'L' + k if named else '[]' + T
    lead = R.choice(['', '', 'p int, ', 'p string, ']); lead_a = {'': '', 'p int, ': R.choice(['n, ', '4, ']), 'p string, ': R.choice(['s, ', '"q", '])}[lead]; lp = lead.split()[0] + ', ' if lead else ''
    body = ['r := %so("in", %s%s)' % ('', '' if False else 'len(v), v == nil, ', show(k, 'v'))]
    if R.random() < .8: body.append('for i, x := range v { if i%%2 == 0 { v[i] = %s } }' % nw)
    if R.random() < .4: body.append('v = append(v, %s)' % vv())
    if R.random() < .3: body.append('if len(v) > 1 { v[0], v[1] = v[1], v[0] }')
    if R.random() < .25: body.append('v = v[:len(v):len(v)]')
    ret = R.choice(['v', 'v', 'append(v, v...)', '[]%s(v)' % T, 'nil']); kind = R.randrange(9); nm = 'c%d' % i
    fdecl = '(%sv ...%s) []%s {\n\t%s\n\t_ = r\n\treturn %s\n}' % (lead, T, T, '\n\t'.join(body), ret); pre = ''
    if kind == 0: pre = 'func %sf%s' % (nm, fdecl); callee = nm + 'f'
    elif kind == 1: pre = 'type %sT struct{ N int }\n\nfunc (t %sT) M%s' % (nm, nm, fdecl); callee = R.choice(['%sT{1}.M' % nm, 'tv.M', 'mv', 'tp.M']); L += ['tv := %sT{2}' % nm, 'tp := &tv', 'mv := tv.M', '_, _, _ = tv, tp, mv']
    elif kind == 2: pre = 'type %sT struct{ N int }\n\nfunc (t *%sT) M%s' % (nm, nm, fdecl); callee = R.choice(['tv.M', 'mv', 'tp.M', '(&%sT{3}).M' % nm]); L += ['tv := %sT{2}' % nm, 'tp := &tv', 'mv := tp.M', '_, _, _ = tv, tp, mv']
    elif kind == 3: callee = 'lf'; L.append('lf := func' + fdecl)
    elif kind == 4: pre = 'func %sf[T any](%sv ...T) []T {\n\tr := o("in", len(v), v == nil)\n\t_ = r\n\tif len(v) > 1 { v[0], v[1] = v[1], v[0] }\n\treturn %s\n}' % (nm, lead, R.choice(['v', 'append(v, v...)', 'nil'])); callee = nm + 'f[%s]' % T
    elif kind == 5: pre = 'type %sI interface{ M(%sv ...%s) []%s }\n\ntype %sT struct{}\n\nfunc (t %sT) M%s' % (nm, lead, T, T, nm, nm, fdecl); callee = 'iv.M'; L.append('var iv %sI = %sT{}' % (nm, nm))
    elif kind == 6: pre = 'func %sg%s\n\nfunc %sf(%sv ...%s) []%s { return %sg(%s%s) }' % (nm, fdecl, nm, lead, T, T, nm, lp, R.choice(['v...', 'v[len(v)/2:]...', 'append(v, v...)...'])); callee = nm + 'f'
    elif kind == 7: pre = 'type %sF func(%sv ...%s) []%s\n\nfunc %sf%s' % (nm, lead, T, T, nm, fdecl); callee = R.choice(['fv', 'fs[0]', 'fm["f"]', 'fx.F']); L += ['var fv %sF = %sf' % (nm, nm), 'fs := []%sF{fv}' % nm, 'fm := map[string]%sF{"f": fv}' % nm, 'fx := struct{ F %sF }{fv}' % nm, '_, _, _, _ = fv, fs, fm, fx']
    else: pre = 'type %sB struct{ N int }\n\nfunc (t *%sB) M%s\n\ntype %sT struct{ *%sB }' % (nm, nm, fdecl, nm, nm); callee = R.choice(['tv.M', 'mv']); L += ['tv := %sT{&%sB{1}}' % (nm, nm), 'mv := tv.M', '_, _ = tv, mv']
    L.append('a := make(%s, 0, 5)' % ST); L.append('a = append(a, %s)' % vv(R.randint(1, 3))); L.append('var z %s; e := %s{}; _, _ = z, e' % (ST, ST))
    for j in range(R.randint(3, 6)):
        arg = R.choice(['a...', 'a...', 'a[1:]...', 'z...', 'e...', 'nil...', '', vv(1), vv(2), vv(3), '[]%s{%s}...' % (T, vv(2)), 'a[:1]...', 'a[:0]...'])
        la = lead_a if arg else lead_a.rstrip(', '); c = '%s(%s%s)' % (callee, la, arg); r = R.random()
        if os.environ.get('DEFER'): r = .3 if r < .15 else .65 if r < .6 else .8 if r < .95 else .95
        if r < .6: L.append('{ r := %s; o(%d, r == nil, len(r), %s); if len(r) > 0 { r[0] = %s }; o("a", len(a), %s, %s) }' % (c, j, show(k, 'r'), R.choice(V), show(k, 'a'), show(k, 'a[:cap(a)]')))
        elif r < .75: L.append('func() { defer %s; a[0] = %s; o("d") }()' % (c, R.choice(V))); L.append('o("a", len(a), %s)' % show(k, 'a'))
        elif r < .85: L.append('func() { done := make(chan bool); go func() { %s; done <- true }(); <-done; o("a", %s) }()' % (c, show(k, 'a')))
        else: L.append('o(%d, len(%s), %s)' % (j, c, show(k, c)))
    funcs.append((pre + '\n\n' if pre else '') + 'func %s() {\n\tvar s2 Str = "s2"\n\t_ = s2\n\tn, s, st, ar, my, is := 3, "s", St{9, "st"}, [2]int{7, 8}, My(6), []int{4}\n\tps := &St{8, "ps"}\n\t_, _, _, _, _, _, _ = n, s, st, ar, my, is, ps\n\t%s\n}' % (nm, '\n\t'.join(L))); cases.append(i)
SRC = '''package main

import (
	"errors"
	"fmt"
	"regexp"
)

type St struct {
	A int
	B string
}

func (s St) String() string { return fmt.Sprint("St", s.A, s.B) }

type My int

type Str string

type Bl bool

type Dur int64

func (m My) String() string { return fmt.Sprintf("My%d", int(m)) }

type MyE int

func (m MyE) Error() string { return fmt.Sprintf("MyE%d", int(m)) }

var E1 = errors.New("e1")

''' + '\n\n'.join('type L%s []%s' % (k, E[k][0]) for k in E) + '''

func twice(a int) int { return a * 2 }

func ders(p []*St) string {
	s := ""
	for _, x := range p {
		if x == nil {
			s += "nil "
		} else {
			s += fmt.Sprint(*x, " ")
		}
	}
	return s
}

var addr = regexp.MustCompile("0x[0-9a-f]+")

var cur int

func o(k any, vs ...any) int {
	fmt.Println(cur, k, addr.ReplaceAllString(fmt.Sprintf("%v", vs), "PTR"))
	return len(vs)
}

func run(n int, f func()) {
	cur = n
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic:", r)
		}
	}()
	f()
}

'''
fn = list(zip(cases, funcs))
def write(fns):
    src = SRC + '\n\n'.join(f for _, f in fns) + '\n\nfunc main() {\n' + ''.join('\trun(%d, c%d)\n' % (i, i) for i, _ in fns) + '}\n'
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(12):
    write(fn); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    if rnd == 0: print(len(lines), 'lines refused:', '\n'.join(sorted({re.sub(r'.*\d+: ', '', l)[:110] for l in e.split('\n') if 'main.go' in l})[:12]))
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'(?:func|type) (?:\(\w+ \*?)?c(\d+)', l); cur = int(m.group(1)) if m else cur; own[i] = cur
    bad = {own[i] for i in lines}; fn = [(i, f) for i, f in fn if i not in bad]
print(len(fn), 'cases after', rnd + 1, 'rounds', e[:200] if lines else '')
