package main

import "fmt"

// A chain of defined types, each over the one before it. A literal of any of them is written as the struct or array the
// chain ends at.

type point struct{ X, Y int }
type spot point
type mark spot
type label mark
type badge label

type grid [2]int
type board grid
type table board
type sheet table

type rows [2]grid
type rows2 rows
type rows3 rows2

type names []string
type list names
type roster list

type counts map[string]int
type tally counts
type total tally

type node struct{ next *link3 }
type link2 node
type link3 link2

type pair[T any] struct{ a, b T }
type duo[T any] pair[T]
type both[T any] duo[T]
type twins both[string]

func (l label) sum() int { return l.X + l.Y }

func structs() {
	a, b, c, d := spot{1, 2}, mark{X: 3}, label{4, 5}, badge{Y: 6}
	fmt.Println(a, b, c, d, c.sum(), label(d).sum(), point(d), badge(a) == badge{1, 2})
	fmt.Printf("%T %T %T %T\n", a, b, c, d)

	p := &label{7, 8}
	p.X++
	empty := badge{}
	fmt.Println(*p, empty, label{} == label(empty), new(label).X)

	fmt.Println([]label{{1, 2}, {Y: 3}}, *[]*badge{{X: 9}}[0], [1]label{{5, 5}})
	fmt.Println(map[label]badge{{1, 2}: {3, 4}})
}

func arrays() {
	a, b, c, d := grid{1}, board{1, 2}, table{1: 3}, sheet{4, 5}
	fmt.Println(a, b, c, d, table{}, sheet{} == sheet(c), len(table{}))

	c[0] = 9
	fmt.Println(c, []table{table{1, 2}, table{}}, &sheet{6}, rows3{{1}, {2, 3}}, rows3{})
}

func others() {
	fmt.Println(roster{"x", "y"}, total{"k": 1}, roster{}, total{})

	n := link3{&link3{&link3{}}}
	fmt.Println(n.next.next.next == nil, node{&n}.next.next != nil)

	fmt.Println(both[int]{1, 2}, twins{"a", "b"}, twins{b: "c"}, []both[int]{{3, 4}})
}

func main() {
	structs()
	arrays()
	others()
}
