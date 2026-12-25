package main

import "fmt"

type Pair interface {
	First() string
	Second(n int) string
	third() string
}

type impl struct{ s string }

func (i impl) First() string        { return i.s + ".First" }
func (i impl) Second(n int) string { return fmt.Sprint(i.s, ".Second", n) }
func (i impl) third() string        { return i.s + ".third" }

type app struct {
	Pair
	name string
}

type gen[T any] struct {
	Pair
	v T
}

type s1 struct {
	*app
	Pair
	k int
}

type w1 struct{ *s1 }

type v1 struct{ s1 }

type s2 struct {
	*app
	Pair
	k int
}

func (x s2) First() string { return fmt.Sprint("own", x.k) }

type w2 struct{ *s2 }

type v2 struct{ s2 }

type s3 struct {
	*app
	Pair
	k int
}

func (x *s3) First() string { return fmt.Sprint("own", x.k) }

type w3 struct{ *s3 }

type v3 struct{ s3 }

type s4 struct {
	Pair
	*app
	k int
}

type w4 struct{ *s4 }

type v4 struct{ s4 }

type s5 struct {
	Pair
	*app
	k int
}

func (x s5) First() string { return fmt.Sprint("own", x.k) }

type w5 struct{ *s5 }

type v5 struct{ s5 }

type s6 struct {
	Pair
	*app
	k int
}

func (x *s6) First() string { return fmt.Sprint("own", x.k) }

type w6 struct{ *s6 }

type v6 struct{ s6 }

type s7 struct {
	app
	Pair
	k int
}

type w7 struct{ *s7 }

type v7 struct{ s7 }

type s8 struct {
	app
	Pair
	k int
}

func (x s8) First() string { return fmt.Sprint("own", x.k) }

type w8 struct{ *s8 }

type v8 struct{ s8 }

type s9 struct {
	app
	Pair
	k int
}

func (x *s9) First() string { return fmt.Sprint("own", x.k) }

type w9 struct{ *s9 }

type v9 struct{ s9 }

type s10 struct {
	Pair
	app
	k int
}

type w10 struct{ *s10 }

type v10 struct{ s10 }

type s11 struct {
	Pair
	app
	k int
}

func (x s11) First() string { return fmt.Sprint("own", x.k) }

type w11 struct{ *s11 }

type v11 struct{ s11 }

type s12 struct {
	Pair
	app
	k int
}

func (x *s12) First() string { return fmt.Sprint("own", x.k) }

type w12 struct{ *s12 }

type v12 struct{ s12 }

type s13 struct {
	*gen[int]
	Pair
	k int
}

type w13 struct{ *s13 }

type v13 struct{ s13 }

type s14 struct {
	*gen[int]
	Pair
	k int
}

func (x s14) First() string { return fmt.Sprint("own", x.k) }

type w14 struct{ *s14 }

type v14 struct{ s14 }

type s15 struct {
	*gen[int]
	Pair
	k int
}

func (x *s15) First() string { return fmt.Sprint("own", x.k) }

type w15 struct{ *s15 }

type v15 struct{ s15 }

type s16 struct {
	Pair
	*gen[int]
	k int
}

type w16 struct{ *s16 }

type v16 struct{ s16 }

type s17 struct {
	Pair
	*gen[int]
	k int
}

func (x s17) First() string { return fmt.Sprint("own", x.k) }

type w17 struct{ *s17 }

type v17 struct{ s17 }

type s18 struct {
	Pair
	*gen[int]
	k int
}

func (x *s18) First() string { return fmt.Sprint("own", x.k) }

type w18 struct{ *s18 }

type v18 struct{ s18 }

func show(what string, p Pair) { fmt.Println(what, p.First(), p.Second(2), p.third()) }

func main() {
	{
		x := s1{app: &app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 1}
		show("*app deep none", &x)
		show("value", x)
		show("in a pointer", w1{&x})
		show("in a value", &v1{x})
		fmt.Println(x.First(), x.Second(1), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s2{app: &app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 2}
		show("*app deep value", &x)
		show("value", x)
		show("in a pointer", w2{&x})
		show("in a value", &v2{x})
		fmt.Println(x.First(), x.Second(2), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s3{app: &app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 3}
		show("*app deep pointer", &x)
		show("in a pointer", w3{&x})
		show("in a value", &v3{x})
		fmt.Println(x.First(), x.Second(3), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s4{app: &app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 4}
		show("*app direct none", &x)
		show("value", x)
		show("in a pointer", w4{&x})
		show("in a value", &v4{x})
		fmt.Println(x.First(), x.Second(4), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s5{app: &app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 5}
		show("*app direct value", &x)
		show("value", x)
		show("in a pointer", w5{&x})
		show("in a value", &v5{x})
		fmt.Println(x.First(), x.Second(5), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s6{app: &app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 6}
		show("*app direct pointer", &x)
		show("in a pointer", w6{&x})
		show("in a value", &v6{x})
		fmt.Println(x.First(), x.Second(6), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s7{app: app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 7}
		show("app deep none", &x)
		show("value", x)
		show("in a pointer", w7{&x})
		show("in a value", &v7{x})
		fmt.Println(x.First(), x.Second(7), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s8{app: app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 8}
		show("app deep value", &x)
		show("value", x)
		show("in a pointer", w8{&x})
		show("in a value", &v8{x})
		fmt.Println(x.First(), x.Second(8), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s9{app: app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 9}
		show("app deep pointer", &x)
		show("in a pointer", w9{&x})
		show("in a value", &v9{x})
		fmt.Println(x.First(), x.Second(9), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s10{app: app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 10}
		show("app direct none", &x)
		show("value", x)
		show("in a pointer", w10{&x})
		show("in a value", &v10{x})
		fmt.Println(x.First(), x.Second(10), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s11{app: app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 11}
		show("app direct value", &x)
		show("value", x)
		show("in a pointer", w11{&x})
		show("in a value", &v11{x})
		fmt.Println(x.First(), x.Second(11), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s12{app: app{impl{"deep"}, "a"}, Pair: impl{"direct"}, k: 12}
		show("app direct pointer", &x)
		show("in a pointer", w12{&x})
		show("in a value", &v12{x})
		fmt.Println(x.First(), x.Second(12), x.third(), x.app.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s13{gen: &gen[int]{impl{"deep"}, 7}, Pair: impl{"direct"}, k: 13}
		show("*gen[int] deep none", &x)
		show("value", x)
		show("in a pointer", w13{&x})
		show("in a value", &v13{x})
		fmt.Println(x.First(), x.Second(13), x.third(), x.gen.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s14{gen: &gen[int]{impl{"deep"}, 7}, Pair: impl{"direct"}, k: 14}
		show("*gen[int] deep value", &x)
		show("value", x)
		show("in a pointer", w14{&x})
		show("in a value", &v14{x})
		fmt.Println(x.First(), x.Second(14), x.third(), x.gen.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s15{gen: &gen[int]{impl{"deep"}, 7}, Pair: impl{"direct"}, k: 15}
		show("*gen[int] deep pointer", &x)
		show("in a pointer", w15{&x})
		show("in a value", &v15{x})
		fmt.Println(x.First(), x.Second(15), x.third(), x.gen.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s16{gen: &gen[int]{impl{"deep"}, 7}, Pair: impl{"direct"}, k: 16}
		show("*gen[int] direct none", &x)
		show("value", x)
		show("in a pointer", w16{&x})
		show("in a value", &v16{x})
		fmt.Println(x.First(), x.Second(16), x.third(), x.gen.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s17{gen: &gen[int]{impl{"deep"}, 7}, Pair: impl{"direct"}, k: 17}
		show("*gen[int] direct value", &x)
		show("value", x)
		show("in a pointer", w17{&x})
		show("in a value", &v17{x})
		fmt.Println(x.First(), x.Second(17), x.third(), x.gen.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
	{
		x := s18{gen: &gen[int]{impl{"deep"}, 7}, Pair: impl{"direct"}, k: 18}
		show("*gen[int] direct pointer", &x)
		show("in a pointer", w18{&x})
		show("in a value", &v18{x})
		fmt.Println(x.First(), x.Second(18), x.third(), x.gen.First())
		f := func(n int) string { return x.Second(n) }
		fmt.Println(f(1))
		var a any = &x
		_, ok := a.(Pair)
		fmt.Println(ok)
	}
}
