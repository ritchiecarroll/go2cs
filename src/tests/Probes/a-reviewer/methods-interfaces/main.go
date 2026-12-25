// gen10 writes random programs over methods and interfaces: value and pointer receivers, method values and
// expressions, embedding by value and by pointer with promotion and shadowing, interface values in maps,
// slices and any, type switches and assertions, fmt with String and Error methods.
//
// usage: gen10 [-seed=S] [-count=N] [-ops=K] [-drop=file] [-skip=file] > main.go
//
// Every operation is one source line that starts with at(ID). The generator does not know which operations
// are valid Go: compile with "go build -gcflags=-e", put the IDs of the lines that fail in the drop file,
// and generate again until it compiles. Trace lines carry the program and the operation ID.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

type prog struct {
	id                                  int
	r                                   *rand.Rand
	A, B, C, E, Num, List, Fn, MP, W, H string
	cPtr, ecPtr, ebPtr                  bool
	vals, ptrs, ifs, structs, types     []string
}

func recv(ptr bool, v, t string) string {
	if ptr {
		return "(" + v + " *" + t + ")"
	}
	return "(" + v + " " + t + ")"
}

func (p *prog) decls(w *strings.Builder) {
	r := p.r
	f := func(format string, a ...any) { fmt.Fprintf(w, format, a...) }
	A, B, C, E := p.A, p.B, p.C, p.E
	f("type %s struct {\n\tn   int\n\ts   string\n\tarr [2]int\n}\n\n", A)
	f("func %s Get() int { return a.n + a.arr[1] }\n", recv(r.Intn(3) == 0, "a", A))
	f("func %s Inc()     { a.n++; a.arr[1] += 2 }\n", recv(r.Intn(4) != 0, "a", A))
	f("func %s Set(k int) { a.n = k; a.s += \"s\" }\n", recv(r.Intn(5) != 0, "a", A))
	f("func (a %s) With(k int) %s { a.n += k; a.arr[0] = k; return a }\n", A, A)
	f("func %s Later() func() int { return func() int { a.n++; return a.n } }\n", recv(r.Intn(2) == 0, "a", A))
	if k := r.Intn(3); k > 0 {
		f("func %s String() string { return fmt.Sprintf(\"A<%%s %%d>\", a.s, a.n) }\n", recv(k == 2, "a", A))
	}
	f("\ntype %s struct {\n\tn    int\n\tName string\n}\n\n", B)
	bGet := r.Intn(3)
	if bGet > 0 {
		f("func %s Get() int { return b.n * 2 }\n", recv(bGet == 2, "b", B))
	}
	if r.Intn(2) == 0 {
		f("func (b *%s) Inc() { b.n += 10 }\n", B)
	}
	if k := r.Intn(3); k > 0 {
		f("func %s Error() string { return \"B!\" + b.Name }\n", recv(k == 2, "b", B))
	}
	if r.Intn(3) == 0 {
		f("func (b %s) String() string { return \"B:\" + b.Name }\n", B)
	}
	p.cPtr = r.Intn(2) == 0
	star := func(b bool) string {
		if b {
			return "*"
		}
		return ""
	}
	f("\ntype %s struct {\n\t%s%s\n\tx int\n", C, star(p.cPtr), A)
	if r.Intn(4) == 0 {
		f("\tn int\n")
	}
	f("}\n\n")
	if k := r.Intn(4); k >= 2 {
		f("func %s Get() int { return c.%s.Get() + c.x + 100 }\n", recv(k == 3, "c", C), A)
	}
	if r.Intn(4) == 0 {
		f("func (c *%s) Inc() { c.x++; c.%s.Inc() }\n", C, A)
	}
	if k := r.Intn(4); k >= 2 {
		f("func %s String() string { return fmt.Sprintf(\"C[%%d]\", c.x) }\n", recv(k == 3, "c", C))
	}
	p.ecPtr, p.ebPtr = r.Intn(2) == 0, r.Intn(2) == 0
	f("\ntype %s struct {\n\t%s%s\n\t%s%s\n\ttag string\n}\n\n", E, star(p.ecPtr), C, star(p.ebPtr), B)
	if bGet > 0 && r.Intn(3) == 0 {
		f("func (e %s) Get() int { return e.%s.Get() - e.%s.Get() }\n", E, C, B)
	}
	f("\ntype %s int\n\n", p.Num)
	f("func (n %s) Get() int { return int(n) * 3 }\n", p.Num)
	if r.Intn(4) != 0 {
		f("func (n *%s) Inc() { *n++ }\n", p.Num)
	} else {
		f("func (n %s) Inc() { n++ }\n", p.Num)
	}
	if r.Intn(2) == 0 {
		f("func (n %s) String() string { return fmt.Sprintf(\"Num(%%d)\", int(n)) }\n", p.Num)
	}
	f("\ntype %s []int\n\n", p.List)
	f("func (l %s) Get() int {\n\tt := 0\n\tfor _, v := range l {\n\t\tt += v\n\t}\n\treturn t\n}\n", p.List)
	if r.Intn(2) == 0 {
		f("func (l %s) Inc() { l[0]++ }\n", p.List)
	} else {
		f("func (l *%s) Inc() { *l = append(*l, len(*l)) }\n", p.List)
	}
	if r.Intn(3) == 0 {
		f("func (l %s) String() string { return fmt.Sprintf(\"List%%d\", len(l)) }\n", p.List)
	}
	f("\ntype %s func() int\n\nfunc (f %s) Get() int { return f() + 1 }\n", p.Fn, p.Fn)
	f("\ntype %s map[string]int\n\nfunc (m %s) Get() int { return m[\"k\"] }\nfunc (m %s) Inc()     { m[\"k\"]++ }\n", p.MP, p.MP, p.MP)
	f("\ntype %s struct {\n\tGetter\n\tn int\n}\n\nfunc (w %s) Twice() int { return w.Get() * 2 }\n", p.W, p.W)
	f("\ntype %s struct {\n\tA %s\n\tb %s\n\tP *%s\n\tN %s\n\tG Getter\n\tg Getter\n\tE error\n\tS fmt.Stringer\n}\n\n", p.H, A, B, A, p.Num)
}

func (p *prog) pools() {
	A, B, C := p.A, p.B, p.C
	cA, eC, eB := "c."+A, "e."+C, "e."+B
	p.vals = []string{"a", "b", "*pa", "*pb", "c", "*pc", "e", "*pe", cA, eC, eC + "." + A, eB, "pc." + A, "pe." + C, "pe." + B,
		"num", "*pnum", "lst", "fn", "mp", "w", "h", "h.A", "h.b", "h.N", "a", "c", "e", "num"}
	p.ptrs = []string{"pa", "pb", "pc", "pe", "pnum", "&a", "&b", "&c", "&e", "&num", "&lst", "&" + cA, "&" + eC, "&" + eB, "&h.A", "h.P", "pa", "pc", "pe"}
	p.ifs = []string{"g", "g2", "ic", "gi", "sr", "er", "w.Getter", "h.G", "h.g", "h.E", "h.S", "gs[0]", "gs[len(gs)-1]", "gm[\"k\"]", "g", "gi", "sr"}
	p.structs = []string{"a", "b", "pa", "pb", "c", "pc", "e", "pe", cA, eC, eC + "." + A, eB, "h.A", "h.b", "w"}
	p.types = []string{A, "*" + A, B, "*" + B, C, "*" + C, p.E, "*" + p.E, p.Num, "*" + p.Num, p.List, "*" + p.List, p.Fn, p.MP, p.W,
		"Getter", "Incer", "GI", "Setter", "fmt.Stringer", "error", "int", "string", A, "*" + A, "Getter"}
}

func (p *prog) pick(xs []string) string { return xs[p.r.Intn(len(xs))] }
func (p *prog) k() int                  { return p.r.Intn(7) + 1 }

type op struct {
	guards []string
	try    bool
}

func (o *op) guard(g string) {
	for _, x := range o.guards {
		if x == g {
			return
		}
	}
	o.guards = append(o.guards, g)
}

// note records the conditions an expression needs before it may be evaluated.
func (o *op) note(e string, called bool) string {
	if strings.Contains(e, "gs[") {
		o.guard("len(gs) > 0")
	}
	if strings.Contains(e, "xs[") {
		o.guard("len(xs) > 0")
	}
	if strings.Contains(e, "h.P") {
		o.guard("h.P != nil")
	}
	if called {
		o.guard(e + " != nil")
	}
	return e
}

func paren(e string) string {
	if strings.HasPrefix(e, "*") || strings.HasPrefix(e, "&") {
		return "(" + e + ")"
	}
	return e
}

// rc is a receiver: a value, a pointer or an interface.
func (p *prog) rc(o *op) string {
	switch p.r.Intn(4) {
	case 0:
		return paren(o.note(p.pick(p.ptrs), false))
	case 1:
		return o.note(p.pick(p.ifs), true)
	}
	return paren(p.pick(p.vals))
}

// ex is any expression that can go into an interface.
func (p *prog) ex(o *op) string {
	switch p.r.Intn(6) {
	case 0, 1:
		return o.note(p.pick(p.ptrs), false)
	case 2:
		return o.note(p.pick(p.ifs), true)
	case 3:
		if p.r.Intn(2) == 0 {
			return o.note(p.pick([]string{"x", "x2", "xs[0]", "xs[len(xs)-1]"}), false)
		}
	}
	return p.pick(p.vals)
}

func (p *prog) iface(o *op) string {
	if p.r.Intn(3) == 0 {
		return o.note(p.pick([]string{"x", "x2", "xs[0]", "xs[len(xs)-1]", "x"}), false)
	}
	return o.note(p.pick(p.ifs), false)
}

func (p *prog) mtype() string {
	t := p.pick(p.types)
	if strings.HasPrefix(t, "*") {
		return "(" + t + ")"
	}
	return t
}

func (p *prog) lit() string {
	amp := func(b bool) string {
		if b {
			return "&"
		}
		return ""
	}
	a := fmt.Sprintf("%s{n: %d, s: \"l\"}", p.A, p.k())
	b := fmt.Sprintf("%s{n: %d, Name: \"lb\"}", p.B, p.k())
	c := fmt.Sprintf("%s{%s: %s%s, x: %d}", p.C, p.A, amp(p.cPtr), a, p.k())
	switch p.r.Intn(4) {
	case 0:
		return a
	case 1:
		return b
	case 2:
		return c
	}
	return fmt.Sprintf("%s{%s: %s%s, %s: %s%s, tag: \"t\"}", p.E, p.C, amp(p.ecPtr), c, p.B, amp(p.ebPtr), b)
}

func (p *prog) dump() string {
	A, B, C := p.A, p.B, p.C
	return fmt.Sprintf("tr(\"st\", a.n, a.s, a.arr, b.n, b.Name, pa.n, pa.arr, pb.n, c.x, c.%s.n, c.%s.arr, pc.x, e.%s.x, e.%s.%s.n, e.%s.n, pe.tag, int(num), int(*pnum), []int(lst), mp[\"k\"], w.n, h.A.n, h.b.n, int(h.N), len(gs), len(gm), len(xs), g == nil, ic == nil, x == nil)",
		A, A, C, C, A, B)
}

func (p *prog) gen(o *op) string {
	r := p.r
	q := strconv.Quote
	switch r.Intn(116) / 4 {
	case 0, 1, 2:
		return fmt.Sprintf("tr(\"get\", %s.Get())", p.rc(o))
	case 3, 4:
		return fmt.Sprintf("%s.Inc()", p.rc(o))
	case 5:
		if r.Intn(2) == 0 {
			return fmt.Sprintf("%s.Set(%d)", p.rc(o), p.k())
		}
		return fmt.Sprintf("tr(\"tw\", w.Twice(), %s.Twice())", p.rc(o))
	case 6:
		switch r.Intn(3) {
		case 0:
			return fmt.Sprintf("tr(\"with\", %s.With(%d).n)", p.rc(o), p.k())
		case 1:
			return fmt.Sprintf("%s = %s.With(%d)", p.pick(p.vals), p.rc(o), p.k())
		}
		return fmt.Sprintf("f0 = %s.Later()", p.rc(o))
	case 7, 8:
		switch r.Intn(4) {
		case 0:
			return fmt.Sprintf("f0 = %s.Get", p.rc(o))
		case 1:
			return fmt.Sprintf("f1 = %s.Inc", p.rc(o))
		case 2:
			return fmt.Sprintf("{ mv := %s.Set; mv(%d); mv(%d) }", p.rc(o), p.k(), p.k())
		}
		return fmt.Sprintf("f0 = func() int { return %s.Get() }", p.rc(o))
	case 9, 10:
		if r.Intn(3) == 0 {
			return "if f1 != nil { f1() }"
		}
		return "if f0 != nil { tr(\"f0\", f0()) }"
	case 11, 12:
		t := p.mtype()
		switch r.Intn(4) {
		case 0:
			return fmt.Sprintf("tr(\"mx\", %s.Get(%s))", t, p.ex(o))
		case 1:
			return fmt.Sprintf("%s.Inc(%s)", t, p.ex(o))
		case 2:
			return fmt.Sprintf("{ mx := %s.Get; tr(\"mxs\", mx(%s), mx(%s)) }", t, p.ex(o), p.ex(o))
		}
		e := p.ex(o)
		return fmt.Sprintf("{ mx := %s.Inc; mx(%s); mx(%s) }", t, e, e)
	case 13, 14, 15, 16:
		e := p.ex(o)
		switch r.Intn(8) {
		case 0:
			return fmt.Sprintf("gs = append(gs, %s)", e)
		case 1:
			return fmt.Sprintf("gm[\"k\"] = %s", e)
		case 2:
			return fmt.Sprintf("xs = append(xs, %s)", e)
		case 3:
			return fmt.Sprintf("h.P = %s", o.note(p.pick(p.ptrs), false))
		}
		lhs := p.pick([]string{"g", "g2", "ic", "gi", "sr", "er", "x", "x2", "w.Getter", "h.G", "h.g", "h.E", "h.S", "g", "x", "gi"})
		if lhs == "w.Getter" && (strings.Contains(e, "w") || strings.Contains(e, "x") || strings.Contains(e, "g") || strings.Contains(e, "h.") || strings.Contains(e, "ic") || strings.Contains(e, "sr") || strings.Contains(e, "er")) {
			e = p.pick([]string{"a", "num", "&a", "pa", "lst", "mp", "c", "pc"})
		}
		return fmt.Sprintf("%s = %s", lhs, e)
	case 17, 18:
		s := p.pick(p.structs)
		switch r.Intn(10) {
		case 0, 1:
			return s + ".n++"
		case 2:
			return fmt.Sprintf("%s.n += %d", s, p.k())
		case 3:
			return s + ".s += \"x\""
		case 4:
			return fmt.Sprintf("%s.arr[1] += %d", s, p.k())
		case 5:
			return fmt.Sprintf("%s.x += %d", s, p.k())
		case 6:
			return fmt.Sprintf("%s += %d", p.pick([]string{"num", "*pnum", "h.N", "lst[0]", "mp[\"k\"]"}), p.k())
		case 7:
			return fmt.Sprintf("lst = append(lst, %d)", p.k())
		case 8:
			return s + ".Name += \"y\""
		}
		return fmt.Sprintf("%s.%s.n += %d", s, p.A, p.k())
	case 19:
		A, B, C := p.A, p.B, p.C
		switch r.Intn(4) {
		case 0:
			return fmt.Sprintf("%s = %s", p.pick(p.vals), p.pick(p.vals))
		case 1:
			return fmt.Sprintf("*%s = %s", paren(o.note(p.pick(p.ptrs), false)), p.pick(p.vals))
		case 2:
			return fmt.Sprintf("%s = %s", p.pick(p.vals), p.lit())
		}
		return p.pick([]string{"pa = &a", "pa = &c." + A, "pa = c." + A, "pa = e." + C + "." + A, "pa = &e." + C + "." + A, "pc = &e." + C, "pc = e." + C,
			"pb = &e." + B, "pb = e." + B, "pb = &b", "pnum = &num", "pnum = &h.N", "pa = &h.A", "pc = &c", "pe = &e"})
	case 20:
		v := paren(p.pick(p.vals))
		if r.Intn(2) == 0 {
			return fmt.Sprintf("{ cp := %s; cp.Inc(); cp.n += 5; tr(\"cp\", cp.Get(), %s.Get()) }", v, v)
		}
		return fmt.Sprintf("{ cp := %s; pcp := &cp; pcp.Inc(); tr(\"cp2\", cp.Get(), %s.Get()) }", v, v)
	case 21, 22:
		i := p.iface(o)
		if r.Intn(3) == 0 {
			t := p.pick(p.types)
			switch r.Intn(3) {
			case 0:
				return fmt.Sprintf("if t, ok := %s.(%s); ok { tr(\"as\", %s, t.Get()) } else { tr(\"as no\", %s) }", i, t, q(t), q(t))
			case 1:
				return fmt.Sprintf("if t, ok := %s.(%s); ok { tr(\"as\", %s, t) } else { tr(\"as no\", %s, t) }", i, t, q(t), q(t))
			}
			o.try = true
			return fmt.Sprintf("tr(\"as!\", %s.(%s))", i, t)
		}
		var b strings.Builder
		bind := r.Intn(5) != 0
		if bind {
			fmt.Fprintf(&b, "switch t := %s.(type) { ", i)
		} else {
			fmt.Fprintf(&b, "switch %s.(type) { ", i)
		}
		used := map[string]bool{}
		for n := 2 + r.Intn(3); n > 0; n-- {
			t := p.pick(p.types)
			if used[t] {
				continue
			}
			used[t] = true
			if t2 := p.pick(p.types); r.Intn(6) == 0 && !used[t2] {
				used[t2] = true
				fmt.Fprintf(&b, "case %s, %s: tr(\"ts\", %s", t, t2, q(t+"|"+t2))
				if bind {
					b.WriteString(", t")
				}
				b.WriteString("); ")
				continue
			}
			switch {
			case !bind:
				fmt.Fprintf(&b, "case %s: tr(\"ts\", %s); ", t, q(t))
			case r.Intn(3) == 0:
				fmt.Fprintf(&b, "case %s: tr(\"ts\", %s, t.Get()); ", t, q(t))
			case r.Intn(4) == 0:
				fmt.Fprintf(&b, "case %s: t.Inc(); tr(\"ts\", %s, fmt.Sprintf(\"%%T\", t)); ", t, q(t))
			default:
				fmt.Fprintf(&b, "case %s: tr(\"ts\", %s, t); ", t, q(t))
			}
		}
		if r.Intn(2) == 0 {
			b.WriteString("case nil: tr(\"ts\", \"nil\"); ")
		}
		if r.Intn(2) == 0 {
			b.WriteString("default: tr(\"ts\", \"default\"); ")
		}
		b.WriteString("}")
		return b.String()
	case 23:
		switch r.Intn(5) {
		case 0:
			o.try = true
			return fmt.Sprintf("tr(\"eq\", %s == %s)", p.iface(o), p.iface(o))
		case 1:
			return fmt.Sprintf("tr(\"nil\", %s == nil)", p.iface(o))
		case 2:
			o.try = true
			return fmt.Sprintf("tr(\"eqc\", %s == %s)", p.iface(o), p.ex(o))
		case 3:
			return fmt.Sprintf("tr(\"eqv\", %s == %s)", p.pick(p.vals), p.pick(p.vals))
		}
		return fmt.Sprintf("tr(\"eqp\", %s == %s)", o.note(p.pick(p.ptrs), false), o.note(p.pick(p.ptrs), false))
	case 24:
		switch r.Intn(6) {
		case 0:
			return "for i, v := range gs { tr(\"rg\", i, v.Get()) }"
		case 1:
			return "for _, v := range xs { if gg, ok := v.(Getter); ok { tr(\"rx\", gg.Get()) } else { tr(\"rx no\") } }"
		case 2:
			return "for k, v := range gm { tr(\"rm\", k, v.Get()) }"
		case 3:
			return "for _, v := range gs { if ii, ok := v.(Incer); ok { ii.Inc() } }"
		case 4:
			return "for _, v := range xs { if ss, ok := v.(fmt.Stringer); ok { tr(\"rs\", ss.String()) } }"
		}
		return "for _, v := range xs { switch t := v.(type) { case Getter: tr(\"rt\", t.Get()); case error: tr(\"rt\", t.Error()); default: tr(\"rt\", \"other\") } }"
	}
	// fmt
	switch r.Intn(10) {
	case 0, 1, 2, 3:
		return fmt.Sprintf("tr(\"fmt\", fmt.Sprintf(%s, %s))", q(p.pick([]string{"%v", "%v", "%+v", "%s", "%d", "%T", "%#v", "%q", "%x", "%v"})), p.ex(o))
	case 4:
		return fmt.Sprintf("tr(\"spr\", fmt.Sprint(%s, %s))", p.ex(o), p.ex(o))
	case 5:
		return fmt.Sprintf("tr(\"ln\", %s)", p.ex(o))
	case 6:
		return fmt.Sprintf("if er != nil { tr(\"ef\", fmt.Errorf(\"wrap %%d: %%w\", %d, er)) }", p.k())
	case 7:
		return p.pick([]string{"if er != nil { tr(\"es\", er.Error()) }", "if sr != nil { tr(\"ss\", sr.String()) }", "if h.E != nil { tr(\"es\", h.E.Error()) }", "if h.S != nil { tr(\"ss\", h.S.String()) }"})
	case 8:
		o.try = true
		t := p.pick([]string{p.B, "*" + p.B, p.A, "*" + p.E, "Getter"})
		return fmt.Sprintf("if er != nil { var t %s; ok := errors.As(fmt.Errorf(\"w: %%w\", er), &t); tr(\"asE\", ok, ok && errors.Is(er, er)) }", t)
	}
	return fmt.Sprintf("tr(\"fmt2\", fmt.Sprintf(\"%%v|%%+v|%%s\", %s, %s, %s))", p.ex(o), p.ex(o), p.ex(o))
}

func (p *prog) body(w *strings.Builder, nops int, drop map[int]bool) {
	f := func(format string, a ...any) { fmt.Fprintf(w, format, a...) }
	A, B, C, E := p.A, p.B, p.C, p.E
	r := p.r
	amp := func(b bool, alias, fresh string) string {
		if !b {
			return fresh
		}
		if r.Intn(2) == 0 {
			return "&" + alias
		}
		return "&" + fresh
	}
	f("func p%03d() {\n", p.id)
	f("\ta := %s{n: 1, s: \"a\"}\n\tb := %s{n: 2, Name: \"b\"}\n\tpa := &%s{n: 3, s: \"pa\"}\n\tpb := &b\n", A, B, A)
	f("\tc := %s{%s: %s, x: 5}\n\tpc := &c\n", C, A, amp(p.cPtr, "a", fmt.Sprintf("%s{n: 4, s: \"ca\"}", A)))
	cl := fmt.Sprintf("%s{%s: %s, x: 6}", C, A, amp(p.cPtr, "a", fmt.Sprintf("%s{n: 7, s: \"eca\"}", A)))
	f("\te := %s{%s: %s, %s: %s, tag: \"e\"}\n\tpe := &e\n", E, C, amp(p.ecPtr, "c", cl), B, amp(p.ebPtr, "b", fmt.Sprintf("%s{n: 8, Name: \"eb\"}", B)))
	f("\tnum := %s(9)\n\tpnum := &num\n\tlst := %s{1, 2, 3}\n\tfn := %s(func() int { return a.n * 10 })\n\tmp := %s{\"k\": 1}\n", p.Num, p.List, p.Fn, p.MP)
	f("\tw := %s{Getter: num, n: 10}\n\th := %s{A: a, b: b, N: num}\n", p.W, p.H)
	f("\tvar g, g2 Getter\n\tvar ic Incer\n\tvar gi GI\n\tvar sr fmt.Stringer\n\tvar er error\n\tvar x, x2 any\n\tvar gs []Getter\n\tgm := map[string]Getter{}\n\tvar xs []any\n\tvar f0 func() int\n\tvar f1 func()\n")
	f("\tg, gi, ic, x = num, pnum, pnum, a\n\tgs = append(gs, num)\n\tgm[\"k\"] = pnum\n\txs = append(xs, a, num)\n\ter = errors.New(\"e0\")\n")
	for j := 1; j <= nops; j++ {
		var o op
		var s string
		if j%8 == 0 {
			s = p.dump()
		} else {
			s = p.gen(&o)
		}
		id := p.id*100 + j
		if drop[id] {
			continue
		}
		if len(o.guards) > 0 {
			s = "if " + strings.Join(o.guards, " && ") + " { " + s + " }"
		}
		if o.try {
			s = "try(func() { " + s + " })"
		}
		f("\tat(%d); %s\n", id, s)
	}
	f("\tat(%d); %s\n", p.id*100+99, p.dump())
	f("\t_, _, _, _, _, _, _, _ = pb, pc, pe, pnum, fn, w, h, g2\n\t_, _, _, _, _, _, _, _ = ic, gi, sr, er, x2, gm, f0, f1\n}\n\n")
}

func readIDs(name string) map[int]bool {
	m := map[int]bool{}
	if name == "" {
		return m
	}
	fh, err := os.Open(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		if n, err := strconv.Atoi(strings.TrimSpace(sc.Text())); err == nil {
			m[n] = true
		}
	}
	return m
}

func main() {
	seed := flag.Int64("seed", 1, "seed")
	count := flag.Int("count", 100, "programs")
	nops := flag.Int("ops", 60, "operations per program (at most 98)")
	dropf := flag.String("drop", "", "file of operation IDs to leave out")
	skipf := flag.String("skip", "", "file of program numbers to leave out")
	flag.Parse()
	drop, skip := readIDs(*dropf), readIDs(*skipf)
	var w strings.Builder
	w.WriteString(`package main

import (
	"errors"
	"fmt"
)

type Getter interface{ Get() int }
type Incer interface{ Inc() }
type Setter interface{ Set(int) }
type GI interface {
	Getter
	Incer
}

var cur, opn int

func at(n int) { opn = n }

func tr(args ...any) {
	fmt.Printf("%03d.%05d| ", cur, opn)
	fmt.Println(args...)
}

func try(f func()) {
	defer func() {
		if e := recover(); e != nil {
			tr("panic", e)
		}
	}()
	f()
}

func run(id int, f func()) {
	cur, opn = id, 0
	defer func() {
		if e := recover(); e != nil {
			tr("PANIC", e)
		}
	}()
	f()
}

var _ = errors.New

`)
	var ids []int
	for i := 1; i <= *count; i++ {
		if skip[i] {
			continue
		}
		p := &prog{id: i, r: rand.New(rand.NewSource(*seed*1000003 + int64(i)))}
		sfx := fmt.Sprintf("%03d", i)
		p.A, p.B, p.C, p.E, p.Num, p.List, p.Fn, p.MP, p.W, p.H = "A"+sfx, "B"+sfx, "C"+sfx, "E"+sfx, "Num"+sfx, "List"+sfx, "Fn"+sfx, "MP"+sfx, "W"+sfx, "H"+sfx
		p.decls(&w)
		p.pools()
		p.body(&w, *nops, drop)
		ids = append(ids, i)
	}
	w.WriteString("func main() {\n")
	for _, i := range ids {
		fmt.Fprintf(&w, "\trun(%d, p%03d)\n", i, i)
	}
	w.WriteString("}\n")
	os.Stdout.WriteString(w.String())
}
