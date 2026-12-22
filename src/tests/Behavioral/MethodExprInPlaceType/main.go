// Method expressions of types written in place: an interface, a struct with an embed, and pointers to them.
package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type num int

func (n num) twice() int              { return int(n) * 2 }
func (n *num) add(d int) int          { *n += num(d); return int(*n) }
func (n num) join(s ...string) string { return fmt.Sprint(int(n), strings.Join(s, "+")) }

type box struct{ n int }

func (b *box) twice() int { b.n *= 2; return b.n }

type inner struct{ s string }

func (i inner) text() string { return i.s }

type outer struct{ *inner }

type doubler interface{ twice() int }

type getter[T any] struct{ v T }

func (g getter[T]) Get() T { return g.v }

func get[T any](x any) (r T, err error) {
	defer func() {
		if e, ok := recover().(error); ok {
			err = e
		}
	}()
	f := interface{ Get() T }.Get
	if x == nil {
		return f(nil), nil
	}
	return f(x.(interface{ Get() T })), nil
}

func apply[A, R any](f func(A) R, a A) R { return f(a) }

func interfaces() {
	f := interface{ twice() int }.twice
	b := &box{4}
	fmt.Println(f(num(3)), f(b), b.n, interface{ twice() int }.twice(num(5)))
	g := (interface{ doubler }).twice
	fmt.Println(g(num(6)), g(b), apply(g, interface{ doubler }(num(7))))
	fmt.Println(interface{ join(...string) string }.join(num(8), "a", "b"))
	fmt.Println(interface{ Error() string }.Error(errors.New("oops")))
	fs := []func(interface{ twice() int }) int{interface{ twice() int }.twice, f}
	fmt.Println(fs[0](num(1)), fs[1](num(2)))
	fmt.Println(get[int](getter[int]{9}))
	fmt.Println(get[string](getter[string]{"g"}))
	_, err := get[bool](nil)
	fmt.Println(err)
}

func structs() {
	f := struct{ num }.twice
	fmt.Println(f(struct{ num }{4}), struct{ num }.twice(struct{ num }{5}))
	p := (*struct{ num }).add
	s := &struct{ num }{6}
	fmt.Println(p(s, 1), s.num, (*struct{ num }).twice(s))
	n := num(1)
	q := struct{ *num }.add
	fmt.Println(q(struct{ *num }{&n}, 4), n)
	fmt.Println(struct{ outer }.text(struct{ outer }{outer{&inner{"deep"}}}))
	h := (*outer).text
	fmt.Println(h(&outer{&inner{"in"}}))
	fmt.Println(struct{ time.Duration }.String(struct{ time.Duration }{time.Second}))
	sb := &struct{ strings.Builder }{}
	(*struct{ strings.Builder }).WriteByte(sb, 'x')
	w := (*struct{ strings.Builder }).WriteString
	w(sb, "yz")
	fmt.Println(sb.String())
	fmt.Println(struct{ doubler }.twice(struct{ doubler }{num(8)}))
}

func main() {
	interfaces()
	structs()
}
