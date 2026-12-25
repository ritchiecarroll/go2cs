// Review probe: bodies of another package's generic that could tell an interface from the value, with value types of
// several kinds from a third package.
package main

import (
	"fmt"
	"math"
	"net/netip"
	"reflect"
	"time"

	"go2cs/P3V2/lib"
	"go2cs/P3V2/mid"
)

func equal() {
	nan := mid.F(math.NaN())
	fmt.Println("01", lib.Eq(mid.F(1), mid.F(1)), lib.Eq(nan, nan), lib.Eq(mid.F(0), mid.F(math.Copysign(0, -1))))
	fmt.Println("02", lib.Eq(mid.Arr{1, 2}, mid.Arr{1, 2}), lib.Eq(mid.Arr{1, 2}, mid.Arr{2, 1}), lib.Eq(mid.Str("a"), mid.Str("a")))
	s := mid.St{1, [2]string{"a", "b"}}
	t := s
	t.Tags[1] = "c"
	fmt.Println("03", lib.Eq(s, s), lib.Eq(s, t), lib.Eq(s, mid.St{1, [2]string{"a", "b"}}))
	now := time.Unix(1, 0)
	fmt.Println("04", lib.Eq(now, now), lib.Eq(now, now.UTC()), lib.Eq(time.Month(3), time.March))
	a1, a2 := netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("127.0.0.1")
	fmt.Println("05", lib.Eq(a1, a2), lib.Eq(a1, netip.MustParseAddr("::ffff:127.0.0.1")))
	fmt.Println("06", lib.SameVia(nan, nan), lib.SameVia(mid.Arr{1, 2}, mid.Arr{1, 2}))
}

func keys() {
	km := map[any]int{}
	km[lib.Key(mid.F(1.5))]++
	km[mid.KeyF()]++
	km[mid.F(1.5)]++
	km[lib.Key(mid.Arr{1, 2})]++
	km[mid.KeyArr()]++
	km[mid.Arr{1, 2}]++
	km[lib.Key(mid.St{1, [2]string{"a", "b"}})]++
	km[mid.KeySt()]++
	km[mid.Pass(mid.St{1, [2]string{"a", "b"}})]++
	km[lib.Key(time.Month(3))]++
	km[mid.Pass(time.March)]++
	km[time.March]++
	fmt.Println("07", len(km), km[mid.F(1.5)], km[mid.Arr{1, 2}], km[mid.St{1, [2]string{"a", "b"}}], km[time.March])
	k := lib.Key(mid.Arr{1, 2})
	arr, isArr := k.(mid.Arr)
	arr[0] = 7
	fmt.Printf("08 %v %v %v %T %T\n", arr, isArr, k, k, mid.KeySt())
	fmt.Println("09", lib.ZeroVia(mid.Arr{1, 2}), mid.Zero(mid.F(2)) == any(mid.F(0)))
	fmt.Println("10", lib.TypeVia(mid.Arr{1, 2}))
	fmt.Println("11", lib.IdentVia(mid.Arr{1, 2})[1])
	fmt.Println("12", lib.Size(time.Second), lib.Size(mid.Arr{1, 2}), lib.Size(mid.Str("x")), lib.Size(time.Month(1)))
	fmt.Println("13", lib.Kind(time.Second), lib.Kind(mid.Arr{1, 2}), lib.Kind(mid.F(1)))
}

func slicesOf() {
	fmt.Println("14", lib.Contains(mid.Arr{1, 2}), lib.IndexVia(mid.F(2), 1, 2, 3))
	xs := []time.Duration{1, 2, 3}
	fmt.Println("15", lib.Rev(xs...), xs, lib.First(xs...), xs, lib.Rev(time.Hour, time.Minute))
	c := lib.Closure(mid.Arr{3, 4})
	d, isArr := c().(mid.Arr)
	fmt.Println("16", d, isArr, c() == any(mid.Arr{3, 4}))
	lib.Hold(time.Second)
	fmt.Println("17", lib.Last(), lib.Expr(mid.F(2)))
	fmt.Println("18", lib.Assert(time.Second, time.Minute), lib.Assert(time.Second, 1), lib.Assert(mid.F(1), mid.F(2)), lib.Assert(mid.F(1), 1.0))
	fmt.Println("19", lib.Case(mid.Arr{}, mid.Arr{1, 1}))
	fmt.Println("20", lib.Deferred(time.Second) == any(time.Second), lib.Go(mid.Arr{5, 6}) == any(mid.Arr{5, 6}), reflect.TypeOf(lib.Go(mid.F(1))))
	a, b, ne := lib.Pair(time.Second, time.Minute)
	fmt.Println("21", a+b, ne, lib.Printed(time.Second), lib.Printed(mid.F(2)))
	fmt.Println("22", lib.Both(time.Second), lib.BothKey(time.Second, time.Second) == any(time.Second), reflect.TypeOf(lib.BothKey(time.Second, time.Minute)))
}

func main() {
	equal()
	keys()
	slicesOf()
}
