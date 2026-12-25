package main

import (
	"fmt"
	"reflect"
)

type sendOnly = chan<- int

func isNil(p *chan<- int) bool { return p == nil }
func deref(p *<-chan string) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "panic"
		}
	}()
	if *p == nil {
		return "nil chan"
	}
	return "chan"
}
func anyNil(a any) bool { return a == nil }

type box struct {
	P *chan<- int
	Q *<-chan string
}

func main() {
	p := (*chan<- int)(nil)
	q := (*<-chan string)(nil)
	var z *chan<- int
	// 1: nil tests
	fmt.Println(1, p == nil, q == nil, isNil(p), isNil((*chan<- int)(nil)), p == z, p != nil, anyNil(p), any(p) == any(z), any(p) == any((*chan int)(nil)))
	// 2: printing
	fmt.Println(2, p, q, fmt.Sprintf("%v %T %T %p", p, p, q, p))
	// 3: through the pointer, and assigned again
	fmt.Println(3, deref(q), deref((*<-chan string)(nil)))
	ch := make(chan int, 1)
	var s chan<- int = ch
	p = &s
	*p <- 4
	fmt.Println(3, p == nil, <-ch, len(*p))
	p = (*chan<- int)(nil)
	fmt.Println(3, p == nil)
	// 4: reflect
	t := reflect.TypeOf((*chan<- int)(nil))
	v := reflect.ValueOf((*chan<- int)(nil))
	fmt.Println(4, t, t.Elem(), t.Elem().ChanDir(), v.IsNil(), v.Kind(), v.IsValid(), reflect.TypeOf((*sendOnly)(nil)).Elem(), reflect.TypeOf((**<-chan int)(nil)).Elem().Elem())
	// 5: assertions and a type switch
	var a any = (*chan<- int)(nil)
	_, ok1 := a.(*chan<- int)
	_, ok2 := a.(*chan int)
	_, ok3 := a.(*<-chan int)
	sw := ""
	switch x := a.(type) {
	case *chan int:
		sw = "two-way"
	case *chan<- int:
		sw = fmt.Sprint("send ", x == nil)
	}
	fmt.Println(5, ok1, ok2, ok3, sw)
	// 6: a struct field, a map key, a slice, a closure's result
	b := box{(*chan<- int)(nil), q}
	m := map[*chan<- int]string{(*chan<- int)(nil): "nil key"}
	ps := []*chan<- int{(*chan<- int)(nil), &s}
	f := func() *chan<- int { return (*chan<- int)(nil) }
	fmt.Println(6, b.P == nil, b.Q == nil, b == box{}, m[nil], m[z], len(m), ps[0] == nil, ps[1] == nil, f() == nil, fmt.Sprintf("%+v", b))
}
