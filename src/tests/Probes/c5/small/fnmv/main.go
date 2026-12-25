package main

import "fmt"

type T struct{ n int }

func (t T) M(x int)            { fmt.Println("M", t.n, x) }
func (t *T) P(x int) int       { t.n += x; return t.n }
func (t T) V(xs ...int) string { return fmt.Sprint(t.n, xs) }

type I interface{ M(int) }

func main() {
	t := T{1}
	f := t.M
	g, ok := any(f).(func(int))
	fmt.Println(ok)
	g(1)
	any(t.M).(func(int))(2)
	h, ok := any(t.M).(func(int))
	fmt.Println(ok, h != nil)
	_, ok = any(t.M).(func(string))
	fmt.Println(ok)
	p := any(t.P).(func(int) int)
	fmt.Println(p(4), t.n)
	var i I = t
	any(i.M).(func(int))(3)
	any(T.M).(func(T, int))(t, 4)
	any((*T).P).(func(*T, int) int)(&t, 5)
	fmt.Println(t.n)
	switch m := any(t.M).(type) {
	case func(string):
		fmt.Println("string")
	case func(int):
		m(6)
	}
	v, ok := any(t.V).(func(...int) string)
	fmt.Println(ok)
	if ok {
		fmt.Println(v(1, 2))
	}
}
