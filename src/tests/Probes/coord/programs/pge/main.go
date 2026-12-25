package main

import (
	"fmt"

	"example.com/pge/lib"
)

type position struct{ line, col int }

// expr is a parser generator's (mna/pigeon): its field has its own name, and other types are defined over it.
type expr struct {
	pos  position
	expr any
}

type andExpr expr

type notExpr expr

type zeroOrMoreExpr expr

type rule struct {
	name string
	expr any
}

type seqExpr struct {
	pos   position
	exprs []any
}

var g = []*rule{{name: "a", expr: &andExpr{pos: position{1, 2}, expr: &notExpr{pos: position{line: 3}, expr: &seqExpr{exprs: []any{1, &zeroOrMoreExpr{expr: "z"}}}}}}, {"b", expr{expr: 5}}}

func walk(e any, depth int) string {
	switch e := e.(type) {
	case *andExpr:
		return fmt.Sprint(depth, "and", e.pos.line, "(", walk(e.expr, depth+1), ")")
	case *notExpr:
		return fmt.Sprint(depth, "not", e.pos, "(", walk(e.expr, depth+1), ")")
	case *zeroOrMoreExpr:
		return fmt.Sprint("*", e.expr)
	case *seqExpr:
		s := ""
		for _, x := range e.exprs {
			s += walk(x, depth+1) + ";"
		}
		return s
	case expr:
		return fmt.Sprint("expr ", e.expr)
	}
	return fmt.Sprint(e)
}

type graph struct {
	edges map[int][]int
	seen  map[int]bool
}

func (g graph) Edges(u lib.T) (r []lib.T) {
	for _, v := range g.edges[u.(int)] {
		r = append(r, v)
	}
	return r
}

func (g graph) Visited(u lib.T) bool {
	if g.seen[u.(int)] {
		return true
	}
	g.seen[u.(int)] = true
	return false
}

func main() {
	for _, r := range g {
		fmt.Println(r.name, walk(r.expr, 0))
	}
	x := expr{expr: 1}
	x.expr = 2
	y := notExpr(x)
	z := expr(y)
	y.expr = "y"
	p := &x.expr
	*p = 3
	fmt.Println(x, y, z, y.expr, fmt.Sprintf("%+v %T", y, y), x == expr{expr: 3})
	h := lib.NewHashMap(func(a, b lib.T) bool { return a == b }, func(a lib.T) int { return len(fmt.Sprint(a)) })
	h.Put("k", 1)
	h.Put(2, "two")
	h.Put("k", 3)
	v, ok := h.Get("k")
	w, no := h.Get("none")
	fmt.Println(v, ok, w, no)
	var m *lib.HashMap = h
	v, _ = m.Get(2)
	fmt.Println(v)
	t := lib.NewTyped[string, int](func(a, b string) bool { return a == b }, func(s string) int { return len(s) })
	t.Put("a", 1)
	fmt.Println(t.Get("a"))
	gr := func() graph { return graph{map[int][]int{1: {2, 3}, 3: {4}, 4: {5}}, map[int]bool{}} }
	fmt.Println(lib.DFSPath(gr(), func(a, b lib.T) bool { return a == b }, 1, 5))
	n := 0
	fmt.Println(lib.DFS(gr(), func(u lib.T) bool { n++; return u == 4 }, 1), n)
	var eq lib.Equals = func(a, b lib.T) bool { return a == b }
	var hs lib.Hash = func(a lib.T) int { return 7 }
	fmt.Println(eq(1, 1), hs("x"))
}
