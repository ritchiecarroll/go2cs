package main

import "fmt"

type c struct{ n int }

func (x *c) Get() int  { return x.n }
func (x *c) Set(v int) { fmt.Println("void", v, x.n) }

type b struct{ c }
type a struct{ *b }
type ppv struct{ *a }

type outer struct{ *c }

func direct(o *c, other *c) {
	defer o.Get()
	o = other
}

func main() {
	o := ppv{&a{&b{c{1}}}}
	defer o.Get()
	defer o.Set(77)
	po := &outer{&c{1}}
	f := po.Get
	po.c = &c{2}
	fmt.Println(f())
	direct(&c{1}, &c{2})
}

func stable(o *c) { defer o.Get() }

func init() { stable(&c{3}) }
