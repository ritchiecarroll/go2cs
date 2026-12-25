package main

import "fmt"

type L struct{ a, b int }
type P1 struct{ p *int }

func out() (int, string) {
	s := "ab"
	set := func() int { s = "zz"; return 1 }
	f := func() (any, any) { return s[0], set() }
	x, y := f()
	fmt.Println(x, y)
	l := L{1, 2}
	g := func() (any, int) { m := L{3, 4}; w := func() int { m.a = 9; return 1 }; _ = l; return m, w() }
	fmt.Println(g())
	return len(s), s
}

func main() {
	fmt.Println(out())
	s := "ab"
	set := func() int { s = "zz"; return 1 }
	fmt.Println(append([]any{}, s[0], set()))
	{
		x, y := 1, 2
		l := P1{&x}
		set := func() int { l.p = &y; return 1 }
		q := []any{l, set()}
		fmt.Println(*q[0].(P1).p)
	}
	{
		x, y := 1, 2
		l := P1{&x}
		set := func() int { l.p = &y; return 1 }
		fmt.Println(*any(l).(P1).p, set())
	}
	{
		x, y := 1, 2
		l := P1{&x}
		set := func() int { l.p = &y; return 1 }
		fmt.Println(any(l).(P1).p == &x, set())
	}
	{
		x, y := 1, 2
		p := &x
		set := func() int { p = &y; return 1 }
		fmt.Println(*any(p).(*int), set())
	}
}
