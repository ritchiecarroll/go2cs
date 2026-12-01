package main

import "fmt"

type S struct{ Arr [2]int }

func (s S) First() int { return s.Arr[0] }

type F interface{ First() int }

type N [2]int

func (n N) First() int { return n[0] }

func show(x any) any { return x }

func ret(s S) any { return any(s) }

func retF(n N) F { return F(n) }

type H struct{ v any }

func main() {
	s := S{[2]int{5, 6}}
	var e1 any = any(s)
	var e2 any
	e2 = any(s)
	e3 := show(any(s))
	e4 := []any{any(s)}
	m := map[string]any{}
	m["k"] = any(s)
	h := H{v: any(s)}
	ch := make(chan any, 1)
	ch <- any(s)
	e5 := (any)(s)
	s.Arr[0] = 9
	fmt.Println(e1.(S).Arr[0], e2.(S).Arr[0], e3.(S).Arr[0], e4[0].(S).Arr[0], m["k"].(S).Arr[0], h.v.(S).Arr[0], (<-ch).(S).Arr[0], e5.(S).Arr[0])

	n := N{1, 2}
	f1 := F(n)
	a1 := any(n)
	var f2 F = F(n)
	n[0] = 7
	fmt.Println(f1.First(), a1.(N)[0], f2.First())

	a := [2]int{1, 2}
	x := any(a)
	y := fmt.Stringer(nil)
	_ = y
	a[0] = 8
	fmt.Println(x.([2]int)[0])

	r := ret(s)
	rf := retF(n)
	fmt.Println(r.(S).Arr[0], rf.First())
}
