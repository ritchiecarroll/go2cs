package main

import "fmt"

type inner struct{ v int }

func (i *inner) Add(n int) { i.v += n }

type base struct{ inner inner }
type outer struct {
	base  base
	inner inner
	v     int
}

func (o *outer) Add(n int) { o.v += n }

// item 1: by-value parameter element FIELD write must not leak
func set[A ~[2]outer](a A, v int)         { a[0].v = v }
func setDeep[A ~[2]outer](a A, v int) int { a[1].base.inner.v += v; return a[1].base.inner.v }
func setInc[A ~[2]outer](a A) int         { a[0].v++; return a[0].v }
func setLit[A ~[2]outer](ps A, v int)     { f := func(a A) { a[0].v = v }; f(ps) }
func setInt[A ~[2]int](a A, v int)        { a[0] = v }
func setWhole[A ~[2]outer](a A, v int)    { a[0] = outer{v: v} }
func setRange[A ~[2]outer](a A, v int) {
	for i := range a {
		a[i].v = v
	}
}
func setMeth[A ~[2]outer](a A, v int) { a[0].Add(v) }

// item 2: element address through two type parameters
func two[A ~[2]B, B ~[3]int](v int) int { var a A; p := &a[1][2]; *p = v; return a[1][2] }

// item 3: deferred pointer-method call on a type-param-array local / named result
func deferLocal[A ~[2]outer](v int) (r int) {
	var a A
	func() { defer a[0].Add(v) }()
	return a[0].v
}
func deferNamed[A ~[2]outer](v int) (a A) { defer a[0].Add(v); return }

// item 4: implicit pointer-receiver call with no &
func implicit[A ~[2]outer](v int) int { var a A; a[0].Add(v); return a[0].v }

func main() {
	var ps [2]outer
	set(ps, 1)
	fmt.Println("set:", ps[0].v)
	fmt.Println("setDeep:", setDeep(ps, 2), ps[1].base.inner.v)
	fmt.Println("setInc:", setInc(ps), ps[0].v)
	setLit(ps, 3)
	fmt.Println("setLit:", ps[0].v)
	var pi [2]int
	setInt(pi, 4)
	fmt.Println("setInt:", pi[0])
	setWhole(ps, 5)
	fmt.Println("setWhole:", ps[0].v)
	setRange(ps, 6)
	fmt.Println("setRange:", ps[0].v, ps[1].v)
	setMeth(ps, 7)
	fmt.Println("setMeth:", ps[0].v)
	fmt.Println("two:", two[[2][3]int](8))
	fmt.Println("deferLocal:", deferLocal[[2]outer](9))
	fmt.Println("deferNamed:", deferNamed[[2]outer](10)[0].v)
	fmt.Println("implicit:", implicit[[2]outer](11))
}
