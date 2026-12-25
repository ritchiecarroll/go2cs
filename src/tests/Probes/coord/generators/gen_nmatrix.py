# gen_nmatrix.py OUTDIR [SKIPFILE]   every awkward name in every position; one package per position, one function per name. SKIPFILE: lines "position name" left out
import io, os, re, subprocess, sys
out = sys.argv[1]; mod = os.path.basename(out.rstrip('/\\')); skip = set()
if len(sys.argv) > 2 and os.path.exists(sys.argv[2]): skip = {tuple(l.split()) for l in open(sys.argv[2], encoding='utf-8') if l.strip()}
CS = '''abstract as base bool byte catch char checked class decimal delegate do double enum event explicit extern false finally fixed float foreach implicit in int internal is lock long namespace new null object operator out override params private protected public readonly ref sbyte sealed short sizeof stackalloc static string this throw true try typeof uint ulong unchecked unsafe ushort using virtual void volatile while
add alias and args ascending async await by descending dynamic equals field file from get global group init into join let managed nameof nint not notnull nuint on or orderby partial record remove required scoped select set unmanaged value var when where with yield
len cap append copy delete panic print println real imag complex make min max clear close recover error any comparable iota nil uint8 int64 float32 rune uintptr complex64
System Object String Int32 Type Exception Console Math Array List Dictionary Task Thread Func Action Delegate Attribute Random Buffer Memory Span Range Index Tuple ValueTuple Nullable Convert Environment GC Guid Version Enum Char Byte Boolean Double Single Decimal Void DateTime TimeSpan Uri Lazy Activator Monitor Timer Interlocked
ToString Equals GetHashCode GetType MemberwiseClone Finalize ReferenceEquals Dispose Length Count Value Item Items Key Keys Values Current MoveNext Reset Add Remove Contains Clone CompareTo Name Invoke Target Method Slice Deconstruct GetEnumerator op_Equality op_Implicit
go golib slice map channel array builtin heap PanicException GoFrame Goroutine box ptr runtime unsafe main init Main Program fmt x _x x_ T K V E err ok package_info go_package main_package EmptyStruct str sstring interp type_ func_ Default nilType NilType GoType zero'''.split()
KW = set('break default func interface select case defer go map struct chan else goto package switch const fallthrough if range type continue for import return var'.split())
NAMES = [n for n in dict.fromkeys(CS) if n not in KW and re.match(r'^\w+$', n)]
PRE = {'nil', 'true', 'false', 'iota'}
U = lambda n: n[0].upper() + n[1:]
use = lambda n, e: 'fmt.Println(%s, %s)' % (n, e)
P = {}
def pos(name, f, top=None, ok=lambda n: True): P[name] = (f, top, ok)
B = '"%s"'
T = lambda t: (lambda i, n: t.replace('@@', str(i)).replace('§', n))
NO = lambda *a: (lambda n: n not in a and n not in ('show', 'showt'))
pos('local', T('func f@@() {\n\t§ := @@\n\t§ += 2\n\tg := func() int { §++; return § }\n\tshow("§", §, g(), §)\n}'), ok=NO())
pos('shadow', T('func f@@() {\n\t§ := @@\n\t{\n\t\t§ := § + 1\n\t\tif § := § * 2; § > 3 {\n\t\t\tshow("§", §)\n\t\t}\n\t\tfor § := range 2 {\n\t\t\tshow(§)\n\t\t}\n\t\tshow(§)\n\t}\n\tshow(§)\n}'), ok=NO())
pos('param', T('func f@@x(§ int, q *int) int { *q += §; § = 5; return § + *q }\n\nfunc f@@() { v := 3; show("§", f@@x(@@, &v), v) }'), ok=NO())
pos('result', T('func f@@x() (§ int, e2 string) {\n\tdefer func() { § *= 2 }()\n\t§ = 4\n\treturn § + 1, "r"\n}\n\nfunc f@@() { a, b := f@@x(); show("§", a, b) }'), ok=NO())
pos('recv', T('type R@@ struct{ N int }\n\nfunc (§ *R@@) inc() int { §.N++; return §.N }\n\nfunc (§ R@@) get() int { return §.N }\n\nfunc f@@() { r := R@@{@@}; show("§", r.inc(), r.get()); g := r.inc; show(g(), r) }'), ok=NO('int'))
pos('field', T('type F@@ struct {\n\t§ int\n\tZz  string\n}\n\nfunc f@@() {\n\tv := F@@{§: @@, Zz: "z"}\n\tp := &v\n\tp.§++\n\tq := &p.§\n\t*q *= 2\n\tw := v\n\tshow("§", v.§, *q, w == v, w)\n\tshowt(v)\n}'))
pos('fieldt', T('type § struct {\n\t§ int\n\tZz  string\n}\n\nfunc f@@() { v := §{§: @@}; v.§++; show("§", v.§); showt(v) }'), ok=NO('main', 'init', 'int', 'string', 'any', 'fmt', 'error'))
pos('method', T('type M@@ struct{ N int }\n\nfunc (m M@@) §(a int) int { return m.N + a }\n\ntype I@@ interface{ §(int) int }\n\nfunc f@@() {\n\tv := M@@{@@}\n\tvar w I@@ = v\n\tg := v.§\n\th := M@@.§\n\tshow("§", v.§(1), w.§(2), g(3), h(v, 4))\n}'))
pos('pmethod', T('type M@@ struct{ N int }\n\nfunc (m *M@@) §() int { m.N++; return m.N }\n\ntype E@@ struct{ *M@@ }\n\ntype I@@ interface{ §() int }\n\nfunc f@@() {\n\tv := &M@@{@@}\n\te := E@@{v}\n\tvar w I@@ = e\n\tg := e.§\n\tshow("§", v.§(), e.§(), w.§(), g(), v.N)\n}'))
pos('func', T('func §(a int) int { return a * 2 }\n\nfunc f@@() { g := §; show("§", §(@@), g(4)) }'), ok=NO('main', 'init', 'int', 'fmt'))
pos('type', T('type § int\n\nfunc (v §) Twice() § { return v * 2 }\n\nfunc f@@() {\n\tvar v § = @@\n\tw := []§{1, v}\n\tm := map[§]§{v: 3}\n\tvar a interface{} = v\n\t_, is := a.(§)\n\tshow("§", v.Twice(), w, m, is)\n\tshowt(v)\n}'), ok=NO('main', 'init', 'any', 'int', 'string', 'fmt'))
pos('stype', T('type § struct {\n\tA int\n\tb []int\n}\n\nfunc (v *§) Set(a int) *§ { v.A = a; v.b = append(v.b, a); return v }\n\ntype Emb@@ struct{ § }\n\nfunc f@@() {\n\tv := §{A: @@}\n\te := Emb@@{v}\n\te.Set(7)\n\tp := new(§).Set(3)\n\tshow("§", v, e, *p, e.§.A)\n\tshowt(&v)\n}'), ok=NO('main', 'init', 'any', 'int', 'string', 'fmt', 'append', 'new'))
pos('iface', T('type § interface{ Do@@() int }\n\ntype D@@ int\n\nfunc (d D@@) Do@@() int { return int(d) }\n\nfunc f@@() {\n\tvar v § = D@@(@@)\n\ts := []§{v, nil}\n\tshow("§", v.Do@@(), len(s), s[1] == nil)\n\tif w, ok := interface{}(v).(§); ok {\n\t\tshow(w.Do@@())\n\t}\n}'), ok=NO('main', 'init', 'any', 'int', 'len', 'nil', 'fmt'))
pos('gtype', T('type §[T any] struct{ V T }\n\nfunc (v §[T]) Get() T { return v.V }\n\nfunc f@@() { v := §[int]{@@}; w := §[string]{"s"}; show("§", v.Get(), w.Get()); showt(v) }'), ok=NO('main', 'init', 'any', 'int', 'string', 'fmt', 'T'))
pos('const', T('const § = @@ + 1\n\nfunc f@@() { var a [§%5 + 1]int; show("§", §, len(a)) }'), ok=NO('main', 'init', 'len', 'int', 'fmt'))
pos('gvar', T('var § = []int{@@}\n\nfunc f@@() { § = append(§, 2); p := &§; (*p)[0]++; show("§", §, len(§)) }'), ok=NO('main', 'init', 'len', 'int', 'append', 'fmt'))
pos('tparam', T('func t@@[§ any](a §, b []§) (§, int) { b = append(b, a); return b[0], len(b) }\n\nfunc f@@() { a, b := t@@(1, nil); c, d := t@@("s", []string{"q"}); show("§", a, b, c, d) }'), ok=NO('any', 'int', 'len', 'append'))
pos('label', T('func f@@() {\n\tk := 0\n§:\n\tfor i := range 4 {\n\t\tfor j := range 4 {\n\t\t\tk += j\n\t\t\tif j == 2 {\n\t\t\t\tcontinue §\n\t\t\t}\n\t\t\tif i == 2 {\n\t\t\t\tbreak §\n\t\t\t}\n\t\t}\n\t}\n\tshow("§", k)\n}'))
pos('range', T('func f@@() {\n\ts0 := 0\n\tfor §, y0 := range []int{3, 4} {\n\t\ts0 += § * y0\n\t}\n\tfor _, § := range "ab" {\n\t\ts0 += int(§)\n\t}\n\tvar fs []func() int\n\tfor § := 0; § < 3; §++ {\n\t\tfs = append(fs, func() int { return § })\n\t}\n\tshow("§", s0, fs[0](), fs[2]())\n}'), ok=NO('int', 'append'))
pos('lfunc', T('func f@@() {\n\t§ := func(a int) int { return a + 1 }\n\tdefer func() { show("d", §(9)) }()\n\tgo §(1)\n\tdefer §(2)\n\tshow("§", §(@@))\n}'), ok=NO('int'))
pos('fparam', T('func f@@() {\n\tg := func(§ int, r0 ...string) (int, int) { return §, len(r0) }\n\ta, b := g(@@, "x", "y")\n\tshow("§", a, b)\n}'), ok=NO('int', 'len', 'string'))
pos('switchv', T('func f@@() {\n\tfor _, a := range []any{1, "s", nil, 2.5} {\n\t\tswitch § := a.(type) {\n\t\tcase int:\n\t\t\tshow("§", §+1)\n\t\tcase string, float64:\n\t\t\tshow(§)\n\t\tdefault:\n\t\t\tshow(§ == nil)\n\t\t}\n\t}\n}'), ok=NO('nil', 'int', 'string', 'any', 'float64'))
pos('ltype', T('func f@@() {\n\ttype § struct{ A, B int }\n\tv := §{1, 2}\n\tm := map[§]int{v: 4}\n\tshow("§", v, m[§{1, 2}], []§{v})\n\tshowt(v)\n}'), ok=NO('int'))
# exported from another package: pk.<U(name)>
EXP = {'xfunc': ('func %s(a int) int { return a + 1 }', 'show("%s", lib.%s(3))'), 'xtype': ('type %s struct{ A int }\n\nfunc (v %s) Get() int { return v.A }', 'show("%s", lib.%s{A: 2}.Get()); showt(lib.%s{})'), 'xvar': ('var %s = 4', 'lib.%s++; show("%s", lib.%s)'), 'xconst': ('const %s = 6', 'show("%s", lib.%s)')}
HEAD = 'package %s\n\nimport "fmt"\n\nfunc show(a ...interface{}) { fmt.Println(a...) }\n\nfunc showt(a interface{}) { fmt.Printf("%%T %%v %%+v\\n", a, a, a) }\n\n'
def gen(p):
    f, top, ok = P[p]; body, runs = [], []
    for i, n in enumerate(NAMES):
        if not ok(n) or (p, n) in skip or n == '_': continue
        body.append(f(i, n)); runs.append(i)
    return HEAD % ('p' + p) + '\n\n'.join(body) + '\n\nfunc Run() {\n' + ''.join('\tf%d()\n' % i for i in runs) + '}\n'
w = lambda p, s: (os.makedirs(os.path.dirname(os.path.join(out, p)) or '.', exist_ok=True), io.open(os.path.join(out, p), 'w', newline='\n', encoding='utf-8').write(s))
w('go.mod', 'module example.com/%s\n\ngo 1.26\n' % mod)
for p in P: w('p%s/p.go' % p, gen(p))
seen = set(); XN = []
for n in NAMES:
    u = U(n)
    if u[0].isupper() and u not in seen: seen.add(u); XN.append(u)
for p, (d, c) in EXP.items():
    names = [n for n in XN if (p, n) not in skip]
    w('p%s/lib/lib.go' % p, 'package lib\n\n' + '\n\n'.join(d.replace('%s', n) for n in names) + '\n')
    w('p%s/p.go' % p, HEAD.replace('import "fmt"', 'import (\n\t"fmt"\n\n\t"example.com/%s/p%s/lib"\n)' % (mod, p)) % ('p' + p) + 'func Run() {\n' + '\n'.join('\t' + c.replace('%s', n) for n in names) + '\n}\n')
allp = list(P) + list(EXP)
w('main.go', 'package main\n\nimport (\n' + ''.join('\t"example.com/%s/p%s"\n' % (mod, p) for p in allp) + ')\n\nfunc main() {\n' + ''.join('\tprintln("== %s")\n\tp%s.Run()\n' % (p, p) for p in allp) + '}\n')
bad = {}
for r in range(6):
    e = subprocess.run(['go', 'vet', '-vettool=', './...'], cwd=out, capture_output=True) if False else subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8')
    if e.returncode == 0: break
    k = 0
    for m in re.finditer(r'p(\w+)[\\/](lib[\\/]lib|p)\.go:(\d+):', e.stderr):
        p, f, l = m.group(1), m.group(2), int(m.group(3)); L = io.open(os.path.join(out, 'p' + p, f.replace('\\', '/') + '.go'), encoding='utf-8').read().split('\n')
        while l > 0 and not re.match(r'func f(\d+)(x?)\(|func t(\d+)\[|type [A-Z](\d+)\b', L[l - 1]) and not (l > 1 and L[l - 2] == '' and L[l - 1]): l -= 1
        # the function that belongs to this block: the next `func fN()` at or after it
        q = l
        while q <= len(L) and not re.match(r'func f(\d+)\(', L[q - 1]): q += 1
        if q <= len(L) and p in P: n = NAMES[int(re.match(r'func f(\d+)\(', L[q - 1]).group(1))]; skip.add((p, n)); bad.setdefault(p, set()).add(n); k += 1
    if not k: print(e.stderr[:1500]); break
    for p in P: w('p%s/p.go' % p, gen(p))
print(len(NAMES), 'names', len(allp), 'positions; Go refuses:', {p: sorted(v) for p, v in bad.items()} if bad else 'none', 'rounds', r + 1, 'rc', e.returncode)
