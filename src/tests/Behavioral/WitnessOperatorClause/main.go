// A generic store whose value type is constrained by a generic interface over an ordered key and one over
// a union, both in a library package: `Store[K cmp.Ordered, V Keyer[K]]`.
package main

import (
	"fmt"
	"strings"

	"WitnessOperatorClause/store"
)

type user struct {
	name string
	age  int
}

func (u user) Key() string { return strings.ToLower(u.name) }

type box struct{ w, h float64 }

func (b box) Size() float64            { return b.w * b.h }
func (b box) Scale(by float64) float64 { return b.w * by }

type meters int

type rod struct{ long meters }

func (r rod) Size() meters           { return r.long + 1 }
func (r rod) Scale(by meters) meters { return r.long * by }

type pairer[K comparable, V any, B ~[]byte | ~string] interface {
	Pair() (K, V)
	Raw() B
}

func collect[K comparable, V any, B ~[]byte | ~string, P pairer[K, V, B]](ps ...P) (m map[K]V, n int) {
	m = map[K]V{}
	for _, p := range ps {
		k, v := p.Pair()
		m[k] = v
		n += len(p.Raw())
	}
	return
}

func (u user) Pair() (string, int) { return u.name, u.age }
func (u user) Raw() string         { return u.name }

func main() {
	users := store.New[string, user]()
	users.Put(user{"Bob", 30}, user{"Ann", 25}).Put(user{name: "Cy"})
	old, ok := users.Delete("bob")
	fmt.Println(old, ok, users.Puts, users.Keys(), users.Max())
	for k, u := range users.All() {
		fmt.Print(k, u, " ")
	}
	fmt.Println(store.Map(users, func(u user) int { return u.age * 2 }))

	t := (&store.Total[float64, box]{}).Add(box{1, 2}, box{3, 4})
	fmt.Println(t.Sum, len(t.Items))
	rods := new(store.Total[meters, rod]).Add(rod{5}, rod{long: 6})
	fmt.Println(rods.Sum, rods.Items)

	fmt.Println(collect(user{"a", 1}, user{"bc", 2}))
}
