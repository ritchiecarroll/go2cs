// Command gen writes the closure-capture hunt grid: one Go program per variable kind, each cell a function that
// declares a variable of one kind and type, captures it by one captor, mutates it by one operation at one point in
// time, and records what the body and the captor see. main runs every cell and prints one line per cell:
//
//	<id> <tag>=<value> ...
//
// cells.tsv beside each program maps the id to kind, type, captor, op and where. A program built from go2cs's C#
// prints the same lines when the capture is converted faithfully; README.md gives the comparison.
//
// Usage: go run gen.go [-perfile N] [-exclude ids.txt] [-only kind,kind] [-direct] <outdir>
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// op is one mutation of v. stmt is the statement; call is set when the op is a single call a defer can take;
// bind/args are set for a method-value op (bind evaluated at capture time, called later with args).
type op struct {
	name, stmt, call, bind, args string
}

type typ struct {
	name    string // grid name
	goType  string // the type as written
	init    string // initial value
	read    string // expression rendering v as a string, with V for the variable
	recv    string // receiver type for a method on it ("" = no receiver kind)
	peek    bool   // has Peek() string and Rec() value methods
	generic bool   // the cell is a generic function over T, instantiated with G
	ops     []op
}

func ops(list ...op) []op { return list }

var types = []typ{
	{name: "basic", goType: "Int", init: "Int(1)", read: "fmt.Sprint(int(V))", recv: "Int", peek: true, ops: ops(
		op{name: "assign", stmt: "V = V*10 + 2"},
		op{name: "pmeth", stmt: "V.Inc()", call: "V.Inc()"},
		op{name: "addr", stmt: "p := &V; *p += 3"},
		op{name: "methval", stmt: "f := V.Inc; f()", bind: "V.Inc", args: ""},
	)},
	{name: "struct", goType: "S", init: "S{n: 1}", read: "V.Peek()", recv: "S", peek: true, ops: ops(
		op{name: "assign", stmt: "V = S{n: V.n + 100}"},
		op{name: "field", stmt: "V.n += 2"},
		op{name: "field2", stmt: "V.mid.in.hits += 5"},
		op{name: "pmeth", stmt: "V.Bump(3)", call: "V.Bump(3)"},
		op{name: "pmeth1", stmt: "V.in.Add(4)", call: "V.in.Add(4)"},
		op{name: "pmeth2", stmt: "V.mid.in.Add(7)", call: "V.mid.in.Add(7)"},
		op{name: "addr", stmt: "p := &V; p.n += 6"},
		op{name: "addrfield", stmt: "q := &V.in; q.hits += 9"},
		op{name: "addrfield2", stmt: "q := &V.mid.in; q.hits += 8"},
		op{name: "methval", stmt: "f := V.Bump; f(5)", bind: "V.Bump", args: "5"},
		op{name: "methval1", stmt: "f := V.in.Add; f(4)", bind: "V.in.Add", args: "4"},
		op{name: "methval2", stmt: "f := V.mid.in.Add; f(6)", bind: "V.mid.in.Add", args: "6"},
	)},
	{name: "array", goType: "Arr", init: "Arr{1, 2, 3}", read: "V.Peek()", recv: "Arr", peek: true, ops: ops(
		op{name: "assign", stmt: "V = Arr{9, 9, 9}"},
		op{name: "elem", stmt: "V[1] += 5"},
		op{name: "pmeth", stmt: "V.Inc()", call: "V.Inc()"},
		op{name: "addr", stmt: "p := &V; p[0] = 7"},
		op{name: "addrelem", stmt: "q := &V[2]; *q = 8"},
		op{name: "methval", stmt: "f := V.Inc; f()", bind: "V.Inc", args: ""},
	)},
	{name: "structarr", goType: "SA", init: "SA{}", read: "V.Peek()", recv: "SA", peek: true, ops: ops(
		op{name: "assign", stmt: "V = SA{arr: [2]Inner{{hits: 50}, {}}}"},
		op{name: "elemfield", stmt: "V.arr[1].hits += 2"},
		op{name: "pmeth", stmt: "V.Fill()", call: "V.Fill()"},
		op{name: "pmethidx", stmt: "V.arr[0].Add(3)", call: "V.arr[0].Add(3)"},
		op{name: "addr", stmt: "p := &V; p.arr[0].hits += 4"},
		op{name: "addrelem", stmt: "q := &V.arr[1]; q.hits += 6"},
		op{name: "methval", stmt: "f := V.Fill; f()", bind: "V.Fill", args: ""},
		op{name: "methvalidx", stmt: "f := V.arr[0].Add; f(7)", bind: "V.arr[0].Add", args: "7"},
	)},
	{name: "arrstruct", goType: "AI", init: "AI{}", read: "V.Peek()", recv: "AI", peek: true, ops: ops(
		op{name: "assign", stmt: "V = AI{{hits: 40}, {}}"},
		op{name: "elemfield", stmt: "V[1].hits += 2"},
		op{name: "pmethidx", stmt: "V[0].Add(3)", call: "V[0].Add(3)"},
		op{name: "addr", stmt: "p := &V; p[1].hits += 4"},
		op{name: "addrelem", stmt: "q := &V[0]; q.hits += 5"},
		op{name: "methvalidx", stmt: "f := V[1].Add; f(6)", bind: "V[1].Add", args: "6"},
	)},
	{name: "slice", goType: "NS", init: "NS{1}", read: "V.Peek()", recv: "NS", peek: true, ops: ops(
		op{name: "assign", stmt: "V = append(V, 5)"},
		op{name: "elem", stmt: "V[0] += 9"},
		op{name: "pmeth", stmt: "V.Push(6)", call: "V.Push(6)"},
		op{name: "addr", stmt: "p := &V; *p = append(*p, 7)"},
		op{name: "methval", stmt: "f := V.Push; f(8)", bind: "V.Push", args: "8"},
	)},
	{name: "map", goType: "NM", init: `NM{"a": 1}`, read: "V.Peek()", recv: "NM", peek: true, ops: ops(
		op{name: "assign", stmt: `V = NM{"b": 2}`},
		op{name: "elem", stmt: `V["c"] = 3`},
		op{name: "pmeth", stmt: "V.Reset()", call: "V.Reset()"},
		op{name: "addr", stmt: `p := &V; *p = NM{"a": 7}`},
		op{name: "methval", stmt: "f := V.Reset; f()", bind: "V.Reset", args: ""},
	)},
	{name: "func", goType: "NF", init: "NF(func() int { return 1 })", read: "V.Peek()", recv: "NF", peek: true, ops: ops(
		op{name: "assign", stmt: "V = func() int { return 2 }"},
		op{name: "addr", stmt: "p := &V; *p = func() int { return 3 }"},
	)},
	{name: "chan", goType: "chan int", init: "make(chan int, 8)", read: "fmt.Sprint(cap(V), len(V))", ops: ops(
		op{name: "assign", stmt: "V = make(chan int, 5)"},
		op{name: "send", stmt: "V <- 1"},
		op{name: "addr", stmt: "p := &V; *p = make(chan int, 7)"},
	)},
	{name: "iface", goType: "I", init: "I(K(1))", read: "fmt.Sprint(V.Get())", ops: ops(
		op{name: "assign", stmt: "V = K(5)"},
		op{name: "addr", stmt: "p := &V; *p = K(6)"},
	)},
	{name: "pointer", goType: "*S", init: "&S{n: 1}", read: "V.Peek()", recv: "*S", peek: true, ops: ops(
		op{name: "assign", stmt: "V = &S{n: 20}"},
		op{name: "field", stmt: "V.n += 2"},
		op{name: "field2", stmt: "V.mid.in.hits += 5"},
		op{name: "pmeth", stmt: "V.Bump(3)", call: "V.Bump(3)"},
		op{name: "pmeth2", stmt: "V.mid.in.Add(7)", call: "V.mid.in.Add(7)"},
		op{name: "addr", stmt: "p := &V; *p = &S{n: 30}"},
		op{name: "addrfield", stmt: "q := &V.in; q.hits += 8"},
		op{name: "methval", stmt: "f := V.Bump; f(5)", bind: "V.Bump", args: "5"},
		op{name: "methval2", stmt: "f := V.mid.in.Add; f(6)", bind: "V.mid.in.Add", args: "6"},
	)},
	{name: "generic", goType: "T", init: "init0", read: "fmt.Sprint(V)", generic: true, ops: ops(
		op{name: "assign", stmt: "V = alt0"},
		op{name: "addr", stmt: "p := &V; *p = alt0"},
	)},
}

var kinds = []string{"local", "define", "param", "result", "recv", "range", "for", "typeswitch", "ifinit", "switchinit", "select"}

// Captors with the wheres they take. mv (method value) and dm (defer of a method call) are special-cased.
var captorWheres = map[string][]string{
	"closure":   {"W", "A", "B", "C", "L", "L2", "E"},
	"go":        {"W", "A"},
	"defer":     {"W", "A", "C", "L"},
	"nested":    {"W", "A", "E"},
	"nestret":   {"W", "A", "E"},
	"rangefunc": {"W", "A", "L"},
	"mv":        {"W", "A", "L"},
	"dm":        {"W", "A"},
}

var captorOrder = []string{"closure", "go", "defer", "nested", "nestret", "rangefunc", "mv", "dm"}

type cell struct {
	id                        int
	kind, typ, captor, op, wh string
	fn                        string // the cell's Go source (one or more top-level declarations)
}

func sub(s, v string) string { return strings.ReplaceAll(s, "V", v) }

// closureExpr renders stmts as a func() value for the closure-valued captors.
func closureExpr(captor, stmts string) string {
	switch captor {
	case "closure":
		return "func() { " + stmts + " }"
	case "nested":
		return "func() { func() { " + stmts + " }() }"
	case "nestret":
		return "func() func() { return func() { " + stmts + " } }()"
	}
	panic(captor)
}

// createInvoke returns the statements that create the captor over stmts and those that later run it.
func createInvoke(captor, stmts string) (string, string) {
	switch captor {
	case "closure", "nested", "nestret":
		return "cf := " + closureExpr(captor, stmts), "cf()"
	case "go":
		return "cstart, cdone := make(chan struct{}), make(chan struct{}); go func() { <-cstart; " + stmts + "; close(cdone) }()",
			"close(cstart); <-cdone"
	case "defer":
		return "defer func() { " + stmts + " }()", ""
	case "rangefunc":
		return "", "for range seq0 { " + stmts + " }"
	}
	panic(captor)
}

// body renders the cell body for v (already declared), or "" when the combination does not apply.
func body(t typ, captor string, o op, wh string) string {
	read := sub(t.read, "v")
	stmt := "{ " + sub(o.stmt, "v") + " }"
	recCap := `rec("cap", ` + read + `)`
	recBody := `rec("body", ` + read + `)`
	var b []string
	add := func(s ...string) {
		for _, x := range s {
			if x != "" {
				b = append(b, x)
			}
		}
	}
	if captor == "defer" || captor == "dm" {
		add(`defer func() { rec("end", ` + read + `) }()`)
	}
	switch captor {
	case "mv":
		switch wh {
		case "W":
			if o.bind == "" {
				return ""
			}
			add("cf := "+sub(o.bind, "v"), `rec("mid", `+read+`)`, "cf("+o.args+")", recBody)
		case "A", "L":
			if !t.peek && t.name != "iface" {
				return ""
			}
			bind, show := "v.Peek", "cg()"
			if t.name == "iface" {
				bind, show = "v.Get", "fmt.Sprint(cg())"
			}
			inner := "cg := " + bind + "; " + stmt + `; rec("cap", ` + show + ")"
			if wh == "A" {
				add(inner, recBody)
			} else {
				add("for j := 0; j < 2; j++ { "+inner+" }", recBody)
			}
		}
		return strings.Join(b, "\n\t")
	case "dm":
		switch wh {
		case "W":
			if o.call == "" {
				return ""
			}
			add("defer "+sub(o.call, "v"), recBody)
		case "A":
			if !t.peek {
				return ""
			}
			add("defer v.Rec()", stmt, recBody)
		}
		return strings.Join(b, "\n\t")
	}
	switch wh {
	case "W":
		c, i := createInvoke(captor, stmt)
		add(c, i, recBody)
	case "A":
		c, i := createInvoke(captor, recCap)
		add(c, stmt, i, recBody)
	case "B":
		c, i := createInvoke(captor, recCap)
		add(stmt, c, i, recBody)
	case "C":
		c, i := createInvoke(captor, recCap)
		add("cw := func() "+stmt, c, "cw()", i, recBody)
	case "L":
		c, i := createInvoke(captor, stmt+"; "+recCap)
		add("for j := 0; j < 2; j++ { "+c+"; "+i+" }", recBody)
	case "L2":
		add("var cfs []func()", "for j := 0; j < 2; j++ { "+stmt+"; cfs = append(cfs, "+closureExpr(captor, recCap)+") }",
			"for _, cf := range cfs { cf() }", recBody)
	case "E":
		add("later = append(later, "+closureExpr(captor, `rec("late", `+read+`)`)+")", stmt, recBody)
	}
	return strings.Join(b, "\n\t")
}

// wrap places body inside the declaration of v for kind, returning the cell's declarations; entry is c<id>.
func wrap(id int, kind string, t typ, bodyText string) string {
	n := "c" + strconv.Itoa(id)
	T := t.goType
	init := t.init
	tp, call := "", "()"
	sig := "()"
	if t.generic {
		tp = "[T any]"
		sig = "(init0, alt0 T)"
		call = "[G](G{1, 2}, G{9, 9})"
	}
	read := func(x string) string { return sub(t.read, x) }
	switch kind {
	case "local":
		return fmt.Sprintf("func %s%s%s {\n\tvar v %s = %s\n\t%s\n}\n", n+"i", tp, sig, T, init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "define":
		return fmt.Sprintf("func %s%s%s {\n\tv := %s(%s)\n\t%s\n}\n", n+"i", tp, sig, typeConv(T), init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "param":
		psig, pcall := "(v "+T+")", "("+init+")"
		if t.generic {
			psig, pcall = "(v T, alt0 T)", "[G](G{1, 2}, G{9, 9})"
		}
		return fmt.Sprintf("func %s%s%s {\n\t%s\n}\n", n+"i", tp, psig, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, pcall)
	case "result":
		return fmt.Sprintf("func %s%s%s (v %s) {\n\tv = %s\n\t%s\n\treturn\n}\n", n+"i", tp, sig, T, init, bodyText) +
			fmt.Sprintf("func %s() { r := %si%s; rec(\"ret\", %s) }\n", n, n, call, read("r"))
	case "recv":
		if t.recv == "" {
			return ""
		}
		return fmt.Sprintf("func (v %s) %si() {\n\t%s\n}\n", t.recv, n, bodyText) +
			fmt.Sprintf("func %s() { var x %s = %s; x.%si(); rec(\"x\", %s) }\n", n, t.recv, init, n, read("x"))
	case "range":
		return fmt.Sprintf("func %s%s%s {\n\tfor _, v := range []%s{%s, %s} {\n\t%s\n\t}\n}\n", n+"i", tp, sig, T, init, init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "for":
		return fmt.Sprintf("func %s%s%s {\n\tfor v, i := %s(%s), 0; i < 2; i++ {\n\t%s\n\t}\n}\n", n+"i", tp, sig, typeConv(T), init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "typeswitch":
		return fmt.Sprintf("func %s%s%s {\n\tvar x any = %s(%s)\n\tswitch v := x.(type) {\n\tcase %s:\n\t%s\n\t}\n}\n", n+"i", tp, sig, typeConv(T), init, T, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "ifinit":
		return fmt.Sprintf("func %s%s%s {\n\tif v := %s(%s); true {\n\t%s\n\t}\n}\n", n+"i", tp, sig, typeConv(T), init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "switchinit":
		return fmt.Sprintf("func %s%s%s {\n\tswitch v := %s(%s); {\n\tdefault:\n\t%s\n\t}\n}\n", n+"i", tp, sig, typeConv(T), init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	case "select":
		return fmt.Sprintf("func %s%s%s {\n\tcch := make(chan %s, 1)\n\tcch <- %s\n\tselect {\n\tcase v := <-cch:\n\t%s\n\t}\n}\n", n+"i", tp, sig, T, init, bodyText) +
			fmt.Sprintf("func %s() { %si%s }\n", n, n, call)
	}
	panic(kind)
}

// typeConv parenthesizes a type for use as a conversion (`(*S)(x)`, `(chan int)(x)`).
func typeConv(T string) string {
	if strings.HasPrefix(T, "*") || strings.Contains(T, " ") {
		return "(" + T + ")"
	}
	return T
}

const prelude = `package main

import (
	"fmt"
	"strings"
)

var out []string
var later []func()

func rec(tag, s string) { out = append(out, tag+"="+strings.ReplaceAll(s, " ", ",")) }

func seq0(yield func() bool) { yield() }

type Int int

func (i *Int) Inc()           { *i += 10 }
func (i Int) Peek() string    { return fmt.Sprint(int(i)) }
func (i Int) Rec()            { rec("cap", i.Peek()) }

type Inner struct{ hits int }

func (i *Inner) Add(k int) { i.hits += k }

type Mid struct{ in Inner }

type S struct {
	n   int
	in  Inner
	mid Mid
}

func (s *S) Bump(k int)     { s.n += k }
func (s S) Peek() string    { return fmt.Sprint(s.n, s.in.hits, s.mid.in.hits) }
func (s S) Rec()            { rec("cap", s.Peek()) }

type Arr [3]int

func (a *Arr) Inc()         { a[0] += 10 }
func (a Arr) Peek() string  { return fmt.Sprint(a[0], a[1], a[2]) }
func (a Arr) Rec()          { rec("cap", a.Peek()) }

type SA struct{ arr [2]Inner }

func (s *SA) Fill()         { s.arr[1].hits += 10 }
func (s SA) Peek() string   { return fmt.Sprint(s.arr[0].hits, s.arr[1].hits) }
func (s SA) Rec()           { rec("cap", s.Peek()) }

type AI [2]Inner

func (a AI) Peek() string   { return fmt.Sprint(a[0].hits, a[1].hits) }
func (a AI) Rec()           { rec("cap", a.Peek()) }

type NS []int

func (s *NS) Push(x int)    { *s = append(*s, x) }
func (s NS) Peek() string   { return fmt.Sprint(len(s), []int(s)) }
func (s NS) Rec()           { rec("cap", s.Peek()) }

type NM map[string]int

func (m *NM) Reset()        { *m = NM{"r": 1} }
func (m NM) Peek() string   { return fmt.Sprint(len(m), m["a"], m["b"], m["c"], m["r"]) }
func (m NM) Rec()           { rec("cap", m.Peek()) }

type NF func() int

// No pointer method on NF: it is CS8337 at master (finding F2), and would fail every cell's build.
func (f NF) Peek() string {
	if f == nil {
		return "nil"
	}
	return fmt.Sprint(f())
}
func (f NF) Rec() { rec("cap", f.Peek()) }

type I interface{ Get() int }
type K int

func (k K) Get() int { return int(k) }

type G struct{ A, B int }

// begin and end bracket a cell when main calls it directly (-direct): an M:N build twins main only when main
// reaches the go statements through direct calls, never through run's func value.
func begin() { out, later = out[:0], nil }
func end(id int) {
	for _, l := range later {
		l()
	}
	fmt.Println(id, strings.Join(out, " "))
}

func run(id int, f func()) {
	out, later = out[:0], nil
	func() {
		defer func() {
			if r := recover(); r != nil {
				rec("PANIC", fmt.Sprint(r))
			}
		}()
		f()
		for _, l := range later {
			l()
		}
	}()
	fmt.Println(id, strings.Join(out, " "))
}
`

func main() {
	exclude := flag.String("exclude", "", "file of cell ids to leave out (one per line)")
	only := flag.String("only", "", "comma-separated kinds to generate")
	perFile := flag.Int("perfile", 150, "cells per source file")
	direct := flag.Bool("direct", false, "main calls each cell directly (begin/c<id>/end) so an M:N build twins main")
	flag.Parse()
	outDir := flag.Arg(0)
	if outDir == "" {
		fmt.Fprintln(os.Stderr, "usage: gen [-exclude f] [-only kinds] <outdir>")
		os.Exit(2)
	}
	skip := map[int]bool{}
	if *exclude != "" {
		f, err := os.Open(*exclude)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if n, err := strconv.Atoi(strings.Fields(sc.Text() + " x")[0]); err == nil {
				skip[n] = true
			}
		}
		f.Close()
	}
	want := map[string]bool{}
	for _, k := range strings.Split(*only, ",") {
		if k != "" {
			want[k] = true
		}
	}
	id := 0
	byKind := map[string][]cell{}
	for _, kind := range kinds {
		for _, t := range types {
			for _, captor := range captorOrder {
				for _, wh := range captorWheres[captor] {
					for _, o := range t.ops {
						bt := body(t, captor, o, wh)
						if bt == "" {
							continue
						}
						id++ // ids are stable across -exclude/-only runs: every applicable cell takes one
						if skip[id] || len(want) > 0 && !want[kind] {
							continue
						}
						fn := wrap(id, kind, t, bt)
						if fn == "" {
							continue
						}
						byKind[kind] = append(byKind[kind], cell{id, kind, t.name, captor, o.name, wh, fn})
					}
				}
			}
		}
	}
	total := 0
	for _, kind := range kinds {
		cells := byKind[kind]
		if len(cells) == 0 {
			continue
		}
		total += len(cells)
		dir := filepath.Join(outDir, kind, "src")
		must(os.RemoveAll(dir))
		must(os.MkdirAll(dir, 0o755))
		must(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module hunt"+kind+"\n\ngo 1.26\n"), 0o644))
		must(os.WriteFile(filepath.Join(dir, "prelude.go"), []byte(prelude), 0o644))
		var tsv, mainSrc strings.Builder
		tsv.WriteString("id\tkind\ttype\tcaptor\top\twhere\n")
		mainSrc.WriteString("package main\n\nfunc main() {\n")
		sort.Slice(cells, func(i, j int) bool { return cells[i].id < cells[j].id })
		for i := 0; i < len(cells); i += *perFile {
			end := min(i+*perFile, len(cells))
			var src strings.Builder
			src.WriteString("package main\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n\n")
			for _, c := range cells[i:end] {
				src.WriteString(c.fn)
				src.WriteString("\n")
			}
			must(os.WriteFile(filepath.Join(dir, fmt.Sprintf("cells%03d.go", i / *perFile)), []byte(src.String()), 0o644))
		}
		for _, c := range cells {
			fmt.Fprintf(&tsv, "%d\t%s\t%s\t%s\t%s\t%s\n", c.id, c.kind, c.typ, c.captor, c.op, c.wh)
			if *direct {
				fmt.Fprintf(&mainSrc, "\tbegin()\n\tc%d()\n\tend(%d)\n", c.id, c.id)
			} else {
				fmt.Fprintf(&mainSrc, "\trun(%d, c%d)\n", c.id, c.id)
			}
		}
		mainSrc.WriteString("}\n")
		must(os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainSrc.String()), 0o644))
		must(os.WriteFile(filepath.Join(outDir, kind, "cells.tsv"), []byte(tsv.String()), 0o644))
		fmt.Printf("%s %d\n", kind, len(cells))
	}
	fmt.Printf("total %d (ids 1..%d)\n", total, id)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
