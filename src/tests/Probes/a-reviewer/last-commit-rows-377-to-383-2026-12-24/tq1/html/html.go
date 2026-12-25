// Package template names FuncMap and Node, which two packages named template own, in every position, beside go/token.
package template

import (
	"fmt"
	"go/token"

	std "tq1/std"
	template "tq1/text"
)

type FuncMap = template.FuncMap

type Node = template.Node

var Funcs = template.FuncMap{"a": 1}

type Template struct {
	Node
	funcs  FuncMap
	pos    token.Pos
	nodes  []Node
	byName map[string]*Node
	ch     chan FuncMap
	arr    [2]Node
}

type Maps []FuncMap

type Named Node

func (n Named) Twice() string { return n.Name + n.Name }

type Box[X any] struct{ V X }

func (b Box[X]) Show() string { return fmt.Sprint(b.V) }

func (t *Template) Add(funcs FuncMap, apply func(FuncMap) int) int {
	t.funcs = funcs
	t.pos = token.Pos(len(funcs)) + token.NoPos
	return apply(funcs) + std.Size(nil) + int(t.pos)
}

func Describe(v any) string {
	switch x := v.(type) {
	case FuncMap:
		return fmt.Sprint("funcmap ", len(x))
	case std.FuncMap:
		return fmt.Sprint("std funcmap ", len(x))
	case *Node:
		return "ptr " + x.String()
	case Node:
		return fmt.Sprint("value ", x.Kind())
	case std.Node:
		return fmt.Sprint("std value ", x.Kind())
	case []Node:
		return fmt.Sprint("slice ", len(x))
	case map[string]FuncMap:
		return fmt.Sprint("map ", len(x))
	case Named:
		return "named " + x.Twice()
	case Box[Node]:
		return "box " + x.Show()
	case fmt.Stringer:
		return "stringer " + x.String()
	}
	return fmt.Sprintf("other %T", v)
}

func All() []string {
	n := Node{Name: "n"}
	var s fmt.Stringer = &n
	var l template.Lister = n
	b, bp := Box[Node]{n}, Box[*Node]{&n}
	p := new(Node)
	*p = n
	p.Name += "2"
	m := map[Node]FuncMap{n: Funcs}
	f := func(x Node) *Node { x.Name += "f"; return &x }
	nm := Named(n)
	c := make(chan Node, 1)
	c <- *f(n)
	a, ok := any(n).(Node)
	_, isStd := any(n).(std.Node)
	t := &Template{Node: n, nodes: []Node{n, *p}, byName: map[string]*Node{"p": p}, ch: make(chan FuncMap, 1), arr: [2]Node{{"x"}, {"yy"}}}
	t.ch <- FuncMap{"k": Node{"in"}, "std": std.Leaf(4)}
	got := <-t.ch
	leaf := std.Leaf(7)
	var ls fmt.Stringer = &leaf
	return []string{
		s.String(), fmt.Sprint(l.Kind()), b.Show(), bp.V.String(), p.Name, fmt.Sprint(m[n]), (<-c).Name, a.Name, fmt.Sprint(ok, isStd),
		t.String(), fmt.Sprint(t.Kind(), len(t.nodes), t.byName["p"].Kind(), t.arr), nm.Twice(), fmt.Sprintf("%T %T %T %T", n, p, nm, got),
		Describe(got), Describe(std.FuncMap{"a": 1, "b": 2}), Describe(&n), Describe(n), Describe(leaf), Describe([]Node{n}), Describe(map[string]FuncMap{}),
		Describe(nm), Describe(b), Describe(ls), Describe(bp), Describe(got["k"]), Describe(got["std"]), fmt.Sprint(t.Add(Funcs, func(f FuncMap) int { return len(f) })),
		fmt.Sprint(Maps{Funcs, nil}, std.Size(std.FuncMap{"z": 1})),
	}
}
