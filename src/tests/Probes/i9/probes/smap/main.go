package main

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"unique"
)

type Conn interface{ Close() error }
type Named interface{ Name() string }
type tcp struct{ id int }

func (c *tcp) Close() error { return nil }
func (c *tcp) Name() string { return "tcp" }

type addr struct{ host string }

func (a addr) Name() string { return a.host }

type holder struct{ c any }
type ints []int

func mk[S ~[]E, E any](n, c int) S { return make(S, n, c) }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

func count(m *sync.Map) (n int) {
	m.Range(func(k, v any) bool { n++; return true })
	return
}

func main() {
	c, d := &tcp{1}, &tcp{1}
	var i Conn = c
	var n Named = c
	try("ptr key", func() string {
		var m sync.Map
		m.Store(c, "alice")
		a, ok := m.Load(i)
		b, ok2 := m.Load(n)
		_, other := m.Load(d)
		l, loaded := m.LoadOrStore(i, "bob")
		m.Store(n, "carol")
		e, _ := m.Load(c)
		s := fmt.Sprint(a, ok, b, ok2, other, l, loaded, e, count(&m))
		m.Delete(i)
		return s + fmt.Sprint(" ", count(&m))
	})
	try("iface key", func() string {
		var m sync.Map
		m.Store(i, 1)
		a, ok := m.Load(c)
		b, ok2 := m.Load(n)
		p, was := m.Swap(n, 2)
		v, del := m.LoadAndDelete(c)
		return fmt.Sprint(a, ok, b, ok2, p, was, v, del, count(&m))
	})
	try("range delete", func() string {
		var m sync.Map
		for j := 0; j < 5; j++ {
			m.Store(&tcp{j}, j)
		}
		m.Range(func(k, v any) bool { m.Delete(k.(Conn)); return true })
		return fmt.Sprint(count(&m))
	})
	try("value key", func() string {
		var m sync.Map
		m.Store(addr{"h"}, 1)
		var nn Named = addr{"h"}
		a, ok := m.Load(nn)
		return fmt.Sprint(a, ok)
	})
	try("struct holding iface key", func() string {
		var m sync.Map
		m.Store(holder{c}, 1)
		a, ok := m.Load(holder{i})
		return fmt.Sprint(a, ok)
	})
	try("array holding iface key", func() string {
		var m sync.Map
		m.Store([2]any{c, 1}, 1)
		a, ok := m.Load([2]any{n, 1})
		return fmt.Sprint(a, ok)
	})
	try("cas value", func() string {
		var m sync.Map
		m.Store("k", c)
		x := m.CompareAndSwap("k", i, d)
		y := m.CompareAndSwap("k", i, c)
		z := m.CompareAndDelete("k", d)
		return fmt.Sprint(x, y, z, count(&m))
	})
	try("cas value iface stored", func() string {
		var m sync.Map
		m.Store("k", i)
		return fmt.Sprint(m.CompareAndDelete("k", n), count(&m))
	})
	try("nil key value", func() string {
		var m sync.Map
		m.Store(nil, i)
		return fmt.Sprint(m.CompareAndSwap(nil, c, nil), m.CompareAndSwap(nil, nil, 1), m.CompareAndDelete(nil, 1), count(&m))
	})
	try("nil ptr key", func() string {
		var m sync.Map
		var np *tcp
		m.Store(np, 1)
		a, ok := m.Load(Conn(np))
		_, isnil := m.Load(nil)
		return fmt.Sprint(a, ok, isnil)
	})
	try("nan key", func() string {
		var m sync.Map
		m.Store(math.NaN(), 1)
		m.Store(math.NaN(), 2)
		_, ok := m.Load(math.NaN())
		m.Delete(math.NaN())
		return fmt.Sprint(ok, count(&m))
	})
	try("nan value", func() string {
		var m sync.Map
		m.Store("k", math.NaN())
		return fmt.Sprint(m.CompareAndSwap("k", math.NaN(), 1), m.CompareAndDelete("k", math.NaN()))
	})
	try("one boxed nan", func() string {
		var m sync.Map
		k := any(math.NaN())
		m.Store(k, 1)
		_, ok := m.Load(k)
		pm := map[any]int{k: 1}
		_, pok := pm[k]
		hk := any(struct{ f float64 }{math.NaN()})
		m.Store(hk, 1)
		_, hok := m.Load(hk)
		m.Store("v", k)
		return fmt.Sprint(ok, pok, hok, m.CompareAndSwap("v", k, 1), count(&m))
	})
	try("negative zero key", func() string {
		var m sync.Map
		m.Store(0.0, 1)
		a, ok := m.Load(math.Copysign(0, -1))
		return fmt.Sprint(a, ok)
	})
	try("key types differ", func() string {
		var m sync.Map
		m.Store(1, "int")
		_, a := m.Load(int64(1))
		_, b := m.Load(uint8(1))
		return fmt.Sprint(a, b)
	})
	for _, op := range []string{"Store", "Load", "Delete", "LoadOrStore", "CompareAndSwap"} {
		try("unhashable "+op, func() string {
			var m sync.Map
			switch op {
			case "Store":
				m.Store([]int{1}, 1)
			case "Load":
				m.Load([]int{1})
			case "Delete":
				m.Delete(map[string]int{})
			case "LoadOrStore":
				m.LoadOrStore(func() {}, 1)
			case "CompareAndSwap":
				m.CompareAndSwap([]int{1}, 1, 2)
			}
			return "no panic"
		})
	}
	try("unhashable inside struct", func() string { var m sync.Map; m.Store(holder{[]int{1}}, 1); return "no panic" })
	try("cas old uncomparable same type", func() string { var m sync.Map; m.Store("k", []int{1}); return fmt.Sprint(m.CompareAndSwap("k", []int{1}, 2)) })
	try("cas old uncomparable other type", func() string { var m sync.Map; m.Store("k", 1); return fmt.Sprint(m.CompareAndSwap("k", []int{1}, 2)) })
	try("cad old uncomparable other type", func() string { var m sync.Map; m.Store("k", 1); return fmt.Sprint(m.CompareAndDelete("k", []int{1})) })
	try("cas old comparable, stored slice", func() string { var m sync.Map; m.Store("k", []int{1}); return fmt.Sprint(m.CompareAndSwap("k", 1, 2)) })
	try("unique", func() string {
		a, b, e := unique.Make[any](c), unique.Make[any](i), unique.Make[any](n)
		f, g := unique.Make[Named](c), unique.Make[Named](i.(Named))
		return fmt.Sprint(a == b, a == e, a == unique.Make[any](d), f == g)
	})
	try("atomic.Value", func() string {
		var v atomic.Value
		v.Store(c)
		return fmt.Sprint(v.CompareAndSwap(i, d), v.CompareAndSwap(c, c), v.Load() == any(n))
	})
	try("compares", func() string {
		return fmt.Sprint(any(c) == any(i), any(i) == any(n), [2]any{c, 1} == [2]any{i, 1}, holder{c} == holder{n}, [1]Conn{c} == [1]Conn{i})
	})
	try("plain map", func() string {
		m := map[any]int{c: 1}
		m2 := map[holder]int{{c}: 1}
		m3 := map[[1]any]int{{c}: 1}
		return fmt.Sprint(m[i], m[n], m2[holder{i}], m3[[1]any{n}])
	})
	type E struct{}
	ln, bad := 5, []int{3, 0, -1, 5, 6}
	for _, cp := range bad {
		try(fmt.Sprintf("make int %d %d", ln, cp), func() string { s := make([]int, ln, cp); return fmt.Sprint(len(s), cap(s)) })
		try(fmt.Sprintf("make empty %d %d", ln, cp), func() string { s := make([]E, ln, cp); return fmt.Sprint(len(s), cap(s)) })
	}
	try("make string 2 1", func() string { l, c := 2, 1; s := make([]string, l, c); return fmt.Sprint(len(s), cap(s)) })
	try("make array 2 1", func() string { l, c := 2, 1; s := make([][2]int, l, c); return fmt.Sprint(len(s), cap(s)) })
	try("make -1 -1", func() string { l := -1; s := make([]int, l, l); return fmt.Sprint(len(s)) })
	try("make -1 2", func() string { l := -1; s := make([]int, l, 2); return fmt.Sprint(len(s)) })
	try("make 0 0", func() string { l := 0; s := make([]int, l, l); return fmt.Sprint(len(s), cap(s), s == nil) })
	try("make int8 cap -1", func() string { l, c := 0, int8(-1); s := make([]int, l, c); return fmt.Sprint(len(s), cap(s)) })
	try("append make", func() string { l, c := 3, 1; s := append([]int{1}, make([]int, l, c)...); return fmt.Sprint(len(s)) })
	try("make named 5 3", func() string { l, c := 5, 3; s := make(ints, l, c); return fmt.Sprint(len(s), cap(s)) })
	try("make named 5 -1", func() string { l, c := 5, -1; s := make(ints, l, c); return fmt.Sprint(len(s), cap(s)) })
	try("make generic 5 3", func() string { s := mk[ints](5, 3); return fmt.Sprint(len(s), cap(s)) })
	try("make generic 5 -1", func() string { s := mk[[]string](5, -1); return fmt.Sprint(len(s), cap(s)) })
	try("make generic 0 -1", func() string { s := mk[[]string](0, -1); return fmt.Sprint(len(s), cap(s)) })
	try("make generic 2 4", func() string { s := mk[ints](2, 4); return fmt.Sprint(len(s), cap(s)) })
	try("make array 2 -1", func() string { l, c := 2, -1; s := make([][2]int, l, c); return fmt.Sprint(len(s), cap(s)) })
	try("make chan -1", func() string { l := -1; ch := make(chan int, l); return fmt.Sprint(cap(ch)) })
	try("make map -1", func() string { l := -1; m := make(map[int]int, l); return fmt.Sprint(len(m)) })
}
