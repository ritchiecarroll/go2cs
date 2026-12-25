package main

import (
	"fmt"
	"time"

	"tprobe/lib"
)

type Func func(int) int

func (h Func) Serve(v int) int { return h(v) }

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

func main() {
	fmt.Println(lib.Describe(time.Second), lib.Describe(own(2)), lib.Describe(time.Monday))
	d := lib.Pick(true, time.Second, time.Minute)
	fmt.Println(d+1, lib.Pick(false, own(1), own(2)))
	fmt.Println(lib.Join([]time.Month{1, 2}), lib.Variadic(time.Second, time.Hour), lib.Variadic([]time.Duration{1, 2}...))
	a, b, s := lib.Both(time.Second, time.Hour)
	fmt.Println(a.Seconds(), b.Hours(), s)
	fmt.Println(lib.Kind(time.Second), lib.Kind(own(1)))
	fmt.Println(lib.Run(Func(func(v int) int { return v + 1 }), 1), lib.Run(lib.HandlerFunc(func(v int) int { return v * 2 }), 4))
}
