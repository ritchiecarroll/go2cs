package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type quad [4]int
type rows [][3]int
type S struct{ n int }
type E struct{ msg string }

func (e *E) Error() string { return e.msg }

type G[T any] struct{ v T }
type I interface{ M() int }
type impl int

func (i impl) M() int { return int(i) }

func as[T any](v any) (T, bool) {
	t, ok := v.(T)
	return t, ok
}

func sw(v any) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprint("int ", x)
	case string:
		return "string " + x
	case []int:
		return fmt.Sprint("[]int ", len(x))
	case map[string]int:
		return fmt.Sprint("map ", len(x))
	case *S:
		return fmt.Sprint("*S ", x.n)
	case S:
		return fmt.Sprint("S ", x.n)
	case quad:
		return fmt.Sprint("quad ", x)
	case rows:
		return fmt.Sprint("rows ", len(x))
	case chan int:
		return "chan int"
	case error:
		return "error " + x.Error()
	case I:
		return fmt.Sprint("I ", x.M())
	case G[int]:
		return fmt.Sprint("G[int] ", x.v)
	case struct{ a int }:
		return "struct"
	case []any, []string:
		return fmt.Sprintf("multi %T", x)
	case nil:
		return "nil"
	}
	return "other"
}

func main() {
	var v any = 5
	n, ok := v.(int)
	fmt.Println(n, ok)
	s, ok := v.(string)
	fmt.Println(s, ok)
	fmt.Println(v.(int))
	v = &S{3}
	p := v.(*S)
	fmt.Println(p.n)
	v = S{4}
	st, ok := v.(S)
	fmt.Println(st, ok)
	v = quad{1}
	q, ok := v.(quad)
	fmt.Println(q, ok)
	v = rows{{1}}
	r, ok := v.(rows)
	fmt.Println(r, ok)
	v = []int{1}
	sl, ok := v.([]int)
	fmt.Println(sl, ok)
	v = map[string]int{"a": 1}
	m, ok := v.(map[string]int)
	fmt.Println(m, ok)
	var err error = &E{"e"}
	e, ok := err.(*E)
	fmt.Println(e.msg, ok)
	var target *E
	fmt.Println(errors.As(err, &target))
	var rd io.Reader = strings.NewReader("x")
	_, isW := rd.(io.Writer)
	_, isS := rd.(io.Seeker)
	_, isR := rd.(*strings.Reader)
	fmt.Println(isW, isS, isR)
	v = impl(7)
	i, ok := v.(I)
	fmt.Println(i.M(), ok)
	gi, ok := as[int](5)
	fmt.Println(gi, ok)
	gs, ok := as[S](S{1})
	fmt.Println(gs, ok)
	gq, ok := as[quad](quad{})
	fmt.Println(gq, ok)
	ge, ok := as[error](err)
	fmt.Println(ge, ok)
	v = G[int]{2}
	g, ok := v.(G[int])
	fmt.Println(g, ok)
	v = make(chan int)
	_, ok = v.(chan int)
	fmt.Println(ok)
	v = struct{ a int }{1}
	_, ok = v.(struct{ a int })
	fmt.Println(ok)
	for _, x := range []any{1, "s", []int{1}, map[string]int{}, &S{1}, S{2}, quad{}, rows{}, make(chan int), err, impl(1), G[int]{3},
		struct{ a int }{}, []any{}, []string{}, nil, 1.5} {
		fmt.Println(sw(x))
	}
}
