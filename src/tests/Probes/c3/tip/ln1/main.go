package main

import "fmt"

type T struct {
	m  [2][5]int
	v  [3]string
	p  *[4]byte
	s  [][6]int
	n  int
	ps [2]*[4]byte
	pp *[2][5]int
}

func (t *T) at(i int) *T { fmt.Print("at", i, " "); return t }

var log string

func idx(i int) int { log += fmt.Sprint(i, ";"); return i }

func try(name string, f func() any) {
	log = ""
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r, log)
		}
	}()
	v := f()
	fmt.Println(name, v, log)
}

func main() {
	t, z := &T{s: make([][6]int, 1), p: new([4]byte)}, (*T)(nil)
	ch := make(chan [3]int, 1)
	try("in range", func() any { return len(t.m[idx(1)]) })
	try("past the end", func() any { return len(t.m[idx(2)]) })
	try("negative", func() any { return cap(t.m[idx(-1)]) })
	try("nil struct", func() any { return len(z.m[idx(1)]) })
	try("slice", func() any { return len(t.s[idx(3)]) })
	try("nil slice", func() any { return len(z.s[idx(0)]) })
	try("method", func() any { return len(z.at(1).v) })
	try("method index", func() any { return len(t.at(1).m[idx(4)]) })
	try("received", func() any { ch <- [3]int{}; return len(<-ch) + len(ch) })
	try("range", func() any {
		n := 0
		for range t.m[idx(7)] {
			n++
		}
		return n
	})
	try("range index", func() any {
		n := 0
		for i := range z.m[idx(1)] {
			n += i
		}
		return n
	})
	try("no call", func() any { return len(z.m[1]) })
	try("pointer call", func() any { return len(t.at(2).p) })
	try("nil pointer call", func() any { return len(z.at(2).p) })
	try("map", func() any { m := map[int][5]int{}; return len(m[idx(9)]) })
	try("two", func() any { return len([2][3][4]int{}[idx(0)][idx(3)]) })
	try("array of pointers", func() any { return len(t.ps[idx(1)]) + len(t.ps[idx(2)]) })
	try("pointer to an array", func() any { return len(t.pp[idx(1)]) })
	try("two results", func() any { a, b := len(t.m[idx(1)]), cap(z.m[idx(0)]); return a + b })
	try("dereferenced", func() any { return len(*t.ps[idx(0)]) })
	try("range of a pointer", func() any {
		n := 0
		for range t.ps[idx(5)] {
			n++
		}
		return n
	})
	try("assigned", func() any { var a [3]int; a[idx(0)], a[idx(1)] = len(t.v), len(t.m[idx(9)]); return a })
	try("in an expression", func() any { return 10*len(t.m[idx(2)]) + 1 })
}
