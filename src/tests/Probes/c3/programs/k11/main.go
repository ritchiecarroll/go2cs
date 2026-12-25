package main

import "fmt"

type T struct{ i int }
type X struct{ x struct{ y int } }

func main() {
	var x T
	p := &x
	p, p.i = new(T), 4
	fmt.Println(x, *p)
	var z X
	q := &z
	q, q.x.y = new(X), 7
	fmt.Println(z, *q)
	a, b := 1, 2
	a, b = b, a
	fmt.Println(a, b)
	s := []int{0, 1, 2}
	i := 0
	i, s[i] = 2, 9
	fmt.Println(i, s)
	s, s[1] = []int{5, 5, 5}, 8
	fmt.Println(s)
	var m map[string]int
	g := 0
	func() {
		defer func() { recover() }()
		g, m["x"] = 1, 2
	}()
	fmt.Println(g)
	func() {
		defer func() { fmt.Println(recover()) }()
		var n *int
		mm := map[int]int{}
		defer func() { fmt.Println(mm) }()
		mm[1], *n = 1, 2
	}()
	big := uint64(0x10001f4a9)
	fmt.Println(string(rune(0x1f4a9)), string(rune(big)) == "\U0001f4a9")
}
