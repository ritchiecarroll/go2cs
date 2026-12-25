package main

import "fmt"

type Opens []func() func() int
type T struct{ n int }

func (t *T) Get() int { return t.n }

func main() {
	t := &T{4}
	var o Opens
	o = append(o, func() func() int { return t.Get })
	o = append(o, func() func() int { return func() int { return 5 } })
	fmt.Println(o[0]()(), o[1]()())
}
