package main

import "fmt"

type point struct{ x, y int }

func (p *point) Move(dx int) { p.x += dx }

func main() {
	// A deferred parenthesized pointer-receiver method on a value and on a pointer.
	r := point{1, 2}
	func() { defer (r.Move)(100) }()
	fmt.Println(r.x)
	t := &point{5, 5}
	func() { defer (t.Move)(1) }()
	fmt.Println(t.x)
}
