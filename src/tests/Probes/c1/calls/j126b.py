# j126b.py : prints a program of defer and go calls with 15 to 20 arguments: methods, variadic ones, embedded and nil receivers.
def ps(n,t='int',s=0): return ', '.join(f'a{i} {t}' for i in range(s,n))
R=lambda a,b: ', '.join(str(i) for i in range(a,b))
print(f'''package main

import (
	"errors"
	"fmt"
)

type T struct{{ s string; arr [2]int }}

func (t T) V(tag string, {ps(17)}) {{ fmt.Println("V", tag, t.s, t.arr, a0, a16) }}
func (t *T) P(tag string, {ps(17)}) {{ fmt.Println("P", tag, t == nil, a0, a16); if t != nil {{ fmt.Println(t.s, t.arr) }} }}
func (t *T) Var(tag string, {ps(15)}, rest ...string) {{ fmt.Println("Var", tag, t.s, a14, len(rest), rest) }}
func (t *T) Self(tag string, {ps(17)}) *T {{ fmt.Println("Self", tag, t.s, a16); return t }}

type I interface{{ V(tag string, {ps(17)}) }}

type Gen[K any] struct{{ k K }}

func (g *Gen[K]) Do(k K, {ps(17)}) {{ fmt.Println("Do", g.k, k, a16) }}
func (g Gen[K]) Dv(k K, {ps(17)}) {{ fmt.Println("Dv", g.k, k, a16) }}

type setter[X any] interface {{
	*X
	Set(tag string, {ps(17)})
}}
type Num struct{{ n int }}
func (n *Num) Set(tag string, {ps(17)}) {{ n.n += a16; fmt.Println("Set", tag, n.n) }}
func viaPT[X any, PT setter[X]](x *X) {{
	defer PT(x).Set("witness", {R(0,17)})
	fmt.Println("viaPT")
}}

func arrs(p *[2]int, a [2]int, st T, e error, f func() string, m map[string]int, {ps(14)}) {{ fmt.Println("arrs", *p, a, st, e, f(), m, a13) }}
func grow(p *int, q *int, {ps(17)}) {{ *p += a16; *q += *p; fmt.Println("grow", *p, *q) }}
func ev(s string, i int) int {{ fmt.Println("ev", s, i); return i }}
func recv(s string) *T {{ fmt.Println("recv", s); return &T{{s: s}} }}
func strs(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q string) {{ fmt.Println(a + b + c + d + e + f + g + h + i + j + k + l + m + n + o + p + q) }}
func anys({ps(17,'any')}) {{ fmt.Println(a0, a1, a2, a16) }}
func floats({ps(17,'float32')}) {{ fmt.Println(a0, a1, a2, a16) }}

var pkg = &T{{s: "pkg"}}
var fn = func({ps(17)}) {{ fmt.Println("fn one", a16) }}

type box struct{{ t *T; f func({ps(17)}); g Gen[string] }}

func try(name string, f func()) {{
	defer func() {{ if r := recover(); r != nil {{ fmt.Println(name, "recovered:", r) }} }}()
	fmt.Println("--", name)
	f()
}}

func main() {{
	x := 5
	try("literal", func() {{
		s := "seen"
		defer func(tag string, {ps(17)}) {{ fmt.Println("lit", tag, s, a0, a16) }}("l", x, {R(1,17)})
		s, x = "changed", 6
	}})
	try("literal recovers", func() {{
		defer func({ps(17)}) {{ fmt.Println("in", recover(), a0) }}(x, {R(1,17)})
		panic("boom")
	}})
	try("variadic literal", func() {{
		defer func(tag string, {ps(6)}, rest ...int) {{ defer func(z int) {{ fmt.Println("z", z, recover()) }}(a5); fmt.Println("vl", tag, rest); panic("again") }}("v", x, {R(1,19)})
		x++
	}})
	try("literal result", func() {{
		defer func({ps(17)}) (int, error) {{ fmt.Println("res", a0); return a0, nil }}(x, {R(1,17)})
		x++
	}})
	try("order", func() {{
		defer recv("a").P("t", ev("1", 1), ev("2", 2), {R(2,16)}, ev("last", 9))
		fmt.Println("body")
	}})
	try("nil pointer", func() {{
		var t *T
		defer t.P("nil", x, {R(1,17)})
		t = pkg
	}})
	try("nil interface", func() {{
		var i I
		defer fmt.Println("runs")
		defer i.V("nil", x, {R(1,17)})
		fmt.Println("not reached")
	}})
	try("nil func", func() {{
		var f func({ps(17)})
		defer f(x, {R(1,17)})
		fmt.Println("reached")
	}})
	try("nil deref", func() {{
		var t *T
		defer t.V("nil", x, {R(1,17)})
		fmt.Println("not reached")
	}})
	try("variadic", func() {{
		t := &T{{s: "one"}}
		r := []string{{"a", "b"}}
		b := box{{t: t}}
		defer b.t.Var("spread", x, {R(1,15)}, r...)
		defer b.t.Var("loose", x, {R(1,15)}, "p", r[0])
		defer b.t.Var("none", x, {R(1,15)})
		r[0] = "A"
		b.t = &T{{s: "two"}}
	}})
	try("fields", func() {{
		b := &box{{t: &T{{s: "one"}}, f: fn, g: Gen[string]{{"g"}}}}
		defer b.t.P("field", x, {R(1,17)})
		defer b.t.V("field", x, {R(1,17)})
		defer b.f(x, {R(1,17)})
		defer b.g.Do("do", {R(0,17)})
		defer b.g.Dv("dv", {R(0,17)})
		defer b.t.Self("inner", {R(0,17)}).Self("outer", x, {R(1,17)})
		b.t = &T{{s: "two"}}
		b.g.k = "changed"
		b.f = nil
	}})
	try("package", func() {{
		defer pkg.P("package", x, {R(1,17)})
		defer pkg.V("package", x, {R(1,17)})
		defer fn(x, {R(1,17)})
		old, of := pkg, fn
		pkg, fn = &T{{s: "new"}}, nil
		defer func() {{ pkg, fn = old, of }}()
	}})
	try("array receiver", func() {{
		t := T{{s: "arr", arr: [2]int{{1, 2}}}}
		defer t.V("copy", x, {R(1,17)})
		defer t.P("addr", x, {R(1,17)})
		t.arr[0], t.s = 9, "arr2"
	}})
	try("args", func() {{
		a, n, m := [2]int{{1, 2}}, 1, map[string]int{{"k": 1}}
		p, q := 1, 2
		defer func() {{ fmt.Println("p q", p, q) }}()
		defer grow(&p, &q, x, {R(1,17)})
		defer arrs(&a, a, T{{arr: a}}, errors.New("e"), func() string {{ return fmt.Sprint("n", n) }}, m, x, {R(1,14)})
		defer arrs(&a, a, T{{}}, nil, func() string {{ return "s" }}, nil, x, {R(1,14)})
		a[0], n, m["k"] = 7, 8, 9
	}})
	try("typed", func() {{
		s := "s"
		defer strs(s, {', '.join('"%s"'%chr(97+i) for i in range(16))})
		defer pkg.V(s+"x", {R(0,17)})
		defer anys(x, "str", nil, {R(3,16)}, 'c')
		defer anys(x, s, 2.5, {R(3,16)}, x)
		f := float32(1.5)
		defer floats(f, 2, 'a', {', '.join(f'{i}+f' for i in range(3,16))}, 1<<3)
		s = "t"
	}})
	try("boxed", func() {{
		f := fn
		set := func() {{ f = nil }}
		defer f(x, {R(1,17)})
		set()
		var i I = T{{s: "i"}}
		seti := func() {{ i = T{{s: "j"}} }}
		defer i.V("boxed", x, {R(1,17)})
		seti()
		v := T{{s: "v"}}
		pv := &v
		defer v.V("boxed", x, {R(1,17)})
		pv.s = "w"
	}})
	try("witness", func() {{ n := Num{{1}}; viaPT(&n); fmt.Println(n) }})
	try("method values", func() {{
		t := T{{s: "mv"}}
		f, g := t.V, (*T).P
		defer f("value", x, {R(1,17)})
		defer g(&t, "expr", x, {R(1,17)})
		defer T.V(t, "texpr", x, {R(1,17)})
		defer I.V(t, "iexpr", x, {R(1,17)})
		t.s = "changed"
	}})
	try("builtins", func() {{
		defer print({', '.join(['x']*17)}, "\\n")
		defer println({R(0,18)})
	}})
	done := make(chan bool)
	b := &box{{t: &T{{s: "go"}}}}
	go func(tag string, {ps(17)}) {{ fmt.Println("golit", tag, a0); done <- true }}("g", x, {R(1,17)})
	<-done
	go func(tag string, {ps(6)}, rest ...int) {{ fmt.Println("govl", tag, rest); done <- true }}("g", x, {R(1,19)})
	<-done
	go func(c chan bool, {ps(17)}) {{ defer close(c); b.t.Self("gosync", {R(0,17)}).Var("x", {R(0,15)}, "r") }}(done, x, {R(1,17)})
	<-done
	func() {{
		defer func() {{ fmt.Println("go nil interface", recover() != nil) }}()
		var i I
		go i.V("nil", x, {R(1,17)})
	}}()
}}
''')
