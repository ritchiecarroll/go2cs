package main

import "fmt"

type arr [2]int

func same(s []int) []int { return s }

func last(s []int, n int) int { return s[len(s)-1] + n }

func deref(p *int) *int { return p }

type holder struct{ s []int }

func sliceKeep[A ~[2]int](x A, mut func() int) int {
	s := x[:]
	mut()
	return s[1]
}

func sliceCall[A ~[2]int](x A, mut func() int) int {
	s := same(x[:])
	mut()
	return s[1]
}

func sliceRange[A ~[2]int](x A, mut func() int) int {
	t := 0
	for _, e := range same(x[:]) {
		mut()
		t += e
	}
	return t
}

func sliceArg[A ~[2]int](x A, mut func() int) int { return last(x[:], mut()) }

func sliceRet[A ~[2]int](x A) []int { return x[:] }

func sliceRetCall[A ~[2]int](x A) []int { return same(x[:]) }

func sliceField[A ~[2]int](x A, mut func() int) int {
	h := holder{same(x[:])}
	mut()
	return h.s[1]
}

func ptrElem[A ~[2]int](x A, mut func() int) int {
	p := &x[1]
	mut()
	return *p
}

func ptrCall[A ~[2]int](x A, mut func() int) int {
	p := deref(&x[1])
	mut()
	return *p
}

func sliceStore[A ~[2]int](x A, out *[]int) { *out = same(x[:]) }

func sliceDefer[A ~[2]int](x A, out *int, mut func() int) {
	defer func(s []int) { *out = s[1] }(same(x[:]))
	mut()
}

func main() {
	var src arr
	reset := func() { src = arr{1, 2} }
	mut := func() int { src[1] = 9; return 0 }
	reset()
	fmt.Println(sliceKeep(src, mut))
	reset()
	fmt.Println(sliceCall(src, mut))
	reset()
	fmt.Println(sliceRange(src, mut))
	reset()
	fmt.Println(sliceArg(src, mut))
	reset()
	s := sliceRet(src)
	mut()
	fmt.Println(s[1])
	reset()
	s = sliceRetCall(src)
	mut()
	fmt.Println(s[1])
	reset()
	fmt.Println(sliceField(src, mut))
	reset()
	fmt.Println(ptrElem(src, mut))
	reset()
	fmt.Println(ptrCall(src, mut))
	reset()
	var out []int
	sliceStore(src, &out)
	mut()
	fmt.Println(out[1])
	reset()
	var n int
	sliceDefer(src, &n, mut)
	fmt.Println(n)
}
