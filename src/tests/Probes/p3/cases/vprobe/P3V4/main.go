// Review probe: equality and map keys through the interface form, a type parameter handed on, bodies that can tell an
// interface from the value, and another package's generic kept as a value.
package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	"go2cs/P3V4/lib"
	"go2cs/P3V4/mid"
	"go2cs/P3V4/util"
)

type holder struct {
	f func(time.Duration) string
}

func equal() {
	nan := mid.G(math.NaN())
	negZero := mid.G(math.Copysign(0, -1))
	fmt.Println("01", lib.Eq(mid.G(1), mid.G(1)), lib.Eq(nan, nan), lib.Eq(mid.G(0), negZero))
	fmt.Println("02", lib.Eq(mid.Arr{1, 2}, mid.Arr{1, 2}), lib.Eq(mid.Arr{1, 2}, mid.Arr{2, 1}))
	s := mid.St{N: 1, Tags: [2]string{"a", "b"}}
	t := s
	t.Tags[1] = "c"
	fmt.Println("03", lib.Eq(s, s), lib.Eq(s, t), lib.Eq(s, mid.St{N: 1, Tags: [2]string{"a", "b"}}))
	fmt.Println("04", lib.Set(nan, nan, mid.G(1), mid.G(1)), lib.Set(mid.G(0), negZero), lib.Set(mid.Arr{1, 2}, mid.Arr{1, 2}, mid.Arr{2, 1}), lib.Set(s, t, s))
	fmt.Println("05", lib.Uniq(time.Second, time.Minute, time.Second), lib.Uniq(nan, nan, mid.G(2), mid.G(2)), lib.Uniq(s, t, s))
}

func handed() {
	fmt.Println("00", slices.Contains([]int{1}, 1), util.Same(1, 1))
	fmt.Println("06", lib.SameOwn(time.Second, time.Second), lib.SameOwn(time.Second, time.Minute))
	fmt.Println("07", lib.IdentOwn(time.Second)+1)
	fmt.Println("08", lib.TypeOwn(time.Second))
	fmt.Println("09", lib.SameUtil(time.Second, time.Second), lib.SameUtil(time.Second, time.Minute))
	fmt.Println("10", lib.IdentUtil(time.Second)+1)
	fmt.Println("11", lib.TypeUtil(time.Second))
}

func bodies() {
	fmt.Println("14", lib.Pad(time.Second, time.Minute))
	fmt.Println("15", lib.Pad3(time.Second))
	fmt.Println("18", lib.Other(time.Second), lib.Other(time.March))
	fmt.Println("19", lib.Verbs(time.Second), lib.Verbs(time.March))
	fmt.Println("20", lib.Refl(time.Second), lib.Refl(time.March))
	fmt.Println("21", lib.Sw(time.Second), lib.Sw(time.March))
}

func values() {
	f := lib.Show[time.Duration]
	g := mid.ShowDur
	h := mid.Shower()
	fmt.Printf("22 %T %T %T %v %v\n", f, g, h, f != nil, g == nil)
	fmt.Println("23", f(time.Second), g(time.Minute), h(time.Hour), mid.ApplyDur(lib.Show[time.Duration], time.Millisecond))
	fs := map[string]func(time.Duration) string{"a": lib.Show[time.Duration], "b": mid.ShowDur}
	hd := holder{f: lib.Show[time.Duration]}
	fmt.Println("24", fs["a"](1), fs["b"](2), hd.f(3), fs["c"] == nil)
	all := lib.All[time.Duration]
	fmt.Printf("25 %v %d %T %v\n", all(1, 2), len(all()), all, mid.AllDur()(3))
	two := lib.Two[time.Duration]
	a, text := two(1, 2)
	fmt.Println("26", a, text)
	func() {
		defer fmt.Println("27", lib.Show[time.Month](time.March))
		defer func(show func(time.Month) string) { fmt.Println("28", show(time.May)) }(lib.Show[time.Month])
	}()
	label := lib.Box[time.Duration].Label
	put := (*lib.Box[time.Duration]).Put
	b := &lib.Box[time.Duration]{}
	put(b, time.Hour)
	bound := b.Label
	b.Put(time.Minute)
	var labeled interface{ Label() string } = lib.Box[time.Duration]{V: 3}
	fmt.Printf("29 %v %v %v %v %T\n", label(lib.Box[time.Duration]{V: time.Second}), bound(), b.Label(), labeled.Label(), label)
}

func main() {
	equal()
	handed()
	bodies()
	values()
}
