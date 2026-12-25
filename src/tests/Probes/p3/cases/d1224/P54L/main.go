// Declared types named record and union beside type parameters of those names.
package main

import "fmt"

type record struct{ id int }

type union []record

func (r record) String() string { return fmt.Sprint("rec", r.id) }

func wrap[record any](v record) []record { return []record{v} }

func mk(id int) record { return record{id} }

type gen[union any] struct {
	v union
	r record
}

func (g gen[union]) both() (union, record) { return g.v, g.r }

func main() {
	u := union{mk(1), mk(2)}
	fmt.Println(wrap(mk(3)), wrap("s"), u, len(u))
	g := gen[int]{7, mk(4)}
	fmt.Println(g.both())
	fmt.Printf("%T %T %T\n", u, g, mk(1))
}
