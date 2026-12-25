// An alias of another package's generic alias of an unnamed interface, at one type argument.
package main

import (
	"fmt"

	"ai2/lib"
)

type IntGetter = lib.Getter[int]

type intGet int

func (i intGet) Get() int { return int(i) }

func main() {
	var v any = intGet(3)
	switch x := v.(type) {
	case IntGetter:
		fmt.Println("getter", x.Get())
	default:
		fmt.Println("default")
	}
	g, ok := v.(IntGetter)
	fmt.Println(ok, g.Get())
}
