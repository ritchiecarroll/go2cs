package main

import "fmt"

// A local variable or constant may reuse the name of a type parameter of its function or
// receiver; C# forbids a local named like a method type parameter (CS0412), so it is renamed.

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

func Sum[E int | float64](xs []E) E {
	var total E
	for _, x := range xs {
		total += x
	}
	{
		const E = 10
		total += E
	}
	return total
}

func Apply[K comparable](k K) string {
	f := func() string {
		K := fmt.Sprint(k, "!")
		return K
	}
	return f()
}

func main() {
	fmt.Println(F(2.5), F("s"))
	fmt.Println(Box[int]{4}.Show())
	fmt.Println(Sum([]int{1, 2, 3}), Sum([]float64{0.5}))
	fmt.Println(Apply(7), Apply("k"))
}
