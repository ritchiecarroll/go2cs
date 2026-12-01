package main

import (
	"fmt"
	"sync"
)

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type Arr [3]int

func (a *Arr) Set(i, v int) { a[i] = v }

type H struct {
	c   C
	arr Arr
}

type Box struct{ last any }

func bump(p *int)        { *p += 10 }
func bumpC(p *C)         { p.n += 100 }
func setPP(pp **C, c *C) { *pp = c }
func show(p *any) string { return fmt.Sprint(*p) }

// 1: parens on the binding itself, a field chain, an array element
func parens(x any) string {
	switch v := x.(type) {
	case C:
		(v).Inc()
		(&v).Inc()
		return fmt.Sprint(v.n)
	case H:
		v.c.Inc()
		(v.c).Inc()
		v.arr.Set(1, 7)
		p := &v.arr[2]
		*p = 5
		q := &v.c
		q.Inc()
		return fmt.Sprint(v.c.n, v.arr)
	case Arr:
		v.Set(0, 4)
		p := &v[1]
		*p = 6
		return fmt.Sprint(v)
	}
	return "?"
}

// 2: a pointer binding whose own address is taken
func ptrBinding(x any) string {
	switch v := x.(type) {
	case *C:
		setPP(&v, &C{n: 42})
		v.Inc()
		return fmt.Sprint(v.n)
	}
	return "?"
}

// 3: multi-type and default arms keep the interface; its address is taken
func ifaceArms(x any) string {
	switch v := x.(type) {
	case int, string:
		s := show(&v)
		p := &v
		*p = "changed"
		return s + " " + fmt.Sprint(v)
	case nil:
		return "nil " + show(&v)
	default:
		p := &v
		f := func() { *p = 3.5 }
		f()
		return fmt.Sprint(v)
	}
}

// 4: inside a by-ref pointer receiver, the binding stored and addressed
func (b *Box) take(x any) string {
	switch v := x.(type) {
	case int:
		bump(&v)
		b.last = v
		return fmt.Sprint(v)
	case C:
		bumpC(&v)
		b.last = &v
		v.Inc()
		return fmt.Sprint(v.n, b.last.(*C).n)
	}
	return "?"
}

// 5: a func literal holding the switch; its parameter is the operand
func lit() string {
	f := func(x any) string {
		switch v := x.(type) {
		case int:
			bump(&v)
			g := func() int { v++; return v }
			return fmt.Sprint(g(), v)
		}
		return "?"
	}
	return f(1)
}

// 6: defer and go on a pointer method of the binding
func deferGo(x any) (s string) {
	var wg sync.WaitGroup
	switch v := x.(type) {
	case C:
		defer func() { s = fmt.Sprint(s, v.n) }()
		defer v.Inc()
		wg.Add(1)
		go func() { defer wg.Done(); v.Inc() }()
		wg.Wait()
		p := &v
		p.Inc()
		return fmt.Sprint(v.n)
	}
	return "?"
}

// 7: a loop; each iteration's binding is its own variable
func loop(xs []any) string {
	var ps []*int
	for _, x := range xs {
		switch v := x.(type) {
		case int:
			ps = append(ps, &v)
		}
	}
	for _, p := range ps {
		*p += 1
	}
	out := ""
	for _, p := range ps {
		out += fmt.Sprint(*p, " ")
	}
	return out
}

// 8: nested switches, the inner shadows
func nested(x, y any) string {
	switch v := x.(type) {
	case int:
		switch v := y.(type) {
		case int:
			bump(&v)
			return fmt.Sprint(v)
		}
		bump(&v)
		return fmt.Sprint(v)
	}
	return "?"
}

// 9: an init statement and a selector operand
func withInit(b *Box) string {
	switch t := b; v := t.last.(type) {
	case int:
		bump(&v)
		return fmt.Sprint(v, t.last)
	}
	return "?"
}

func main() {
	fmt.Println(parens(C{1}), parens(H{}), parens(Arr{1, 2, 3}))
	c := &C{n: 1}
	fmt.Println(ptrBinding(c), c.n)
	fmt.Println(ifaceArms(1), ifaceArms("s"), ifaceArms(nil), ifaceArms(2.5))
	b := &Box{}
	r1 := b.take(1)
	l1 := b.last
	fmt.Println(r1, l1, b.take(C{1}))
	fmt.Println(lit())
	fmt.Println(deferGo(C{1}))
	fmt.Println(loop([]any{1, "a", 2, 3}))
	fmt.Println(nested(1, 2), nested(1, "s"))
	fmt.Println(withInit(&Box{last: 5}))
}
