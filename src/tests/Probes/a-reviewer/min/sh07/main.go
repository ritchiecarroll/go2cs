// Locals named len, nil, true, false and iota.
package main

import "fmt"

func main() {
	xs := []int{1, 2, 3}
	n1 := len(xs)
	len := func(xs []int) int { return -1 }
	n2 := len(xs)
	var p *int
	isNil := p == nil
	nil := "nil string"
	t0 := true
	true := false
	false := 1
	iota := "iota"
	nil += "!"
	false++
	fmt.Println(n1, n2, isNil, nil, t0, true, !true, false, iota)
}
