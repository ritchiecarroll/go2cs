package main

import "fmt"

type Named interface{ Name() string }
type sp struct{ n int }

func (s *sp) Name() string { return fmt.Sprint("sp", s.n) }

type vv struct{ n int }

func (s vv) Name() string { return fmt.Sprint("vv", s.n) }

func find[T Named](vs []any) (r string) {
	for _, v := range vs {
		if x, ok := v.(T); ok {
			r += x.Name()
		}
		switch y := v.(type) {
		case T:
			r += "c" + y.Name()
		}
	}
	return
}

type point struct{ n int }

func (p *point) Show()   { fmt.Print("show", p.n, " ") }
func (p point) Val() int { return p.n }

type outer struct{ *point }

func swap2() (int, int, int) {
	x := 1
	p := &x
	x, a := 2, *p
	return x, a, *p
}

var gx = 1

func nextg() int { gx++; return gx * 10 }
func readg() int { return gx }

func main() {
	fmt.Println()
	fmt.Println(swap2())
	x := 1
	next := func() int { x++; return x * 10 }
	x, y := next(), next()
	fmt.Println(x, y)
	gx, y = nextg(), nextg()
	fmt.Println(gx, y)
	m := map[int]int{}
	k := 0
	key := func() int { k++; return k }
	for m[key()] = range []int{4, 5} {
	}
	a := []int{0, 0, 0}
	var i int
	for i, a[i] = range []int{7, 8, 9} {
	}
	fmt.Println(a, i, m)
}
