package main

import "fmt"

type T struct{ a [2]int }

func main() {
	m := map[string][][2]int{"a": make([][2]int, 1, 4)}
	s := m["a"]
	p := &s[:2][1]
	m["a"] = append(m["a"], [2]int{5, 6})
	fmt.Println(*p)
	x := [][2]int{{3, 3}, {1, 1}}
	q := &x[0]
	x[0], x[1] = x[1], x[0]
	fmt.Println(*q, x)
	clear(x)
	fmt.Println(*q)
	mm := []map[int][2]int{{}}
	arr := [2]int{1, 2}
	mm[0][1] = arr
	arr[0] = 9
	fmt.Println(mm)
	c := make([][3]int, 0, 2)[:1]
	fmt.Println(c, len(c[0]))
}
