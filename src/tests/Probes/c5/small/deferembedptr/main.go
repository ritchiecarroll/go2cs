package main

import "fmt"

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

type outer struct{ *point }
type def outer

func main() {
	a, b := &point{5}, &point{100}
	o := &def{a}
	func() { defer o.Move(7); o.point = b }()
	fmt.Println(a.x, b.x)
}
