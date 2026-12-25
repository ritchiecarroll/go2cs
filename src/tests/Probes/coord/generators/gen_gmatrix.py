# gen_gmatrix.py OUTDIR PART   the stores of gen_fmatrix.py for the other types Go assigns to implicitly.
# PART: err (errors, Stringers), any (any), con (containers, pointers, structs), num (strings, numbers, bools)
import io, os, re, sys
out, part = sys.argv[1:3]
src = io.open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'gen_fmatrix.py'), encoding='utf-8').read()
ns = {}
exec(src[src.index('CTX = {'):src.index('# values fixed by the context')], ns)
CTX, PKG = ns['CTX'], ns['PKG']
CTX.pop('libfield')
for k in ('retdefer', 'retif', 'retsw'):
    CTX[k] = CTX[k].replace('return nil', 'return {Z}')
for k in ('forinit', 'forpost', 'ifinit', 'swinit'):
    CTX[k] = CTX[k].replace('x = {V}', 'x = ({V})')
CTX['iface'] = 'var i any = ({T})({V}); x, ok := i.({T}); _ = ok; {S}({L}, x)'

P = {}
P['err'] = {
    'E': ('error', 'nil', {
        'ptr': ('', '&pErr{1}'), 'val': ('', 'vErr(2)'), 'call': ('', 'mkP()'), 'vcall': ('', 'mkV()'), 'plus': ('', 'pkgPlus'),
        'nil': ('', 'nil'), 'std': ('', 'io.EOF'), 'new': ('', 'errors.New("new")'), 'fmterr': ('', 'fmt.Errorf("f %d", 1)'),
        'fld': ('', 'pkgS.p'), 'vfld': ('', 'pkgS.v'), 'elem': ('', 'pkgPL[0]'), 'mapel': ('', 'pkgVM["a"]'), 'deref': ('', '*pkgVP'),
        'emb': ('', 'wrapE{io.EOF}'), 'pemb': ('', '&wrapE{io.ErrShortWrite}'), 'pemb2': ('', '&deepE{&wrapE{io.EOF}}'), 'loc': ('p := &pErr{4}', 'p'),
        'vloc': ('w := vErr(5)', 'w'), 'boxed': ('w := vErr(6); q := &w; _ = q', 'w'), 'asrt': ('', 'pkgAny.(*pErr)'), 'same': ('', 'mkE()'),
        'path': ('', '&os.PathError{Op: "op", Path: "p", Err: io.EOF}'), 'gen': ('', 'gErr[int]{7}'), 'pgen': ('', '&pgErr[string]{"g"}'),
    }),
    'R': ('fmt.Stringer', 'nil', {
        'ptr': ('', '&pStr{1}'), 'val': ('', 'vStr(2)'), 'dur': ('', '1500 * time.Millisecond'), 'durv': ('d := time.Second', 'd'),
        'nil': ('', 'nil'), 'emb': ('', 'embS{vStr(3)}'), 'pemb': ('', '&embS{vStr(3)}'), 'bld': ('b := &strings.Builder{}; b.WriteString("built")', 'b'),
        'month': ('', 'time.March'), 'plus': ('', 'pkgStrPlus'), 'loc': ('v := vStr(9)', 'v'), 'refl': ('', 'reflect.TypeOf(1)'),
    }),
    'V': ('stringerEr', 'nil', {'ptr': ('', '&pErr{1}'), 'val': ('', 'vErr(3)'), 'loc': ('p := &pErr{4}', 'p'), 'call': ('', 'mkP()')}),
}
P['any'] = {
    'A': ('any', 'nil', {
        'int': ('', '5'), 'neg': ('', '-5'), 'flt': ('', '1.5'), 'rune': ('', "'x'"), 'str': ('', '"s"'), 'bool': ('', 'true'), 'cplx': ('', '1 + 2i'),
        'shl': ('', '1 << 3'), 'const': ('', 'cInt'), 'fconst': ('', 'cFlt'), 'sconst': ('', 'cStr'), 'tconst': ('', 'cTyped'), 'u8': ('', 'uint8(3)'),
        'nil': ('', 'nil'), 'nilp': ('', '(*pErr)(nil)'), 'nslc': ('', '[]int(nil)'), 'st': ('', 'pt{1, 2}'), 'pst': ('', '&pt{1, 2}'), 'arr': ('', '[2]int{1, 2}'),
        'slc': ('', '[]string{"a"}'), 'mp': ('', 'map[string]int{"a": 1}'), 'eof': ('', 'io.EOF'), 'add': ('n := 4', 'n + 1'), 'cmp': ('n := 4', 'n > 3'),
        'i8': ('var n int8 = 100', 'n + 100'), 'u16': ('var n uint16 = 1', 'n << 15'), 'named': ('', 'vErr(2)'), 'dur': ('', 'time.Second'), 'cat': ('s := "a"', 's + "b"'),
        'idx': ('s := "abc"', 's[1]'), 'conv': ('n := 65', 'string(rune(n))'), 'f32': ('var f float32 = 0.1', 'f * 3'), 'len': ('s := "abc"', 'len(s)'), 'err': ('', 'mkE()'),
        'anon': ('', 'struct{ X int }{1}'), 'byts': ('', '[]byte("hi")'), 'ch': ('c := make(chan int, 3)', 'cap(c)'), 'uptr': ('', 'uintptr(9)'),
    }),
}
P['con'] = {
    'SL': ('IntSl', 'nil', {'lit': ('', '[]int{1, 2}'), 'var': ('v := []int{3}', 'v'), 'call': ('', 'mkSl()'), 'nil': ('', 'nil'), 'app': ('v := []int{3}', 'append(v, 4)'), 'cut': ('v := []int{3, 4, 5}', 'v[1:]'), 'arr': ('a := [3]int{1, 2, 3}', 'a[:2]'), 'own': ('', 'IntSl{9}'), 'mk': ('', 'make([]int, 2)')}),
    'US': ('[]int', 'nil', {'var': ('v := IntSl{3}', 'v'), 'lit': ('', 'IntSl{1, 2}'), 'fld': ('', 'pkgC.s'), 'app': ('v := IntSl{3}', 'append(v, 4)'), 'cut': ('v := IntSl{3, 4, 5}', 'v[1:]')}),
    'MP': ('IntMp', 'nil', {'lit': ('', 'map[string]int{"a": 1}'), 'var': ('v := map[string]int{"b": 2}', 'v'), 'nil': ('', 'nil'), 'mk': ('', 'make(map[string]int)'), 'call': ('', 'mkMp()')}),
    'UM': ('map[string]int', 'nil', {'lit': ('', 'IntMp{"a": 1}'), 'var': ('v := IntMp{"b": 2}', 'v'), 'fld': ('', 'pkgC.m')}),
    'CH': ('IntCh', 'nil', {'mk': ('', 'make(chan int, 2)'), 'var': ('v := make(chan int, 3)', 'v'), 'nil': ('', 'nil')}),
    'RO': ('<-chan int', 'nil', {'mk': ('', 'make(chan int, 2)'), 'var': ('v := make(chan int, 3)', 'v'), 'named': ('v := make(IntCh, 4)', 'v')}),
    'SO': ('chan<- int', 'nil', {'mk': ('', 'make(chan int, 2)'), 'var': ('v := make(chan int, 3)', 'v'), 'named': ('v := make(IntCh, 4)', 'v')}),
    'NP': ('NodeP', 'nil', {'new': ('', '&node{1}'), 'var': ('v := &node{2}', 'v'), 'nil': ('', 'nil'), 'addr': ('var n node; n.v = 3', '&n')}),
    'UP': ('*node', 'nil', {'named': ('var v NodeP = &node{2}', 'v'), 'new': ('', 'new(node)'), 'addr': ('n := node{4}', '&n'), 'elem': ('', '&pkgNL[1]'), 'fld': ('', '&pkgC.n')}),
    'AR': ('Arr2', 'Arr2{}', {'lit': ('', '[2]int{1, 2}'), 'var': ('v := [2]int{3, 4}', 'v'), 'call': ('', 'mkAr()'), 'own': ('', 'Arr2{5}'), 'deref': ('p := &[2]int{6, 7}', '*p')}),
    'UA': ('[2]int', '[2]int{}', {'lit': ('', 'Arr2{1, 2}'), 'var': ('v := Arr2{3, 4}', 'v'), 'same': ('v := [2]int{8, 9}', 'v'), 'fld': ('', 'pkgC.a')}),
    'ST': ('Pt', 'Pt{}', {'lit': ('', 'struct{ X, Y int }{1, 2}'), 'var': ('v := struct{ X, Y int }{3, 4}', 'v'), 'own': ('', 'Pt{5, 6}'), 'deref': ('p := &Pt{7, 8}', '*p')}),
    'UT': ('struct{ X, Y int }', 'struct{ X, Y int }{}', {'own': ('', 'Pt{5, 6}'), 'var': ('v := Pt{7, 8}', 'v'), 'same': ('', 'struct{ X, Y int }{1, 2}')}),
    'BX': ('Box[int]', 'Box[int]{}', {'lit': ('', 'Box[int]{3}'), 'var': ('v := Box[int]{4}', 'v'), 'deref': ('v := NewBox(5)', '*v')}),
}
P['num'] = {
    'Y': ('Str', '""', {'lit': ('', '"x"'), 'cat': ('', '"a" + "b"'), 'const': ('', 'cStr'), 'own': ('v := Str("y")', 'v'), 'app': ('v := Str("y")', 'v + "z"'), 'cut': ('v := Str("yes")', 'v[1:]'), 'empty': ('', '""')}),
    'YS': ('string', '""', {'lit': ('', '"é"'), 'const': ('', 'cStr'), 'app': ('v := "y"', 'v + "z" + cStr'), 'byt': ('b := []byte("by")', 'string(b)'), 'run': ('', 'string(rune(233))'), 'spr': ('', 'fmt.Sprint(1)')}),
    'N8': ('Num8', '0', {'lit': ('', '5'), 'rune': ('', "'a'"), 'neg': ('', '-128'), 'shl': ('', '1 << 3'), 'add': ('v := Num8(127)', 'v + 1'), 'inv': ('v := Num8(1)', '^v'), 'div': ('v := Num8(-128)', 'v / -1'), 'const': ('', 'cInt')}),
    'U8': ('uint8', '0', {'rune': ('', "'a'"), 'max': ('', '255'), 'add': ('v := uint8(255)', 'v + 1'), 'shl': ('v := uint8(200)', 'v << 1'), 'inv': ('v := uint8(1)', '^v'), 'idx': ('s := "abc"', 's[2]'), 'andn': ('v := uint8(7)', 'v &^ 2'), 'sub': ('v := uint8(0)', 'v - 1')}),
    'I6': ('int64', '0', {'lit': ('', '1 << 40'), 'mul': ('v := int64(1) << 62', 'v * 4'), 'conv': ('v := 3', 'int64(v)'), 'shr': ('v := int64(-9)', 'v >> 1')}),
    'UI': ('uint', '0', {'lit': ('', '5'), 'sub': ('v := uint(0)', 'v - 1'), 'len': ('s := "abc"', 'uint(len(s))'), 'shl': ('v := 3', '1 << v')}),
    'F4': ('float32', '0', {'lit': ('', '0.1'), 'int': ('', '1'), 'mul': ('v := float32(0.1)', 'v * 3'), 'const': ('', 'cFlt'), 'div': ('v := float32(1)', 'v / 3')}),
    'F8': ('float64', '0', {'lit': ('', '0.1'), 'int': ('', '3'), 'div': ('v := 1.0', 'v / 3'), 'big': ('', '1 << 60'), 'conv': ('v := 7', 'float64(v) / 2'), 'rune': ('', "'a'")}),
    'RN': ('rune', '0', {'lit': ('', "'é'"), 'add': ('v := 1', "'a' + rune(v)"), 'int': ('', '65')}),
    'C1': ('complex128', '0', {'lit': ('', '1 + 2i'), 'int': ('', '3'), 'mul': ('v := 1i', 'v * v'), 'fl': ('', '1.5')}),
    'BL': ('Bool', 'false', {'lit': ('', 'true'), 'cmp': ('v := 3', 'v > 2'), 'not': ('v := Bool(true)', '!v'), 'and': ('v := 3; w := Bool(true)', 'w && v > 2')}),
    'DU': ('time.Duration', '0', {'lit': ('', '5'), 'sec': ('', 'time.Second'), 'mul': ('', '2 * time.Minute'), 'var': ('v := 3', 'time.Duration(v) * time.Hour')}),
    'FM': ('os.FileMode', '0', {'lit': ('', '0o644'), 'or': ('', 'os.ModeDir | 0o755'), 'var': ('v := os.FileMode(0o600)', 'v & 0o400')}),
    'LC': ('lib.Color', '0', {'lit': ('', '2'), 'own': ('', 'lib.Red'), 'add': ('v := lib.Red', 'v + 1'), 'call': ('', 'lib.Get()')}),
}

P['cpy'] = {
    'AR': ('[2]int', '[2]int{}', {
        'var': ('q := [2]int{1, 2}', 'q', 'q[0] = 99'), 'pvar': ('q := &[2]int{1, 2}', '*q', 'q[0] = 99'), 'fld': ('q := struct{ a [2]int }{[2]int{1, 2}}', 'q.a', 'q.a[0] = 99'),
        'elem': ('q := [][2]int{{1, 2}}', 'q[0]', 'q[0][0] = 99'), 'arr': ('q := [2][2]int{{1, 2}, {3, 4}}', 'q[0]', 'q[0][0] = 99'), 'mapel': ('q := map[string][2]int{"a": {1, 2}}', 'q["a"]', 'q["a"] = [2]int{99, 99}'),
        'call': ('', 'getA()', 'pkgA[0]++'), 'asrt': ('q := [2]int{1, 2}; var qi any = q', 'qi.([2]int)', 'q[0] = 99'), 'recv': ('q := [2]int{1, 2}; qc := make(chan [2]int, 2); qc <- q; qc <- q', '<-qc', 'q[0] = 99'),
        'clos': ('q := [2]int{1, 2}; qf := func() [2]int { return q }', 'qf()', 'q[0] = 99'), 'conv': ('q := Arr2{1, 2}', '[2]int(q)', 'q[0] = 99'), 'named': ('q := Arr2{1, 2}', 'q', 'q[0] = 99'),
        'ptrf': ('q := &holder{a: [2]int{1, 2}}', 'q.a', 'q.a[0] = 99'), 'deep': ('q := []*holder{{a: [2]int{1, 2}}}', 'q[0].a', 'q[0].a[0] = 99'), 'pkg': ('', 'pkgA', 'pkgA[0]++'), 'par': ('q := [2]int{1, 2}', '(q)', 'q[0] = 99')}),
    'AS': ('AS', 'AS{}', {
        'var': ('q := AS{[2]int{1, 2}, 3, nil}', 'q', 'q.a[0] = 99; q.n = 99'), 'pvar': ('q := &AS{[2]int{1, 2}, 3, nil}', '*q', 'q.a[0] = 99; q.n = 99'), 'fld': ('q := struct{ s AS }{AS{[2]int{1, 2}, 3, nil}}', 'q.s', 'q.s.a[0] = 99; q.s.n = 99'),
        'elem': ('q := []AS{{[2]int{1, 2}, 3, nil}}', 'q[0]', 'q[0].a[0] = 99; q[0].n = 99'), 'mapel': ('q := map[string]AS{"a": {[2]int{1, 2}, 3, nil}}', 'q["a"]', 'q["a"] = AS{}'), 'call': ('', 'getAS()', 'pkgAS.a[0]++; pkgAS.n++'),
        'clos': ('q := AS{[2]int{1, 2}, 3, nil}; qf := func() AS { return q }', 'qf()', 'q.a[0] = 99'), 'asrt': ('q := AS{[2]int{1, 2}, 3, nil}; var qi any = q', 'qi.(AS)', 'q.a[0] = 99'),
        'recv': ('q := AS{[2]int{1, 2}, 3, nil}; qc := make(chan AS, 2); qc <- q; qc <- q', '<-qc', 'q.a[0] = 99'), 'emb': ('q := EmbS{AS{[2]int{1, 2}, 3, nil}}', 'q.AS', 'q.a[0] = 99; q.n = 99'), 'lit': ('q := [2]int{1, 2}', 'AS{q, 3, nil}', 'q[0] = 99'),
        'meth': ('q := AS{[2]int{1, 2}, 3, nil}', 'q.self()', 'q.a[0] = 99'), 'pmeth': ('q := &AS{[2]int{1, 2}, 3, nil}', 'q.pself()', 'q.a[0] = 99'), 'pkg': ('', 'pkgAS', 'pkgAS.a[1]++')}),
    'AA': ('[2][2]int', '[2][2]int{}', {
        'var': ('q := [2][2]int{{1, 2}, {3, 4}}', 'q', 'q[0][0] = 99; q[1] = [2]int{}'), 'pvar': ('q := &[2][2]int{{1, 2}, {3, 4}}', '*q', 'q[0][0] = 99'), 'elem': ('q := [][2][2]int{{{1, 2}, {3, 4}}}', 'q[0]', 'q[0][1][1] = 99'), 'lit': ('q := [2]int{1, 2}', '[2][2]int{q, q}', 'q[0] = 99')}),
    'MV': ('func() int', 'nil', {
        'var': ('q := tally{1}', 'q.get', 'q.n = 99'), 'pvar': ('q := &tally{1}', 'q.get', 'q.n = 99'), 'ptrm': ('q := &tally{1}', 'q.pget', 'q.n = 99'), 'addr': ('q := tally{1}', 'q.pget', 'q.n = 99'), 'fld': ('q := struct{ t tally }{tally{1}}', 'q.t.get', 'q.t.n = 99'),
        'elem': ('q := []tally{{1}}', 'q[0].get', 'q[0].n = 99'), 'ifc': ('q := tally{1}; var qi getter = q', 'qi.get', 'q.n = 99'), 'clos': ('q := tally{1}', 'func() int { return q.n }', 'q.n = 99'), 'emb': ('q := outer{tally{1}}', 'q.get', 'q.n = 99'),
        'call': ('q := tally{1}; qf := func() tally { return q }', 'qf().get', 'q.n = 99'), 'arr': ('q := tarr{[2]int{1, 2}}', 'q.first', 'q.a[0] = 99'), 'parr': ('q := &tarr{[2]int{1, 2}}', 'q.first', 'q.a[0] = 99'), 'mexp': ('q := tally{1}', 'func() int { return tally.get(q) }', 'q.n = 99')}),
    'AN': ('any', 'nil', {
        'arr': ('q := [2]int{1, 2}', 'q', 'q[0] = 99'), 'parr': ('q := &[2]int{1, 2}', '*q', 'q[0] = 99'), 'st': ('q := AS{[2]int{1, 2}, 3, nil}', 'q', 'q.a[0] = 99; q.n = 99'), 'pst': ('q := &AS{[2]int{1, 2}, 3, nil}', '*q', 'q.a[0] = 99'), 'elem': ('q := []AS{{[2]int{1, 2}, 3, nil}}', 'q[0]', 'q[0].a[0] = 99'),
        'fld': ('q := &holder{a: [2]int{1, 2}}', 'q.a', 'q.a[0] = 99'), 'named': ('q := Arr2{1, 2}', 'q', 'q[0] = 99'), 'int': ('q := 1', 'q', 'q = 99'), 'pt': ('q := tally{1}', 'q', 'q.n = 99'), 'slc': ('q := []int{1, 2}', 'q', 'q[0] = 99'), 'call': ('', 'getA()', 'pkgA[0]++'), 'aa': ('q := [2][2]int{{1, 2}, {3, 4}}', 'q', 'q[0][0] = 99')}),
    'IF': ('getter', 'nil', {
        'st': ('q := tally{1}', 'q', 'q.n = 99'), 'pst': ('q := &tally{1}', 'q', 'q.n = 99'), 'dst': ('q := &tally{1}', '*q', 'q.n = 99'), 'arr': ('q := tarr{[2]int{1, 2}}', 'q', 'q.a[0] = 99'), 'elem': ('q := []tarr{{[2]int{1, 2}}}', 'q[0]', 'q[0].a[0] = 99'), 'emb': ('q := outer{tally{1}}', 'q', 'q.n = 99')}),
    'SS': ('[]int', 'nil', {'var': ('q := []int{1, 2}', 'q', 'q[0] = 99'), 'cut': ('q := [3]int{1, 2, 3}', 'q[:2]', 'q[0] = 99'), 'app': ('q := []int{1, 2}', 'append(q, 3)', 'q[0] = 99')}),
    'BA': ('Box[[2]int]', 'Box[[2]int]{}', {'var': ('q := Box[[2]int]{[2]int{1, 2}}', 'q', 'q.v[0] = 99'), 'lit': ('q := [2]int{1, 2}', 'Box[[2]int]{q}', 'q[0] = 99'), 'pv': ('q := &Box[[2]int]{[2]int{1, 2}}', '*q', 'q.v[0] = 99'), 'get': ('q := &Box[[2]int]{[2]int{1, 2}}', '*q', 'q.Set([2]int{98, 98})')}),
}
SHOW = {
    'cpy': 'func %(S)s(label string, x %(T)s) { fmt.Println(label, x) }\n',
    'err': 'func %(S)s(label string, x %(T)s) {\n\tif x == nil {\n\t\tfmt.Println(label, "nil")\n\t\treturn\n\t}\n\tfmt.Printf("%%s %%T %%v\\n", label, x, x)\n}\n',
    'any': 'func %(S)s(label string, x %(T)s) {\n\tif p, ok := x.(*pt); ok {\n\t\tfmt.Println(label, *p)\n\t\treturn\n\t}\n\tfmt.Printf("%%s %%T %%v\\n", label, x, x)\n}\n',
    'num': 'func %(S)s(label string, x %(T)s) { fmt.Printf("%%s %%T %%v\\n", label, x, x) }\n',
}
CON = {'SL': 'x, x == nil, len(x)', 'US': 'x, x == nil, len(x)', 'MP': 'x, x == nil', 'UM': 'x, x == nil', 'CH': 'cap(x), x == nil', 'RO': 'cap(x), x == nil', 'SO': 'cap(x), x == nil',
       'NP': 'x == nil || (*node)(x).v >= 0, vOf(x)', 'UP': 'vOf(x)', 'AR': 'x, len(x)', 'UA': 'x, len(x)', 'ST': 'x, x.X', 'UT': 'x, x.X', 'BX': 'x, x.v'}

HEAD = '''package main

import (
%(imports)s
	"example.com/%(mod)s/lib"
)

var _ = lib.Red

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func (b *Box[T]) Get() T { return b.v }

func NewBox[T any](v T) *Box[T] { return &Box[T]{v} }

func ident[T any](v T) T { return v }

func send[T any](c chan T, v T) { c <- v }
'''
ERRS = '''
type pErr struct{ n int }

func (p *pErr) Error() string { if p == nil { return "nil pErr" }; return fmt.Sprint("p", p.n) }

func (p *pErr) String() string { return "s" + p.Error() }

type vErr int

func (v vErr) Error() string { return fmt.Sprint("v", int(v)) }

func (v vErr) String() string { return "s" + v.Error() }

type stringerEr interface {
	error
	fmt.Stringer
}

type wrapE struct{ error }

type deepE struct{ *wrapE }

type gErr[T any] struct{ v T }

func (g gErr[T]) Error() string { return fmt.Sprint("g", g.v) }

type pgErr[T any] struct{ v T }

func (g *pgErr[T]) Error() string { return fmt.Sprint("pg", g.v) }

func mkP() *pErr { return &pErr{8} }

func mkV() vErr { return 9 }

func mkE() error { return io.ErrUnexpectedEOF }

var pkgPlus stringerEr = &pErr{3}

var pkgS = struct {
	p *pErr
	v vErr
}{&pErr{10}, 11}

var pkgPL = []*pErr{{12}}

var pkgVM = map[string]vErr{"a": 13}

var pkgV vErr = 14

var pkgVP = &pkgV

var pkgAny any = &pErr{15}
'''
EXTRA = {
'cpy': '''
type Arr2 [2]int

type AS struct {
	a [2]int
	n int
	s []int
}

func (s AS) self() AS { return s }

func (s *AS) pself() AS { return *s }

type EmbS struct{ AS }

type holder struct {
	n int
	a [2]int
}

type tally struct{ n int }

func (t tally) get() int { return t.n }

func (t *tally) pget() int { return t.n }

type outer struct{ tally }

type tarr struct{ a [2]int }

func (t tarr) first() int { return t.a[0] }

func (t tarr) get() int { return t.a[0] }

type getter interface{ get() int }

var pkgA = [2]int{1, 2}

var pkgAS = AS{[2]int{1, 2}, 3, nil}

func getA() [2]int { return pkgA }

func getAS() AS { return pkgAS }
''',
'err': ERRS + '''
type pStr struct{ n int }

func (p *pStr) String() string { return fmt.Sprint("P", p.n) }

type vStr int

func (v vStr) String() string { return fmt.Sprint("V", int(v)) }

type embS struct{ fmt.Stringer }

type strPlus interface {
	fmt.Stringer
	Error() string
}

var pkgStrPlus strPlus = &pErr{16}
''',
'any': ERRS + '''
type pt struct{ X, Y int }

const cInt = 7

const cFlt = 2.5

const cStr = "const"

const cTyped int32 = 8

var _ = errors.New

var _ = os.Args
''',
'con': '''
type IntSl []int

type IntMp map[string]int

type IntCh chan int

type node struct{ v int }

type NodeP *node

type Arr2 [2]int

type Pt struct{ X, Y int }

func mkSl() []int { return []int{7, 8} }

func mkMp() map[string]int { return map[string]int{"m": 5} }

func mkAr() [2]int { return [2]int{9, 10} }

func vOf(p *node) int { if p == nil { return -1 }; return p.v }

var pkgNL = []node{{1}, {2}}

var pkgC = struct {
	s IntSl
	m IntMp
	n node
	a Arr2
}{IntSl{11}, IntMp{"c": 12}, node{13}, Arr2{14, 15}}
''',
'num': '''
type Str string

type Num8 int8

type Bool bool

const cInt = 7

const cFlt = 2.5

const cStr = "const"
''',
}
IMPORTS = {'cpy': ['fmt'], 'err': ['errors', 'fmt', 'io', 'os', 'reflect', 'strings', 'time'], 'any': ['errors', 'fmt', 'io', 'os', 'time'], 'con': ['fmt'], 'num': ['fmt', 'os', 'time']}

FAMS = P[part]
if os.environ.get('ONLYFAMS'):   # a part of the part
    FAMS = {k: v for k, v in FAMS.items() if k in os.environ['ONLYFAMS'].split(',')}
if part == 'any':
    HEADX = EXTRA[part]
PERFAM = ns.get('PERFAM') or src[src.index("PERFAM = '''") + len("PERFAM = '''"):src.index("'''", src.index("PERFAM = '''") + 12)]
PERFAM = PERFAM[:PERFAM.index('func %(S)s(label')]
mod = os.path.basename(out.rstrip('/\\'))
os.makedirs(os.path.join(out, 'lib'), exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'lib', 'lib.go'), 'w', newline='\n').write('package lib\n\ntype Color int\n\nconst (\n\tNone Color = iota\n\tRed\n)\n\nfunc (c Color) String() string { return [...]string{"none", "red", "blue"}[c%3] }\n\nfunc Get() Color { return Red }\n')
SKIP = set()
skf = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'skip-%s.txt' % part)
if os.path.exists(skf) and len(sys.argv) > 3:
    SKIP = set(io.open(skf).read().split())
def mutated(code, M):
    # the mutation M runs after the store and before the value is shown
    i = code.find('{S}({L}, ')
    if i < 0: return None
    j = i + len('{S}({L}, '); d = 1; k = j
    while d:
        d += {'(': 1, ')': -1}.get(code[k], 0); k += 1
    X = code[j:k - 1]
    if code[:i].endswith('defer '):
        return code[:k] + '; ' + M + code[k:]
    if '{V}' in X:
        return code[:i] + 'rr := ' + X + '; ' + M + '; {S}({L}, rr)' + code[k:]
    return code[:i] + M + '; ' + code[i:]
calls, body = [], []
for fam, (T, Z, kinds) in FAMS.items():
    H, S = fam, 'show' + fam
    body.append(PERFAM % dict(H=H, T=T, S=S))
    if part == 'cpy' and fam in ('MV', 'IF'):
        body.append('func %s(label string, x %s) {\n\tif x == nil {\n\t\tfmt.Println(label, "nil")\n\t\treturn\n\t}\n\tfmt.Println(label, x%s())\n}\n' % (S, T, '' if fam == 'MV' else '.get'))
    elif part == 'con':
        body.append('func %s(label string, x %s) { fmt.Println(label, %s) }\n' % (S, T, CON[fam]))
    else:
        body.append(SHOW[part] % dict(S=S, T=T))
    for kind, kv in kinds.items():
        pre, V = kv[:2]
        M = kv[2] if len(kv) > 2 else ''
        for nm in re.findall(r'(?:^|; )(?:var )?(\w+)(?: :=| \w)', pre):   # a name of its own, so that no store's variable meets it
            if nm != '_':
                r = re.compile(r'(?<![\w."])%s(?![\w"])' % nm)
                pre, V, M = r.sub('q' + nm, pre), r.sub('q' + nm, V), r.sub('q' + nm, M)
        def sub(code):
            if T.startswith(('<-', 'chan')):
                code = code.replace('[]{T}', '[]({T})').replace('make(chan {T}', 'make(chan ({T})').replace('chan {T}', 'chan ({T})')
            return code.replace('{T}', T).replace('{V}', V).replace('{S}', S).replace('{H}', H).replace('{Z}', Z)
        for ctx, code in CTX.items():
            name = 'c%s_%s_%s' % (ctx, fam, kind)
            if name in SKIP: continue
            if M: code = mutated(code, M)
            if code is None: continue
            t = sub(code).replace('{L}', '"%s/%s/%s"' % (ctx, fam, kind))
            body.append('func %s() {\n%s\t%s\n}\n' % (name, '\t' + pre + '\n' if pre else '', t))
            calls.append(name)
        if not pre and not M:
            for ctx, code in PKG.items():
                name = 'c%s_%s_%s' % (ctx, fam, kind)
                if name in SKIP: continue
                N = 'v%s_%s_%s' % (ctx, fam, kind)
                body.append(sub(code).replace('{N}', N) + '\n')
                if ctx != 'kblank':
                    body.append('func %s() {\n\t%s("%s/%s/%s", %s)\n}\n' % (name, S, ctx, fam, kind, N))
                    calls.append(name)
main = 'func main() {\n' + ''.join('\t%s()\n' % c for c in calls) + '}\n'
imports = ''.join('\t"%s"\n' % i for i in IMPORTS[part])
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(HEAD % dict(mod=mod, imports=imports) + EXTRA[part] + '\n'.join(body) + '\n' + main)
print(part, len(calls), 'cases')
