package main

import (
	"fmt"
	"time"

	"example.com/x78c/lib"
	"example.com/x78c/mid"
)

type id int

func (i id) String() string { return fmt.Sprintf("id%d", int(i)) }

type name string

func (n name) String() string { return string(n) }

type pt struct{ x, y int }

func (p pt) String() string { return fmt.Sprint(p.x, "/", p.y) }

type stringer interface{ String() string }
type both interface {
	stringer
	comparable
}
type cell[T stringer] struct{ v T }

func (c cell[T]) get() T { return c.v }

type grid[T stringer] struct {
	cell[T]
	rows [2]cell[T]
	next *grid[T]
}

func wrap[T both](v T) cell[T]            { return cell[T]{v} }
func wrapG[T both](v T) *grid[T]          { g := &grid[T]{cell: wrap(v)}; g.rows[1] = wrap(v); g.next = &grid[T]{}; return g }
func is[T both](v any) (a, b, c bool)     { _, a = v.(cell[T]); _, b = v.(*grid[T]); _, c = v.([2]cell[T]); return }
func eq[T both](a, b T) bool              { return any(wrap(a)) == any(wrap(b)) }
func mapped[T both](vs ...T) int          { m := map[cell[T]]int{}; for _, v := range vs { m[wrap(v)]++ }; return len(m) }
func apply[T both](f func(cell[T]) cell[T], v T) string { return f(wrap(v)).get().String() }
func deferred[T both](v T) (s string)     { defer func(c cell[T]) { s += c.v.String() }(wrap(v)); return "d:" }

func all[T lib.Named](vs ...T) {
	r := mid.Make(vs...)
	fmt.Println(r.Text(), len(r.M), r.M[vs[0]] != nil)
	r.Tree.Walk(func(v T) { fmt.Print(v, " ") })
	n, ok := r.Get(vs[0].String())
	fmt.Println(ok, mid.Show[T](n), mid.Show[T](r), mid.Show[T](r.Tree), mid.Show[T](r.Set), mid.Show[T](5))
	fmt.Println(eq(vs[0], vs[0]), eq(vs[0], vs[1]), mapped(vs...), apply(func(c cell[T]) cell[T] { return c }, vs[1]), deferred(vs[0]))
	g := wrapG(vs[1])
	fmt.Println(g.get(), g.rows[1].get(), g.next.next == nil)
	for _, v := range []any{wrap(vs[0]), g, g.rows, vs[0]} {
		fmt.Println(is[T](v))
	}
}

func main() {
	all(id(3), id(1), id(2), id(3))
	all(name("b"), name("a"))
	all(pt{1, 2}, pt{0, 5}, pt{1, 2})
	all(time.Second, time.Millisecond, 90*time.Minute)
	all(time.March, time.January)
	_, a := any(wrap(id(1))).(cell[id])
	_, b := any(lib.Tree(id(1))).(*lib.Node[id])
	_, c := any(mid.Make(id(1), id(2)).Set).(*mid.Strs[id])
	fmt.Println(a, b, c)
}
