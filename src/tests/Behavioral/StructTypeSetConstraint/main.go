// A type parameter whose constraint is a struct type, `~struct{ X, Y int }`. Go allows no field access through such a
// parameter, so C# needs nothing from the constraint but the parameterless constructor, and every operation below is
// one Go allows for the parameter. (A struct literal of the parameter and a conversion to or from it are listed in
// docs/KnownIssues.md.)
package main

import "fmt"

type point struct{ X, Y int }

func (p point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

type bound interface{ ~struct{ X, Y int } }

type box[T ~struct{ X, Y int }] struct {
	v    T
	list []T
}

func (b *box[T]) add(v T) { b.list = append(b.list, v); b.v = v }
func (b box[T]) last() T  { return b.v }

func same[T ~struct{ X, Y int }](a, b T) bool { return a == b }

func exact[T struct{ X, Y int }](v T) T { return v }

func union[T ~struct{ X, Y int } | ~struct{ S string }](v T) any { return v }

func throughBound[T bound](v T) T { return v }

func slices[S ~[]T, T ~struct{ X, Y int }](s S) (T, int) { return s[0], len(s) }

func use[T ~struct{ X, Y int }](v T, more ...T) T {
	var zero T
	w := v
	fmt.Println(w == v, v != zero, len(more))
	p := &w
	q := new(T)
	*q = w
	fmt.Println(*p == *q, p == q)
	s := []T{v, zero}
	s = append(s, more...)
	for i, e := range s {
		fmt.Println(i, e)
	}
	m := map[T]int{v: 1}
	m[zero]++
	fmt.Println(len(s), m[v], m[zero])
	var a any = v
	back, ok := a.(T)
	fmt.Println(back, ok)
	switch t := a.(type) {
	case T:
		fmt.Println("case T", t)
	}
	ch := make(chan T, 1)
	ch <- v
	fmt.Println(<-ch)
	arr := [2]T{v}
	arr[1] = arr[0]
	fmt.Println(arr[0] == arr[1], arr)
	holder := struct{ f T }{v}
	fmt.Println(holder.f == v)
	id := func(x T) T { return x }
	defer func(x T) { fmt.Println("deferred", x) }(zero)
	v, w = w, zero
	fmt.Println(same(v, w), same[T](v, v))
	fmt.Printf("%v %+v\n", v, w)
	return id(v)
}

func main() {
	fmt.Println(use(point{1, 2}, point{3, 4}))
	fmt.Println(use(struct{ X, Y int }{5, 6}))
	fmt.Println(exact(struct{ X, Y int }{7, 8}))
	fmt.Println(union(point{1, 1}), union(struct{ S string }{"s"}))
	fmt.Println(throughBound(point{9, 9}))
	fmt.Println(slices([]point{{4, 5}, {6, 7}}))
	var b box[point]
	b.add(point{1, 2})
	b.add(point{3, 4})
	fmt.Println(b.last(), b.list)
}
