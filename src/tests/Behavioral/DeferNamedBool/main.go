// An untyped bool passed to a parameter of a defined bool type by a deferred or a spawned call.
package main

import "fmt"

type flag bool

type alias = bool

type name string

const on = true

const typed flag = true

type sw struct{}

func (sw) set(f flag)              { fmt.Println("set", f) }
func (*sw) many(v ...flag)         { fmt.Println("many", v) }
func (sw) two(f flag, b bool)      { fmt.Println("two", f, b) }
func (sw) al(a alias, s name)      { fmt.Println("al", a, s) }
func (sw) ptr(f *flag, g flag)     { fmt.Println("ptr", *f, g) }
func (sw) ret(f flag) (int, error) { fmt.Println("ret", f); return 0, nil }
func plain(f flag)                 { fmt.Println("plain", f) }
func gen[T ~bool](v T)             { fmt.Printf("%T %v\n", v, v) }

type gate struct{ f flag }

func (g *gate) set(f flag) { g.f = f; fmt.Println("gate", f) }

type setter interface{ set(f flag) }

func work(s string, n int, t flag) {
	x := sw{}
	var i setter = x
	f := t
	fn := x.set
	g := &gate{}
	defer g.set(false)
	defer g.set(n > 1)
	defer g.set(!on || n == 0)
	defer x.set(on)
	defer x.set(!on)
	defer x.set(typed)
	defer x.set(t)
	defer x.set(!t)
	defer x.set(s == "a" && n > 1)
	defer x.set(s == "a" || t)
	defer x.set((n < 0))
	defer x.many(true, false, t)
	defer x.many()
	defer x.two(true, n == 1)
	defer x.al(n == 1, "a"+"b"+"c")
	defer x.ptr(&f, n != 1)
	defer x.ret(false)
	defer i.set(true)
	defer fn(n == 3)
	defer plain(!(n > 3))
	defer gen[flag](true)
	defer gen(t)
	defer func(f flag, s name) { fmt.Println(f, s) }(n > 1, ("a" + ("b" + "c")))
	f = !f
}

func main() {
	labels()
	basics()
	work("a", 2, true)
	c := make(chan flag)
	go func(f flag) { c <- f }(1 < 2)
	fmt.Println(<-c)
	send := func(f flag) { c <- f }
	go send(false)
	fmt.Println(<-c)
}
