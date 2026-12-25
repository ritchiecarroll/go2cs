package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }
func (i inner) Get() int   { return i.v }

type base struct{ inner }

type defined base

type holder struct{ d defined }

func run(h *holder) {
	(&h.d).Set(21)
	fmt.Println(h.d.v, (&h.d).Get())
}

func main() {
	var d defined
	(&d).Set(8)
	fmt.Println((&d).Get())
	func() {
		defer (&d).Set(19)
	}()
	fmt.Println(d.v)

	var h holder
	(&h.d).Set(20)
	fmt.Println(h.d.v)
	run(&h)

	arr := [2]defined{}
	(&arr[1]).Set(22)
	fmt.Println(arr[1].v)

	var b base
	(&b).Set(23)
	fmt.Println((&b).Get())
}
