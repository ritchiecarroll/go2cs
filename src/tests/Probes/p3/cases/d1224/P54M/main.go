// Generic types that are no struct, with type parameters named like C# keywords.
package main

import "fmt"

type conv[in, out any] func(in) out
type objs[object any] []object
type table[params comparable, ref any] map[params]ref
type pipe[event any] chan event
type getter[out any] interface{ Get() out }
type five struct{}

func (five) Get() int { return 5 }

func main() {
	var c conv[int, string] = func(i int) string { return fmt.Sprint(i + 1) }
	o := objs[string]{"a", "b"}
	t := table[string, int]{"k": 1}
	p := make(pipe[int], 1)
	p <- 3
	var g getter[int] = five{}
	fmt.Println(c(1), o, len(o), t["k"], <-p, g.Get())
	fmt.Printf("%T %T %T %T\n", c, o, t, p)
}
