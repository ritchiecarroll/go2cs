package main

import "fmt"

type buf struct{ b []byte }
type T struct{ n int }

func (t *T) Sum(a ...int) (s int) {
	if t == nil {
		return -1
	}
	for _, v := range a {
		s += v
	}
	return s + t.n
}

type A = T

type W struct{ *T }

func main() {
	s := append([]*T{}, &T{1})
	fmt.Println(len(s))
	fmt.Println((*T).Sum(nil, 1, 2), (*T).Sum(&T{1}, 1, 2))
	f := (*T).Sum
	fmt.Println(f(&T{2}, 3), W{&T{5}}.Sum(1))
	var i any = true
	switch i {
	case 1 == 1:
		fmt.Println("true")
	}
	switch {
	case i == true:
		fmt.Println("yes")
	}
	x := struct{ a, b []byte }{[]byte("a"), nil}
	y := append([]struct{ a, b []byte }{}, x)
	fmt.Println(len(y), string(y[0].a))
}
