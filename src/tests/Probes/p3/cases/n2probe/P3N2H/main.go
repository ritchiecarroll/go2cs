package main

import "fmt"

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

func anon() {
	o := struct{ *point }{&point{}}
	defer func() { fmt.Println("anon", o.x) }()
	defer o.Move(1)
}

func main() {
	anon()
}
