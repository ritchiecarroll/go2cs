package main

import "fmt"

type Opens []func() (func() int, error)

func main() {
	n, e := 4, error(nil)
	var o Opens
	o = append(o, func() (func() int, error) { return func() int { return n }, e })
	f, err := o[0]()
	fmt.Println(f(), err)
}
