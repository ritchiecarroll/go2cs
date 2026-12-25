// Locals named string, int, new, append and make.
package main

import "fmt"

func main() {
	s0 := string(rune(65))
	f0 := 2.9
	i0 := int(f0)
	p0 := new(int)
	a0 := append([]int{1}, 2)
	m0 := make([]int, 2)
	string := 5
	int := "int"
	new := func() float64 { return 9.5 }
	append := func(a []float64, b ...float64) float64 { return 0.5 }
	make := 3
	string += make
	int += "!"
	fmt.Println(s0, i0, *p0, a0, m0, string, int, new(), append([]float64{1}, 2), make)
}
