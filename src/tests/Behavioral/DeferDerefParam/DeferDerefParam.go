// DeferDerefParam: a pointer parameter dereferenced in an operand of a defer or go statement. A pointer parameter a
// function only dereferences is passed by ref and has no box, and the operand named that box, `Ꮡp`, which nothing
// declares (CS0103). Go evaluates the operand when the statement runs, so each function changes the pointee afterward,
// and the deferred call prints the value from before.
package main

import "fmt"

type pt struct{ a, b int }

func show(v int)                   { fmt.Println("int", v) }
func showPoint(s pt)               { fmt.Println("point", s) }
func showAny(v any)                { fmt.Println("any", v) }
func showAll(tag string, v ...int) { fmt.Println(tag, v) }
func showPair(a, b int)            { fmt.Println("pair", a, b) }
func through(p *int)               { fmt.Println("through", *p) }
func through2(q **int)             { fmt.Println("through2", **q) }
func pair(p int) (int, int)        { return p, p + 1 }

func (s *pt) method() { defer showPoint(*s); s.a = 9 }

func one(p *int)        { defer show(*p); *p = 2 }
func two(pp **int)      { defer show(**pp); defer through(*pp); **pp = 3 }
func three(pp ***int)   { defer show(***pp); defer through(**pp); defer through2(*pp); ***pp = 4 }
func structure(s *pt)   { defer showPoint(*s); s.a = 7 }
func boxed(p *int)      { defer showAny(*p); *p = 11 }
func variadic(p *int)   { defer showAll("variadic", *p, 2); *p = 12 }
func expression(p *int) { defer show(*p + 1); *p = 13 }
func parens(p *int)     { defer show((*p)); *p = 14 }
func spread(p *int)     { defer showPair(pair(*p)); *p = 15 }
func literal(p *int)    { defer func(v int) { fmt.Println("literal", v) }(*p); *p = 16 }
func array(p *[2]int)   { defer show((*p)[1]); p[1] = 6 }
func slice(p *[]int)    { defer show((*p)[0]); *p = []int{8} }
func function(f *func(int)) {
	defer (*f)(3)
	*f = func(int) { fmt.Println("the new function") }
}

// slot: the deferred call holds the pointer the statement read, not the one stored after it.
func slot(pp ***int) {
	defer through(**pp)
	y := 77
	**pp = &y
}

// captured: a func literal in the body keeps the parameter's box, and the operand reads through it.
func captured(p *int) { defer show(*p); func() { *p = 17 }() }

// null: the operand is read at the defer statement, which panics there.
func null(p *int) { defer show(*p); fmt.Println("not reached") }

func recovered() {
	defer func() { fmt.Println("recovered", recover() != nil) }()
	null(nil)
}

func goOne(p *int, done chan bool)   { go func(v int) { show(v); done <- true }(*p); *p = 21 }
func goTwo(pp **int, done chan bool) { go func(p *int) { through(p); done <- true }(*pp) }
func goThree(pp ***int, done chan bool) {
	go func(q **int, v int) { through2(q); show(v); done <- true }(*pp, ***pp)
}

func main() {
	x := 1
	p := &x
	q := &p
	one(p)
	two(q)
	three(&q)
	s := pt{1, 2}
	s.method()
	structure(&s)
	boxed(p)
	variadic(p)
	expression(p)
	parens(p)
	spread(p)
	literal(p)
	arr := [2]int{4, 5}
	array(&arr)
	sl := []int{6}
	slice(&sl)
	f := func(v int) { fmt.Println("function", v) }
	function(&f)
	f(0)
	captured(p)
	recovered()

	done := make(chan bool)
	goOne(p, done)
	<-done
	goTwo(q, done)
	<-done
	goThree(&q, done)
	<-done

	slot(&q)
	fmt.Println("after", *p, x, s, arr, sl)
}
