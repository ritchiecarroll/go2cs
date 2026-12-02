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

// A type switch binding named like the type parameter: each arm declares it.
func Kind[T any](x any, v T) string {
	switch T := x.(type) {
	case int:
		return fmt.Sprint("int ", T+1)
	case string, bool:
		return fmt.Sprint("string or bool ", T)
	case nil:
		return "nil"
	default:
		return fmt.Sprint("other ", T, v)
	}
}

// More declaration forms: a range key and value, a loop variable, a comma-ok, a func literal's
// parameter and named result, and a boxed local whose address is taken.
func Forms[K comparable, V any](m map[K]V, k K) string {
	s := ""
	for K, V := range m {
		s += fmt.Sprint(K, V)
	}
	for V := 0; V < 2; V++ {
		s += fmt.Sprint(V)
	}
	if V, ok := m[k]; ok {
		s += fmt.Sprint(" ", V)
	}
	g := func(K int) (V string) {
		V = fmt.Sprint(K * 2)
		return
	}
	s += " " + g(4)
	{
		K := 5
		p := &K
		*p++
		s += fmt.Sprint(" ", K)
	}
	return s
}

func main() {
	fmt.Println(F(2.5), F("s"))
	fmt.Println(Box[int]{4}.Show())
	fmt.Println(Sum([]int{1, 2, 3}), Sum([]float64{0.5}))
	fmt.Println(Apply(7), Apply("k"))
	fmt.Println(Kind(2, 0), Kind("s", 0), Kind(true, ""), Kind(nil, 1), Kind(2.5, "d"))
	fmt.Println(Forms(map[string]int{"a": 1}, "a"))
}
