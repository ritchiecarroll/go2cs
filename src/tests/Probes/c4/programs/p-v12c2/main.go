package main

import "fmt"

type A2 [2]int
type Cell[T any] struct{ V T }
type Two[T any] struct { V T; L [3]T; In Cell[T] }

func pass[T any](c Cell[T]) Cell[T] { d := c; return d }

func main() {
	x := Cell[[2]int]{V: [2]int{1, 2}}
	y := x
	y.V[0] = 5
	z := pass(x)
	z.V[1] = 6
	s := []Cell[[2]int]{x}
	w := s[0]
	w.V[0] = 7
	s = append(s, x)
	s[1].V[0] = 8
	p := &s[0]
	q := *p
	q.V[1] = 9
	fmt.Println(x, y, z, s, w, q)
	c := make(chan Cell[A2], 1)
	a := Cell[A2]{A2{1, 2}}
	c <- a
	a.V[0] = 3
	b := <-c
	fmt.Println(a, b)
	for _, e := range s {
		e.V[0] = 100
	}
	arr := [1]Cell[[2]int]{x}
	arr2 := arr
	arr2[0].V[0] = 44
	var i any = x
	x.V[0] = 55
	fmt.Println(s, arr, arr2, i, i == any(arr[0]))
	t := Two[[2]int]{V: [2]int{1, 2}, L: [3][2]int{{1}, {2}, {3}}, In: Cell[[2]int]{[2]int{8, 9}}}
	u := t
	u.V[0], u.L[1][0], u.In.V[0] = 70, 71, 72
	fmt.Println(t, u)
}
