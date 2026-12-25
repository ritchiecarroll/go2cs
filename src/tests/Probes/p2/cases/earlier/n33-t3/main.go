package main

import (
	"fmt"
	"time"

	"t3probe/lib"
)

type Func func(int) int

func (h Func) Serve(v int) int { return h(v) }

func values() []time.Duration { return []time.Duration{3, 4} }

func deeper(f func(string) string) string { return f("x") }

func main() {
	var set lib.Set[time.Duration]
	set.Add(time.Second)
	set.Add(time.Second)
	fmt.Println(set.Len())
	fmt.Println(lib.Describe[time.Duration](5), lib.Variadic(values()...), lib.Variadic[time.Duration]())
	fmt.Println(deeper(func(s string) string { return s + lib.Describe(time.Duration(len(s))) }))
	x, _, _ := lib.Both(time.Second, time.Hour)
	lib.Describe(x)
	_ = lib.Describe(lib.Pick(true, x, x))
	if s := lib.Describe(x); s != "" {
		fmt.Println(s)
	}
	defer lib.Describe(x)
	go lib.Describe(x)
	fmt.Println(lib.Describe(&x))
}
