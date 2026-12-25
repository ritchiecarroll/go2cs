package main

import (
	"fmt"

	"P3FF/lib"
)

type Mine lib.Press

type Loc struct {
	Code  int
	Cells [2]int
}

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func f1() {
	x := Mine(lib.Make(1))
	l := Loc(x)
	l.Cells[0] = 10
	line(1, l, x.Cells)
}

func f2() {
	p := lib.Make(2)
	r := lib.Release(p)
	r.Cells[0] = 20
	line(2, r.First(), p.Cells, fmt.Sprintf("%T", r))
}

func f3() {
	p := lib.Make(3)
	l := Loc(p)
	l.Cells[1] = 30
	line(3, l, p.Cells, lib.Press(l).Code)
}

func f4() {
	m := Mine(Loc{Code: 4})
	line(4, m.Code, fmt.Sprintf("%T", m))
}

func f5() {
	x := Mine(lib.Make(5))
	r := lib.Release(x)
	line(5, r.First(), Mine(r).Code)
}

func main() {
	f1()
	f2()
	f3()
	f4()
	f5()
}
