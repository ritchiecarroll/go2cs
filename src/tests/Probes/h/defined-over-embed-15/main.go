package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

type defined base

type holder struct{ d defined }

func pick(d *defined) *defined { return d }

func main() {
	var d defined
	q := &(&d).inner
	q.Set(30)
	fmt.Println(d.v)
	(&d).inner.Set(31)
	fmt.Println(d.v)
	var h holder
	q2 := &(&h.d).inner
	q2.Set(32)
	fmt.Println(h.d.v)
	pick(&d).Set(33)
	fmt.Println(d.v)
	(*(&d)).Set(34)
	fmt.Println(d.v)
}
