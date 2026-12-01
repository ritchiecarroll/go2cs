package main

import "fmt"

type AC struct{ arr [2]int }

func (c AC) First() int        { return c.arr[0] }
func (c AC) show(label string) { fmt.Println(label, c.arr[0]) }
func (c *AC) Set(v int) int    { c.arr[0] = v; return v }

type AW struct{ *AC }

type H struct{ f func() int }

type Firster interface{ First() int }

func call(f func() int) int { return f() }
func pos(f func() int) bool { return f() > 0 }
func use3(a int, f func() int, b int) int {
	return a*10000 + f()*100 + b
}

var pkgS = AC{[2]int{1, 0}}
var pkgTbl = map[string]func() int{"a": pkgS.First}
var pkgFs = []func() int{pkgS.First, pkgS.First}
var pkgH = H{f: pkgS.First}

func bindT[T Firster](x T) func() int { return x.First }

func viaDefer() (f func() int) {
	s := AC{[2]int{2, 0}}
	defer func() { s.arr[0] = 20 }()
	return s.First
}

func closures() {
	s := AC{[2]int{3, 0}}
	g := func() func() int { return s.First }
	s.arr[0] = 30
	f := g()
	s.arr[0] = 31
	fmt.Println("closure body", f())

	t := AC{[2]int{4, 0}}
	fs := []func() int{t.First}
	m := map[string]func() int{"a": t.First}
	h := H{f: t.First}
	t.arr[0] = 40
	fmt.Println("literals", fs[0](), m["a"](), h.f())
}

func guards() {
	var p *AC
	if p != nil && pos(p.First) {
		fmt.Println("guard: unreachable")
	}
	q := &AC{[2]int{5, 0}}
	if q != nil && pos(q.First) {
		fmt.Println("guard q", q.arr[0])
	}
	xs := []AC{{[2]int{1, 0}}, {[2]int{2, 0}}, {[2]int{0, 0}}}
	n := 0
	for i := 0; i < len(xs) && pos(xs[i].First); i++ {
		n++
	}
	fmt.Println("loop cond", n)
	var f func() int
	if p == nil {
		f = q.First
	} else {
		f = p.First
	}
	q.arr[0] = 50
	fmt.Println("branches", f())
	if g := q.First; g() == 50 {
		q.arr[0] = 51
		fmt.Println("if init", g())
	}
}

func defers() {
	w := AW{&AC{[2]int{6, 0}}}
	defer w.show("defer embed")
	w.arr[0] = 60
	vs := []AC{{[2]int{7, 0}}}
	defer vs[0].show("defer elem")
	vs[0].arr[0] = 70
	p := &AC{[2]int{8, 0}}
	defer p.show("defer ptr")
	p.arr[0] = 80
	u := AC{[2]int{9, 0}}
	defer func(f func() int) { fmt.Println("defer arg", f()) }(u.First)
	u.arr[0] = 90
}

func gos() {
	s := AC{[2]int{10, 0}}
	done := make(chan bool)
	ready := make(chan bool)
	go func(f func() int) {
		<-ready
		fmt.Println("go arg", f())
		done <- true
	}(s.First)
	s.arr[0] = 100
	ready <- true
	<-done
}

func generics() {
	s := AC{[2]int{11, 0}}
	f := bindT(s)
	g := bindT(&s)
	s.arr[0] = 110
	fmt.Println("generic", f(), g())
}

func args() {
	s := AC{[2]int{12, 0}}
	fmt.Println("later arg", use3(0, s.First, s.Set(13)))
	a, b := s.First, s.First
	s.arr[0] = 14
	fmt.Println("multi", a(), b())
	var i Firster = s
	k := i.First
	s.arr[0] = 15
	fmt.Println("iface", k())
}

func main() {
	pkgS.arr[0] = 99
	fmt.Println("package", pkgTbl["a"](), pkgFs[0](), pkgFs[1](), pkgH.f())
	fmt.Println("via defer", viaDefer()())
	closures()
	guards()
	defers()
	gos()
	generics()
	args()
}
