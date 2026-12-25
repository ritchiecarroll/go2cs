package main

import "fmt"

type Opens []func() (func() int, error)
type T struct{ n int }

func (t *T) Get() int { return t.n }
func (t T) Val() int  { return t.n + 1 }

type I interface{ Get() int }

func plain() int { return 9 }

var g T
var none error

func main() {
	p := &T{4}
	var o Opens
	o = append(o, func() (func() int, error) { return p.Val, none })
	var o2 []func() func() int
	type Q []func() func() int
	var q Q
	q = append(q, func() func() int { return g.Get })
	o2 = append(o2, q...)
	fmt.Println(o2[0]()())
	for _, f := range o {
		r, err := f()
		fmt.Println(r(), err)
	}
}
