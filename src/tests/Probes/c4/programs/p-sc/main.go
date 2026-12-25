package main

import "fmt"

type celsiusPoint struct{ X, Y int }
type other struct{ X, Y int }

func use[T ~struct{ X, Y int }](v T, vs ...T) T {
	var zero T
	w := v
	fmt.Println(w == v, v != zero, len(vs))
	p := &w
	q := new(T)
	*q = w
	fmt.Println(*p == *q, p == q)
	s := []T{v, zero}
	s = append(s, vs...)
	m := map[T]int{v: 1}
	m[zero]++
	fmt.Println(len(s), m[v], m[zero])
	u := struct{ X, Y int }(v)
	u.X += 10
	t := T(u)
	fmt.Println(t)
	lit := T{X: 5, Y: 6}
	fmt.Println(lit, T{7, 8}, T{})
	fmt.Println(other(v))
	var a any = v
	_, ok := a.(T)
	fmt.Println(ok)
	switch a.(type) {
	case T:
		fmt.Println("T")
	}
	ch := make(chan T, 1)
	ch <- v
	fmt.Println(<-ch)
	arr := [2]T{v, zero}
	fmt.Println(arr)
	f := func(x T) T { return x }
	return f(t)
}

func main() { fmt.Println(use(celsiusPoint{1, 2}, celsiusPoint{3, 4})); fmt.Println(use(struct{ X, Y int }{1, 2})) }
