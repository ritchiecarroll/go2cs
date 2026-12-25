// Review probe: the same instantiation of another package's generic made in two packages, then compared, stored,
// asserted and used as a map key.
package main

import (
	"fmt"
	"time"

	"go2cs/P3V1/lib"
	"go2cs/P3V1/mid"
)

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

func boxes() {
	b := lib.Wrap(time.Second)
	fmt.Println("01", b == mid.Box(), any(b) == mid.BoxAny(), any(b) == mid.WrapAny(), any(b) == lib.WrapAny(time.Second))
	fmt.Println("02", any(b) == mid.Generic(time.Second), b == mid.GenericBox(time.Second), b.Label(), mid.Box().Label())
	_, ok1 := mid.BoxAny().(lib.Box[time.Duration])
	_, ok2 := mid.WrapAny().(lib.Box[time.Duration])
	_, ok3 := mid.Generic(time.Second).(lib.Box[time.Duration])
	_, ok4 := mid.LevelBoxAny().(lib.Box[mid.Level])
	_, ok5 := mid.BoxAny().(lib.Box[mid.Level])
	_, ok6 := lib.WrapAny(own(1)).(lib.Box[own])
	_, ok7 := mid.Generic(own(1)).(lib.Box[own])
	fmt.Println("03", ok1, ok2, ok3, ok4, ok5, ok6, ok7)
	fmt.Printf("04 %T %T %T %T\n", b, mid.BoxAny(), mid.Generic(mid.Level(1)), mid.Generic(own(2)))
	m := map[any]string{b: "main"}
	m[mid.BoxAny()] = "mid"
	m[mid.WrapAny()] = "wrap"
	m[mid.LevelBoxAny()] = "level"
	m[lib.WrapAny(mid.Level(1))] = "level2"
	fmt.Println("05", len(m), m[b], m[lib.Wrap(mid.Level(1))])
	mk := map[lib.Box[time.Duration]]int{b: 1}
	mk[mid.Box()]++
	mk[mid.GenericBox(time.Second)]++
	fmt.Println("06", len(mk), mk[b], mid.LevelBox() == lib.Wrap(mid.Level(1)), mid.LevelBox().V)
}

func keys() {
	km := map[any]int{}
	km[lib.Key(time.Second)]++
	km[mid.Key()]++
	km[time.Second]++
	km[mid.GenericKey(time.Second)]++
	km[lib.Key(mid.Level(1))]++
	km[mid.LevelKey()]++
	km[mid.Level(1)]++
	km[lib.Key(own(1))]++
	km[own(1)]++
	fmt.Println("07", len(km), km[time.Second], km[mid.Level(1)], km[own(1)])
	s := lib.NewSet(time.Second)
	_, isSet := mid.SetAny().(*lib.Set[time.Duration])
	fmt.Println("08", s.Has(time.Second), s.Has(time.Minute), mid.Set().Has(time.Second), isSet)
	fmt.Printf("09 %T %T\n", s, mid.SetAny())
	fmt.Println("10", lib.Eq(time.Second, time.Second), lib.Eq(time.Second, time.Minute), lib.Eq(mid.Level(1), mid.Level(1)), lib.Eq(own(1), own(2)))
	fmt.Println("11", lib.Cmp(time.Second, time.Second), lib.Cmp(time.Second, time.Duration(5)), lib.Cmp(mid.Level(1), mid.Level(1)), lib.Cmp(mid.Level(1), 1))
	k, n := lib.First(time.Second, time.Minute, time.Second)
	fmt.Println("12", k == time.Second, n, lib.Lit(time.Second), lib.Lit(mid.Level(2)))
}

func stored() {
	lib.Store(time.Second)
	d, ok := lib.Stored.(time.Duration)
	fmt.Println("13", d, ok, lib.Stored == fmt.Stringer(time.Second), lib.Stored)
	mid.Store()
	d, ok = lib.Stored.(time.Duration)
	_, isLevel := lib.Stored.(mid.Level)
	fmt.Println("14", d, ok, isLevel)
	lib.Keep(time.Second)
	n := mid.Keep()
	fmt.Println("15", n, lib.Kept[0] == any(time.Second), lib.Kept[1] == any(time.Minute), lib.Kept[2] == any(mid.Level(3)))
	fmt.Printf("16 %T %T %v\n", lib.Kept[0], lib.Kept[2], lib.Kept)
	v := lib.AsAny(time.Second)
	dd, isDur := v.(time.Duration)
	fmt.Printf("17 %v %v %v %T\n", dd, isDur, v == any(time.Second), v)
	fmt.Println("18", lib.Pass(time.Second) == time.Second, lib.Pass(mid.Level(4)) == 4, lib.Pass(own(5))+1)
}

func containers() {
	xs := []time.Duration{1, 2}
	top := lib.Swap(xs)
	h := lib.Head(xs)
	h[0] = 9
	fmt.Println("19", top, xs, len(h), cap(h))
	_, isSlice := mid.SliceAny().([]time.Duration)
	fmt.Printf("20 %v %v %T\n", lib.Slice(time.Second, time.Minute)[1] == mid.Slice()[1], isSlice, mid.SliceAny())
	mp := lib.Map(time.Second, time.Minute)
	_, isMap := mid.MapAny().(map[time.Duration]string)
	fmt.Printf("21 %v %v %v %T\n", mp[time.Second], mid.Map()[time.Second], isMap, mid.MapAny())
	c := lib.Chan(time.Second)
	f := lib.Fn(time.Second)
	g, isFn := mid.Fn().(func() time.Duration)
	fmt.Printf("22 %v %T %v %T %v\n", <-c == time.Second, c, f() == time.Second, f, isFn && g() == time.Second)
	p := lib.Ptr(time.Second)
	*p += time.Second
	fmt.Printf("23 %v %T %v %v\n", *p, p, *mid.Ptr(), lib.Method(time.Minute)())
	fmt.Println("24", lib.Type(time.Second), lib.Type(mid.Level(1)), lib.Type(own(1)))
	fmt.Println("25", lib.Zero[time.Duration](), lib.Zero[mid.Level](), lib.Zero[own]())
	fmt.Println("26", lib.Switch(time.Second), lib.Switch(mid.Level(1)), lib.Switch(own(1)))
}

func main() {
	boxes()
	keys()
	stored()
	containers()
}
