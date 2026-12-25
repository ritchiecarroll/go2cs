package main

import "fmt"

// (a) multi-parameter self-referential constraint, instantiated at a pointer.
type Linker[T any, N any] interface {
	Value() T
	Next() N
}

type list struct {
	v    int
	rest *list
}

func (l *list) Value() int  { return l.v }
func (l *list) Next() *list { return l.rest }

func Walk[T any, N Linker[T, N]](n N, steps int) []T {
	var out []T
	for range steps {
		out = append(out, n.Value())
		n = n.Next()
	}
	return out
}

// (b) a single-parameter self-referential proxy whose method set crosses a composite boundary.
type Edger[N any] interface {
	Edges() []N
}

type gnode struct{ edges []*gnode }

func (g *gnode) Edges() []*gnode { return g.edges }

func Degree[N Edger[N]](n N) int { return len(n.Edges()) }

// (b2) the generic's OWN position crosses the boundary: a []N field filled from []*gnode.
type Bag[N Edger[N]] struct{ items []N }

// (c) an anonymous inline method-set constraint.
type namer struct{ s string }

func (n namer) Name() string { return n.s }

func Show[T interface{ Name() string }](t T) string { return t.Name() }

func main() {
	l := &list{1, &list{2, nil}}
	fmt.Println(Walk[int](l, 2))
	g := &gnode{}
	g.edges = []*gnode{g}
	fmt.Println(Degree(g))
	b := Bag[*gnode]{items: []*gnode{g}}
	fmt.Println(len(b.items))
	fmt.Println(Show(namer{"x"}))
}

// (c-terms) an anonymous constraint with a type term beside its method.
type myint int

func (m myint) String() string { return "myint" }

func Str[T interface {
	~int
	String() string
}](t T) string {
	return t.String()
}

var _ = Str(myint(1))
