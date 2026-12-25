package main

import "fmt"

func id[T any](v T) T { return v }

// the type assertion writes the struct first
func rd[T any](a any, mutate func(*T)) (T, T) {
	s := a.(struct{ V T })
	d := s
	mutate(&d.V)
	return s.V, d.V
}
func mk[T any](v T) any { return id(struct{ V T }{v}) }

func rdp(a any) ([2]int, [2]int) {
	s := *a.(*struct{ W [2]int })
	d := s
	d.W[0] = 9
	return s.W, d.W
}
func mkp() any { return id(&struct{ W [2]int }{[2]int{1, 2}}) }

func sw[T any](a any) string {
	switch x := a.(type) {
	case struct{ V T }:
		return fmt.Sprint("V ", x.V)
	case struct{ V []T }:
		return fmt.Sprint("[]V ", x.V)
	}
	return "none"
}

func main() {
	fmt.Println(rd(mk([2]int{1, 2}), func(x *[2]int) { x[0] = 9 }))
	fmt.Println(sw[int](mk(1)), sw[int](mk([]int{2})), sw[string](mk(1)))
}
