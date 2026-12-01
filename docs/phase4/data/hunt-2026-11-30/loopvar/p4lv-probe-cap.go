package main

import "fmt"

type T struct{ n int }

func a() {
	x := 0
	p := &x
	f := func() int { return x }
	*p = 5
	x++
	fmt.Println(f(), *p)
}

func b() {
	t := T{1}
	f := func() int { return t.n }
	t.n = 7
	fmt.Println(f())
}

func c() {
	t := T{1}
	p := &t
	f := func() int { return t.n }
	g := func() { t.n++ }
	p.n = 7
	g()
	fmt.Println(f(), t.n)
}

func d() {
	var fs []func() int
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	fmt.Println(fs[0](), fs[1]())
}

func e() {
	var fs []func() int
	for _, v := range []int{1, 2} {
		p := &v
		fs = append(fs, func() int { return v })
		*p += 10
	}
	fmt.Println(fs[0](), fs[1]())
}

func main() { a(); b(); c(); d(); e(); f(); g() }

func f() {
	var fs []func() int
	for _, s := range [][]int{{1}, {2}} {
		fs = append(fs, func() int { return len(s) })
		s = append(s, 9)
	}
	fmt.Println(fs[0](), fs[1]())
}

func g() {
	var fs []func() int
	for i := 0; i < 2; i++ {
		t := T{i}
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	fmt.Println(fs[0](), fs[1]())
}
