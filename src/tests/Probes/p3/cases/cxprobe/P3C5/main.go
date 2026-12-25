package main

import "fmt"

type Name string

type E uint8

const bb byte = 200
const nm Name = "nm"
const u8 uint8 = 3
const i8 int8 = -3
const e0 E = 1

type G[T any] struct{ v T }

func (g G[T]) M(v any) string { return fmt.Sprintf("%T", v) }

func (g G[T]) N(v T) string { return fmt.Sprintf("%T", v) }

func gen[T any](v T) string { return fmt.Sprintf("%T %v", v, v) }

func gi[T ~uint8 | ~int](v T) string { return fmt.Sprintf("%T %v", v, v) }

func pair[T any](a, b T) string { return fmt.Sprintf("%T %v %v", a, a, b) }

func ptrOf[T any](v T) *T { return &v }

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func multi() (any, any) { return u8 + 1, i8 - 1 }

func main() {
	mk := map[any]int{}
	mk[u8+1] = 1
	fmt.Println("h1", mk[uint8(4)], mk[u8+1], len(mk))
	delete(mk, u8+1)
	fmt.Println("h2", len(mk))
	show("h3", any((u8 + 1)))
	show("h4", min(u8+1, 9))
	show("h5", max(i8-1, -9))
	fmt.Println("h6", gen(min(u8, 9)), gen(max(u8+1, 2)))
	show("h7", u8+1 == 4)
	show("h8", len("ab")+int(u8))
	show("h10", uint8(u8+1))
	show("h13", u8+1|8)
	fmt.Println("h14", func() any { return u8 + 1 }())
	xs := []any{0: u8 + 1}
	fmt.Printf("h15 %T\n", xs[0])
	a, b := multi()
	fmt.Printf("h16 %T %T\n", a, b)
	var g G[int]
	var g8 G[uint8]
	fmt.Println("h17", g.M(u8+1), g8.N(u8+1), gi(u8+1), pair(u8+1, uint8(9)), gen(e0+1))
	ch := make(chan any, 2)
	select {
	case ch <- u8 + 1:
	default:
	}
	show("h18", <-ch)
	p := ptrOf(u8 + 1)
	fmt.Printf("h19 %T %v\n", p, *p)
	var x8 uint8 = 4
	show("h20", any(x8) == any(u8+1))
	var arr [3]any
	arr[u8-2] = bb - u8
	show("h21", arr[1])
	type T struct{ m map[string]any }
	t := T{m: map[string]any{}}
	t.m["k"] = -i8
	show("h22", t.m["k"])
	var err error
	_ = err
	fmt.Println("h23", fmt.Sprintf("%T|%T|%T", u8+1, nm+"x", i8*2))
	for _, v := range []any{u8 + 1, nm + "r"} {
		fmt.Printf("h24 %T\n", v)
	}
	func(vs ...any) { fmt.Printf("h25 %T %T\n", vs[0], vs[1]) }(u8+1, nm+"v")
	var np *Name = ptrOf(nm + "p")
	fmt.Printf("h26 %T %v %s\n", np, *np, gen(ptrOf(nm+"q") != nil))
	fmt.Println("h27", pair(nm+"a", nm), pair("x"+nm, Name("y")))
}
