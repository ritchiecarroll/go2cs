package main

import "fmt"

type ArrPtr *[3]int

type A [3]int

type cell struct{ x int }

type holder struct {
	arr   [3]int
	cells [2]cell
}

type outer struct{ in holder }

// index and slice forms under an approximate core
func swapP[P ~*[3]int](p P) {
	p[0], p[2] = p[2], p[0]
	p[1]++
}

func shareP[P ~*[3]int](p P) int {
	s := p[:]
	s[0] = 70
	t := p[1:2:3]
	t = append(t, 80)
	return p[0] + p[2] + cap(t)
}

func elemAddr[P ~*[3]int](p P) int {
	q := &p[1]
	*q = 41
	return p[1]
}

func rangeSlice[P ~*[3]int](p P) int {
	n := 0
	for i, v := range p[:] {
		n += i * v
	}
	copy(p[:], []int{5, 6})
	return n + p[0] + p[1]
}

func idx[P ~*[3]int](p P, i int) int { return p[i] }

func named[P ~*A](p P) int {
	p[2] = 12
	return p[2] + len(p) + len(p[1:])
}

// the same under an exact (erased) core
func swapE[P *[3]int](p P) {
	p[0], p[2] = p[2], p[0]
	p[1]++
}

func shareE[P *[3]int](p P) int {
	s := p[:]
	s[0] = 70
	q := &p[1]
	*q = 41
	return p[0] + p[1]
}

// element address through (*p), more forms
func addrVar[P ~*holder](p P, i int) int {
	q := &(*p).arr[i]
	*q += 3
	return (*p).arr[i]
}

func addrCellField[P ~*holder](p P) int {
	q := &(*p).cells[1].x
	*q = 9
	return (*p).cells[1].x
}

func addrExact[P *holder](p P) int {
	q := &(*p).arr[2]
	*q = 6
	return (*p).arr[2]
}

func addrNested[P ~*outer](p P) int {
	q := &(*p).in.cells[0].x
	*q = 8
	return (*p).in.cells[0].x
}

// len and cap of evaluated operands
var calls int

func mk() *[3]int { calls++; return nil }

func mkNamed() ArrPtr { calls++; return nil }

func mkGen[P ~*[3]int]() P { calls++; var z P; return z }

type src struct{}

func (src) get() *[4]int { calls++; return nil }

var pkgN = len(mk()) + cap(mkNamed())

func recvLen(ch chan *[3]int) int { return len(<-ch) + cap(<-ch) }

func recvGen[P ~*[3]int](ch chan P) int { return len(<-ch) }

func try(name string, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	a := [3]int{1, 2, 3}
	swapP(&a)
	fmt.Println("swapP", a)
	fmt.Println("shareP", shareP(ArrPtr(&a)), a)
	fmt.Println("elemAddr", elemAddr(&a), a)
	fmt.Println("rangeSlice", rangeSlice(&a), a)
	try("idx ok", func() int { return idx(&a, 2) })
	i := 5
	try("idx range", func() int { return idx(&a, i) })
	try("idx nil", func() int { var z *[3]int; return idx(z, 1) })
	try("idx nil named", func() int { var z ArrPtr; return idx(z, 1) })
	n := A{1, 2, 3}
	fmt.Println("named", named(&n), n)

	b := [3]int{1, 2, 3}
	swapE(&b)
	fmt.Println("swapE", b)
	fmt.Println("shareE", shareE(&b), b)

	var h holder
	fmt.Println("addrVar", addrVar(&h, 1), addrVar(&h, 1), h)
	fmt.Println("addrCellField", addrCellField(&h), h)
	fmt.Println("addrExact", addrExact(&h), h)
	var o outer
	fmt.Println("addrNested", addrNested(&o), o)
	try("addr nil", func() int { var z *holder; return addrVar(z, 1) })

	fmt.Println("pkgN", pkgN, calls)
	calls = 0
	fmt.Println("gen", len(mkGen[ArrPtr]()), cap(mkGen[*[3]int]()), len((mk())), len(src{}.get()), calls)
	fs := []func() *[3]int{mk}
	fmt.Println("elem call", len(fs[0]()), calls)
	func() {
		defer fmt.Println("deferred", len(mk()), calls)
		calls += 10
	}()
	ch := make(chan *[3]int, 2)
	ch <- nil
	ch <- &a
	fmt.Println("recv", recvLen(ch), len(ch))
	cg := make(chan ArrPtr, 1)
	cg <- nil
	fmt.Println("recvGen", recvGen(cg), len(cg))
	done := make(chan int)
	go func(n int) { done <- n }(len(mk()))
	fmt.Println("go", <-done, calls)
}
