# gen_fmatrix.py OUTDIR: writes a Go program that stores a func value of every written form through every kind of store,
# in both directions between a defined func type and its unnamed signature. Each case is one function c<ctx>_<fam>_<kind>.
import io, os, sys

out = sys.argv[1]
only_old = False
NOL = len(sys.argv) > 2 and sys.argv[2] == 'nolists'   # leave out the named slices and maps, whose types 1.26.11.1 does not build

# family: target type, show function, zero-ish second value, kinds: name -> (pre statement, value expression)
FAMS = {
    'W': ('W', 'showW', {
        'twin': ('', 'utf8.RuneCountInString'),
        'fn': ('', 'one'),
        'lit': ('', 'func(s string) int { return 30 + len(s) }'),
        'loc': ('loc := one', 'loc'),
        'un': ('var un func(string) int = one', 'un'),
        'cap': ('k := 4; un := func(s string) int { return k + len(s) }', 'un'),
        'mval': ('', 'num(5).add'),
        'mvar': ('n5 := num(6); add := n5.add', 'add'),
        'call': ('', 'mk()'),
        'fld': ('', 'pkgS.u'),
        'elem': ('', 'pkgL[0]'),
        'mapel': ('', 'pkgM["a"]'),
        'deref': ('', '*pkgP'),
        'asrt': ('', 'pkgI.(func(string) int)'),
        'recv': ('', '<-mkch()'),
        'par': ('', '(utf8.RuneCountInString)'),
        'parun': ('var un func(string) int = one', '(un)'),
        'nil': ('', 'nil'),
        'nilu': ('', 'pkgNil'),
        'conv': ('', '(func(string) int)(one)'),
        'alias': ('var al A = one', 'al'),
        'same': ('var same W = one', 'same'),
    }),
    'MW': ('MW', 'showMW', {
        'mexpr': ('', 'num.add'),
        'pmexpr': ('', '(num).add'),
        'mev': ('me := num.add', 'me'),
    }),
    'PW': ('PW', 'showPW', {
        'pexpr': ('', '(*node).add'),
        'pev': ('me := (*node).add', 'me'),
    }),
    'SP': ('SP', 'showSP', {
        'twin': ('', 'fmt.Sprintf'),
        'spv': ('spv := fmt.Sprintf', 'spv'),
        'lit': ('', 'func(f string, a ...any) string { return f }'),
        'fld': ('', 'pkgS.sp'),
    }),
    'U': ('func(string) int', 'showU', {
        'wloc': ('var wloc W = one', 'wloc'),
        'wcall': ('', 'mkW()'),
        'wfld': ('', 'pkgS.w'),
        'welem': ('', 'pkgWL[0]'),
        'wmap': ('', 'pkgWM["a"]'),
        'wderef': ('', '*pkgWP'),
        'wasrt': ('', 'pkgWI.(W)'),
        'wrecv': ('', '<-mkWch()'),
        'wconv': ('', 'W(one)'),
        'wnil': ('', 'pkgWNil'),
        'twin': ('', 'utf8.RuneCountInString'),
        'def': ('', 'lib.Make()'),
    }),
    'G': ('G[string]', 'showG', {
        'twin': ('', 'utf8.RuneCountInString'),
        'un': ('var un func(string) int = one', 'un'),
        'mval': ('', 'num(5).add'),
        'call': ('', 'mk()'),
    }),
    'D': ('lib.Def', 'showD', {
        'twin': ('', 'utf8.RuneCountInString'),
        'un': ('var un func(string) int = one', 'un'),
        'call': ('', 'mk()'),
        'fn': ('', 'one'),
    }),
    'M': ('M', 'showM', {
        'twin': ('', 'utf8.RuneCountInString'),
        'un': ('var un func(string) int = one', 'un'),
        'call': ('', 'mk()'),
        'mval': ('', 'num(5).add'),
    }),
}

# contexts: name -> body with {T} the type, {V} the value, {S} the show function, {L} the label, {H} the family's struct
CTX = {
    'assign': 'var x {T}; x = {V}; {S}({L}, x)',
    'vardecl': 'var x {T} = {V}; {S}({L}, x)',
    'varmulti': 'var x, y {T} = {V}, {V}; {S}({L}, x); {S}({L}, y)',
    'vargroup': 'var (\n\t\tx {T} = {V}\n\t\ty = 1\n\t)\n\t_ = y; {S}({L}, x)',
    'boxed': 'var x {T}; p := &x; x = {V}; {S}({L}, *p)',
    'boxeddecl': 'var x {T} = {V}; p := &x; {S}({L}, *p)',
    'deref': 'p := new({T}); *p = {V}; {S}({L}, *p)',
    'blank': 'var _ {T} = {V}',
    'field': 'var s H{H}; s.f = {V}; {S}({L}, s.f)',
    'pfield': 's := &H{H}{}; s.f = {V}; {S}({L}, s.f)',
    'promoted': 'var e E{H}; e.f = {V}; {S}({L}, e.f)',
    'ppromoted': 'e := Eq{H}{&H{H}{}}; e.f = {V}; {S}({L}, e.f)',
    'anonfield': 'var s struct{ f {T} }; s.f = {V}; {S}({L}, s.f)',
    'arrelem': 'var a [2]{T}; a[1] = {V}; {S}({L}, a[1])',
    'parrelem': 'a := new([2]{T}); a[1] = {V}; {S}({L}, a[1])',
    'slcelem': 'a := make([]{T}, 2); a[1] = {V}; {S}({L}, a[1])',
    'slcslc': 'a := [][]{T}{make([]{T}, 2)}; a[0][1] = {V}; {S}({L}, a[0][1])',
    'mapslc': 'a := map[string][]{T}{"a": make([]{T}, 2)}; a["a"][1] = {V}; {S}({L}, a["a"][1])',
    'mapelem': 'm := map[string]{T}{}; m["a"] = {V}; {S}({L}, m["a"])',
    'mapmap': 'm := map[string]map[int]{T}{"x": {}}; m["x"][1] = {V}; {S}({L}, m["x"][1])',
    'slcmap': 'm := []map[int]{T}{{}}; m[0][1] = {V}; {S}({L}, m[0][1])',
    'fldmap': 's := Mp{H}{m: map[string]{T}{}}; s.m["a"] = {V}; {S}({L}, s.m["a"])',
    'pmap': 'm := &map[string]{T}{}; (*m)["a"] = {V}; {S}({L}, (*m)["a"])',
    'callmap': 'm := map[string]{T}{}; g := func() map[string]{T} { return m }; g()["a"] = {V}; {S}({L}, m["a"])',
    'slcfield': 'h := make([]H{H}, 1); h[0].f = {V}; {S}({L}, h[0].f)',
    'mapfield': 'h := map[string]*H{H}{"a": {}}; h["a"].f = {V}; {S}({L}, h["a"].f)',
    'tuple': 'var x {T}; var n int; x, n = {V}, 1; _ = n; {S}({L}, x)',
    'tuplefld': 'var s H{H}; a := make([]{T}, 1); s.f, a[0] = {V}, {V}; {S}({L}, s.f); {S}({L}, a[0])',
    'tuplemap': 'var s H{H}; m := map[string]{T}{}; s.f, m["a"] = {V}, {V}; {S}({L}, s.f); {S}({L}, m["a"])',
    'redecl': 'var x {T}; x, n := {V}, 1; _ = n; {S}({L}, x)',
    'closure': 'var x {T}; func() { x = {V} }(); {S}({L}, x)',
    'ret': 'f := func() {T} { return {V} }; {S}({L}, f())',
    'retmulti': 'f := func() ({T}, error) { return {V}, nil }; x, _ := f(); {S}({L}, x)',
    'retnamed': 'f := func() (r {T}) { r = {V}; return }; {S}({L}, f())',
    'retnamedx': 'f := func() (r {T}) { return {V} }; {S}({L}, f())',
    'retdefer': 'f := func() (r {T}) { defer func() { r = {V} }(); return nil }; {S}({L}, f())',
    'retnmulti': 'f := func() (r {T}, err error) { return {V}, nil }; x, _ := f(); {S}({L}, x)',
    'retif': 'f := func(b bool) {T} { if b { return {V} }; return nil }; {S}({L}, f(true))',
    'retsw': 'f := func(b bool) {T} { switch { case b: return {V}; default: return nil } }; {S}({L}, f(true))',
    'arg': '{S}({L}, {V})',
    'argid': '{S}({L}, id{H}({V}))',
    'argmeth': 'var s H{H}; {S}({L}, s.use({V}))',
    'argpmeth': 's := &H{H}{}; s.set({V}); {S}({L}, s.f)',
    'argiface': 'var i I{H} = H{H}{}; {S}({L}, i.use({V}))',
    'argvar': 'f := id{H}; {S}({L}, f({V}))',
    'argfld': 's := struct{ g func({T}) {T} }{id{H}}; {S}({L}, s.g({V}))',
    'argmexpr': '{S}({L}, H{H}.use(H{H}{}, {V}))',
    'argvariadic': 'for _, x := range all{H}({V}, {V}) { {S}({L}, x) }',
    'arggeneric': '{S}({L}, ident[{T}]({V}))',
    'arggenmeth': 'var b Box[{T}]; b.Set({V}); {S}({L}, b.Get())',
    'argnewbox': 'b := NewBox[{T}]({V}); {S}({L}, b.Get())',
    'iife': '{S}({L}, func(x {T}) {T} { return x }({V}))',
    'iifetwo': '{S}({L}, func(n int, x {T}) {T} { return x }(1, {V}))',
    'iifevar': '{S}({L}, func(x ...{T}) {T} { return x[0] }({V}))',
    'litvar': 'f := func(x ...{T}) {T} { return x[0] }; {S}({L}, f({V}))',
    'deferlit': 'func() { defer func(x {T}) { {S}({L}, x) }({V}) }()',
    'deferfn': 'func() { defer {S}({L}, {V}) }()',
    'deferm': 'func() { s := &H{H}{}; defer func() { {S}({L}, s.f) }(); defer s.set({V}) }()',
    'gofn': 'c := make(chan {T}); go send[{T}](c, {V}); {S}({L}, <-c)',
    'golit': 'c := make(chan {T}); go func(x {T}) { c <- x }({V}); {S}({L}, <-c)',
    'append': 'a := append([]{T}{}, {V}); {S}({L}, a[0])',
    'appendtwo': 'var a []{T}; a = append(a, {V}, {V}); {S}({L}, a[1])',
    'appendfld': 's := Mp{H}{}; s.l = append(s.l, {V}); {S}({L}, s.l[0])',
    'send': 'c := make(chan {T}, 1); c <- {V}; {S}({L}, <-c)',
    'selsend': 'c := make(chan {T}, 1); select { case c <- {V}: default: }; {S}({L}, <-c)',
    'litkeyed': 's := H{H}{f: {V}}; {S}({L}, s.f)',
    'litunkeyed': 's := H{H}{{V}, 1}; {S}({L}, s.f)',
    'litptr': 's := &H{H}{f: {V}}; {S}({L}, s.f)',
    'litptrun': 's := &H{H}{{V}, 1}; {S}({L}, s.f)',
    'litslc': 'a := []{T}{{V}}; {S}({L}, a[0])',
    'litslckey': 'a := []{T}{1: {V}}; {S}({L}, a[1])',
    'litarr': 'a := [1]{T}{{V}}; {S}({L}, a[0])',
    'litarrdots': 'a := [...]{T}{{V}, 2: {V}}; {S}({L}, a[0]); {S}({L}, a[1]); {S}({L}, a[2])',
    'litmap': 'a := map[string]{T}{"a": {V}}; {S}({L}, a["a"])',
    'litslcst': 'a := []H{H}{{f: {V}}, {{V}, 1}}; {S}({L}, a[0].f); {S}({L}, a[1].f)',
    'litslcpst': 'a := []*H{H}{{f: {V}}, {{V}, 1}}; {S}({L}, a[0].f); {S}({L}, a[1].f)',
    'litmapst': 'a := map[string]H{H}{"a": {{V}, 1}}; {S}({L}, a["a"].f)',
    'litmapslc': 'a := map[string][]{T}{"a": {{V}}}; {S}({L}, a["a"][0])',
    'litslcslc': 'a := [][]{T}{{{V}}}; {S}({L}, a[0][0])',
    'litmapmap': 'a := map[string]map[string]{T}{"a": {"b": {V}}}; {S}({L}, a["a"]["b"])',
    'litanon': 's := struct{ f {T} }{{V}}; {S}({L}, s.f)',
    'litanonkey': 's := struct{ f {T} }{f: {V}}; {S}({L}, s.f)',
    'litembed': 'e := E{H}{H{H}{f: {V}}}; {S}({L}, e.f)',
    'litnamedslc': 'a := L{H}{{V}}; {S}({L}, a[0])',
    'litnamedmap': 'a := N{H}{"a": {V}}; {S}({L}, a["a"])',
    'litgen': 'b := Box[{T}]{{V}}; {S}({L}, b.v)',
    'litgenkey': 'b := &Box[{T}]{v: {V}}; {S}({L}, b.Get())',
    'convert': 'x := ({T})({V}); {S}({L}, x)',
    'yield': 'seq := func(yield func({T}) bool) { yield({V}) }; for x := range seq { {S}({L}, x) }',
    'forinit': 'var x {T}; n := 0; for x = {V}; n < 1; n++ { {S}({L}, x) }',
    'forpost': 'var x {T}; for n := 0; n < 2; x = {V} { n++ }; {S}({L}, x)',
    'ifinit': 'var x {T}; if x = {V}; true { {S}({L}, x) }',
    'swinit': 'var x {T}; switch x = {V}; { default: {S}({L}, x) }',
    'swbody': 'var x {T}; switch n := 1; n { case 1: x = {V} }; {S}({L}, x)',
    'iface': 'var i any = {T}({V}); x, ok := i.({T}); _ = ok; {S}({L}, x)',
    'pkgfield': 'pkgH{H}.f = {V}; {S}({L}, pkgH{H}.f)',
    'pkgvar': 'pkgX{H} = {V}; {S}({L}, pkgX{H})',
    'pkgmap': 'pkgN{H}["a"] = {V}; {S}({L}, pkgN{H}["a"])',
    'libfield': None,
}

# package-level declarations: only for values that need no statement before them
PKG = {
    'kvar': 'var {N} {T} = {V}',
    'kblank': 'var _ {T} = {V}',
    'kmulti': 'var {N}a, {N} {T} = {V}, {V}',
    'klit': 'var {N}s = H{H}{f: {V}}\n\nvar {N} = {N}s.f',
    'kslc': 'var {N}s = []{T}{{V}}\n\nvar {N} = {N}s[0]',
    'kmap': 'var {N}s = map[string]{T}{"a": {V}}\n\nvar {N} = {N}s["a"]',
    'kfunc': 'func {N}f() {T} { return {V} }\n\nvar {N} = {N}f()',
    'kfuncn': 'func {N}f() (r {T}, n int) { return {V}, 1 }\n\nvar {N}, _ = {N}f()',
}

# values fixed by the context: from func types that a multi-value source gives
FIXED = '''
func twoU() (func(string) int, int) { return one, 1 }

func pairU() (func(string) int, func(string) int) { return one, utf8.RuneCountInString }

func pairW() (W, W) { return one, one }

func take2(x, y W) W { return y }

func take2U(x, y func(string) int) func(string) int { return y }

func takeN(xs ...W) W { return xs[len(xs)-1] }

func retPair() (W, W) { return pairU() }

func retPairU() (func(string) int, func(string) int) { return pairW() }

func closed() chan func(string) int { c := make(chan func(string) int, 1); c <- one; close(c); return c }

func seqU(yield func(func(string) int) bool) { yield(one) }

func seqU2(yield func(int, func(string) int) bool) { yield(1, utf8.RuneCountInString) }

func fixed() {
	var x W
	var n int
	x, n = twoU()
	showW("fix assign", x)
	var y, z W = pairU()
	showW("fix var", y)
	showW("fix var", z)
	x, m := twoU()
	_ = m
	showW("fix redecl", x)
	showW("fix spread", take2(pairU()))
	showW("fix spread variadic", takeN(pairU()))
	a, b := retPair()
	showW("fix return", a)
	showW("fix return", b)
	var ok bool
	x, ok = pkgM["a"]
	showW("fix comma ok map", x)
	x, ok = <-mkch()
	showW("fix comma ok recv", x)
	x, ok = pkgI.(func(string) int)
	showW("fix comma ok assert", x)
	_ = ok
	_ = n
	for _, x = range pkgL {
		showW("fix range", x)
	}
	for _, x = range pkgM {
		showW("fix range map", x)
	}
	for x = range closed() {
		showW("fix range chan", x)
	}
	for x = range seqU {
		showW("fix range func", x)
	}
	for n, x = range seqU2 {
		showW("fix range func 2", x)
	}
	var px W
	ppx := &px
	for _, px = range pkgL {
		showW("fix range boxed", *ppx)
	}
	var hx HW
	for _, hx.f = range pkgL {
		showW("fix range field", hx.f)
	}
	var ax [2]W
	for _, ax[1] = range pkgL {
		showW("fix range elem", ax[1])
	}
	mx := map[string]W{}
	for _, mx["k"] = range pkgL {
		showW("fix range map elem", mx["k"])
	}
	for _, x := range pkgL {
		var y W = x
		showW("fix range own", y)
	}
	select {
	case x = <-mkch():
		showW("fix select", x)
	}
	select {
	case x, ok = <-mkch():
		showW("fix select ok", x)
	}
	var h HW
	h.f, h.n = twoU()
	showW("fix field", h.f)
	l := make([]W, 1)
	l[0], n = twoU()
	showW("fix elem", l[0])
	mw := map[string]W{}
	mw["a"], n = twoU()
	showW("fix map elem", mw["a"])
	p := new(W)
	*p, n = twoU()
	showW("fix deref", *p)
	go func(x, y W) {}(pairU())
	defer func(x, y W) { showW("fix defer", y) }(pairU())
	defer showBoth(pairU())

	var u func(string) int
	var v func(string) int
	u, v = pairW()
	showU("fix back assign", u)
	showU("fix back assign", v)
	showU("fix back spread", take2U(pairW()))
	u, v = retPairU()
	showU("fix back return", v)
	u, ok = pkgWM["a"]
	showU("fix back comma ok", u)
	u, ok = <-mkWch()
	showU("fix back recv", u)
	for _, u = range pkgWL {
		showU("fix back range", u)
	}
	xa, xb := x, u
	xa, xb = xb, xa
	showW("fix swap", xa)
	showU("fix swap", xb)
}

func showBoth(x, y W) { showW("fix defer fn", y) }
'''

HEAD = '''package main

import (
	"fmt"
	"unicode/utf8"

	"example.com/%(mod)s/lib"
)

type W func(string) int

type A = func(string) int

type MW func(num, string) int

type PW func(*node, string) int

type SP func(string, ...any) string

type G[T any] func(T) int

// M has a method.
type M func(string) int

func (m M) Peek() int { return m("peek") }

type num int

func (n num) add(s string) int { return int(n)*10 + len(s) }

type node struct{ v int }

func (n *node) add(s string) int { return n.v*10 + len(s) }

func one(s string) int { return len(s) }

func mk() func(string) int { return one }

func mkW() W { return one }

func mkch() chan func(string) int { c := make(chan func(string) int, 1); c <- one; return c }

func mkWch() chan W { c := make(chan W, 1); c <- one; return c }

type Src struct {
	u  func(string) int
	w  W
	sp func(string, ...any) string
}

var pkgS = Src{one, one, fmt.Sprintf}

var pkgL = []func(string) int{one}

var pkgM = map[string]func(string) int{"a": one}

var pkgU func(string) int = one

var pkgP = &pkgU

var pkgI any = pkgU

var pkgNil func(string) int

var pkgWL = []W{one}

var pkgWM = map[string]W{"a": one}

var pkgWV W = one

var pkgWP = &pkgWV

var pkgWI any = pkgWV

var pkgWNil W

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func (b *Box[T]) Get() T { return b.v }

func NewBox[T any](v T) *Box[T] { return &Box[T]{v} }

func ident[T any](v T) T { return v }

func send[T any](c chan T, v T) { c <- v }

func show(label string, isNil bool, f func() any) {
	if isNil {
		fmt.Println(label, "nil")
		return
	}
	fmt.Println(label, f())
}
'''

PERFAM = '''
type H%(H)s struct {
	f %(T)s
	n int
}

func (h H%(H)s) use(x %(T)s) %(T)s { return x }

func (h *H%(H)s) set(x %(T)s) { h.f = x }

type I%(H)s interface{ use(%(T)s) %(T)s }

type E%(H)s struct{ H%(H)s }

type Eq%(H)s struct{ *H%(H)s }

type Mp%(H)s struct {
	m map[string]%(T)s
	l []%(T)s
}

type L%(H)s []%(T)s

type N%(H)s map[string]%(T)s

var pkgH%(H)s H%(H)s

var pkgX%(H)s %(T)s

var pkgN%(H)s = map[string]%(T)s{}

func id%(H)s(x %(T)s) %(T)s { return x }

func all%(H)s(xs ...%(T)s) []%(T)s { return xs }

func %(S)s(label string, x %(T)s) { show(label, x == nil, func() any { return x(%(A)s) }) }
'''

ARGS = {'W': '"ab"', 'MW': '2, "ab"', 'PW': '&node{3}, "ab"', 'SP': '"%d", 7', 'U': '"ab"', 'G': '"ab"', 'D': '"ab"', 'M': '"ab"'}

if NOL:
    for k in ('litnamedslc', 'litnamedmap', 'pkgmap'):
        CTX.pop(k)
    import re
    PERFAM = re.sub(r'type [LN]%\(H\)s [^\n]*\n\n', '', PERFAM)
    PERFAM = re.sub(r'var pkgN%\(H\)s [^\n]*\n\n', '', PERFAM)

mod = os.path.basename(out.rstrip('/\\'))
os.makedirs(os.path.join(out, 'lib'), exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'lib', 'lib.go'), 'w', newline='\n').write(
    'package lib\n\ntype Def func(string) int\n\nfunc Make() Def { return func(s string) int { return 90 + len(s) } }\n')

calls, body = [], []

SKIP = set()
if only_old:
    for l in io.open(os.path.join(os.path.dirname(out.rstrip('/\\')), 'fmatrix-old.txt')):
        SKIP.add(l.strip())

for fam, (T, S, kinds) in FAMS.items():
    H = fam
    body.append(PERFAM % dict(H=H, T=T, S=S, A=ARGS[fam]))
    for kind, (pre, V) in kinds.items():
        for ctx, code in CTX.items():
            if code is None:
                continue
            if kind == 'nil' and ctx in ('redecl', 'arggeneric') and False:
                continue
            if ctx in ('appendtwo', 'varmulti') and kind == 'recv':
                pass
            name = 'c%s_%s_%s' % (ctx, fam, kind)
            if name in SKIP:
                continue
            t = code.replace('{T}', T).replace('{V}', V).replace('{S}', S).replace('{H}', H).replace('{L}', '"%s/%s/%s"' % (ctx, fam, kind))
            lines = '\t' + pre + '\n' if pre else ''
            body.append('func %s() {\n%s\t%s\n}\n' % (name, lines, t))
            calls.append(name)
        if not pre:
            for ctx, code in PKG.items():
                name = 'c%s_%s_%s' % (ctx, fam, kind)
                if name in SKIP:
                    continue
                N = 'v%s_%s_%s' % (ctx, fam, kind)
                body.append(code.replace('{T}', T).replace('{V}', V).replace('{H}', H).replace('{N}', N) + '\n')
                if ctx != 'kblank':
                    body.append('func %s() {\n\t%s("%s/%s/%s", %s)\n}\n' % (name, S, ctx, fam, kind, N))
                    calls.append(name)

main = 'func main() {\n' + ''.join('\t%s()\n' % c for c in calls)
if not only_old or 'fixed' not in SKIP:
    body.append(FIXED)
    main += '\tfixed()\n'
main += '}\n'
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(HEAD % dict(mod=mod) + '\n'.join(body) + '\n' + main)
print(len(calls), 'cases')
