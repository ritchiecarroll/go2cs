package main

import "fmt"

type K struct {
	A [2]string
	B int
}

func main() {
	var x, y any = K{[2]string{"a", "b"}, 1}, K{[2]string{"a", "b"}, 1}
	fmt.Println(x == y)
	y = K{[2]string{"a", "c"}, 1}
	fmt.Println(x == y)
	m := map[any]int{}
	m[K{[2]string{"a", "b"}, 1}] = 1
	m[K{[2]string{"a", "b"}, 1}] = 2
	fmt.Println(len(m), m[x])
	var a1, a2 any = [2]int{1, 2}, [2]int{1, 2}
	fmt.Println(a1 == a2)
	var a3 any = [2]int64{1, 2}
	fmt.Println(a1 == a3)
}
