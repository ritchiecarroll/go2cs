package main

import "fmt"

type S struct {
	a [2]int
	n int
}

type T struct{ n int }

func a() {
	arr := [2]S{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	var fs []func() int
	for _, s := range arr {
		fs = append(fs, func() int { return s.a[1] + s.n })
	}
	fmt.Println(fs[0](), fs[1]())
}

func b() {
	xs := []int{1, 2}
	var fs []func() int
	var ps []*int
	for _, v := range xs {
		ps = append(ps, &v)
		fs = append(fs, func() int { return v })
	}
	*ps[0] = 9
	fmt.Println(fs[0](), fs[1]())
}

func c() {
	ts := []T{{1}, {2}}
	var fs []func() int
	for _, t := range ts {
		fs = append(fs, func() int { return t.n })
	}
	fmt.Println(fs[0](), fs[1]())
}

func d() {
	var fs []func() int
	for i := 0; i < 2; i++ {
		p := &i
		fs = append(fs, func() int { return i + *p })
	}
	fmt.Println(fs[0](), fs[1]())
}

func e() {
	ts := []T{{1}, {2}}
	var fs []func()
	for _, t := range ts {
		fs = append(fs, func() { t.n += 10; fmt.Print(t.n, " ") })
	}
	fs[0]()
	fs[1]()
	fmt.Println()
}

func main() { a(); b(); c(); d(); e() }
