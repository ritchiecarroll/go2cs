package main

import "fmt"

type Opens []func() (func() int, error)
type T struct{ n int }

func (t *T) Get() int { return t.n }

func main() {
	t := &T{4}
	var o Opens
	o = append(o, func() (func() int, error) { return t.Get, nil })
	f, err := o[0]()
	fmt.Println(f(), err)
}
