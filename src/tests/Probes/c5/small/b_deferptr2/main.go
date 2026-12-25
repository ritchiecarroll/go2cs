package main

import "fmt"

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }
func (p *point) Show() int  { fmt.Println("show", p.x); return p.x }

type outer struct{ *point }
type outer2 struct{ outer }

func main() {
	a, b := &point{5}, &point{100}
	o := &outer{a}
	func() { defer o.Show(); o.point = b }()
	o.point = a
	func() { f := o.Show; o.point = b; f() }()
	t := &outer2{outer{a}}
	func() { defer t.Show(); t.point = b }()
}
