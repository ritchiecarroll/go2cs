package main

import (
	"fmt"
	"strings"
)

type point struct{ x, y int }

func (p *point) Move(dx int) { p.x += dx }
func (p point) Show(tag string) { fmt.Println(tag, p.x, p.y) }

func main() {
	// A foreign pointer-receiver method on a local value nothing else takes the address of.
	var sb strings.Builder
	(sb.WriteString)("built")
	fmt.Println(sb.String())

	// An own pointer-receiver method on such a local.
	q := point{1, 2}
	(q.Move)(3)
	fmt.Println(q.x)

	// Deferred, on a value, a pointer and a value receiver.
	r := point{1, 2}
	func() { defer (r.Move)(100) }()
	fmt.Println(r.x)
	t := &point{5, 5}
	func() { defer (t.Move)(1) }()
	fmt.Println(t.x)
	func() { defer (r.Show)("show") }()
}
