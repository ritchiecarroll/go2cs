package main

import "fmt"

type P struct{ A [2]int }

func main() {
	p := P{[2]int{1, 2}}
	s := []P{p, p}
	s[0].A[0] = 9
	fmt.Println(p, s)
	arr := [2]int{3, 4}
	q := P{arr}
	arr[0] = 0
	fmt.Println(q, arr)
	m := map[string][2]int{"k": arr}
	arr[1] = 0
	fmt.Println(m, arr)
	nested := [2][2]int{arr, arr}
	nested[0][0] = 5
	fmt.Println(nested, arr)
	st := struct{ In P }{p}
	st.In.A[1] = 8
	fmt.Println(st, p)
}
