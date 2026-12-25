package main

import (
	"fmt"
	"strings"
	"sync"

	"go2cs/P3PA/lib"
)

type point struct{ x, y int }

func (p point) Sum() int          { return p.x + p.y }
func (p *point) Move(dx int)      { p.x += dx }
func (p point) Scale(k int) point { return point{p.x * k, p.y * k} }
func (p *point) Pair() (int, int) { return p.x, p.y }
func (p point) All(ns ...int) int {
	t := p.x
	for _, n := range ns {
		t += n
	}
	return t
}

type shape interface{ Sum() int }

type outer struct {
	point
	name string
}

type ptrOuter struct{ *point }

type box[T any] struct{ v T }

func (b box[T]) Get() T   { return b.v }
func (b *box[T]) Set(v T) { b.v = v }

type list []int

func (l list) Len() int { return len(l) }

type inHolder struct{ lib.In }

type chainHolder struct{ *lib.Chain }

var calls int

func next() *point { calls++; return &point{calls, calls} }

func main() {
	p := point{1, 2}
	pp := &p

	// A parenthesized method callee on a value, a pointer, a field and an embed.
	(p.Move)(3)
	(pp.Move)(1)
	fmt.Println((p.Sum)(), (pp.Sum)(), (p.Scale)(2), ((p.Scale))(3).x)

	o := outer{point{2, 3}, "o"}
	(o.Move)(5)
	(o.point.Move)(1)
	po := ptrOuter{&point{4, 4}}
	(po.Move)(2)
	fmt.Println((o.Sum)(), (po.Sum)(), o.x, po.x)

	// Through an interface, a map element, a slice element and a call result.
	var s shape = p
	m := map[string]point{"k": {7, 1}}
	ps := []point{{1, 1}, {2, 2}}
	(ps[1].Move)(10)
	fmt.Println((s.Sum)(), (m["k"].Sum)(), (ps[1].Sum)(), (next().Sum)(), (next().Sum)(), calls)

	// Multiple results, variadic arguments and a spread.
	a, b := (pp.Pair)()
	ns := []int{1, 2}
	fmt.Println(a, b, (p.All)(), (p.All)(1, 2, 3), (p.All)(ns...))

	// A generic receiver, a defined slice and another package's method.
	bx := box[string]{"g"}
	(bx.Set)((bx.Get)() + "!")
	var sb strings.Builder
	(sb.WriteString)("built")
	fmt.Println((bx.Get)(), (list{1, 2, 3}.Len)(), (sb.String)(), (sb.Len)())

	// Under defer and go.
	done := make(chan int)
	func() {
		defer (p.Move)(100)
		go func() { done <- (pp.Sum)() }()
		<-done
	}()
	var wg sync.WaitGroup
	(wg.Add)(1)
	go (wg.Done)()
	(wg.Wait)()
	fmt.Println(p.x, p.y)

	// Past another package's unexported embed, plain and parenthesized.
	ih := inHolder{lib.NewIn()}
	(ih.Inc)()
	ch := chainHolder{lib.NewChain()}
	(ch.Plus)(4)
	fmt.Println((ih.Read)(), ih.Read(), (ch.Total)(), (ch.Add)(2))
}
