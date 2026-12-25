package main

import (
	"fmt"
	"net/netip"
	"reflect"
	"sort"
	"time"

	"genx/lib"
	"genx/mid"
)

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

func show(id int, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%02d PANIC %v\n", id, e)
		}
	}()
	fmt.Printf("%02d %s\n", id, f())
}

func main() {
	show(1, func() string {
		b := mid.DurBox(3 * time.Second)
		var c lib.Named[time.Duration] = b
		c.Set(5 * time.Second)
		return fmt.Sprint(b.Label(), c.Label(), mid.DurLabel(c), mid.DurLabel(lib.Make(time.Minute)), b == lib.Make(3*time.Second), c == b)
	})
	show(2, func() string {
		x := mid.AnyDur(time.Second)
		var y any = lib.Make(time.Second)
		_, ok := x.(lib.Named[time.Duration])
		return fmt.Sprint(ok, x == y, mid.IsDurBox(y), mid.IsDurBox(x), map[any]int{x: 1}[y], reflect.TypeOf(x) == reflect.TypeOf(y))
	})
	show(3, func() string {
		x := mid.AnyDur(time.Second)
		var y any = lib.Make(time.Second)
		return fmt.Sprintf("%T %T %v %+v", x, y, x, y)
	})
	show(4, func() string {
		f := mid.ShowDur
		r := f(2 * time.Second)
		f = lib.Show[time.Duration]
		return fmt.Sprint(r, f(2*time.Second), mid.ShowDur(time.Minute), mid.ShowLevel(2), lib.Show(mid.Level(1)), lib.Show(own(4)))
	})
	show(5, func() string {
		ds := []time.Duration{time.Second, time.Minute}
		return fmt.Sprint(mid.ShowAll(ds), lib.Join(ds), lib.Join([]mid.Level{0, 1, 2}), lib.Join([]own{1, 2}), lib.Join([]netip.Addr{netip.MustParseAddr("10.0.0.1")}))
	})
	show(6, func() string {
		p := mid.PtrBox(time.Second)
		var q *lib.Named[time.Duration] = p
		q.Set(time.Hour)
		return fmt.Sprint(p.Label(), q == p, mid.DurLabel(*p), mid.Describe(p), mid.Describe(*p))
	})
	show(7, func() string {
		a := mid.LevelBox(2)
		b := lib.Make(mid.Level(2))
		return fmt.Sprint(a == b, a.Label(), mid.Describe(a), mid.Describe(b), mid.Describe(lib.Make(own(1))), mid.Describe(own(3)), mid.Describe(time.Second))
	})
	show(8, func() string {
		ls := []lib.Labeled{mid.Labeled(time.Second), lib.Make(time.Millisecond), mid.LevelBox(1), lib.Make(own(9)), mid.AddrBox(netip.MustParseAddr("::1"))}
		out := ""
		for _, l := range ls {
			out += l.Label() + " "
		}
		_, isDur := ls[0].(lib.Named[time.Duration])
		_, isDur1 := ls[1].(lib.Named[time.Duration])
		return fmt.Sprint(out, isDur, isDur1, ls[0] == ls[1], ls[0] == lib.Labeled(lib.Make(time.Second)))
	})
	show(9, func() string {
		bs := []lib.Named[time.Duration]{mid.DurBox(time.Minute), lib.Make(time.Second), mid.DurBox(time.Hour)}
		sort.Slice(bs, func(i, j int) bool { return bs[i].V < bs[j].V })
		return fmt.Sprint(bs, mid.Apply(func(b lib.Named[time.Duration]) string { return "applied " + b.Label() }), mid.Apply(mid.DurLabel), mid.Apply(lib.Named[time.Duration].Label))
	})
	show(10, func() string {
		l := mid.DurList(time.Second, time.Minute)
		var m lib.List[time.Duration] = append(l, time.Hour)
		return fmt.Sprint(l.String(), m.String(), lib.Show(m), mid.Describe(l), mid.Describe(m), len(m))
	})
	show(11, func() string {
		s := mid.NewStack()
		s.Push(time.Second)
		mid.PushTwo(s)
		t := &lib.Stack[time.Duration]{}
		mid.PushTwo(t)
		t.Push(time.Minute)
		return fmt.Sprint(s.Len(), s.Top(), s.Dump(), t.Len(), t.Top(), t.Dump(), reflect.TypeOf(s) == reflect.TypeOf(t))
	})
	show(12, func() string {
		ch := make(chan lib.Named[time.Duration], 2)
		ch <- mid.DurBox(time.Second)
		ch <- lib.Make(time.Minute)
		a, b := <-ch, <-ch
		m := map[lib.Named[time.Duration]]string{a: "a", b: "b"}
		return fmt.Sprint(a.Label(), b.Label(), m[mid.DurBox(time.Minute)], m[lib.Make(time.Second)], len(m))
	})
	show(13, func() string {
		rs := lib.Map([]time.Duration{time.Second, time.Minute}, mid.DurBox)
		ls := lib.Map([]mid.Level{1}, func(l mid.Level) string { return rs[0].Label() + l.String() })
		ns := lib.Map([]mid.Level{0, 2}, lib.Make[mid.Level])
		return fmt.Sprint(rs, ls, ns, lib.Map([]own{1}, func(o own) lib.Named[own] { return lib.Make(o) }))
	})
	show(14, func() string {
		return fmt.Sprintf("%T|%T|%T|%T|%T", mid.LevelBox(1), mid.AddrBox(netip.Addr{}), mid.PtrBox(0), mid.DurList(), mid.NewStack())
	})
}
