package main

import "fmt"

type Open func() (func() int, error)
type Opens []Open

func main() {
	n, err := 4, error(nil)
	var o Opens
	o = append(o, func() (func() int, error) { return func() int { return n }, err })
	f, e := o[0]()
	fmt.Println(f(), e)
}
