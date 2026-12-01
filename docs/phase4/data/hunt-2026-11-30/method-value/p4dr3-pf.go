package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

var kept *counter

// keep stores its receiver: the method takes the box as its receiver.
func (c *counter) keep() { kept = c; c.n += 10 }

type mid struct {
	counter
	slots [3]counter
}

type holder struct {
	in   mid
	mids [2]mid
	pm   *[2]mid
	sl   []mid
}

var garr [2]mid

func (h *holder) viaPtrRecv() { h.mids[1].inc() }

func (h holder) viaValRecv() int { h.mids[1].inc(); return h.mids[1].n }

func param(arr [2]mid) int { arr[0].inc(); return arr[0].n }

func ptrParam(h *holder) { h.mids[0].inc() }

func main() {
	// 1: defer with a variable index, changed after the statement
	func() {
		var arr [2]mid
		i := 1
		defer func() { fmt.Println("1", arr[0].n, arr[1].n) }()
		defer arr[i].inc()
		i = 0
	}()

	// 2: method value, index changed after the binding
	var arr2 [2]mid
	j := 1
	f := arr2[j].inc
	j = 0
	f()
	fmt.Println("2", arr2[0].n, arr2[1].n)

	// 3: go statement
	var arr3 [2]mid
	done := make(chan bool)
	k := 1
	go func() { arr3[k].inc(); done <- true }()
	<-done
	fmt.Println("3", arr3[1].n)

	// 4: box-receiver method (stores its receiver) on an element of an unboxed array
	var arr4 [2]mid
	arr4[1].keep()
	kept.n++
	fmt.Println("4", arr4[1].n)

	// 5: package variable
	garr[1].inc()
	fmt.Println("5", garr[1].n)

	// 6: pointer to array, pointer field, slice field
	var arr6 [2]mid
	p := &arr6
	p[1].inc()
	h := holder{pm: &arr6, sl: make([]mid, 2)}
	h.pm[1].inc()
	h.sl[1].inc()
	fmt.Println("6", arr6[1].n, h.sl[1].n)

	// 7: receivers and parameters
	var h7 holder
	h7.viaPtrRecv()
	fmt.Println("7", h7.mids[1].n, h7.viaValRecv(), h7.mids[1].n, param(h7.mids), h7.mids[0].n)
	ptrParam(&h7)
	fmt.Println("7b", h7.mids[0].n)

	// 8: range with index, array of arrays of structs
	var arr8 [2][2]mid
	for i := range arr8 {
		for j := range arr8[i] {
			arr8[i][j].inc()
		}
	}
	fmt.Println("8", arr8[1][1].n)

	// 9: slice of structs holding arrays
	s := make([]holder, 2)
	s[1].mids[1].inc()
	fmt.Println("9", s[1].mids[1].n)

	// 10: array element copied out, then called
	var arr10 [2]mid
	m := arr10[1]
	m.inc()
	fmt.Println("10", arr10[1].n, m.n)
}
