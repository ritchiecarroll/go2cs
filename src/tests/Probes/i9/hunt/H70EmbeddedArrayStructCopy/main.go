package main

import "fmt"

type Base struct{ Arr [3]int }
type Derived struct {
	Base
	Name string
}

func (b Base) First() int { return b.Arr[0] }
func (b Base) Mutate() Base {
	b.Arr[0] = 100
	return b
}

func main() {
	d := Derived{Base{[3]int{1, 2, 3}}, "d"}
	e := d
	e.Arr[0] = 9
	fmt.Println(d, e)
	m := d.Mutate()
	fmt.Println(d.First(), m.First())
	b := d.Base
	b.Arr[2] = 0
	fmt.Println(d.Arr, b.Arr)
	f := d.First
	d.Arr[0] = 42
	fmt.Println(f(), d.First())
}
