package main

import (
	"fmt"
	"strings"
	"sync"
)

type point struct{ x, y int }

func (p *point) Move(d int)         { p.x += d }
func (p point) Sum() int            { return p.x + p.y }
func (p point) Report(c chan<- int) { c <- p.x + p.y }
func (p *point) Later(c chan<- int) { c <- p.x * 10 }
func (p point) Pair() (int, string) { return p.x, "pair" }
func (p *point) Add(ns ...int) *point {
	for _, n := range ns {
		p.x += n
	}
	return p
}

type mover interface{ Move(int) }

type reporter interface{ Report(chan<- int) }

type outer struct {
	*point
	name string
}

type box[T any] struct{ v T }

func (b *box[T]) Set(v T)        { b.v = v }
func (b box[T]) Send(c chan<- T) { c <- b.v }

type fields struct{ fn func() int }

var made int

func mk() *point { made++; return &point{made, 0} }

func deferred() (out string) {
	var mu sync.Mutex
	var sb strings.Builder
	r := point{1, 1}
	var m mover = &r
	o := outer{&point{5, 5}, "o"}
	b := box[string]{}
	f := fields{fn: func() int { r.x += 1000; return r.x }}
	defer func() { out = fmt.Sprint(r.x, o.x, b.v, sb.String()) }()
	mu.Lock()
	defer (mu.Unlock)()
	defer (r.Move)(100)
	defer (m.Move)(10)
	func() { (o.Move)(7) }()
	defer (o.point.Move)(1)
	defer (b.Set)("set")
	defer (sb.WriteString)("w")
	defer (f.fn)()
	defer (mk().Move)(3)
	r.Move(1)
	return "early"
}

func spawned() string {
	var wg sync.WaitGroup
	c := make(chan int, 8)
	p := &point{2, 3}
	v := point{4, 5}
	var rp reporter = point{6, 7}
	o := outer{&point{8, 9}, "o"}
	ps := []point{{1, 0}, {2, 0}}
	pm := map[string]*point{"k": {3, 0}}
	bs := box[int]{v: 42}
	wg.Add(1)
	go (wg.Done)()
	wg.Wait()
	go (p.Report)(c)
	a := <-c
	go (v.Report)(c)
	b := <-c
	go (rp.Report)(c)
	d := <-c
	(o.Later)(c)
	e := <-c
	go (ps[1].Later)(c)
	f := <-c
	go (pm["k"].Later)(c)
	g := <-c
	go (mk().Later)(c)
	h := <-c
	go (bs.Send)(c)
	i := <-c
	// The receiver is bound when the go statement runs, not when the goroutine does.
	gate := make(chan bool)
	late := make(chan int, 1)
	go func() { <-gate; (v.Report)(late) }()
	go (v.Report)(c)
	j := <-c
	v.x = 100
	gate <- true
	return fmt.Sprint(a, b, d, e, f, g, h, i, j, <-late)
}

func plain() string {
	p := point{1, 2}
	pp := &p
	mv := (p.Move)
	mv(4)
	(pp.Add)(1, 2).Move(3)
	n, s := (p.Pair)()
	fs := fields{fn: (p.Sum)}
	xs := []int{(p.Sum)(), (point.Sum)(p), fs.fn(), ((*point).Add)(pp, 5).x}
	if (p.Sum)() > 3 && (pp.Add)().x == p.x {
		xs = append(xs, -1)
	}
	switch (p.Sum)() {
	case 18:
		xs = append(xs, -2)
	}
	for i := 0; i < (p.Sum)()-16; i++ {
		xs = append(xs, i)
	}
	return fmt.Sprint(n, s, xs, p, func() int { return (p.Sum)() }())
}

func main() {
	fmt.Println(deferred())
	fmt.Println(spawned(), made)
	fmt.Println(plain())
}
