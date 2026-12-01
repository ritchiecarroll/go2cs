// PromotedPtrMethodArrayElement: a pointer-receiver method promoted through a value embed, called on an element of
// an array whose variable has no box: a local array, a range index, an array field of a local struct (two levels
// of arrays too), a value parameter, a value receiver's field, a closure with a call as the index, and two embeds
// deep. The boxed roots (an array and a struct whose address is taken, a package variable), a method value and a
// slice are controls. Each line is compared with go run (P3 142636Z FOUND 1).
package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type mid struct{ counter }

type top struct{ mid }

type holder struct {
	mids [2]mid
	grid [2][2]mid
}

var gArr [2]mid

func localArray() {
	var arr [2]mid
	arr[1].inc()
	fmt.Println("local array:", arr[0].n, arr[1].n)
}

func rangeIndex() {
	var arr [3]mid
	for i := range arr {
		arr[i].inc()
		arr[i].inc()
	}
	fmt.Println("range index:", arr[0].n, arr[2].n)
}

func structField() {
	var h holder
	h.mids[1].inc()
	h.grid[1][0].inc()
	fmt.Println("struct field:", h.mids[1].n, h.grid[1][0].n)
}

func valueParam(p [2]mid) int {
	p[0].inc()
	return p[0].n
}

func (h holder) valueRecv() int {
	h.mids[0].inc()
	return h.mids[0].n
}

func closure() {
	var h holder
	k := 0
	next := func() int { k++; return k % 2 }
	f := func() { h.grid[next()][0].inc() }
	f()
	f()
	fmt.Println("closure:", h.grid[0][0].n, h.grid[1][0].n, k)
}

func boxedRoot() {
	var arr [2]mid
	p := &arr
	arr[1].inc()
	fmt.Println("boxed root:", p[1].n)
}

func boxedStructField() {
	var h holder
	q := &h
	h.mids[1].inc()
	h.grid[0][1].inc()
	fmt.Println("boxed struct field:", q.mids[1].n, q.grid[0][1].n)
}

func packageVar() {
	gArr[1].inc()
	fmt.Println("package var:", gArr[1].n)
}

func twoHops() {
	var arr [2]top
	arr[0].inc()
	fmt.Println("two hops:", arr[0].n)
}

func methodValue() {
	var arr [2]mid
	f := arr[1].inc
	f()
	fmt.Println("method value:", arr[1].n)
}

func sliceControl() {
	s := make([]mid, 2)
	s[1].inc()
	fmt.Println("slice control:", s[1].n)
}

func main() {
	localArray()
	rangeIndex()
	structField()
	var p [2]mid
	fmt.Println("value param:", valueParam(p), p[0].n)
	var h holder
	fmt.Println("value receiver:", h.valueRecv(), h.mids[0].n)
	closure()
	boxedRoot()
	boxedStructField()
	packageVar()
	twoHops()
	methodValue()
	sliceControl()
}
