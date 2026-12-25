package main

import "fmt"

type T struct{ n int }

func (t *T) Get() int { return t.n }

func main() {
	t, e := &T{4}, error(nil)
	var o []func() (func() int, error)
	o = append(o, func() (func() int, error) { return t.Get, e })
	f, err := o[0]()
	fmt.Println(f(), err)
}
