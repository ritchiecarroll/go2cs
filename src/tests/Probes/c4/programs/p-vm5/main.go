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
	t := T{4}
	g.n = 3
	var o Opens
	_ = t
	o = append(o, func() (func() int, error) { return (func() int)(t.Get), none })
	for _, f := range o {
		r, err := f()
		fmt.Println(r(), err)
	}
}
