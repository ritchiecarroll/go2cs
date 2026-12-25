package main

import (
	"fmt"

	"P3N2I/lib"
)

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

func (p *point) Tick() { p.x++ }

func (p *point) Send(c chan<- int) { c <- p.x }

type outer struct{ *point }

// alt is a defined type over a named struct: Go gives it the embedded pointer's promoted methods.
type alt outer

type deep struct{ outer }

type altDeep deep

type falt lib.Outer

func viaPtr(a *alt) {
	defer a.Move(1)
	defer a.Tick()
}

func viaVal(a alt) {
	defer a.Move(2)
	defer a.Tick()
}

func spawn(a *alt, ch chan int) { go a.Send(ch) }

func spawnVal(a alt, ch chan int) { go a.Send(ch) }

func viaDeep(a altDeep) { defer a.Move(3) }

func viaDeepPtr(a *altDeep) { defer a.Move(4) }

func foreign(f falt) { defer f.Move(5) }

func foreignPtr(f *falt) { defer f.Move(6) }

func rebound(a *alt) {
	defer a.Move(7)
	a.point = &point{100}
}

func main() {
	a := &alt{&point{}}
	viaPtr(a)
	viaVal(*a)
	ch := make(chan int)
	spawn(a, ch)
	n1 := <-ch
	spawnVal(*a, ch)
	fmt.Println(a.x, n1, <-ch)
	d := altDeep{outer{&point{}}}
	viaDeep(d)
	viaDeepPtr(&d)
	f := falt{&lib.Point{}}
	foreign(f)
	foreignPtr(&f)
	fmt.Println(d.x, f.X)
	first := a.point
	rebound(a)
	fmt.Println(first.x, a.x)
}
