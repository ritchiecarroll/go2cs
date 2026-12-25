import os, sys
name, out, names, st, dp = sys.argv[1], sys.argv[2], sys.argv[3].split(','), sys.argv[4], sys.argv[5]
# names: type names in package main; st: name of the type in package store; dp: name of the type in package depot
def w(p, s):
    os.makedirs(os.path.dirname(p), exist_ok=True); open(p, 'w').write(s)
w(f"{out}/go.mod", f"module {name}\n\ngo 1.26\n")
w(f"{out}/order.txt", "store/kinds\nstore\ndepot/parts\ndepot\n.\n")
w(f"{out}/store/kinds/kinds.go", '''package kinds

type Store interface {
	Get(k string) string
	Put(k, v string) int
}

type Mem map[string]string

func (m Mem) Get(k string) string { return m[k] }
func (m Mem) Put(k, v string) int { m[k] = v; return len(m) }
''')
w(f"{out}/store/store.go", f'''package store

import "{name}/store/kinds"

// An embedded interface of a subpackage, one method overridden.
type {st} struct {{
	kinds.Store
	n int
}}

func (s *{st}) Get(k string) string {{ s.n++; return "wrapped " + s.Store.Get(k) }}

func New() kinds.Store {{ return &{st}{{Store: kinds.Mem{{}}}} }}

func Count(s kinds.Store) int {{
	if w, ok := s.(*{st}); ok {{
		return w.n
	}}
	return -1
}}

func Direct() (string, int, int) {{
	s := &{st}{{Store: kinds.Mem{{"a": "1"}}}}
	g := s.Get("a")
	return g, s.Put("b", "2"), s.n
}}
''')
w(f"{out}/depot/parts/parts.go", '''package parts

type Base struct{ N string }

func (b Base) Name() string   { return "base " + b.N }
func (b *Base) Rename(n string) { b.N = n }
func (b Base) Size() int      { return len(b.N) }

type Named interface {
	Name() string
	Size() int
}
''')
w(f"{out}/depot/depot.go", f'''package depot

import "{name}/depot/parts"

// An embedded struct of a subpackage, one method overridden by value and one by pointer.
type {dp} struct {{
	parts.Base
	calls int
}}

func (d {dp}) Name() string {{ return "depot over " + d.Base.Name() }}
func (d *{dp}) Size() int   {{ d.calls++; return 100 + d.Base.Size() }}

func New(n string) parts.Named {{ return &{dp}{{Base: parts.Base{{N: n}}}} }}

func Direct() (string, int, string, int) {{
	d := &{dp}{{Base: parts.Base{{N: "x"}}}}
	d.Rename("yz")
	n := d.Name()
	s := d.Size()
	var v parts.Named = d
	return n, s, v.Name(), v.Size() + d.calls
}}
''')
decl, calls = [], []
for i, n in enumerate(names):
    f = "ABCD"[i % 4]
    calls.append(f"\ttest_{n}()\n")
    if f == "A":
        decl.append(f'''// {n}: an embedded interface, overridden by a pointer and by a value receiver.
type {n} struct {{
	base
	n int
}}

func (x *{n}) Put(k, v string) int {{ x.n++; return x.base.Put(k, "["+v+"]") * 100 }}
func (x {n}) Limit() string        {{ return "{i} over " + x.base.Limit() }}

type outer_{n} struct{{ *{n} }}

func test_{n}() {{
	x := &{n}{{base: mem{{}}}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_{n}{{x}}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println({i}, s, x.n, len(x.base.(mem)))
}}
''')
    elif f == "B":
        decl.append(f'''// {n}: an embedded struct, a value method overridden by value and another by pointer.
type {n} struct {{
	impl
	n int
}}

func (x {n}) Get(k string) string {{ return "<" + x.impl.Get(k) + ">" }}
func (x *{n}) Limit() string      {{ x.n++; return "{i} limit" }}

type outer_{n} struct{{ {n} }}

func test_{n}() {{
	x := &{n}{{impl: impl{{tag: "t"}}}}
	var b base = x
	o := &outer_{n}{{*x}}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println({i}, s, x.n, x.hits, o.n, o.hits)
}}
''')
    elif f == "C":
        decl.append(f'''// {n}: a pointer embed, two methods overridden by value.
type {n} struct{{ *impl }}

func (x {n}) Get(k string) string {{ return "{{" + x.impl.Get(k) + "}}" }}
func (x {n}) Extra() string       {{ return "{i} extra" }}

func test_{n}() {{
	x := {n}{{&impl{{tag: "p"}}}}
	var b base = x
	y := x
	var e interface{{ Extra() string }} = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println({i}, s, x.hits)
}}
''')
    else:
        decl.append(f'''// {n}: defined over a struct that promotes, one method of its own.
type src_{n} struct{{ *impl }}

func (s src_{n}) Get(k string) string {{ return "src " + s.impl.Get(k) }}

type {n} src_{n}

func (x {n}) Limit() string {{ return "{i} defined over " + x.impl.Limit() }}

func test_{n}() {{
	x := {n}{{&impl{{tag: "d"}}}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_{n}(x).Get("a"), b.Limit())
	fmt.Println({i}, s, x.hits)
}}
''')
main = f'''package main

import (
	"fmt"
	"math/rand"
	"unicode/utf8"

	"{name}/depot"
	"{name}/store"
)

type base interface {{
	Get(k string) string
	Put(k, v string) int
	Limit() string
}}

type mem map[string]string

func (m mem) Get(k string) string {{ return m[k] }}
func (m mem) Put(k, v string) int {{ m[k] = v; return len(m) }}
func (m mem) Limit() string       {{ return "mem" }}

type impl struct {{
	tag  string
	hits int
}}

func (i impl) Get(k string) string  {{ return i.tag + ":" + k }}
func (i *impl) Put(k, v string) int {{ i.hits++; return i.hits }}
func (i impl) Limit() string        {{ return "impl " + i.tag }}
func (i impl) Extra() string        {{ return "extra " + i.tag }}

func use[B base](b B) string {{ return fmt.Sprint(b.Get("g"), "|", b.Put("p", "q"), "|", b.Limit()) }}
func viaIface(b base) string {{ return fmt.Sprint(b.Get("i"), "|", b.Put("p", "q"), "|", b.Limit()) }}

{chr(10).join(decl)}
func main() {{
{"".join(calls)}	s := store.New()
	p := s.Put("a", "1")
	g := s.Get("a")
	d1, d2, d3 := store.Direct()
	fmt.Println("store", p, g, s.Get("zz"), store.Count(s), d1, d2, d3)
	n := depot.New("abc")
	nm := n.Name()
	e1, e2, e3, e4 := depot.Direct()
	fmt.Println("depot", nm, n.Size(), n.Size(), e1, e2, e3, e4)
	fmt.Println(rand.New(rand.NewSource(1)).Intn(1), utf8.RuneLen('é'))
}}
'''
import re
main = re.sub(r"\bbase\b", "kv", main)
w(f"{out}/main.go", main)
