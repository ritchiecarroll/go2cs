// Review probe: the forms the first probe of the assignment order found, each on its own line.
package main

import (
	"bytes"
	"fmt"
	"slices"
)

type node struct {
	val int
	arr [3]byte
}

func total(view []byte) (sum int) {
	for _, b := range view {
		sum += int(b - 'a')
	}
	return
}

func read(p *int) int { return *p }

func main() {
	buf := [4]byte{'a', 'b', 'c', 'd'}
	whole := buf[:]
	buf, n1 := [4]byte{'e', 'f', 'g', 'h'}, total(whole)
	fmt.Println("01 call with the slice", n1)
	buf, n2 := [4]byte{'i', 'j', 'k', 'l'}, slices.Clone(whole)
	fmt.Println("02 slices.Clone", string(n2))
	buf, n3 := [4]byte{'m', 'n', 'o', 'p'}, bytes.ToUpper(whole)
	fmt.Println("03 bytes.ToUpper", string(n3))
	buf, n4 := [4]byte{'q', 'r', 's', 't'}, append([]byte(nil), whole...)
	fmt.Println("04 append spread", string(n4))
	buf, n5 := [4]byte{'u', 'v', 'w', 'x'}, len(whole)+cap(whole)
	fmt.Println("05 len and cap", n5, string(buf[:]))

	n := node{val: 1, arr: [3]byte{'a', 'b', 'c'}}
	pv := &n.val
	n, d1 := node{val: 2}, *pv
	fmt.Println("06 pointer to a field", n.val, d1)
	n, d2 := node{val: 3}, read(pv)
	fmt.Println("07 call with a pointer to a field", n.val, d2)
	n.arr = [3]byte{'a', 'b', 'c'}
	pa := &n.arr
	n, d3 := node{val: 4}, pa[1]
	fmt.Println("08 pointer to an array field", n.val, string(d3))
	n.arr = [3]byte{'d', 'e', 'f'}
	view := n.arr[:]
	n, d4 := node{val: 5}, view[2]
	fmt.Println("09 slice of an array field", n.val, string(d4))
	var d5 int
	n, d5 = node{val: 6}, *pv
	fmt.Println("10 plain assignment, pointer to a field", n.val, d5)

	x := 1
	p := &x
	x, e1 := 2, read(p)
	fmt.Println("11 call with a pointer", x, e1)
	arr := [2]int{1, 2}
	pe := &arr[1]
	arr, e2 := [2]int{3, 4}, read(pe)
	fmt.Println("12 call with a pointer to an element", arr, e2)
}
