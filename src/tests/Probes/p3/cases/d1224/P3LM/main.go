package main

import (
	"fmt"
	"time"

	"P3LM/lib"
)

type Handler func(bool) uint8

type Wide = int64

type Num[T any] int

type holder struct {
	h   Handler
	p   lib.Pick
	d   func(bool) time.Duration
	gen func(bool) Num[string]
}

var pkgF = func(b bool) uint16 {
	if b {
		return 7
	}
	return 1 << 3
}

var pkgG func(bool) lib.Ratio

var vU8 uint8 = 3
var vDur lib.Dur = 3
var vTime time.Duration = 3

func c01() {
	var h Handler
	h = func(b bool) uint8 {
		if b {
			return 7
		}
		return vU8
	}
	fmt.Printf("c01 %v %v %T\n", h(true), h(false), h(true))
}

func c02() {
	var s holder
	s.h = func(b bool) uint8 { return 1 + 2 }
	s.p = func(b bool) lib.Dur {
		if b {
			return 5
		}
		return vDur
	}
	s.d = func(b bool) time.Duration {
		if b {
			return 1500
		}
		return vTime
	}
	s.gen = func(b bool) Num[string] {
		if b {
			return 4
		}
		return 1 << 2
	}
	fmt.Printf("c02 %v %v %v %v %v %v %v %T %T\n", s.h(true), s.p(true), s.p(false), s.d(true), s.d(false), s.gen(true), s.gen(false), s.d(true), s.gen(true))
	fmt.Println("c02b", lib.Run(s.p))
}

func c03() {
	type local int32
	f := func(b bool) local {
		if b {
			return 7
		}
		return 'a'
	}
	var a any = f(true)
	fmt.Printf("c03 %v %v %T\n", f(true), f(false), a)
	_ = f != nil
}

func c04() {
	f := func(b bool) Wide {
		if b {
			return 7
		}
		return 1 << 40
	}
	g := func(b bool) rune {
		if b {
			return 'x'
		}
		return 7 + 1
	}
	k := func(b bool) byte {
		if b {
			return 'x'
		}
		return 7 + 1
	}
	fmt.Printf("c04 %v %v %T %v %v %T %v %v %T %v\n", f(true), f(false), f(true), g(true), g(false), g(true), k(true), k(false), k(true), f != nil && g != nil && k != nil)
}

func c05() {
	f := func(_ bool, _ int, xs ...int) int64 {
		if len(xs) > 1 {
			return 7
		}
		return 3 / 2
	}
	fs := []func(bool, int, ...int) int64{f}
	fmt.Printf("c05 %v %v %T\n", fs[0](true, 1), fs[0](true, 1, 2, 3), fs[0](true, 1))
}

func c06() {
	pkgG = func(b bool) lib.Ratio {
		if b {
			return 3 / 2
		}
		return 2.5
	}
	fmt.Printf("c06 %v %v %T %v %v %T\n", pkgF(true), pkgF(false), pkgF(true), pkgG(true), pkgG(false), pkgG(true))
}

func c07() {
	var fs []func(bool) float64
	for i := 0; i < 3; i++ {
		f := func(b bool) float64 {
			if b {
				return 7 / 2
			}
			return float64(i)
		}
		fs = append(fs, f)
	}
	fmt.Printf("c07 %v %v %v %T\n", fs[0](true), fs[1](false), fs[2](false), fs[0](true))
}

func c08() {
	f := func(b bool) lib.Dur {
		if b {
			return 9
		}
		return 1 << 3
	}
	a, b := lib.Call(f)
	g := func(b bool) uint32 { return 1 << 31 }
	c, d := lib.Call(g)
	fmt.Printf("c08 %v %v %T %v %v %T\n", a, b, a, c, d, c)
}

func gen[T ~int | ~int64](v T) (T, any) {
	f := func(b bool) int64 {
		if b {
			return 7
		}
		return 1 << 3
	}
	h := func(b bool) Num[T] {
		if b {
			return 2
		}
		return 3 / 2
	}
	return v + T(f(true)) + T(f(false)), h(true) + h(false)
}

func c09() {
	a, b := gen(1)
	c, d := gen(lib.Dur(2))
	fmt.Printf("c09 %v %v %T %v %v %T\n", a, b, b, c, d, d)
}

func c10() {
	m := map[string]func(bool) complex64{}
	m["a"] = func(b bool) complex64 {
		if b {
			return 2
		}
		return 3 / 2
	}
	ch := make(chan func(bool) uintptr, 1)
	f := func(b bool) uintptr {
		if b {
			return 7
		}
		return 'a'
	}
	ch <- f
	g := <-ch
	fmt.Printf("c10 %v %v %T %v %v %T\n", m["a"](true), m["a"](false), m["a"](true), g(true), g(false), g(true))
}

func c11() (r func(bool) int8) {
	r = func(b bool) int8 {
		if b {
			return -1
		}
		return 6 / 2.0
	}
	var f, g = func(b bool) int16 { return 300 - 100 }, func(b bool) uint64 { return 1<<63 + 1 }
	fmt.Printf("c11 %v %v %T %v %T %v %T\n", r(true), r(false), r(true), f(true), f(true), g(true), g(true))
	_ = f != nil && g != nil
	return
}

func main() {
	c01()
	c02()
	c03()
	c04()
	c05()
	c06()
	c07()
	c08()
	c09()
	c10()
	c11()
}
