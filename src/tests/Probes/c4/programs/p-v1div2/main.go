package main

import "fmt"

var g int
var px, py = 4, 0

func bump() int { g++; return g }

func p1(x, y int)       { fmt.Println(x/y, bump()) }
func p2()               { fmt.Println(px/py, bump()) }
func p3()               { x, y := 4, 0; fmt.Println(x/y, bump()) }
func p4(x, y int) (int, int) { return x / y, bump() }
func p5(x, y int) int   { return x/y + bump() }
func p6(x, y int)       { m := map[int]int{x / y: bump()}; _ = m }
func p7(xs []int, i int) { fmt.Println(xs[i], bump()) }
func p8(x, y int)       { switch x / y { case bump(): } }
func p9(x, y int)       { var a, b = x / y, bump(); _, _ = a, b }
func p10(x, y int)      { bump2(x/y, bump()) }
func p11(x, y int)      { if x/y > bump() { fmt.Println() } }
func p12(x, y int)      { for i := x / y; i < bump(); i++ { } }
func p13(x, y int)      { xs := []int{1}; xs[x/y] = bump() }
func p14(x, y int)      { xs := []int{1}; xs[x/y] += bump() }
func p15(x, y int)      { fmt.Println(1<<(uint(bump())), x/y) }
func p16(x, y int)      { c := make(chan int, 1); c <- x/y + bump() }
func bump2(a, b int) {}

func main() {
	run := func(n string, f func()) {
		g = 0
		func() { defer func() { fmt.Println(n, recover(), g) }(); f() }()
	}
	run("p1", func() { p1(4, 0) })
	run("p2", p2)
	run("p3", p3)
	run("p4", func() { p4(4, 0) })
	run("p5", func() { p5(4, 0) })
	run("p6", func() { p6(4, 0) })
	run("p7", func() { p7(nil, 2) })
	run("p8", func() { p8(4, 0) })
	run("p9", func() { p9(4, 0) })
	run("p10", func() { p10(4, 0) })
	run("p11", func() { p11(4, 0) })
	run("p13", func() { p13(4, 0) })
	run("p14", func() { p14(4, 0) })
	run("p15", func() { p15(4, 0) })
	run("p16", func() { p16(4, 0) })
}
