// Every call of a method that two embedded interfaces both declare.
package main

import (
	"errors"
	"fmt"

	"td11/lib"
	"td11/mid"
)

type val string

func (v val) A() string { return "v" + string(v) }
func (v val) B() int    { return 1 }
func (v val) C() int    { return 2 }
func (v val) D() int    { return 3 }
func (v val) E() int    { return 4 }
func (v val) M(x int, s ...string) (int, error) {
	if len(s) == 0 {
		return x, errors.New("none")
	}
	return x + len(s), nil
}

type ptr struct{ s string }

func (p *ptr) A() string { return "p" + p.s }
func (p *ptr) B() int    { return 10 }
func (p *ptr) C() int    { return 20 }
func (p *ptr) D() int    { return 30 }
func (p *ptr) E() int    { return 40 }
func (p *ptr) M(x int, s ...string) (int, error) {
	p.s += "m"
	return x * 2, nil
}

type cell[T any] struct{ v T }

func (c *cell[T]) Get() T    { return c.v }
func (c *cell[T]) Set(v T)   { c.v = v }
func (c *cell[T]) A() string { return "cell" }

type first interface{ A() string }
type second interface{ A() string }

type both interface {
	first
	second
}

type mineC interface {
	lib.One
	lib.Two
}

func own[S both](s S) string   { return "own" + s.A() }
func mine[S mineC](s S) string { return "mine" + s.A() + lib.CallA(s) }

func is[T any](v any) bool { _, ok := v.(T); return ok }

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string {
	v := val("a")
	return fmt.Sprint(lib.CallA(v), lib.CallA3(v), lib.CallDeep(v), lib.CallInline(v), lib.CallOne(v))
}

func u0002() string {
	p := &ptr{"a"}
	return fmt.Sprint(lib.CallA(p), lib.CallA3(p), lib.CallDeep(p), lib.CallInline(p), lib.CallOne(p))
}

func u0003() string {
	return fmt.Sprint(lib.CallM(val("m")))
}

func u0004() string {
	p := &ptr{"m"}
	return fmt.Sprint(lib.CallM(p), p.s)
}

func u0005() string {
	c := &cell[int]{}
	s := &cell[string]{}
	return fmt.Sprint(lib.CallG(c, 7), lib.CallG(s, "x"), c.v, s.v)
}

func u0006() string {
	v := val("h")
	return fmt.Sprint(lib.Hand(v), lib.Dyn(v), lib.Each(v, val("i")))
}

func u0007() string {
	p := &ptr{"h"}
	return fmt.Sprint(lib.Dyn(p), lib.Each(p, &ptr{"i"}))
}

func u0008() string {
	b := lib.NewBox(val("b"))
	b.Add("c")
	b.Add("d")
	n := lib.Narrowed(val("n"))
	var x any = b
	_, ok := x.(*lib.Box[val])
	return fmt.Sprint(b.All(), n.A(), ok, is[lib.OneBox[val]](n), is[lib.One](n), fmt.Sprintf("%T %T", b, n))
}

func u0009() string {
	b := lib.NewBox(&ptr{"b"})
	b.Add(&ptr{"c"})
	n := lib.Narrowed(&ptr{"n"})
	var x any = b
	_, ok := x.(*lib.Box[*ptr])
	return fmt.Sprint(b.All(), n.A(), ok, is[lib.OneBox[*ptr]](n), fmt.Sprintf("%T %T", b, n))
}

func u0010() string {
	v := val("x")
	return fmt.Sprint(mid.CallCross(v), mid.CallCross3(v))
}

func u0011() string {
	p := &ptr{"x"}
	return fmt.Sprint(p.A())
}

func u0012() string {
	return fmt.Sprint(own(val("o")), mine(val("o")))
}

func u0013() string {
	return fmt.Sprint(own(&ptr{"o"}))
}

func u0014() string {
	var n lib.Narrow = val("i")
	var t lib.Three3 = &ptr{"j"}
	return fmt.Sprint(lib.CallA[lib.Narrow](n), lib.CallOne[lib.Narrow](n), lib.CallA[lib.Three3](t), lib.Hand[lib.Narrow](t), lib.CallTwo[lib.Two](n), n.A(), t.A())
}

func u0015() string {
	var c mid.Cross3 = val("k")
	b := lib.NewBox[lib.Narrow](val("b"))
	b.Add(&ptr{"c"})
	return fmt.Sprint(mid.CallCross[mid.Cross](c), mid.CallCross3[mid.Cross3](c), b.All(), is[*lib.Box[lib.Narrow]](b))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
}
