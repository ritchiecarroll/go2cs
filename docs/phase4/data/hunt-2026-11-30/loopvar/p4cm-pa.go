package main

import "fmt"

type Inner struct{ n int }

func (i *Inner) Inc() { i.n++ }

type Mid struct{ in Inner }

type T struct {
	n   int
	mid Mid
	in  Inner
	arr [2]Inner
	Inner2
}

type Inner2 struct{ m int }

func (i *Inner2) Bump() { i.m++ }

func (t *T) Inc()    { t.n++ }
func (t T) Get() int { return t.n }

// a: paren receiver
func a() {
	var fs []func() int
	for t := (T{}); t.n < 3; {
		fs = append(fs, func() int { return t.n })
		(t).Inc()
	}
	fmt.Println("a", len(fs), fs[0](), fs[2]())
}

// b: deep field chain
func b() {
	var fs []func() int
	for t := (T{}); t.mid.in.n < 3; {
		fs = append(fs, func() int { return t.mid.in.n })
		t.mid.in.Inc()
	}
	fmt.Println("b", len(fs), fs[0](), fs[2]())
}

// c: single field projection
func c() {
	var fs []func() int
	for t := (T{}); t.in.n < 3; {
		fs = append(fs, func() int { return t.in.n })
		t.in.Inc()
	}
	fmt.Println("c", len(fs), fs[0](), fs[2]())
}

// d: array element receiver
func d() {
	var fs []func() int
	for t := (T{}); t.arr[1].n < 3; {
		fs = append(fs, func() int { return t.arr[1].n })
		t.arr[1].Inc()
	}
	fmt.Println("d", len(fs), fs[0](), fs[2]())
}

// e: promoted pointer method through a value embed
func e() {
	var fs []func() int
	for t := (T{}); t.m < 3; {
		fs = append(fs, func() int { return t.m })
		t.Bump()
	}
	fmt.Println("e", len(fs), fs[0](), fs[2]())
}

// f: method value bound then called
func f() {
	var fs []func() int
	for t := (T{}); t.n < 3; {
		fs = append(fs, func() int { return t.n })
		inc := t.Inc
		inc()
	}
	fmt.Println("f", len(fs), fs[0](), fs[2]())
}

// g: clause variable is an array, element method
func g() {
	var fs []func() int
	for arr := [2]Inner{}; arr[0].n < 3; {
		fs = append(fs, func() int { return arr[0].n })
		arr[0].Inc()
	}
	fmt.Println("g", len(fs), fs[0](), fs[2]())
}

// h: array element write and IncDec through a field
func h() {
	var fs []func() int
	for t := (T{}); t.arr[0].n < 3; {
		fs = append(fs, func() int { return t.arr[0].n })
		t.arr[0].n++
	}
	fmt.Println("h", len(fs), fs[0](), fs[2]())
}

// i: the write is in a called literal
func i() {
	var fs []func() int
	for t := (T{}); t.n < 3; {
		fs = append(fs, func() int { return t.n })
		func() { t.Inc() }()
	}
	fmt.Println("i", len(fs), fs[0](), fs[2]())
}

// j: value-receiver call only (no write): control
func j() {
	var fs []func() int
	for t := (T{}); len(fs) < 3; {
		fs = append(fs, func() int { return t.n })
		_ = t.Get()
	}
	fmt.Println("j", len(fs), fs[0](), fs[2]())
}

// k: method expression with explicit address
func k() {
	var fs []func() int
	for t := (T{}); t.n < 3; {
		fs = append(fs, func() int { return t.n })
		(*T).Inc(&t)
	}
	fmt.Println("k", len(fs), fs[0](), fs[2]())
}

// l: two clause variables, the second written by a method
func l() {
	var fs []func() int
	for i, t := 0, (T{}); t.n < 3; i++ {
		fs = append(fs, func() int { return t.n*10 + i })
		t.Inc()
	}
	fmt.Println("l", len(fs), fs[0](), fs[2]())
}

func main() {
	a()
	b()
	c()
	d()
	e()
	f()
	g()
	h()
	i()
	j()
	k()
	l()
}
