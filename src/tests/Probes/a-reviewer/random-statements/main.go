// gen9 writes random statement programs over a small safe subset of Go that always ends: scoping and
// shadowing, closures, defer / panic / recover, labelled jumps, goto, fallthrough, every range form,
// select, type switches and multiple assignment, nested into each other at random. Each program is one
// function pNNN that prints a trace; main runs them all, each under recover.
// usage: gen9 [-seed=S] [-count=N] [-fuel=F] [-only=I] [skipfile] > main.go
// It avoids what Go leaves unspecified: no map with two keys is ranged, a closure call is never mixed
// with other operands, no append result is aliased, every loop has a counter nothing can lower.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

type vr struct {
	name, typ string
	ro        bool
}
type target struct {
	label string
	loop  bool
	used  bool
}
type G struct {
	r       *rand.Rand
	scopes  [][]vr
	targets []*target
	fuel    int
	depth   int
	uniq    int
	ret     string // "top", "void" or "int": what a return statement may be here
}

var pools = map[string][]string{
	"int":    {"x", "y", "z", "n", "i", "k"},
	"string": {"s", "t", "w"},
	"bool":   {"ok", "b"},
	"fn":     {"f", "h"},
}
var allNames = []string{"x", "y", "z", "n", "i", "k", "s", "t", "w", "ok", "b", "f", "h", "v", "a", "c"}
var strLits = []string{`"a"`, `"bc"`, `"h\u00e9\u00e9"`, `"\u65e5\u672c"`, `""`, `"q"`}

func (g *G) n() int { g.uniq++; return g.uniq }
func (g *G) pick(xs []string) string { return xs[g.r.Intn(len(xs))] }
func (g *G) push() { g.scopes = append(g.scopes, nil) }
func (g *G) pop()  { g.scopes = g.scopes[:len(g.scopes)-1] }
func (g *G) inTop(name string) bool {
	for _, v := range g.scopes[len(g.scopes)-1] {
		if v.name == name {
			return true
		}
	}
	return false
}
func (g *G) decl(name, typ string, ro bool) {
	top := g.scopes[len(g.scopes)-1]
	for i := range top {
		if top[i].name == name {
			top[i] = vr{name, typ, ro}
			return
		}
	}
	g.scopes[len(g.scopes)-1] = append(top, vr{name, typ, ro})
}
func (g *G) vis(typ string, rw bool) []string {
	seen := map[string]bool{}
	var out []string
	for i := len(g.scopes) - 1; i >= 0; i-- {
		for j := len(g.scopes[i]) - 1; j >= 0; j-- {
			v := g.scopes[i][j]
			if seen[v.name] {
				continue
			}
			seen[v.name] = true
			if v.typ == typ && (!rw || !v.ro) {
				out = append(out, v.name)
			}
		}
	}
	return out
}

// newName picks a name not yet declared in the innermost scope; it often shadows an outer one.
func (g *G) newName(typ string) string {
	pool := pools[typ]
	if pool == nil || g.r.Intn(10) < 3 {
		pool = allNames
	}
	var free []string
	for _, n := range pool {
		if !g.inTop(n) {
			free = append(free, n)
		}
	}
	if len(free) == 0 {
		return fmt.Sprintf("u%d", g.n())
	}
	return g.pick(free)
}

func (g *G) iterm() string {
	c := []string{fmt.Sprint(g.r.Intn(10)), fmt.Sprint(g.r.Intn(4)), "st.n", fmt.Sprintf("st.arr[%d]", g.r.Intn(3)), fmt.Sprintf("sl[%d]", g.r.Intn(3)), "len(sl)", `m["a"]`, `m["b"]`, "*p"}
	for _, v := range g.vis("int", false) {
		c = append(c, v, v)
	}
	for _, v := range g.vis("string", false) {
		c = append(c, "len("+v+")")
	}
	return g.pick(c)
}
func (g *G) ie(d int) string {
	if d <= 0 || g.r.Intn(3) == 0 {
		return g.iterm()
	}
	a := g.ie(d - 1)
	switch g.r.Intn(7) {
	case 0, 1:
		return "(" + a + " + " + g.ie(d-1) + ")"
	case 2:
		return "(" + a + " - " + g.ie(d-1) + ")"
	case 3:
		return fmt.Sprintf("(%s * %d)", a, 2+g.r.Intn(3))
	case 4:
		return fmt.Sprintf("(%s %% %d)", a, 2+g.r.Intn(4))
	case 5:
		return fmt.Sprintf("(%s / %d)", a, 2+g.r.Intn(3))
	}
	return fmt.Sprintf("(%s & %d)", a, 1+g.r.Intn(7))
}
func (g *G) se(d int) string {
	c := []string{g.pick(strLits), "st.s", "fmt.Sprint(" + g.ie(1) + ")"}
	for _, v := range g.vis("string", false) {
		c = append(c, v, v)
	}
	if d > 0 && g.r.Intn(3) == 0 {
		return "(" + g.se(d-1) + " + " + g.se(d-1) + ")"
	}
	return g.pick(c)
}

// sgrow is a string that grows by a constant at most: one variable plus literals.
func (g *G) sgrow() string {
	c := []string{g.pick(strLits), "fmt.Sprint(" + g.ie(1) + ")"}
	for _, v := range g.vis("string", false) {
		c = append(c, v, "("+v+" + "+g.pick(strLits)+")")
	}
	return g.pick(c)
}
func (g *G) be(d int) string {
	if d <= 0 || g.r.Intn(4) == 0 {
		c := []string{"(" + g.ie(1) + " < " + g.ie(1) + ")", "(" + g.ie(1) + " == " + g.ie(0) + ")", "(" + g.ie(1) + "%2 == 0)", "(" + g.ie(1) + " > " + fmt.Sprint(g.r.Intn(8)) + ")", "(len(sl) > " + fmt.Sprint(3+g.r.Intn(3)) + ")", "(" + g.se(0) + " == " + g.se(0) + ")"}
		for _, v := range g.vis("bool", false) {
			c = append(c, v, v, "!"+v)
		}
		return g.pick(c)
	}
	switch g.r.Intn(3) {
	case 0:
		return "(" + g.be(d-1) + " && " + g.be(d-1) + ")"
	case 1:
		return "(" + g.be(d-1) + " || " + g.be(d-1) + ")"
	}
	return "!" + g.be(d-1)
}
func (g *G) ilv() string {
	c := []string{"st.n", fmt.Sprintf("st.arr[%d]", g.r.Intn(3)), fmt.Sprintf("sl[%d]", g.r.Intn(3)), `m["a"]`, `m["b"]`, "*p"}
	for _, v := range g.vis("int", true) {
		c = append(c, v, v, v)
	}
	return g.pick(c)
}
func (g *G) tr() string {
	args := []string{fmt.Sprintf("\"t%d\"", g.n())}
	for k := 1 + g.r.Intn(3); k > 0; k-- {
		switch g.r.Intn(6) {
		case 0, 1, 2:
			args = append(args, g.ie(2))
		case 3:
			args = append(args, g.se(1))
		case 4:
			args = append(args, g.be(1))
		default:
			args = append(args, g.pick([]string{"st", "sl", "m", "ifc", "st.arr", "len(fns)"}))
		}
	}
	return "tr(" + strings.Join(args, ", ") + ")"
}

func (g *G) simple() string {
	switch g.r.Intn(16) {
	case 0, 1:
		return g.tr()
	case 2, 3:
		return g.ilv() + " = " + g.ie(2)
	case 4:
		return g.ilv() + " " + g.pick([]string{"+=", "-=", "*=", "|=", "^="}) + " " + g.ie(1)
	case 5:
		return g.ilv() + g.pick([]string{"++", "--"})
	case 6:
		if vs := g.vis("string", true); len(vs) > 0 {
			return g.pick(vs) + " = " + g.sgrow()
		}
		return "st.s = " + g.sgrow()
	case 7:
		if vs := g.vis("bool", true); len(vs) > 0 {
			return g.pick(vs) + " = " + g.be(1)
		}
		return g.tr()
	case 8, 9: // a declaration that often shadows
		typ := g.pick([]string{"int", "int", "string", "bool"})
		var e string
		switch typ {
		case "int":
			e = g.ie(2)
		case "string":
			e = g.sgrow()
		default:
			e = g.be(1)
		}
		name := g.newName(typ)
		g.decl(name, typ, false)
		return fmt.Sprintf("%s := %s\ntr(\"d%d\", %s)", name, e, g.n(), name)
	case 10: // swaps and multiple assignment
		a, b := g.ilv(), g.ilv()
		if a == b {
			return a + ", st.arr[0] = st.arr[0], " + a
		}
		switch g.r.Intn(3) {
		case 0:
			return a + ", " + b + " = " + b + ", " + a
		case 1:
			return a + ", " + b + " = " + g.ie(1) + ", " + g.ie(1)
		}
		return a + ", " + b + " = " + b + ", (" + a + " + " + b + ")"
	case 11: // one new, one reused
		if vs := g.vis("int", true); len(vs) > 0 {
			old := g.pick(vs)
			if g.inTop(old) {
				name := g.newName("int")
				if name != old {
					e1, e2 := g.ie(1), g.ie(1)
					g.decl(name, "int", false)
					return fmt.Sprintf("%s, %s := %s, %s\ntr(\"d%d\", %s, %s)", old, name, e1, e2, g.n(), old, name)
				}
			}
		}
		return g.tr()
	case 12:
		return g.pick([]string{"sl = append(sl, " + g.ie(1) + ")", "m[\"b\"] += " + g.ie(1), "delete(m, \"b\")", "ifc = " + g.ie(1), "ifc = " + g.se(0), "ifc = st", "ifc = nil", "ifc = sl", "st.arr = [3]int{" + g.ie(0) + ", " + g.ie(0) + ", " + g.ie(0) + "}"})
	case 13:
		c := []string{"p = &st.n", fmt.Sprintf("p = &st.arr[%d]", g.r.Intn(3)), "p = &pv"}
		for _, v := range g.vis("int", true) {
			c = append(c, "p = &"+v)
		}
		return g.pick(c)
	case 14:
		k := g.r.Intn(3)
		id := g.n()
		return g.pick([]string{
			fmt.Sprintf("{\ncp := st\ncp.arr[%d] = %s\ncp.s += \"!\"\ntr(\"c%d\", cp, st)\nif %s {\nst = cp\n}\n}", k, g.ie(1), id, g.be(1)),
			fmt.Sprintf("{\nar := st.arr\nar[%d] += %s\ntr(\"c%d\", ar, st.arr, ar == st.arr)\n}", k, g.ie(1), id),
			fmt.Sprintf("{\nqq := &st\nqq.arr[%d]++\nqq.n += %s\ntr(\"c%d\", *qq, st.n)\n}", k, g.ie(1), id),
			fmt.Sprintf("{\nal := sl\nal[%d] += %s\ntr(\"c%d\", al, sl)\n}", k, g.ie(1), id),
			fmt.Sprintf("{\nv, ok := m[%s]\ntr(\"c%d\", v, ok)\n}", g.pick([]string{`"a"`, `"b"`, `"zz"`}), id),
			fmt.Sprintf("{\nold := ifc\nifc = st\nst.arr[%d]++\ntr(\"c%d\", ifc, old, st.arr)\n}", k, id),
		})
	default:
		if vs := g.vis("fn", false); len(vs) > 0 { // a closure call stands alone
			f := g.pick(vs)
			if g.r.Intn(2) == 0 {
				return fmt.Sprintf("tr(\"call%d\", %s())", g.n(), f)
			}
			return g.ilv() + " = " + f + "()"
		}
		return g.tr()
	}
}

func (g *G) stmts(n int) string {
	var out []string
	for i := 0; i < n; i++ {
		out = append(out, g.stmt())
	}
	return strings.Join(out, "\n")
}
func (g *G) block(n int) string {
	g.push()
	s := g.stmts(n)
	g.pop()
	return s
}
func (g *G) body() string { return g.block(1 + g.r.Intn(4)) }

// breakable runs gen with a new jump target and puts the label in front only if something used it.
func (g *G) breakable(loop bool, gen func() string) string {
	t := &target{label: fmt.Sprintf("L%d", g.n()), loop: loop}
	g.targets = append(g.targets, t)
	s := gen()
	g.targets = g.targets[:len(g.targets)-1]
	lbl := ""
	if t.used {
		lbl = t.label + ":\n"
	}
	if strings.Contains(s, "@LABEL@\n") {
		return strings.Replace(s, "@LABEL@\n", lbl, 1)
	}
	return lbl + s
}
func (g *G) jump() string {
	if len(g.targets) == 0 {
		return g.tr()
	}
	var loops []*target
	for _, t := range g.targets {
		if t.loop {
			loops = append(loops, t)
		}
	}
	cond := g.be(1)
	switch g.r.Intn(5) {
	case 0:
		return "if " + cond + " {\nbreak\n}"
	case 1:
		if len(loops) > 0 {
			return "if " + cond + " {\ncontinue\n}"
		}
	case 2, 3:
		if len(loops) > 0 {
			t := loops[g.r.Intn(len(loops))]
			t.used = true
			return "if " + cond + " {\n" + g.pick([]string{"continue ", "break "}) + t.label + "\n}"
		}
	}
	t := g.targets[g.r.Intn(len(g.targets))]
	t.used = true
	return "if " + cond + " {\nbreak " + t.label + "\n}"
}

// lit runs gen as the body of a function literal: jump targets do not cross it.
func (g *G) lit(ret string, gen func() string) string {
	saveT, saveR := g.targets, g.ret
	g.targets, g.ret = nil, ret
	g.push()
	s := gen()
	g.pop()
	g.targets, g.ret = saveT, saveR
	return s
}
func (g *G) capture() string { // a closure stored for later, over whatever is in scope
	e := g.ie(2)
	if vs := g.vis("int", true); len(vs) > 0 && g.r.Intn(2) == 0 {
		v := g.pick(vs)
		return fmt.Sprintf("fns = append(fns, func() int {\n%s++\nreturn %s + %s\n})", v, v, e)
	}
	return "fns = append(fns, func() int { return " + e + " })"
}
func (g *G) callAll() string {
	return fmt.Sprintf("for _, fn := range fns {\ntr(\"fns%d\", fn())\n}", g.n())
}

func (g *G) stmt() string {
	g.fuel--
	if g.fuel <= 0 || g.depth >= 4 {
		return g.simple()
	}
	g.depth++
	defer func() { g.depth-- }()
	id := g.n()
	switch g.r.Intn(34) {
	case 0, 1: // if with a header that declares
		g.push()
		defer g.pop()
		x := g.newName("int")
		e := g.ie(2)
		g.decl(x, "int", false)
		out := fmt.Sprintf("if %s := %s; %s {\ntr(\"if%d\", %s)\n%s\n}", x, e, g.be(1), id, x, g.body())
		if g.r.Intn(2) == 0 {
			s := g.newName("string")
			e2 := g.sgrow()
			g.decl(s, "string", false)
			out += fmt.Sprintf(" else if %s := %s; %s {\ntr(\"elif%d\", %s)\n%s\n}", s, e2, g.be(1), id, s, g.body())
		}
		if g.r.Intn(2) == 0 {
			out += fmt.Sprintf(" else {\ntr(\"else%d\", %s)\n%s\n}", id, x, g.body())
		}
		return out
	case 2:
		out := "if " + g.be(2) + " {\n" + g.body() + "\n}"
		if g.r.Intn(2) == 0 {
			out += " else {\n" + g.body() + "\n}"
		}
		return out
	case 3, 4, 5: // three-clause for: a fresh variable every iteration
		return g.breakable(true, func() string {
			g.push()
			defer g.pop()
			i := g.newName("int")
			g.decl(i, "int", true)
			k := 2 + g.r.Intn(2)
			head := fmt.Sprintf("for %s := 0; %s < %d; %s++ {", i, i, k, i)
			if g.r.Intn(4) == 0 {
				j := g.newName("int")
				g.decl(j, "int", true)
				head = fmt.Sprintf("for %s, %s := 0, %d; %s < %s; %s, %s = %s+1, %s-1 {", i, j, k+1, i, j, i, j, i, j)
			}
			g.push()
			b := g.capture() + "\n" + g.stmts(1+g.r.Intn(4))
			if g.r.Intn(3) == 0 && !g.inTop(i) {
				b += "\n" + i + "++"
			}
			if g.r.Intn(2) == 0 {
				b += "\n" + g.jump() + "\n" + g.stmts(1)
			}
			g.pop()
			return head + "\n" + b + "\n}\n" + g.callAll()
		})
	case 6: // condition-only for: one variable shared by every iteration
		return g.breakable(true, func() string {
			g.push()
			defer g.pop()
			c := fmt.Sprintf("c%d", id)
			g.decl(c, "int", true)
			g.push()
			b := g.capture() + "\n" + g.stmts(1+g.r.Intn(4))
			if g.r.Intn(2) == 0 {
				b += "\n" + g.jump()
			}
			g.pop()
			return fmt.Sprintf("%s := 0\n@LABEL@\nfor %s < %d {\n%s++\n%s\n}\n%s", c, c, 2+g.r.Intn(2), c, b, g.callAll())
		})
	case 7, 8, 9, 10: // range forms
		return g.breakable(true, func() string {
			g.push()
			defer g.pop()
			var head, first string
			switch g.r.Intn(9) {
			case 0:
				i := g.newName("int")
				g.decl(i, "int", false)
				head, first = fmt.Sprintf("for %s := range %d {", i, 2+g.r.Intn(2)), fmt.Sprintf("tr(\"r%d\", %s)", id, i)
			case 1:
				i, v := g.newName("int"), ""
				g.decl(i, "int", false)
				v = g.newName("int")
				g.decl(v, "int", false)
				head = fmt.Sprintf("for %s, %s := range sl {", i, v)
				first = fmt.Sprintf("tr(\"r%d\", %s, %s)\nif len(sl) < 7 {\nsl = append(sl, %s+%s)\n}", id, i, v, v, i)
			case 2:
				i, v := g.newName("int"), ""
				g.decl(i, "int", false)
				v = g.newName("int")
				g.decl(v, "int", false)
				head = fmt.Sprintf("for %s, %s := range st.arr {", i, v)
				first = fmt.Sprintf("st.arr[(%s+1)%%3] += %s\ntr(\"r%d\", %s, %s, st.arr)", i, v, id, i, v)
			case 3:
				kn, v := g.newName("string"), ""
				mapVal := g.ie(1)
				g.decl(kn, "string", false)
				v = g.newName("int")
				g.decl(v, "int", false)
				head = fmt.Sprintf("for %s, %s := range map[string]int{%s: %s} {", kn, v, g.pick(strLits), mapVal)
				first = fmt.Sprintf("tr(\"r%d\", %s, %s)", id, kn, v)
			case 4:
				i, rn := g.newName("int"), ""
				g.decl(i, "int", false)
				rn = g.newName("")
				g.decl(rn, "other", false)
				head = fmt.Sprintf("for %s, %s := range %s {", i, rn, g.pick([]string{`"h\u00e9\u00e9"`, `"\u65e5\u672cx"`, "st.s", `"a\xffb"`}))
				first = fmt.Sprintf("tr(\"r%d\", %s, %s, string(%s))", id, i, rn, rn)
			case 5:
				v := g.newName("int")
				g.decl(v, "int", false)
				head, first = fmt.Sprintf("for %s := range seq(%d) {", v, 2+g.r.Intn(3)), fmt.Sprintf("tr(\"r%d\", %s)", id, v)
			case 6: // outer variables as the targets
				a, b := g.ilv(), g.ilv()
				if a == b {
					b = "st.n"
					if a == b {
						a = "sl[0]"
					}
				}
				head, first = fmt.Sprintf("for %s, %s = range []int{%s, %s, %s} {", a, b, g.ie(0), g.ie(0), g.ie(0)), fmt.Sprintf("tr(\"r%d\", %s, %s)", id, a, b)
			case 7:
				a := g.ilv()
				head, first = fmt.Sprintf("for %s = range %d {", a, 2+g.r.Intn(2)), fmt.Sprintf("tr(\"r%d\", %s)", id, a)
			default:
				i := g.newName("int")
				g.decl(i, "int", false)
				head, first = fmt.Sprintf("for %s := range sl[:2] {", i), fmt.Sprintf("sl[%s] += %s\ntr(\"r%d\", %s)", i, g.ie(1), id, i)
			}
			g.push()
			b := first + "\n" + g.capture() + "\n" + g.stmts(1+g.r.Intn(4))
			if g.r.Intn(2) == 0 {
				b += "\n" + g.jump() + "\n" + g.stmts(1)
			}
			g.pop()
			return head + "\n" + b + "\n}\n" + g.callAll()
		})
	case 11, 12, 13: // switch with a tag, a header, fallthrough
		return g.breakable(false, func() string {
			g.push()
			defer g.pop()
			x := g.newName("int")
			e := g.ie(2)
			g.decl(x, "int", false)
			tagless := g.r.Intn(3) == 0
			out := fmt.Sprintf("switch %s := %s; %s %% 3 {\n", x, e, x)
			if tagless {
				out = fmt.Sprintf("switch %s := %s; {\n", x, e)
			}
			n := 2 + g.r.Intn(2)
			for c := 0; c < n; c++ {
				if tagless {
					out += "case " + g.be(1) + ":\n"
				} else if c == 1 && g.r.Intn(2) == 0 {
					out += "case 1, 2:\n"
					n = 2
				} else if c == 2 && g.r.Intn(2) == 0 {
					out += "case " + g.pick([]string{"st.n % 3 + 5", "len(sl) + 9"}) + ":\n"
				} else {
					out += fmt.Sprintf("case %d:\n", c)
				}
				g.push()
				out += fmt.Sprintf("tr(\"sw%d\", %d, %s)\n", id, c, x) + g.stmts(1+g.r.Intn(4)) + "\n"
				if g.r.Intn(3) == 0 {
					out += g.jump() + "\n"
				}
				g.pop()
				if g.r.Intn(3) == 0 {
					out += "fallthrough\n"
				}
			}
			return out + fmt.Sprintf("default:\ntr(\"sw%d\", \"default\", %s)\n%s\n}", id, x, g.body())
		})
	case 14, 15: // type switch that binds
		return g.breakable(false, func() string {
			v := g.newName("")
			set := g.pick([]string{"ifc = " + g.ie(1) + "\n", "ifc = " + g.se(0) + "\n", "ifc = st\n", "ifc = nil\n", "ifc = sl\n", "ifc = " + g.be(0) + "\n", ""})
			clause := func(typ, first string) string {
				g.push()
				defer g.pop()
				g.decl(v, typ, false)
				out := first + "\n" + g.stmts(1+g.r.Intn(2)) + "\n"
				if typ == "two" {
					out += g.jump() + "\n"
				}
				return out
			}
			out := set + "@LABEL@\n" + fmt.Sprintf("switch %s := ifc.(type) {\n", v)
			out += "case int:\n" + clause("int", fmt.Sprintf("tr(\"ts%d\", \"int\", %s+1)", id, v))
			out += "case string:\n" + clause("string", fmt.Sprintf("tr(\"ts%d\", \"string\", %s+\"!\")", id, v))
			out += "case T:\n" + clause("other", fmt.Sprintf("%s.arr[0]++\ntr(\"ts%d\", \"T\", %s, st.arr)", v, id, v))
			out += "case nil:\n" + clause("other", fmt.Sprintf("tr(\"ts%d\", \"nil\", %s == nil)", id, v))
			if g.r.Intn(2) == 0 {
				out += "case bool, []int:\n" + clause("two", fmt.Sprintf("tr(\"ts%d\", \"two\", %s)", id, v))
			}
			return out + "default:\n" + clause("other", fmt.Sprintf("tr(\"ts%d\", \"other\", %s)", id, v)) + "}"
		})
	case 16, 17: // select
		ch := fmt.Sprintf("ch%d", id)
		switch g.r.Intn(4) {
		case 0:
			return g.breakable(false, func() string {
				g.push()
				defer g.pop()
				v := g.newName("int")
				pre := fmt.Sprintf("%s := make(chan int, 2)\nvar nil%d chan int\n", ch, id)
				if g.r.Intn(3) > 0 {
					pre += ch + " <- " + g.ie(1) + "\n"
				}
				g.push()
				g.decl(v, "int", false)
				a := fmt.Sprintf("case %s := <-%s:\ntr(\"sel%d\", %s)\n%s\n%s\n", v, ch, id, v, g.stmts(1+g.r.Intn(2)), g.jump())
				g.pop()
				return pre + "@LABEL@\nselect {\n" + a + fmt.Sprintf("case <-nil%d:\ntr(\"sel%d\", \"never\")\ndefault:\ntr(\"sel%d\", \"default\")\n%s\n}", id, id, id, g.body())
			})
		case 1:
			return g.breakable(false, func() string {
				return fmt.Sprintf("%s := make(chan int, 1)\n", ch) + g.pick([]string{ch + " <- " + g.ie(0) + "\n", ""}) + "@LABEL@\n" + fmt.Sprintf("select {\ncase %s <- %s:\ntr(\"sel%d\", \"sent\", len(%s))\n%s\ndefault:\ntr(\"sel%d\", \"full\")\n}", ch, g.ie(1), id, ch, g.body(), id)
			})
		default: // drain a closed channel in a loop, leaving by a labelled break out of the select
			send1, send2 := g.ie(1), g.ie(1)
			g.push()
			defer g.pop()
			v, ok := g.newName("int"), ""
			g.decl(v, "int", false)
			ok = g.newName("bool")
			g.decl(ok, "bool", false)
			t := &target{label: fmt.Sprintf("L%d", id), loop: true, used: true}
			g.targets = append(g.targets, t)
			b := g.capture() + "\n" + g.stmts(1+g.r.Intn(4))
			g.targets = g.targets[:len(g.targets)-1]
			return fmt.Sprintf("%s := make(chan int, 3)\n%s <- %s\n%s <- %s\nclose(%s)\n%s:\nfor {\nselect {\ncase %s, %s := <-%s:\nif !%s {\ntr(\"sel%d\", \"closed\", %s)\nbreak %s\n}\ntr(\"sel%d\", %s, %s)\n%s\n}\n}\n%s", ch, ch, send1, ch, send2, ch, t.label, v, ok, ch, ok, id, v, t.label, id, v, ok, b, g.callAll())
		}
	case 18, 19: // a closure kept in a variable and called later; it reads and assigns what it captured
		f := g.newName("fn")
		body := g.lit("int", func() string {
			b := g.stmts(1 + g.r.Intn(3))
			return b + "\nreturn " + g.ie(2)
		})
		g.decl(f, "fn", false)
		return fmt.Sprintf("%s := func() int {\ntr(\"in%d\")\n%s\n}\ntr(\"f%d\", %s())", f, id, body, id, f)
	case 20: // a closure with parameters that shadow, called at once
		x, s := g.pick(pools["int"]), g.pick(pools["string"])
		a1, a2 := g.ie(1), g.sgrow()
		body := g.lit("void", func() string {
			g.decl(x, "int", false)
			g.decl(s, "string", false)
			inner := g.stmts(1 + g.r.Intn(3))
			return fmt.Sprintf("tr(\"par%d\", %s, %s)\n%s += 1\n%s += \"p\"\n{\n%s := %s * 2\ntr(\"par%d\", %s)\n}\n%s\ntr(\"par%d\", %s, %s)", id, x, s, x, s, x, x, id, x, inner, id, x, s)
		})
		return fmt.Sprintf("func(%s int, %s string) {\n%s\n}(%s, %s)", x, s, body, a1, a2)
	case 21, 22, 23: // named result, defers that write it, panic and recover
		r := g.newName("int")
		a1 := g.ie(1)
		body := g.lit("int", func() string {
			g.decl("res", "int", false)
			g.decl("q", "int", false)
			out := fmt.Sprintf("defer func() {\nif e := recover(); e != nil {\ntr(\"rec%d\", e, res)\nres = res*10 + %d\n}\n}()\n", id, 1+g.r.Intn(8))
			out += fmt.Sprintf("defer tr(\"darg%d\", res, q, %s)\n", id, g.ie(1))
			if g.r.Intn(2) == 0 {
				out += fmt.Sprintf("defer func() {\nres += %s\ntr(\"dres%d\", res)\n}()\n", g.ie(1), id)
			}
			out += "res = " + g.ie(1) + "\nq++\n" + g.stmts(1+g.r.Intn(3)) + "\n"
			if g.r.Intn(2) == 0 {
				out += fmt.Sprintf("{\nres := %s\ntr(\"shadow%d\", res)\n}\n", g.sgrow(), id)
			}
			if g.r.Intn(2) == 0 {
				out += fmt.Sprintf("for lv%d := range 3 {\nif lv%d == %s %% 3 {\nreturn res + lv%d\n}\n}\n", id, id, g.ie(1), id)
			}
			if g.r.Intn(2) == 0 {
				out += fmt.Sprintf("if %s {\npanic(fmt.Sprint(\"p%d \", %s))\n}\n", g.be(1), id, g.ie(1))
			}
			return out + g.pick([]string{"return res + " + g.ie(1), "return " + g.ie(1), "res += 100\nreturn"})
		})
		g.decl(r, "int", false)
		return fmt.Sprintf("%s := func(q int) (res int) {\n%s\n}(%s)\ntr(\"lit%d\", %s)", r, body, a1, id, r)
	case 24: // a panic raised inside a deferred call replaces the first; a nested recover sees nothing
		body := g.lit("void", func() string { return g.block(1 + g.r.Intn(2)) })
		return g.pick([]string{
			fmt.Sprintf("func() {\ndefer func() { tr(\"outer%d\", recover()) }()\ndefer func() {\ntr(\"inner%d\")\npanic(%s)\n}()\n%s\npanic(\"first%d\")\n}()", id, id, g.se(0), body, id),
			fmt.Sprintf("func() {\ndefer func() { tr(\"real%d\", recover()) }()\ndefer func() {\nfunc() { tr(\"nested%d\", recover()) }()\n}()\n%s\nif %s {\npanic(%s)\n}\n}()", id, id, body, g.be(1), g.ie(1)),
			fmt.Sprintf("func() {\ndefer func() { tr(\"last%d\", recover()) }()\ndefer func() {\nif e := recover(); e != nil {\npanic(fmt.Sprint(\"again \", e))\n}\n}()\n%s\npanic(%s)\n}()", id, body, g.ie(1)),
		})
	case 25: // defers: arguments fixed now, bodies later; in loops; one that returns from inside a loop
		switch g.r.Intn(4) {
		case 0:
			return fmt.Sprintf("defer tr(\"def%d\", %s, %s)", id, g.ie(2), g.se(1))
		case 1:
			body := g.lit("void", func() string { return g.block(1 + g.r.Intn(2)) })
			return fmt.Sprintf("defer func() {\ntr(\"defbody%d\", %s)\n%s\n}()", id, g.ie(1), body)
		case 2:
			lv := g.ilv()
			return fmt.Sprintf("for dv%d := range 3 {\ndefer tr(\"defloop%d\", dv%d, %s)\n%s += dv%d\n}", id, id, id, lv, lv, id)
		}
		return fmt.Sprintf("defer func() {\nfor dv%d := range 4 {\nif dv%d == %d {\nreturn\n}\ntr(\"defret%d\", dv%d, %s)\n}\n}()", id, id, 1+g.r.Intn(3), id, id, g.ie(1))
	case 26: // goto back over plain statements, with a counter
		g.decl(fmt.Sprintf("g%d", id), "int", true)
		return fmt.Sprintf("g%d := 0\nG%d:\ng%d++\n{\n%s\n}\nif g%d < %d {\ngoto G%d\n}", id, id, id, g.block(1+g.r.Intn(2)), id, 2+g.r.Intn(2), id)
	case 27: // goto forward
		return fmt.Sprintf("if %s {\ngoto F%d\n}\n{\n%s\n}\nF%d:\ntr(\"fwd%d\", %s)", g.be(1), id, g.block(1+g.r.Intn(2)), id, id, g.ie(1))
	case 28:
		return "{\n" + g.body() + "\n}"
	case 29: // the same name at three depths
		x := g.newName("int")
		e := g.ie(1)
		g.decl(x, "int", false)
		return fmt.Sprintf("%s := %s\n{\n%s := %s + 1\n{\n%s := fmt.Sprint(%s, \"deep\")\ntr(\"d3_%d\", %s)\n}\n%s++\ntr(\"d2_%d\", %s)\n}\ntr(\"d1_%d\", %s)", x, e, x, x, x, x, id, x, x, id, x, id, x)
	case 30:
		if g.ret == "void" && g.r.Intn(3) == 0 {
			return "if " + g.be(1) + " {\nreturn\n}"
		}
		if g.ret == "int" && g.r.Intn(2) == 0 {
			return "if " + g.be(1) + " {\nreturn " + g.ie(1) + "\n}"
		}
		return g.jump()
	case 31:
		return g.jump()
	default:
		return g.simple()
	}
}

func program(seed int64, idx, fuel int) string {
	g := &G{r: rand.New(rand.NewSource(seed*1000003 + int64(idx))), fuel: fuel, ret: "top"}
	g.push()
	g.decl("x", "int", false)
	g.decl("s", "string", false)
	g.decl("ok", "bool", false)
	body := g.stmts(8 + g.r.Intn(6))
	for g.fuel > 0 {
		body += "\n" + g.stmt()
	}
	return fmt.Sprintf(`func p%03d() {
st := T{arr: [3]int{1, 2, 3}, n: 4, s: "st"}
sl := []int{5, 6, 7}
m := map[string]int{"a": 1, "b": 2}
pv := 8
p := &pv
var ifc any = 9
var fns []func() int
x, s, ok := %d, %s, %v
%s
for _, fn := range fns {
tr("endfns", fn())
}
tr("end", st, sl, m, *p, pv, ifc, len(fns), x, s, ok)
}
`, idx, g.r.Intn(5), strLits[g.r.Intn(3)], g.r.Intn(2) == 0, body)
}

func main() {
	seed := flag.Int64("seed", 1, "seed")
	count := flag.Int("count", 300, "programs")
	fuel := flag.Int("fuel", 40, "statements with structure per program")
	only := flag.Int("only", -1, "write this one program")
	flag.Parse()
	skip := map[int]bool{}
	for _, a := range flag.Args() {
		if f, err := os.Open(a); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var n int
				if _, err := fmt.Sscan(sc.Text(), &n); err == nil {
					skip[n] = true
				}
			}
		}
	}
	fmt.Print(`package main

import (
	"fmt"
	"iter"
)

type T struct {
	arr [3]int
	n   int
	s   string
}

var cur int

func tr(xs ...any) {
	fmt.Printf("%03d|", cur)
	for _, x := range xs {
		fmt.Printf(" %v", x)
	}
	fmt.Println()
}
func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i * 3) {
				tr("seq stopped", i)
				return
			}
		}
		tr("seq done", n)
	}
}
func run(id int, f func()) {
	cur = id
	defer func() {
		if r := recover(); r != nil {
			tr("PANIC", r)
		}
	}()
	f()
}

`)
	var ids []int
	for i := 1; i <= *count; i++ {
		if skip[i] || (*only >= 0 && i != *only) {
			continue
		}
		fmt.Println(program(*seed, i, *fuel))
		ids = append(ids, i)
	}
	fmt.Println("func main() {")
	for _, i := range ids {
		fmt.Printf("run(%d, p%03d)\n", i, i)
	}
	fmt.Println("}")
	fmt.Fprintln(os.Stderr, "programs:", len(ids))
}
