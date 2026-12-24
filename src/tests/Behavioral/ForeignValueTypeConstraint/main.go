// Program ForeignValueTypeConstraint instantiates another package's generic functions and types with types C# cannot make
// implement their constraint: a number of a third package (time.Duration under fmt.Stringer) and func types, one of its
// own and one of the generic's package.
package main

import (
	"fmt"
	"time"

	"ForeignValueTypeConstraint/lib"
)

type Func func(int) int

func (h Func) Serve(v int) int { return h(v) }

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

func values() []time.Duration { return []time.Duration{3, 4} }

func deeper(f func(string) string) string { return f("x") }

func main() {
	fmt.Println(lib.Describe(time.Second), lib.Describe(own(2)), lib.Describe(time.Monday))
	d := lib.Pick(true, time.Second, time.Minute)
	fmt.Println(d+1, lib.Pick(false, own(1), own(2)))
	fmt.Println(lib.Join([]time.Month{1, 2}), lib.Variadic(time.Second, time.Hour), lib.Variadic([]time.Duration{1, 2}...))
	a, b, s := lib.Both(time.Second, time.Hour)
	fmt.Println(a.Seconds(), b.Hours(), s)
	fmt.Println(lib.Kind(time.Second), lib.Kind(own(1)))
	fmt.Println(lib.Run(Func(func(v int) int { return v + 1 }), 1), lib.Run(lib.HandlerFunc(func(v int) int { return v * 2 }), 4))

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
	fmt.Println(lib.Zero[time.Duration](), lib.Zero[time.Month](), lib.Zero[own]())
	fmt.Println(lib.Assert[time.Duration](x), lib.Assert[time.Month](x), lib.Named(x) > 1, lib.Load(&x))
	c := make(chan time.Duration, 1)
	c <- x
	fmt.Println(lib.Receive(c), lib.Keys(map[time.Duration]int{time.Second: 2, time.Hour: 3}))
	fmt.Println(lib.SameUtil(time.Second, time.Minute), lib.SameUtil(x, x), lib.IdentUtil(x))
	fmt.Println(lib.Size(x), lib.Bits(x), lib.Data(x, 1), lib.SizeUtil(x), lib.Counted(x), lib.Size(own(1)))
	middle()
	handed()
	based()
}
