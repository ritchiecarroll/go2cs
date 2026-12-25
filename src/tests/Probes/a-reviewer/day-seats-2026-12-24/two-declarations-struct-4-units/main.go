// The shared method called through the struct's methods and through a function.
package main

import (
	"fmt"

	"td8/lib"
)

type val string

func (v val) A() string { return "v" + string(v) }
func (v val) B() int    { return 1 }
func (v val) C() int    { return 2 }

type ptr struct{ s string }

func (p *ptr) A() string { return "p" + p.s }
func (p *ptr) B() int    { return 10 }
func (p *ptr) C() int    { return 20 }

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string {
	b := lib.NewBox(val("b"))
	b.Add("c")
	var x any = b
	_, ok := x.(*lib.Box[val])
	return fmt.Sprint(b.All(), ok, fmt.Sprintf("%T", b))
}

func u0002() string {
	b := lib.Box[val]{V: "d"}
	b.Add("e")
	return b.All()
}

func u0003() string {
	return lib.CallA(val("f")) + lib.CallA(&ptr{"g"})
}

func u0004() string {
	var n lib.Narrow = val("i")
	b := lib.NewBox[lib.Narrow](n)
	b.Add(&ptr{"j"})
	return b.All() + lib.CallA[lib.Narrow](n)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
}
