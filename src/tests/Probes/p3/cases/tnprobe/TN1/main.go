package main

import (
	"fmt"
	"reflect"
)

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Num int

func (n *Num) Set(s string) { *n = Num(len(s)) }

type Setter[T any] interface {
	*T
	Set(string)
}

type Plain[T any] struct{ v T }

type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ v T }

type Box[T any, PT Setter[T]] struct{ items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.items = append(b.items, v)
}

type Deep[T any, PT Setter[T]] struct{ v T }

func (d *Deep[T, PT]) Set(s string) { PT(&d.v).Set(s) }

type Two[A any, PA Setter[A], B any, PB Setter[B]] struct {
	a A
	b B
}

func (t *Two[A, PA, B, PB]) Put(s string) {
	PA(&t.a).Set(s)
	PB(&t.b).Set(s + s)
}

type Keyed[K comparable, T any, PT Setter[T]] struct{ m map[K]T }

func (k *Keyed[K, T, PT]) Put(key K, s string) {
	var v T
	PT(&v).Set(s)
	if k.m == nil {
		k.m = map[K]T{}
	}
	k.m[key] = v
}

type List[T any, PT Setter[T]] []T

func (l *List[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	*l = append(*l, v)
}

type Dict[T any, PT Setter[T]] map[string]T
type Pipe[T any, PT Setter[T]] chan T
type Arr[T any, PT Setter[T]] [2]T
type Fn[T any, PT Setter[T]] func(T) T

func names[T any, PT Setter[T]]() string {
	var b Box[T, PT]
	var l List[T, PT]
	return fmt.Sprintf("%T %T %T", b, l, map[string]Tagged[T, PT]{})
}

func main() {
	var t Tagged[Label, *Label]
	var b Box[Label, *Label]
	var two Two[Label, *Label, Num, *Num]
	var k Keyed[string, Num, *Num]
	var l List[Label, *Label]
	var d Dict[Num, *Num]
	var p Pipe[Num, *Num]
	var a Arr[Label, *Label]
	var f Fn[Num, *Num] = func(n Num) Num { return n }
	b.Put("x")
	two.Put("ab")
	k.Put("k", "abc")
	l.Put("y")
	fmt.Printf("%T\n%T\n%T\n%T\n", t, b, two, k)
	fmt.Printf("%T\n%T\n%T\n%T\n%T\n", l, d, p, a, f)
	var dp Deep[Label, *Label]
	dp.Set("n")
	fmt.Printf("%T %v\n", dp, dp)
	fmt.Printf("%T\n", Plain[Tagged[Label, *Label]]{})
	fmt.Printf("%T\n", map[string]Box[Num, *Num]{})
	fmt.Printf("%T\n", []*Tagged[Label, *Label]{})
	fmt.Printf("%T\n", func(Box[Label, *Label]) Tagged[Num, *Num] { return Tagged[Num, *Num]{} })
	fmt.Printf("%T\n", struct{ B Box[Label, *Label] }{})
	fmt.Printf("%T %T\n", make(chan Tagged[Num, *Num]), [2]Box[Label, *Label]{})
	rt := reflect.TypeOf(b)
	fmt.Println(rt.String(), rt.Name(), rt.Kind(), reflect.TypeOf(&t).Elem().Name())
	fmt.Println(reflect.TypeOf(t) == reflect.TypeOf(Tagged[Label, *Label]{}), reflect.TypeOf(t) == reflect.TypeOf(Tagged[Num, *Num]{}))
	fmt.Println(reflect.TypeFor[Box[Num, *Num]]())
	var x any = b
	switch x.(type) {
	case Box[Num, *Num]:
		fmt.Println("num")
	case Box[Label, *Label]:
		fmt.Println("label")
	}
	func() {
		defer func() { fmt.Println(recover()) }()
		_ = x.(Tagged[Label, *Label])
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		_ = x.(fmt.Stringer)
	}()
	fmt.Printf("%v %+v %#v\n", two, k, l)
	fmt.Printf("%#v %#v\n", d, a)
	fmt.Println(names[Num]())
}
