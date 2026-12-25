// Shapes where one function makes and asks: right before the seat.
package main

import (
	"fmt"
	"reflect"
	"sync"
)

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func one() {
	p := &struct{ N int }{1}
	var a any = p
	q, ok := a.(*struct{ N int })
	q.N = 7
	_, ok2 := a.(*struct{ N int32 })
	_, ok3 := a.(struct{ N int })
	line(1, ok, ok2, ok3, p.N, q == p, a == any(q))
}

func two() {
	v := struct{ A, B string }{"a", "b"}
	var a any = v
	w, ok := a.(struct{ A, B string })
	w.A = "z"
	var b any = &v
	pw, ok2 := b.(*struct{ A, B string })
	pw.B = "y"
	line(2, ok, ok2, v.A, v.B, w.A, w.B)
}

func three() {
	var a any = &struct {
		sync.Mutex
		N int
	}{N: 3}
	p := a.(*struct {
		sync.Mutex
		N int
	})
	p.Lock()
	p.N++
	p.Unlock()
	line(3, p.N, a.(*struct {
		sync.Mutex
		N int
	}).N)
}

func four() {
	xs := []any{&struct{ K int }{1}, struct{ K int }{2}, &struct{ K string }{"s"}, nil, 5}
	out := ""
	for _, x := range xs {
		switch t := x.(type) {
		case *struct{ K int }:
			t.K += 10
			out += fmt.Sprint("p", t.K, " ")
		case struct{ K int }:
			out += fmt.Sprint("v", t.K, " ")
		case *struct{ K string }:
			out += fmt.Sprint("s", t.K, " ")
		case nil:
			out += "nil "
		default:
			out += "other "
		}
	}
	line(4, out)
}

func five() {
	p := &struct{ N int }{5}
	var a any = p
	line(5, fmt.Sprintf("%T %v %+v", a, a, *p), reflect.TypeOf(a).String(), reflect.TypeOf(a).Elem().NumField(), reflect.ValueOf(a).Elem().Field(0).Int())
}

func six() {
	var a any = &struct{ In *struct{ Q int } }{&struct{ Q int }{6}}
	p := a.(*struct{ In *struct{ Q int } })
	var b any = p.In
	q, ok := b.(*struct{ Q int })
	pp := &q
	var c any = pp
	r, ok2 := c.(**struct{ Q int })
	(*r).Q = 66
	line(6, ok, ok2, p.In.Q)
}

func seven() {
	m := map[string]*struct{ N int }{"a": {1}}
	var a any = m
	mm, ok := a.(map[string]*struct{ N int })
	mm["a"].N = 70
	ch := make(chan *struct{ N int }, 1)
	var b any = ch
	cc, ok2 := b.(chan *struct{ N int })
	cc <- m["a"]
	f := func() *struct{ N int } { return m["a"] }
	var c any = f
	ff, ok3 := c.(func() *struct{ N int })
	line(7, ok, ok2, ok3, (<-ch).N, ff().N, ff() == m["a"])
}

func eight() (r any) {
	defer func() { r = recover() != nil }()
	var a any = &struct{ N int }{8}
	_ = a.(*struct{ M int })
	return false
}

func nine() {
	var a any = &struct{ n, m int }{1, 2}
	p, ok := a.(*struct{ n, m int })
	_, ok2 := a.(*struct{ m, n int })
	_, ok3 := a.(*struct {
		n int
		m int
	})
	var e any = &struct{}{}
	_, ok4 := e.(*struct{})
	line(9, ok, ok2, ok3, ok4, p.n+p.m)
}

func main() {
	one()
	two()
	three()
	four()
	five()
	six()
	seven()
	line(8, eight())
	nine()
}
