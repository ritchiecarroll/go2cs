package main

import (
	"fmt"
	"os"
)

type S struct{ Arr [2]int }

type N [2]int

func (n N) First() int { return n[0] }

type F interface{ First() int }

type St [2]int

func (s St) String() string { return fmt.Sprint("St", s[0]) }

type W struct{ In St }

var g [2]int

func f() int { g[0] = 7; return 1 }

func show(x any) { fmt.Println(x) }

func main() {
	s := S{[2]int{5, 6}}
	e := any(s)
	s.Arr[0] = 9
	fmt.Println(e.(S).Arr[0])
	n := N{1, 2}
	ff := F(n)
	a1 := any(n)
	n[0] = 7
	fmt.Println(ff.First(), a1.(N)[0])
	a := [2]int{1, 2}
	x := any(a)
	a[0] = 8
	fmt.Println(x.([2]int)[0])
	show(any(s))

	fmt.Println(a)
	fmt.Printf("%v %d\n", a, len(a))
	fmt.Fprintln(os.Stdout, s)
	_ = fmt.Sprint(a)
	fmt.Println(g, f())
	st := St{1, 2}
	fmt.Println(st)
	w := W{st}
	fmt.Println(w)
	defer fmt.Println("defer", a)
	a[0] = 3
}
