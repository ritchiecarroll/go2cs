package main

import (
	"errors"
	"fmt"

	. "DotImportVariableAssign/lib"
)

// Count, Where and the others are variables of the dot-imported package. A plain assignment to one declared a new local of
// its name, and the store was lost.
func two() (int, error) { return 40, errors.New("two") }

func all() {
	Count = 5
	fmt.Println(Show())
	Count++
	Count += 2
	Names = append(Names, "a")
	Where = Pt{X: 1, Y: 2}
	Where.X = 9
	Tab["k"] = 1
	Arr = [3]int{1, 2, 3}
	Arr[1] = 7
	Hook = func() string { return "mine" }
	fmt.Println(Show())
	Count, Err = two()
	fmt.Println(Show())
	Count, Names = 1, nil
	*Ptr = Pt{X: 3, Y: 3}
	fmt.Println(Show())
	for Count = range 4 {
	}
	for _, Count = range []int{7, 8} {
	}
	for Count = 0; Count < 3; Count++ {
	}
	fmt.Println(Show())
	if Count = 12; Count > 3 {
		fmt.Println(Show())
	}
	func() { Count = 13 }()
	defer func() { Err = nil; fmt.Println(Show()) }()
	c := make(chan int, 1)
	c <- 44
	select {
	case Count = <-c:
	}
	fmt.Println(Show())
	Count, Err = 77, nil
	fmt.Println(Count, Err)
}

func local() {
	Where := Pt{X: 5, Y: 5}
	Where = Pt{X: 6, Y: 6}
	fmt.Println(Where)
}

func swap(xs [2]Pt) {
	Where, xs[0] = xs[0], Where
	Count, xs[1].X = xs[1].X, Count
	fmt.Println(xs)
	set := func(p Pt) { Where = p }
	set(Pt{X: 8, Y: 8})
	switch Count = 3; Count {
	case 3:
		Names, Arr = []string{"z"}, [3]int{4}
	}
	var any any = 21
	var ok bool
	Count, ok = any.(int)
	fmt.Println(ok)
	Count, ok = Tab["k"]
	fmt.Println(ok, Count)
	Count <<= 3
	Count--
	Err = fmt.Errorf("e %d", Count)
	Reset = 6
	Reset++
}

func store(p *int, n int) { *p = n }

// A pointer to a variable of the dot-imported package, or into it, leads to that variable.
func addresses() {
	p := &Count
	*p = 41
	fmt.Println(Count, p == &Count, p == CountAddress())
	store(&Count, *p+1)
	store(&Reset, 11)
	names := &Names
	*names = append(*names, "by", "address")
	where := &Where
	where.X = 6
	store(&Where.Y, 60)
	store(&Arr[1], 61)
	view := Arr[:]
	view[2] = 62
	store(&Route.To.X, 63)
	store(&Cells[1].Y, 64)
	Guard.Lock()
	fmt.Println(ShowAddressed())
	Guard.Unlock()
	Where.Reset()
	reset := Cells[1].Reset
	Route.From.Y = 65
	func() {
		defer Route.To.Reset()
		store(&Count, 43)
	}()
	fmt.Println(ShowAddressed())
	reset()
	for i, n := range &Arr {
		Arr[2] = 70 + i
		fmt.Print(n, " ")
	}
	resetAll(&Route.From, &Where)
	fmt.Println(ShowAddressed())
}

func resetAll(all ...interface{ Reset() }) {
	for _, r := range all {
		r.Reset()
	}
}

func main() {
	local()
	swap([2]Pt{{X: 1, Y: 2}, {X: 3, Y: 4}})
	fmt.Println(Show())
	all()
	fmt.Println(Show())
	addresses()
}
