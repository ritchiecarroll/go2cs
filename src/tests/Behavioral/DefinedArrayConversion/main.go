// A type defined over a named array type, `type board grid` with `type grid [2]int`, converts to and from the array
// itself and is the element of an array, slice or map literal with its type left out.
package main

import (
	"fmt"
	"sort"
)

type grid [2]int
type board grid
type table board
type sheet table

type square [2][2]int
type tile square

type label string
type names [2]label
type roster names

func (g grid) sum() int   { return g[0] + g[1] }
func (t *table) bump()    { t[0]++ }
func (t table) last() int { return t[len(t)-1] }

func total(a [2]int) int      { return a[0] + a[1] }
func give(b board) board      { b[0] = 100; return b }
func first[T any](a [2]T) T   { return a[0] }
func size[A ~[2]int](a A) int { return len(a) + a[1] }

type holder struct {
	b board
	t *table
}

func conversions() {
	b := board{1, 2}
	t := table(b)
	s := sheet([2]int{3, 4})
	fmt.Println([2]int(b), [2]int(s), grid(t), grid(s).sum(), board(s), sheet(b), table([2]int{5, 6}).last())
	fmt.Println(total(b), total([2]int(t)), total(s), give([2]int{7, 8}), give(board(t)), first[int](s), size(b), size(s))

	a := [2]int(b)
	a[0] = 50
	b[1] = 60
	fmt.Println(a, b, t)

	b = [2]int{9, 9}
	a = b
	a[1] = 1
	b[0] = 0
	fmt.Println(a, b, b == board([2]int{0, 9}), b != board(a), board(t) == board{1, 2})

	arr := [2]int{4, 4}
	c := board(arr)
	arr[0] = 5
	c.set()
	fmt.Println(arr, c)
	fmt.Printf("%T %T %T %v\n", b, t, s, any(b) == any(board{0, 9}))
}

func (b *board) set() { b[1] = 77 }

func elements() {
	fmt.Println([]board{{1, 2}, {}}, [2]table{{3, 4}}, []sheet{1: {5, 6}})
	m := map[string]board{"a": {1}, "b": {2, 3}}
	keys := make([]string, 0, len(m))
	for k, v := range m {
		keys = append(keys, fmt.Sprint(k, v[0]+v[1]))
	}
	sort.Strings(keys)
	fmt.Println(keys, map[table]int{{1, 2}: 3}[table{1, 2}])
	p := []*table{{8, 8}, {}}
	p[0].bump()
	fmt.Println(*p[0], p[0][0], *p[1])
	h := holder{b: board{1, 1}, t: &table{2, 2}}
	h.t.bump()
	h.b[1]++
	fmt.Println(h.b, *h.t, holder{[2]int{6, 7}, nil})
}

func nested() {
	q := tile{{1, 2}, {3, 4}}
	r := [2][2]int(q)
	r[1][1] = 40
	u := tile(r)
	r[0][0] = 10
	fmt.Println(q, r, u, []tile{{{5, 6}}, {}}, square(u)[1][1])
	n := roster{"x", "y"}
	fmt.Println(n, [2]label(n), []roster{{"z"}}, roster([2]label{"p", "q"}))
	var zero sheet
	var za [2]int = zero
	fmt.Println(zero, za, zero == sheet([2]int{}), len(zero), sheet(za) == zero)
	for i, v := range sheet([2]int{1, 2}) {
		fmt.Print(i, v, " ")
	}
	sl := zero[:]
	sl[0] = 3
	ch := make(chan board, 1)
	ch <- [2]int{1, 5}
	fmt.Println(zero, <-ch)
}

func main() {
	conversions()
	elements()
	nested()
}
