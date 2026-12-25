// Command gen writes the address-chain hunt grid (COORD 2026-12-01, P3 163403Z: &slice[i].arr[j] does not compile at
// master). A cell declares a root, reaches a leaf value through a chain of two to four steps, applies one operation
// to the leaf through that chain, and reads the value back through the root. There is no closure axis: the only
// literal any cell holds is the deferred reader of the defer op, which reads the root after the deferred call.
//
// Steps: field, ptrfield, embed (a field promoted through an embedded struct), embedptr (through an embedded
// pointer), array, slice, map (a map of pointers, so the chain stays addressable), call (a method returning a
// pointer into its receiver) and paren. Each chain gets its own named container types, innermost first.
//
// Roots: local, param, valrecv, ptrrecv, result, pkgvar, boxed (a local whose address is also taken), range, loop.
// Ops: addrwrite (&leaf then a write through it), pmeth (pointer method), promoted (pointer method promoted from an
// embedded Base), methval (pointer-method value), opassign, incdec, defer (deferred pointer method), keep (&leaf
// handed to a function that keeps it; a later write goes through the kept pointer). Leaves: S (struct embedding
// Base), N (named int), A (named [2]int), G (generic struct G[int] embedding Base).
//
// Three sets keep the grid buildable: A, every 2-, 3- and 4-step chain family on every root with ops pmeth and
// addrwrite on S; B, every 2-step chain on root local with every op and leaf; C, twelve chains crossed with every
// root, op and leaf. main prints one line per cell, `<id> <tag>=<value> ...`; cells.tsv maps ids to axes.
//
// Usage: go run gen.go [-exclude ids.txt] [-perprog N] <outdir>
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var stepKinds = []string{"field", "ptrfield", "embed", "embedptr", "array", "slice", "map", "call", "paren"}

type leaf struct {
	name, goType, init string
	render             string // with E for the leaf expression
	write              map[string]string
}

var leaves = []leaf{
	{name: "S", goType: "S", init: "S{n: 1}", render: "fmt.Sprint(E.n, E.k)", write: map[string]string{
		"addrwrite": "p := &E; p.n += 5", "opassign": "E.n += 3", "incdec": "E.n++", "keep": "kept.(*S).n += 7"}},
	{name: "N", goType: "N", init: "N(1)", render: "fmt.Sprint(int(E))", write: map[string]string{
		"addrwrite": "p := &E; *p += 5", "opassign": "E += 3", "incdec": "E++", "keep": "*kept.(*N) += 7"}},
	{name: "A", goType: "A", init: "A{1, 2}", render: "fmt.Sprint(E[0], E[1])", write: map[string]string{
		"addrwrite": "p := &E; p[1] += 5", "opassign": "E[0] += 3", "incdec": "E[1]++", "keep": "kept.(*A)[0] += 7"}},
	{name: "G", goType: "G[int]", init: "G[int]{n: 1}", render: "fmt.Sprint(E.n, E.k)", write: map[string]string{
		"addrwrite": "p := &E; p.n += 5", "opassign": "E.n += 3", "incdec": "E.n++", "keep": "kept.(*G[int]).n += 7"}},
}

var opNames = []string{"addrwrite", "pmeth", "promoted", "methval", "opassign", "incdec", "defer", "keep"}
var rootKinds = []string{"local", "param", "valrecv", "ptrrecv", "result", "pkgvar", "boxed", "range", "loop"}

// family is a chain on a leaf: its container type declarations, the root type and its initializer, and the leaf
// expression built over a root expression.
type family struct {
	key      string
	decls    string
	rootType string
	rootInit string
	isLeaf   bool // the chain is all parens: the root is the leaf itself
	rootKind string
	chain    []string
	leaf     leaf
}

// build derives a family's types. Containers wrap innermost first: step i's container holds the type step i+1 needs.
func build(id int, chain []string, lf leaf) family {
	inner, innerInit := lf.goType, lf.init
	var decls strings.Builder
	containers := []string{} // per non-paren step, outermost first after reverse
	for i := len(chain) - 1; i >= 0; i-- {
		s := chain[i]
		if s == "paren" {
			continue
		}
		c := fmt.Sprintf("f%d_%d", id, i)
		switch s {
		case "field":
			fmt.Fprintf(&decls, "type %s struct{ f %s }\n", c, inner)
			innerInit = fmt.Sprintf("%s{f: %s}", c, innerInit)
		case "ptrfield":
			fmt.Fprintf(&decls, "type %s struct{ p *%s }\n", c, inner)
			innerInit = fmt.Sprintf("%s{p: ptrTo(%s)}", c, innerInit)
		case "embed":
			fmt.Fprintf(&decls, "type %se struct{ e %s }\ntype %s struct{ %se }\n", c, inner, c, c)
			innerInit = fmt.Sprintf("%s{%se{e: %s}}", c, c, innerInit)
		case "embedptr":
			fmt.Fprintf(&decls, "type %se struct{ e %s }\ntype %s struct{ *%se }\n", c, inner, c, c)
			innerInit = fmt.Sprintf("%s{&%se{e: %s}}", c, c, innerInit)
		case "array":
			fmt.Fprintf(&decls, "type %s [2]%s\n", c, inner)
			innerInit = fmt.Sprintf("%s{%s, %s}", c, innerInit, innerInit)
		case "slice":
			fmt.Fprintf(&decls, "type %s []%s\n", c, inner)
			innerInit = fmt.Sprintf("%s{%s, %s}", c, innerInit, innerInit)
		case "map":
			fmt.Fprintf(&decls, "type %s map[int]*%s\n", c, inner)
			innerInit = fmt.Sprintf("%s{0: ptrTo(%s)}", c, innerInit)
		case "call":
			fmt.Fprintf(&decls, "type %s struct{ x %s }\nfunc (c *%s) get() *%s { return &c.x }\n", c, inner, c, inner)
			innerInit = fmt.Sprintf("%s{x: %s}", c, innerInit)
		}
		inner = c
		containers = append(containers, c)
	}
	return family{key: fmt.Sprint(id), decls: decls.String(), rootType: inner, rootInit: innerInit,
		isLeaf: len(containers) == 0, chain: chain, leaf: lf}
}

// leafExpr applies the chain to root expression r. rootIsPtr says r is a pointer to the root type. The result is
// an addressable expression of the leaf type.
func leafExpr(chain []string, r string, rootIsPtr bool) string {
	e, isPtr := r, rootIsPtr
	for _, s := range chain {
		switch s {
		case "paren":
			e = "(" + e + ")"
		case "field":
			e, isPtr = e+".f", false
		case "ptrfield":
			e, isPtr = e+".p", true
		case "embed", "embedptr":
			e, isPtr = e+".e", false
		case "array":
			e, isPtr = e+"[1]", false
		case "slice":
			if isPtr {
				e = "(*" + e + ")"
			}
			e, isPtr = e+"[1]", false
		case "map":
			if isPtr {
				e = "(*" + e + ")"
			}
			e, isPtr = e+"[0]", true
		case "call":
			e, isPtr = e+".get()", true
		}
	}
	if isPtr {
		e = "(*" + e + ")"
	}
	return e
}

func sub(s, e string) string { return strings.ReplaceAll(s, "E", e) }

// opStmt renders op on leaf expression e; "" when the op does not apply to the leaf.
func opStmt(op string, lf leaf, e string) string {
	switch op {
	case "pmeth":
		return e + ".Inc()"
	case "promoted":
		if lf.name == "S" || lf.name == "G" {
			return e + ".Bump()"
		}
		return ""
	case "methval":
		return "f := " + e + ".Inc; f()"
	case "defer":
		return "defer " + e + ".Inc()"
	case "keep":
		return "keep(&" + e + "); " + lf.write["keep"]
	}
	if w, ok := lf.write[op]; ok {
		return sub(w, e)
	}
	return ""
}

type cell struct {
	id                   int
	set, root, op, chain string
	leaf                 string
	src                  string
	fam                  *family
}

// cellSource renders cell id's declarations. The cell's leaf expression is re-evaluated from the root to read back.
func cellSource(id int, fam *family, root, op string) string {
	lf := fam.leaf
	n := "c" + strconv.Itoa(id)
	T := fam.rootType
	read := func(r string, ptr bool) string { return sub(lf.render, leafExpr(fam.chain, r, ptr)) }
	act := func(r string, ptr bool) string { return opStmt(op, lf, leafExpr(fam.chain, r, ptr)) }
	if act("r", false) == "" {
		return ""
	}
	// The defer op reads back after the deferred call runs, from a deferred reader registered first.
	body := func(r string, ptr bool) string {
		a := act(r, ptr)
		if op == "defer" {
			return fmt.Sprintf("\tdefer func() { rec(\"after\", %s) }()\n\t%s\n\trec(\"body\", %s)\n", read(r, ptr), a, read(r, ptr))
		}
		return fmt.Sprintf("\t{ %s }\n\trec(\"v\", %s)\n", a, read(r, ptr))
	}
	switch root {
	case "local":
		return fmt.Sprintf("func %si() {\n\tvar r %s = %s\n%s}\nfunc %s() { %si() }\n", n, T, fam.rootInit, body("r", false), n, n)
	case "param":
		return fmt.Sprintf("func %si(r %s) {\n%s}\nfunc %s() { %si(%s) }\n", n, T, body("r", false), n, n, fam.rootInit)
	case "valrecv":
		if strings.Contains(T, "[") {
			return "" // a generic leaf as the root type: no method on an instantiation
		}
		return fmt.Sprintf("func (r %s) %si() {\n%s}\nfunc %s() { x := %s; x.%si(); rec(\"x\", %s) }\n",
			T, n, body("r", false), n, fam.rootInit, n, read("x", false))
	case "ptrrecv":
		if strings.Contains(T, "[") {
			return ""
		}
		return fmt.Sprintf("func (r *%s) %si() {\n%s}\nfunc %s() { x := %s; x.%si(); rec(\"x\", %s) }\n",
			T, n, body("r", true), n, fam.rootInit, n, read("x", false))
	case "result":
		return fmt.Sprintf("func %si() (r %s) {\n\tr = %s\n%s\treturn\n}\nfunc %s() { x := %si(); rec(\"ret\", %s) }\n",
			n, T, fam.rootInit, body("r", false), n, n, read("x", false))
	case "pkgvar":
		return fmt.Sprintf("var g%s %s = %s\nfunc %si() {\n%s}\nfunc %s() { %si(); rec(\"g\", %s) }\n",
			n, T, fam.rootInit, n, body("g"+n, false), n, n, read("g"+n, false))
	case "boxed":
		return fmt.Sprintf("func %si() {\n\tvar r %s = %s\n\tkeepAny(&r)\n%s}\nfunc %s() { %si() }\n", n, T, fam.rootInit, body("r", false), n, n)
	case "range":
		return fmt.Sprintf("func %si() {\n\tfor _, r := range []%s{%s} {\n%s\t}\n}\nfunc %s() { %si() }\n", n, T, fam.rootInit, body("r", false), n, n)
	case "loop":
		return fmt.Sprintf("func %si() {\n\tfor r, i := (%s), 0; i < 1; i++ {\n%s\t}\n}\nfunc %s() { %si() }\n", n, fam.rootInit, body("r", false), n, n)
	}
	panic(root)
}

const prelude = `package main

import (
	"fmt"
	"strings"
)

var out []string

func rec(tag, s string) { out = append(out, tag+"="+strings.ReplaceAll(s, " ", ",")) }

func ptrTo[T any](v T) *T { return &v }

var kept any

func keep(p any) { kept = p }

var keptAny []any

func keepAny(p any) { keptAny = append(keptAny, p) }

type Base struct{ k int }

func (b *Base) Bump() { b.k += 10 }

type S struct {
	Base
	n int
}

func (s *S) Inc() { s.n++ }

type N int

func (n *N) Inc() { *n += 1 }

type A [2]int

func (a *A) Inc() { a[0]++ }

type G[T any] struct {
	Base
	n int
	t T
}

func (g *G[T]) Inc() { g.n++ }

func run(id int, f func()) {
	out = out[:0]
	func() {
		defer func() {
			if r := recover(); r != nil {
				rec("PANIC", fmt.Sprint(r))
			}
		}()
		f()
	}()
	fmt.Println(id, strings.Join(out, " "))
}
`

// chains returns every chain of length n over the step kinds, with at most one paren.
func chains(n int) [][]string {
	var outc [][]string
	var walk func(prefix []string)
	walk = func(prefix []string) {
		if len(prefix) == n {
			parens := 0
			for _, s := range prefix {
				if s == "paren" {
					parens++
				}
			}
			if parens <= 1 {
				outc = append(outc, append([]string(nil), prefix...))
			}
			return
		}
		for _, s := range stepKinds {
			walk(append(prefix, s))
		}
	}
	walk(nil)
	return outc
}

func main() {
	exclude := flag.String("exclude", "", "file of cell ids to leave out")
	perProg := flag.Int("perprog", 1800, "cells per program")
	flag.Parse()
	outDir := flag.Arg(0)
	if outDir == "" {
		fmt.Fprintln(os.Stderr, "usage: gen [-exclude f] [-perprog N] <outdir>")
		os.Exit(2)
	}
	skip := map[int]bool{}
	if *exclude != "" {
		f, err := os.Open(*exclude)
		must(err)
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if n, err := strconv.Atoi(strings.TrimSpace(strings.SplitN(sc.Text(), "\t", 2)[0])); err == nil {
				skip[n] = true
			}
		}
		f.Close()
	}

	// Set A takes every 2-step chain, and for 3 and 4 steps a deterministic spread: each ordered pair of step kinds
	// once as the head of a 3-step chain and once as the tail of a 4-step chain, so every adjacent pair appears at
	// each depth without the full product.
	two := chains(2)
	var three, four [][]string
	for i, c := range two {
		third := stepKinds[(i*5+3)%len(stepKinds)]
		lead1, lead2 := stepKinds[(i*7+1)%len(stepKinds)], stepKinds[(i*2+5)%len(stepKinds)]
		t := append(append([]string(nil), c...), third)
		f := append([]string{lead1, lead2}, c...)
		if countParen(t) <= 1 {
			three = append(three, t)
		}
		if countParen(f) <= 1 {
			four = append(four, f)
		}
	}
	reps := [][]string{
		{"slice", "field"}, {"slice", "array"}, {"field", "array"}, {"ptrfield", "array"}, {"map", "field"},
		{"call", "array"}, {"embed", "slice"}, {"embedptr", "field"}, {"array", "slice", "field"},
		{"slice", "field", "array"}, {"map", "embed", "array", "field"}, {"paren", "slice", "call"},
	}

	famID := 0
	fams := map[string]*family{}
	getFam := func(chain []string, lf leaf) *family {
		k := strings.Join(chain, ".") + "|" + lf.name
		if f, ok := fams[k]; ok {
			return f
		}
		famID++
		f := build(famID, chain, lf)
		fams[k] = &f
		return &f
	}

	var cells []cell
	id := 0
	add := func(set string, chain []string, lf leaf, root, op string) {
		fam := getFam(chain, lf)
		src := cellSource(id+1, fam, root, op)
		if src == "" {
			return
		}
		id++
		if skip[id] {
			return
		}
		cells = append(cells, cell{id, set, root, op, strings.Join(chain, "."), lf.name, src, fam})
	}
	S := leaves[0]
	for _, group := range [][][]string{two, three, four} {
		for _, c := range group {
			for _, root := range rootKinds {
				for _, op := range []string{"pmeth", "addrwrite"} {
					add("A", c, S, root, op)
				}
			}
		}
	}
	for _, c := range two {
		for _, lf := range leaves {
			for _, op := range opNames {
				add("B", c, lf, "local", op)
			}
		}
	}
	for _, c := range reps {
		for _, lf := range leaves {
			for _, root := range rootKinds {
				for _, op := range opNames {
					add("C", c, lf, root, op)
				}
			}
		}
	}

	// Programs of perProg cells, one source file each (a multi-file package crashes master's converter, F1).
	for p := 0; p*(*perProg) < len(cells); p++ {
		part := cells[p*(*perProg) : min((p+1)*(*perProg), len(cells))]
		name := fmt.Sprintf("p%02d", p)
		dir := filepath.Join(outDir, name, "src")
		must(os.RemoveAll(dir))
		must(os.MkdirAll(dir, 0o755))
		must(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module ach"+name+"\n\ngo 1.26\n"), 0o644))
		var src, tsv strings.Builder
		src.WriteString(prelude)
		used := map[*family]bool{}
		for _, c := range part {
			if !used[c.fam] {
				used[c.fam] = true
				src.WriteString(c.fam.decls)
			}
		}
		tsv.WriteString("id\tset\troot\top\tchain\tleaf\n")
		src.WriteString("\nfunc main() {\n")
		for _, c := range part {
			fmt.Fprintf(&src, "\trun(%d, c%d)\n", c.id, c.id)
			fmt.Fprintf(&tsv, "%d\t%s\t%s\t%s\t%s\t%s\n", c.id, c.set, c.root, c.op, c.chain, c.leaf)
		}
		src.WriteString("}\n\n")
		for _, c := range part {
			src.WriteString(c.src)
		}
		must(os.WriteFile(filepath.Join(dir, "main.go"), []byte(src.String()), 0o644))
		must(os.WriteFile(filepath.Join(outDir, name, "cells.tsv"), []byte(tsv.String()), 0o644))
		fmt.Printf("%s %d\n", name, len(part))
	}
	fmt.Printf("total %d cells (ids 1..%d), %d families\n", len(cells), id, len(fams))
}

func countParen(c []string) int {
	n := 0
	for _, s := range c {
		if s == "paren" {
			n++
		}
	}
	return n
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
