package main

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
)

type Alias = int

type Named struct {
	Inner struct{ V any }
	List  []struct {
		K string
		V interface{}
	}
}

type box[T any] struct{ v T }

type row struct{ V any }

type impl struct{}

func (impl) Get() struct{ V any } { return struct{ V any }{16} }

var global = []struct {
	N Alias
	R rune
}{{1, 'a'}}

func is[T any](v any) bool { _, ok := v.(T); return ok }

func first[T any](xs []T) T { return xs[0] }

func c1() {
	var a struct{ V any }
	b := struct{ V interface{} }{7}
	a = b
	fmt.Println(1, a.V, a == b)
}

func c2() {
	var n Named
	x := struct{ V interface{} }{"x"}
	n.Inner = x
	n.List = append(n.List, struct {
		K string
		V any
	}{"k", 1})
	fmt.Println(2, n.Inner.V, len(n.List), n.List[0].V)
}

func c3a() any {
	type tmp struct{ A int }
	var s struct {
		tmp
		ID any
	}
	s.A, s.ID = 1, "a"
	return s
}

func c3b() any {
	type tmp struct{ B string }
	var s struct {
		tmp
		ID interface{}
	}
	s.B, s.ID = "b", 2
	return s
}

func c3() {
	x, y := c3a(), c3b()
	fmt.Println(3, fmt.Sprintf("%v %v", x, y), reflect.TypeOf(x) == reflect.TypeOf(y))
}

func c4() {
	type tmp struct{ A int }
	var s struct {
		tmp
		ID any
	}
	var t struct {
		tmp
		ID interface{}
	}
	s.A, s.ID = 3, "s"
	t = s
	var v any = s
	_, ok := v.(struct {
		tmp
		ID interface{}
	})
	fmt.Println(4, t.A, t.ID, ok)
}

func c5() {
	var r interface{ io.Reader } = strings.NewReader("abc")
	var w interface {
		Read(p []byte) (n int, err error)
	} = r
	var q interface{ Read([]uint8) (int, error) } = w
	buf := make([]byte, 2)
	n, _ := q.Read(buf)
	var v any = []interface{ io.Reader }{r}
	_, ok1 := v.([]interface {
		Read(p []byte) (n int, err error)
	})
	_, ok2 := v.([]interface{ io.Reader })
	var u any = []interface{ Read([]uint8) (int, error) }{q}
	_, ok3 := u.([]interface {
		Read(p []byte) (n int, err error)
	})
	fmt.Println(5, n, string(buf), ok1, ok2, ok3)
}

func c6() {
	var v any = []struct {
		F func(a int, b string) bool
	}{}
	fmt.Println(6, is[[]struct {
		F func(x int, y string) bool
	}](v), is[[]struct{ F func(int, string) bool }](v), is[[]struct {
		F func(int, string) (ok bool)
	}](v))
}

func c7() {
	m := map[struct{ K any }][]*struct{ V [2]interface{} }{}
	m[struct{ K interface{} }{1}] = append(m[struct{ K any }{1}], &struct{ V [2]any }{[2]any{1, "b"}})
	var v any = m
	_, ok := v.(map[struct{ K interface{} }][]*struct{ V [2]any })
	fmt.Println(7, len(m), m[struct{ K any }{1}][0].V[1], ok)
}

func kind(v any) string {
	switch t := v.(type) {
	case struct{ V interface{} }:
		return fmt.Sprint("struct ", t.V)
	case [1]struct{ V interface{} }:
		return fmt.Sprint("array ", t[0].V)
	case func(struct{ V interface{} }) struct{ V interface{} }:
		return "func"
	case chan<- struct{ V interface{} }:
		return "chan"
	}
	return "none"
}

func c8() {
	fmt.Println(8, kind(struct{ V any }{1}), kind([1]struct{ V any }{{2}}), kind(func(x struct{ V any }) struct{ V any } { return x }), kind(make(chan<- struct{ V any })))
}

func c9() {
	b := box[struct{ V any }]{struct{ V interface{} }{9}}
	var c box[struct{ V interface{} }] = b
	f := first[struct{ V interface{} }]
	fmt.Println(9, c.v.V, f([]struct{ V any }{{10}}).V)
}

func c10() {
	r := row{1}
	a := struct{ V interface{} }(r)
	b := struct{ V any }(a)
	r2 := row(b)
	fmt.Println(10, a == b, r2 == r, r2.V)
}

func c11() {
	var v any = struct {
		V any `json:"v"`
	}{1}
	_, ok1 := v.(struct {
		V interface{} `json:"v"`
	})
	_, ok2 := v.(struct{ V interface{} })
	bs, _ := json.Marshal(v)
	fmt.Println(11, ok1, ok2, string(bs))
}

func give() (struct{ V any }, []struct{ B byte }) {
	return struct{ V interface{} }{12}, []struct{ B uint8 }{{1}, {2}}
}

func take(x struct{ V interface{} }, ys []struct{ B uint8 }) string {
	return fmt.Sprint(x.V, len(ys), ys[1].B)
}

func c12() {
	a, b := give()
	fmt.Println(12, take(a, b))
}

func c13() {
	ch := make(chan struct{ V any }, 1)
	send := func(c chan<- struct{ V interface{} }) { c <- struct{ V interface{} }{13} }
	send(ch)
	fmt.Println(13, (<-ch).V)
}

func c14() {
	p := &global
	*p = append(*p, struct {
		N int
		R int32
	}{2, 'b'})
	var q *[]struct {
		N int
		R int32
	} = p
	fmt.Println(14, len(*q), (*q)[1].N, string((*q)[1].R))
}

func c15() {
	var a struct {
		In struct{ V any }
		L  []struct{ W interface{} }
	}
	b := struct {
		In struct{ V interface{} }
		L  []struct{ W any }
	}{struct{ V interface{} }{1}, nil}
	a = b
	a.L = append(a.L, struct{ W any }{2})
	var v any = a
	_, ok := v.(struct {
		In struct{ V interface{} }
		L  []struct{ W any }
	})
	fmt.Println(15, a.In.V, a.L[0].W, ok)
}

func c16() {
	var g interface{ Get() struct{ V interface{} } } = impl{}
	var v any = impl{}
	_, ok := v.(interface{ Get() struct{ V any } })
	h, ok2 := v.(interface{ Get() struct{ V interface{} } })
	fmt.Println(16, g.Get().V, ok, ok2, h.Get().V)
}

func c17() {
	var v any = []any{1}
	_, ok1 := v.([]interface{})
	var w any = map[string]interface{}{"a": 1}
	_, ok2 := w.(map[string]any)
	fmt.Println(17, ok1, ok2)
}

func c18() {
	a := struct{ V any }{1}
	b := struct{ V interface{} }{1}
	fmt.Println(18, reflect.TypeOf(a) == reflect.TypeOf(b), reflect.TypeOf(a).String(), fmt.Sprintf("%T|%v|%+v", b, b, a))
}

func c19() {
	var v any = []struct{ A any }{}
	fmt.Println(19, is[[]struct {
		A any
		_ int
	}](v), is[[]struct{ a any }](v), is[[]struct{ A []any }](v), is[[]struct{ A *any }](v))
}

func c20() {
	xs := []struct{ V any }{{1}, {"two"}}
	fmt.Println(20, slices.Contains(xs, struct{ V interface{} }{"two"}), slices.Index(xs, struct{ V interface{} }{3}))
}

func c21() {
	done := make(chan []struct{ B byte })
	go func(out chan<- []struct{ B uint8 }) { out <- []struct{ B uint8 }{{21}} }(done)
	fmt.Println(21, (<-done)[0].B)
}

func c22() {
	a := [2]struct{ V any }{{1}, {2}}
	b := [2]struct{ V interface{} }{{1}, {2}}
	p := &a
	*p = b
	fmt.Println(22, a == b, p[1].V)
}

func main() {
	c1()
	c2()
	c3()
	c4()
	c5()
	c6()
	c7()
	c8()
	c9()
	c10()
	c11()
	c12()
	c13()
	c14()
	c15()
	c16()
	c17()
	c18()
	c19()
	c20()
	c21()
	c22()
}
