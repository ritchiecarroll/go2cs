# gen_cmatrix.py OUTDIR [FILTERED-SKIP]: constraints x bodies x type arguments. Go's own compiler drops what is not legal.
import io, os, re, subprocess, sys
out = sys.argv[1]; mod = os.path.basename(out.rstrip('/\\'))
CON = {
 'any': 'any', 'cmpb': 'comparable', 'ord': 'cmp.Ordered', 'tstr': '~string', 'str': 'string', 'tbyt': '~[]byte', 'tstrbyt': '~string | ~[]byte', 'strbyt': 'string | []byte', 'anystr': 'any | string', 'anyint': 'any | int', 'tint': '~int', 'ints': '~int | ~int64 | ~uint8',
 'num': '~int | ~float64', 'intstr': '~int | ~string', 'str2': '~string | ~int | fmt.Stringer', 'strgr': 'fmt.Stringer', 'intstrgr': 'interface{ ~int; fmt.Stringer }', 'strlen': 'interface{ ~string; Len() int }', 'cmpstrgr': 'interface{ comparable; String() string }', 'err': 'error',
 'stx': '~struct{ X int }', 'arr': '~[2]int', 'arr2': '~[2]int | ~[2]string', 'bool': '~bool', 'uint': '~uint8 | ~uint16 | ~uint', 'flt': '~float32 | ~float64', 'cplx': '~complex128', 'slint': '~[]int', 'slany': '[]any | []int', 'mapsi': '~map[string]int', 'fn': '~func() int', 'chn': '~chan int', 'ptr': '~*node', 'exp': 'int | string', 'own': 'number', 'runes': '~string | ~[]rune', 'sig': 'constraintsSigned',
}
for k in os.environ.get('SKIPCON', '').split(','):
    CON.pop(k, None)
BODY = {
 'ret': 'return v', 'zero': 'var z T; return z', 'eq': 'return v == w', 'ne': 'if v != w { return 1 }; return 0', 'lt': 'return v < w', 'add': 'return v + w', 'addeq': 'v += w; return v', 'mul': 'return v * w', 'sub': 'return v - w', 'neg': 'return -v', 'not': 'return !v', 'xor': 'return v ^ w', 'shl': 'return v << 2', 'mod': 'return v % 3', 'inc': 'v++; return v',
 'len': 'return len(v)', 'idx': 'return v[0]', 'cut': 'return v[1:]', 'cutt': 'x := v[:1]; return x', 'rng': 'n := 0; for i, x := range v { n += i; _ = x }; return n', 'rngv': 's := ""; for _, x := range v { s += fmt.Sprint(x) }; return s', 'rngi': 'n := 0; for i := range v { _ = i; n++ }; return n',
 'str': 'return string(v)', 'byt': 'return []byte(v)', 'int': 'return int(v)', 'f64': 'return float64(v)', 'one': 'return T(1)', 'tx': 'return T("x")', 'tt': 'return T(v)', 'constadd': 'return v + 1', 'constcmp': 'return v > 2', 'consts': 'return v + "s"',
 'app': 'return append([]T{}, v, w)', 'lit': 'return []T{v, w}', 'mapk': 'm := map[T]int{v: 1}; m[w]++; return len(m)', 'mapv': 'm := map[string]T{"a": v}; m["b"] = w; return m["b"]', 'sw': 'switch x := any(v).(type) { case int: return x + 1; case string: return x + "!"; case fmt.Stringer: return x.String(); default: return "other" }', 'swt': 'switch any(v).(type) { case T: return "T"; default: return "no" }', 'asrt': 'x, ok := any(v).(T); _ = x; return ok',
 'spr': 'return fmt.Sprint(v, w)', 'typ': 'return fmt.Sprintf("%T %v", v, w)', 'String': 'return v.String()', 'Error': 'return v.Error()', 'Len': 'return v.Len()', 'clos': 'f := func() T { return v }; v = w; return f()', 'new': 'p := new(T); *p = v; return *p', 'addr': 'p := &v; *p = w; return v', 'chan': 'c := make(chan T, 1); c <- v; return <-c', 'st': 's := struct{ f T }{v}; s.f = w; return s.f', 'box': 'b := Box[T]{v}; b.Set(w); return b.Get()', 'pbox': 'return NewBox(v).Get()',
 'id': 'return id(v)', 'pair': 'a, b := swap(v, w); _ = b; return a', 'appv': 'v = append(v, w...); return v', 'make': 'x := make(T, 3); return len(x)', 'set': 'v["k"] = 1; delete(v, "a"); return v', 'seti': 'v[0] = v[1]; return v', 'copy': 'return copy(v, w)', 'copys': 'b := make([]byte, 2); return copy(b, v)', 'clear': 'clear(v); return len(v)', 'call': 'return v()', 'send': 'v <- 3; return <-v', 'X': 'return v.X', 'pv': 'return v.v', 'nil': 'if v == nil { return "nil" }; return "set"',
 'min': 'return min(v, w)', 'max': 'return max(v, w)', 'cmp': 'return cmp.Compare(v, w)', 'sorts': 'x := []T{w, v}; slices.Sort(x); return x', 'cont': 'return slices.Contains([]T{v}, w)', 'clone': 'return slices.Clone(v)', 'keys': 'return slices.Sorted(maps.Keys(v))', 'defer': 'r := v; func() { defer func(x T) { r = x }(w) }(); return r', 'variad': 'return count(v, w)', 'arr': 'a := [2]T{v}; a[1] = w; return a', 'nest': 'return inner(v, w)', 'fnarg': 'return apply(v, func(x T) T { return x })', 'gochan': 'c := make(chan T); go func(x T) { c <- x }(w); return <-c', 'iface': 'var i any = v; return i', 'bufw': 'var b strings.Builder; b.WriteString(string(v)); return b.String()', 'rev': 'x := []byte(v); return len(x) + len(string(x))', 'conv2': 'return T([]byte("yz"))', 'imag': 'return imag(v)', 'meth': 'f := v.String; return f()',
}
ARG = {
 'int': ('int', '5', '7'), 'myint': ('MyInt', '5', '7'), 'i64': ('int64', '5', '7'), 'u8': ('uint8', '250', '7'), 'u16': ('uint16', '5', '7'), 'f64': ('float64', '1.5', '2.25'), 'f32': ('float32', '1.5', '2.25'), 'str': ('string', '"abc"', '"xyz"'), 'mystr': ('MyStr', '"abc"', '"xyz"'), 'byt': ('[]byte', '[]byte("abc")', '[]byte("xyz")'), 'mybyt': ('MyBytes', 'MyBytes("abc")', 'MyBytes("xyz")'), 'runes': ('[]rune', '[]rune("abc")', '[]rune("é")'),
 'bool': ('bool', 'true', 'false'), 'mybool': ('MyBool', 'true', 'true'), 'any': ('any', 'any(3)', 'any("s")'), 'anyi': ('any', 'any(3)', 'any(3)'), 'strgr': ('fmt.Stringer', 'MyInt(3)', 'MyStr("s")'), 'err': ('error', 'errors.New("e1")', 'MyErr{2}'), 'myerr': ('MyErr', 'MyErr{1}', 'MyErr{2}'), 'pt': ('Pt', 'Pt{1}', 'Pt{2}'), 'ptx': ('struct{ X int }', 'struct{ X int }{1}', 'struct{ X int }{2}'), 'pnode': ('*node', 'n1', 'n2'), 'mynode': ('PNode', 'PNode(n1)', 'PNode(n2)'),
 'arr': ('[2]int', '[2]int{1, 2}', '[2]int{3, 4}'), 'myarr': ('MyArr', 'MyArr{1, 2}', 'MyArr{3, 4}'), 'arrs': ('[2]string', '[2]string{"a", "b"}', '[2]string{"c"}'), 'sli': ('[]int', '[]int{1, 2}', '[]int{3}'), 'mysl': ('MySl', 'MySl{1, 2}', 'MySl{3}'), 'sla': ('[]any', '[]any{1, "a"}', '[]any{2}'), 'map': ('map[string]int', 'map[string]int{"a": 1}', 'map[string]int{"b": 2}'), 'mymap': ('MyMap', 'MyMap{"a": 1}', 'MyMap{"b": 2}'),
 'fn': ('func() int', 'func() int { return 4 }', 'func() int { return 6 }'), 'myfn': ('MyFn', 'func() int { return 4 }', 'func() int { return 6 }'), 'chn': ('chan int', 'make(chan int, 4)', 'make(chan int, 4)'), 'cpx': ('complex128', '1 + 2i', '3i'), 'dur': ('time.Duration', 'time.Second', 'time.Minute'), 'month': ('time.Month', 'time.March', 'time.May'),
}
HEAD = '''package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

type MyInt int

func (m MyInt) String() string { return fmt.Sprint("MyInt ", int(m)) }

type MyStr string

func (m MyStr) String() string { return "MyStr " + string(m) }

func (m MyStr) Len() int { return len(m) }

type MyBytes []byte

type MyBool bool

type MyErr struct{ n int }

func (m MyErr) Error() string { return fmt.Sprint("MyErr ", m.n) }

type Pt struct{ X int }

type node struct{ v int }

func (n *node) String() string { return fmt.Sprint("node ", n.v) }

type PNode *node

var n1, n2 = &node{1}, &node{2}

type MyArr [2]int

type MySl []int

type MyMap map[string]int

type MyFn func() int

type number interface {
	~int | ~int64 | ~float64
}

type constraintsSigned interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func (b Box[T]) Get() T { return b.v }

func NewBox[T any](v T) *Box[T] { return &Box[T]{v} }

func id[T any](v T) T { return v }

func swap[A, B any](a A, b B) (B, A) { return b, a }

func count[T any](vs ...T) int { return len(vs) }

func inner[T any](v, w T) any { return []any{any(w), any(v)} }

func apply[T any](v T, f func(T) T) T { return f(v) }

var _ = errors.New

var _ = cmp.Compare[int]

var _ = maps.Keys[map[int]int]

var _ = slices.Clone[[]int]

var _ strings.Builder

var _ time.Duration

func show(label string, v any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "panic", r)
		}
	}()
	switch x := v.(type) {
	case nil:
		fmt.Println(label, "nil")
	case *node:
		fmt.Println(label, "node", x.v)
	case PNode:
		fmt.Println(label, "PNode", x.v)
	case func() int:
		fmt.Println(label, "func", x())
	case MyFn:
		fmt.Println(label, "MyFn", x())
	case chan int:
		fmt.Println(label, "chan", cap(x))
	case []*node, []PNode, [2]*node, [2]PNode, []func() int, []MyFn, [2]func() int, [2]MyFn, []chan int, [2]chan int:
		fmt.Printf("%s %T\\n", label, v)
	default:
		fmt.Printf("%s %T %v\\n", label, v, v)
	}
}

func run(label string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "panicked:", r)
		}
	}()
	show(label, f())
}

'''
os.makedirs(out, exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
funcs = {'g_%s_%s' % (c, b): 'func g_%s_%s[T %s](v, w T) any { %s }' % (c, b, ct, bt) for c, ct in CON.items() for b, bt in BODY.items() if not (c == 'chn' and b.startswith('rng'))}
calls = {'g_%s_%s' % (c, b): ['\trun("%s/%s/%s", func() any { return g_%s_%s[%s](%s, %s) })' % (c, b, a, c, b, at, x, y) for a, (at, x, y) in ARG.items()] for c in CON for b in BODY if not (c == 'chn' and b.startswith('rng'))}
DROP = set(os.environ.get('DROP', '').split(','))
calls = {n: [l for l in v if re.search(r'"(\S+)"', l).group(1) not in DROP and not (os.environ.get('DROPRE') and re.fullmatch(os.environ['DROPRE'], re.search(r'"(\S+)"', l).group(1)))] for n, v in calls.items()}
if os.environ.get('DROPFILE'):
    gone = set(io.open(os.environ['DROPFILE'], encoding='utf-8').read().split())
    funcs = {n: f for n, f in funcs.items() if n not in gone}
    calls = {n: [l for l in v if re.search(r'"(\S+)"', l).group(1) not in gone] for n, v in calls.items() if n in funcs}
env = dict(os.environ, GOROOT=r'$GOROOT', GOTOOLCHAIN='local', PATH=r'$GOROOT\bin;' + os.environ['PATH'])
def write(names, lines):
    src = HEAD; where = {}
    ln = src.count('\n') + 1
    for n in names:
        where[ln] = ('f', n); src += funcs[n] + '\n'; ln += 1
    src += '\n'; ln += 1
    for n in names:
        if not lines[n]:
            continue
        src += 'func c%s() {\n' % n; ln += 1
        for i, l in enumerate(lines[n]):
            where[ln] = ('c', n, l); src += l + '\n'; ln += 1
        src += '}\n\n'; ln += 2
    src += 'func main() {\n' + ''.join('\tc%s()\n' % n for n in names if lines[n]) + '}\n'
    io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
    return where
names = list(funcs); lines = {n: [] for n in names}
for rnd in range(12):
    where = write(names, lines)
    p = subprocess.run([r'$GOROOT\bin\go.exe', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, env=env, capture_output=True, text=True, encoding='utf-8')
    bad = {int(m) for m in re.findall(r'main\.go:(\d+):', p.stderr)}
    if p.returncode == 0:
        if any(lines.values()):
            break
        lines = {n: list(calls[n]) for n in names}   # the bodies are legal; now the type arguments
        continue
    if not bad:
        print(p.stderr[:1000]); sys.exit(1)
    dropf = {where[b][1] for b in bad if b in where and where[b][0] == 'f'}
    dropc = {(where[b][1], where[b][2]) for b in bad if b in where and where[b][0] == 'c'}
    other = [b for b in bad if b not in where]
    if other and not dropf and not dropc:
        print('elsewhere', other[:5], p.stderr[:800]); sys.exit(1)
    names = [n for n in names if n not in dropf]
    lines = {n: [l for l in lines[n] if (n, l) not in dropc] for n in names}
names = [n for n in names if lines[n]]
write(names, lines)
print(len(names), 'functions,', sum(len(v) for v in lines.values()), 'instances after', rnd, 'rounds')
