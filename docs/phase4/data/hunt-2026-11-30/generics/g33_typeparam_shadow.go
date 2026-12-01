package main

import "fmt"

func F[T any](v T) string {
	s := fmt.Sprintf("%T", v)
	{
		T := 3
		s += fmt.Sprint(" ", T+1)
	}
	var x T
	return s + fmt.Sprintf(" %v", x)
}

type Box[V comparable] struct{ v V }

func (b Box[V]) Show() string {
	s := ""
	{
		V := "local"
		s = fmt.Sprint(b.v, V)
	}
	var z V
	return s + fmt.Sprint(z)
}

func G[T, U any](t T, u U) (U, T) { return u, t }

func main() {
	fmt.Println(F(2.5), F("s"))
	fmt.Println(Box[int]{4}.Show())
	a, b := G(1, "x")
	fmt.Println(a, b)
}
