package main

import (
	"fmt"
)

type P struct{ X int }

func main() {
	total, x, k := 0, []int{1, 2, 3}, 3
	var p *P
	func() { defer func() { recover() }(); total, p.X = 9, 1 }()
	func() { defer func() { recover() }(); x[1], x[k] = 4, 5 }()
	fmt.Println(total, x)
	ok := false
	m := map[string]int{}
	func() { defer func() { recover() }(); var q *int; ok, m["a"] = true, *q }()
	fmt.Println(ok, len(m))
}
