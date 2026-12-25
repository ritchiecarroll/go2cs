# gen_tmatrix.py OUTDIR [alias|def|both]: a Go program that declares every type constructor over every kind of inner type, as an
# alias and as a defined type, half of the inner declarations after their use, and uses each in a variable, a function and %T.
import io, os, sys
out = sys.argv[1]; which = sys.argv[2] if len(sys.argv) > 2 else 'both'
INNER = {
 'bool': 'bool', 'str': 'string', 'err': 'error', 'int': 'int', 'any': 'any', 'emp': 'interface{}', 'byte': 'byte', 'rune': 'rune', 'f64': 'float64', 'cplx': 'complex128', 'uptr': 'uintptr', 'unsp': 'unsafe.Pointer',
 'dur': 'time.Duration', 'purl': '*url.URL', 'url': 'url.URL', 'fi': 'fs.FileInfo', 'hf': 'http.HandlerFunc', 'req': '*http.Request', 'rw': 'http.ResponseWriter', 'wr': 'io.Writer', 'ctx': 'context.Context', 'cf': 'context.CancelFunc',
 'lcol': 'lib.Color', 'lfn': 'lib.Fn', 'lbox': 'lib.Box[bool]', 'lst': 'lib.Struct', 'lal': 'lib.Alias', 'lpal': '*lib.Struct', 'lif': 'lib.Iface',
 'own': 'Own', 'pown': '*Own', 'oif': 'OwnI', 'ofn': 'OwnFn', 'ofm': 'OwnFnM', 'stop': 'stopFn', 'efn': 'errFn', 'asl': 'boolList', 'amp': 'errMap', 'gen': 'Gen[string]', 'gal': 'genBool', 'gfn': 'GenFn[bool]',
 'anon': 'struct{ A int; B bool }', 'fn0': 'func()', 'fnb': 'func(bool) error', 'fnv': 'func(string, ...any) bool', 'slb': '[]bool', 'arb': '[2]bool', 'mpb': 'map[string]bool', 'chb': 'chan bool', 'roe': '<-chan error', 'pbool': '*bool', 'perr': '*error', 'late': 'lateFn', 'lateT': 'Late',
}
OUTER = {
 'id': '{I}', 'fparam': 'func({I})', 'fres': 'func() {I}', 'fboth': 'func({I}, int) ({I}, error)', 'fnamed': 'func(a {I}, b bool) (r {I}, err error)', 'fvar': 'func(int, ...{I})', 'sl': '[]{I}', 'arr': '[3]{I}', 'mapv': 'map[string]{I}', 'ch': 'chan {P}',
 'ptr': '*{I}', 'nest': 'func(func({I}) bool) {I}', 'slfn': '[]func({I}) {I}', 'st': 'struct{ F {I}; G func({I}) bool }', 'ifc': 'interface{ M({I}) {I} }', 'mapfn': 'map[string]func({I}) bool', 'genr': 'Gen[{I}]', 'genfn': 'Gen[func({I}) bool]', 'chfn': '<-chan func({I}) error', 'two': 'func(stopFn, {I}) (errFn, {I})',
}
HEAD = '''package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"time"
	"unsafe"

	"example.com/%(mod)s/lib"
)

var _ = context.Background

var _ io.Writer

var _ fs.FileInfo

var _ http.Handler

var _ url.URL

var _ time.Duration

var _ unsafe.Pointer

type Own struct{ N int }

type OwnI interface{ Do(bool) error }

type OwnFn func(*Own) bool

type OwnFnM func(string) error

func (OwnFnM) Do(bool) error { return nil }

type stopFn = func(*Own, int) bool

type errFn = func(error) error

type boolList = []bool

type errMap = map[string]error

type Gen[T any] struct{ V T }

type genBool = Gen[bool]

type GenFn[T any] func(T) bool

func show(label string, p any) { fmt.Printf("%%s %%T\\n", label, p) }
'''
TAIL = '''
type lateFn = func(lateStop) lateErr

type lateStop = func(Late) bool

type lateErr = error

type Late struct{ F lateStop }
'''
mod = os.path.basename(out.rstrip('/\\'))
os.makedirs(os.path.join(out, 'lib'), exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'lib', 'lib.go'), 'w', newline='\n').write('''package lib

type Color int

type Fn func(string) bool

type Box[T any] struct{ V T }

type Struct struct{ N int }

type Alias = func(string, ...bool) error

type Iface interface{ Get() bool }
''')
body, calls = [], []
for o, of in OUTER.items():
    for i, it in INNER.items():
        P = '(%s)' % it if it.startswith('<-') else it
        t = of.replace('{I}', it).replace('{P}', P)
        for w, eq in (('a', '= '), ('d', '')):
            if which == 'alias' and w == 'd' or which == 'def' and w == 'a':
                continue
            if w == 'd' and o == 'id' and i == 'lal': continue   # refused by name, GO2CS2023
            n = '%s_%s_%s' % (w, o, i)
            body.append('type T%s %s%s\n\nvar v%s T%s\n\nfunc f%s(x T%s) T%s { return x }\n\nfunc c%s() { v%s = f%s(v%s); show("%s", &v%s) }\n' % (n, eq, t, n, n, n, n, n, n, n, n, n, n, n))
            calls.append('c' + n)
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(HEAD % dict(mod=mod) + '\n' + '\n'.join(body) + TAIL + '\nfunc main() {\n' + ''.join('\t%s()\n' % c for c in calls) + '}\n')
print(len(calls), 'types')
