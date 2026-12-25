package main

import "fmt"

type outer struct{ v int }

func (o outer) Get() int { return o.v }

func local[A ~[2]outer](a A, v int) int { b := a; b[0].v = v; return a[0].v }
func nested[A ~[2][3]int](a A, v int)   { a[1][2] = v }
func valMeth[A ~[2]outer](a A) int      { return a[0].Get() }

func main() {
	var ps [2]outer
	fmt.Println("local:", local(ps, 1))
	var pn [2][3]int
	nested(pn, 2)
	fmt.Println("nested:", pn[1][2])
	ps[0].v = 3
	fmt.Println("valMeth:", valMeth(ps))
}
