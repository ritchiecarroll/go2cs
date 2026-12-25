package main

import (
	"encoding/json"
	"fmt"
)

type impl struct{ n int }

func (i impl) M(v any) int { return i.n }

func sum[T interface{ M(any) int }](xs []T) (s int) {
	for _, x := range xs {
		s += x.M(nil)
	}
	return
}

func c1() {
	var x interface{ M(interface{}) int } = impl{2}
	fmt.Println(1, sum([]impl{{1}, {2}}), x.M(1), sum([]interface{ M(interface{}) int }{x, impl{5}}))
}

type G[T any] struct {
	In  struct{ G2 any }
	Val T
}

func c2() {
	var g G[int]
	x := struct{ G2 interface{} }{"g"}
	g.In = x
	fmt.Println(2, g.In.G2, g.In == x)
}

func wrap[T any](v T) any { return struct{ W3 any }{v} }

func c3() {
	_, ok := wrap(3).(struct{ W3 interface{} })
	fmt.Println(3, ok, wrap("x") == any(struct{ W3 interface{} }{"x"}))
}

type ab struct{}

func (ab) A4() {}
func (ab) B4() {}

func c4() {
	var v any = []interface {
		A4()
		B4()
	}{ab{}}
	_, ok := v.([]interface {
		B4()
		A4()
	})
	var p interface {
		B4()
		A4()
	} = ab{}
	var q interface {
		A4()
		B4()
	} = p
	fmt.Println(4, ok, q != nil)
}

type str struct{ s string }

func (s str) String6(x any) string { return s.s }

func c6() {
	a := interface{ String6(any) string }(str{"a"})
	var b interface{ String6(interface{}) string } = a
	fmt.Println(6, a.String6(1), b.String6(2), a == b)
}

func Exported7(x struct{ E7 any }) []struct{ E7 interface{} } {
	return []struct{ E7 interface{} }{x}
}

type Pub7 struct{ F struct{ E7 interface{} } }

func c7() {
	var p Pub7
	p.F = Exported7(struct{ E7 any }{7})[0]
	fmt.Println(7, p.F.E7)
}

func c8() {
	early8 = append(early8, struct{ F8 any }{"late"})
	var v any = []struct{ F8 any }{}
	fmt.Println(8, len(early8), early8[1].F8, isEarly8(v), isEarly8(early8))
}

func c9() {
	f := func() any { return struct{ L9 any }{9} }
	g := func(v any) bool { _, ok := v.(struct{ L9 interface{} }); return ok }
	h := func(v any) bool { _, ok := v.([]struct{ L9 interface{} }); return ok }
	fmt.Println(9, g(f()), h([]struct{ L9 any }{}))
}

type base11 struct{ id int }

func (b base11) ID() int { return b.id }

func c11() {
	a := struct {
		base11
		X any
	}{base11{11}, 1}
	var b struct {
		base11
		X interface{}
	} = a
	var i interface{ ID() int } = b
	fmt.Println(11, a.ID(), i.ID(), b == a)
}

func c12() {
	a := struct {
		a [2]byte
		_ uint8
		r []rune
	}{a: [2]byte{1, 2}, r: []rune("hi")}
	var b struct {
		a [2]uint8
		_ byte
		r []int32
	} = a
	var v any = &b
	p, ok := v.(*struct {
		a [2]byte
		_ uint8
		r []rune
	})
	fmt.Println(12, b.a[1], string(b.r), ok, p.a[0])
}

type node struct {
	Next *node
	V    any
}

func c13() {
	a := struct {
		Head *node
		Any  any
	}{&node{nil, 13}, "a"}
	var b struct {
		Head *node
		Any  interface{}
	} = a
	fmt.Println(13, b.Head.V, b.Any, a == b)
}

func c14() {
	var a struct {
		Name string
		Tags []struct{ K any }
	}
	err := json.Unmarshal([]byte(`{"Name":"n","Tags":[{"K":1},{"K":"x"}]}`), &a)
	b := struct {
		Name string
		Tags []struct{ K interface{} }
	}(a)
	out, _ := json.Marshal(b)
	fmt.Println(14, err, string(out))
}

type m15 struct{}

func (m15) M15(v any) {}

func kind15(v any) string {
	switch v.(type) {
	case interface{ M15(interface{}) }:
		return "iface"
	}
	return "none"
}

func c15() {
	var i interface{ M15(any) } = m15{}
	fmt.Println(15, kind15(i), kind15(m15{}), kind15(15))
}

func c16() {
	var f func(struct{ P16 any }) string = func(x struct{ P16 interface{} }) string { return fmt.Sprint("f", x.P16) }
	g := map[string]func(struct{ P16 interface{} }) string{"f": f}
	fmt.Println(16, f(struct{ P16 any }{1}), g["f"](struct{ P16 interface{} }{2}))
}

type T18 = struct{ V18 any }

func c18() {
	var a T18 = struct{ V18 interface{} }{18}
	var v any = a
	_, ok := v.(struct{ V18 interface{} })
	_, ok2 := v.(T18)
	_, ok3 := any([]T18{}).([]struct{ V18 interface{} })
	fmt.Println(18, a.V18, ok, ok2, ok3)
}

func c19() {
	type local struct{ n int }
	xs := []struct {
		local
		V any
	}{{local{1}, "a"}}
	ys := append([]struct {
		local
		V interface{}
	}{}, xs...)
	var v any = ys
	_, ok := v.([]struct {
		local
		V any
	})
	fmt.Println(19, ys[0].n, ys[0].V, ok)
}

func c20() {
	type local struct{ s string }
	xs := []struct {
		local
		V any
	}{{local{"z"}, 20}}
	var v any = xs
	_, ok := v.([]struct {
		local
		V interface{}
	})
	fmt.Println(20, xs[0].s, xs[0].V, ok)
}

func main() {
	c1()
	c2()
	c3()
	c4()
	c6()
	c7()
	c8()
	c9()
	c11()
	c12()
	c13()
	c14()
	c15()
	c16()
	c18()
	c19()
	c20()
}
