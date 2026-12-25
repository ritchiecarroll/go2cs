package main

import "fmt"

type outer struct{ v int }

func (o *outer) Add(n int) { o.v += n }

func gDefer[A ~[2]outer](v int) int  { var a A; func() { defer a[0].Add(v) }(); return a[0].v }
func gCall[A ~[2]outer](v int) int   { var a A; func() { a[0].Add(v) }(); return a[0].v }
func gAssign[A ~[2]outer](v int) int { var a A; func() { a[0].v = v }(); return a[0].v }
func nDefer(v int) int               { var a [2]outer; func() { defer a[0].Add(v) }(); return a[0].v }
func gDeferPlain[A ~[2]outer](v int) (r int) {
	var a A
	defer func() { r = a[0].v }()
	defer a[0].Add(v)
	return
}

func main() {
	fmt.Println(gDefer[[2]outer](1), gCall[[2]outer](2), gAssign[[2]outer](3), nDefer(4), gDeferPlain[[2]outer](5))
}
