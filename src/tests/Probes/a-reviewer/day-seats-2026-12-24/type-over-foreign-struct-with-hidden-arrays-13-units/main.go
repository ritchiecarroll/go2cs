// A type written over another package's struct that this package cannot look into: with arrays and no exported field,
// with one exported field, with no arrays, nested, generic; and what a program does with such a value.
package main

import (
	"fmt"

	"fw524/lib"
)

type Key lib.Sealed
type Key2 Key
type MKey lib.Mixed
type PKey lib.Plain
type NKey lib.Nested
type GKey lib.Gen[int16]
type OKey lib.OfArr

func (k *Key) Set(b byte) { (*lib.Sealed)(k).Fill(b) }
func (k Key) Sum() int    { return lib.Sealed(k).Sum() }

type holder struct {
	name string
	k    Key
	ks   [2]Key
	p    *Key
}

type summer interface{ Sum() int }

func zero[T any]() (z T) { return }
func keep[T any](x, y T) []T {
	o := x
	x = y
	return []T{o, x}
}
func sumOf(k Key) int {
	k.Set(9)
	return k.Sum()
}

func run(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	f()
}

func main() {
	run("01 the zero value and a write through the pointer", func() {
		var k Key
		z := k.Sum()
		(*lib.Sealed)(&k).Poke(2, 7)
		k.Set(3)
		(*lib.Sealed)(&k).Poke(0, 1)
		fmt.Println("01 the zero value and a write through the pointer |", z, k.Sum(), lib.Sealed(k).Seed(), k)
	})
	run("02 a copy is a copy", func() {
		k := Key(lib.NewSealed(5))
		c := k
		k.Set(1)
		d := k
		(*lib.Sealed)(&d).Poke(3, 200)
		fmt.Println("02 a copy is a copy |", k.Sum(), c.Sum(), d.Sum(), c, k == c, k == d, c == Key(lib.NewSealed(5)))
	})
	run("03 an assignment replaces the value", func() {
		a, b := Key(lib.NewSealed(1)), Key(lib.NewSealed(2))
		saved := a
		a = b
		b.Set(8)
		a, b = b, a
		fmt.Println("03 an assignment replaces the value |", saved.Sum(), a.Sum(), b.Sum())
	})
	run("04 conversions both ways", func() {
		s := lib.NewSealed(4)
		k := Key(s)
		s.Fill(9)
		back := lib.Sealed(k)
		k.Set(2)
		k2 := Key2(k)
		k.Set(6)
		fmt.Println("04 conversions both ways |", s.Sum(), k.Sum(), back.Sum(), Key(k2).Sum(), (*lib.Sealed)(&k).Equal(&back), lib.Sealed(k2).Seed())
	})
	run("05 a slice, an array, a map", func() {
		s := make([]Key, 2)
		s[1].Set(4)
		s = append(s, s[1], Key(lib.NewSealed(7)))
		s[1].Set(5)
		arr := [2]Key{s[2], s[3]}
		arr2 := arr
		arr[0].Set(1)
		m := map[string]Key{"a": s[1]}
		v := m["a"]
		v.Set(2)
		miss := m["none"]
		mk := map[Key]string{s[1]: "five", arr2[0]: "four"}
		fmt.Println("05 a slice, an array, a map |", s[0].Sum(), s[1].Sum(), s[2].Sum(), s[3].Sum(), arr[0].Sum(), arr2[0].Sum(), m["a"].Sum(), v.Sum(), miss.Sum(), mk[v], mk[m["a"]], mk[s[2]], len(mk))
	})
	run("06 a field, a pointer, new", func() {
		var h holder
		h.k.Set(3)
		h.ks[1] = h.k
		h.p = &h.ks[0]
		h.p.Set(4)
		g := h
		g.k.Set(5)
		g.p.Set(6)
		n := new(Key)
		n.Set(7)
		*n = h.k
		fmt.Println("06 a field, a pointer, new |", h.k.Sum(), h.ks[0].Sum(), h.ks[1].Sum(), g.k.Sum(), g.ks[0].Sum(), n.Sum(), h.p == g.p)
	})
	run("07 by value into a function, an interface, a type switch", func() {
		k := Key(lib.NewSealed(2))
		r := sumOf(k)
		var i any = k
		k.Set(1)
		var s summer = k
		_, isSealed := i.(lib.Sealed)
		j, isKey := i.(Key)
		fmt.Println("07 by value into a function, an interface, a type switch |", r, k.Sum(), s.Sum(), isSealed, isKey, j.Sum(), i == any(Key(lib.NewSealed(2))), fmt.Sprintf("%T %v", i, i))
	})
	run("08 generic code, a channel, a closure", func() {
		z := zero[Key]()
		ks := keep(Key(lib.NewSealed(1)), Key(lib.NewSealed(2)))
		c := make(chan Key, 1)
		k := Key(lib.NewSealed(3))
		c <- k
		k.Set(1)
		got := <-c
		f := func() int { k.Set(2); return k.Sum() }
		fmt.Println("08 generic code, a channel, a closure |", z.Sum(), ks[0].Sum(), ks[1].Sum(), got.Sum(), f(), k.Sum())
	})
	run("09 one exported field beside the hidden one", func() {
		var m MKey
		m.Pub[0] = 5
		(*lib.Mixed)(&m).Bump()
		c := m
		c.Pub[1] = 9
		(*lib.Mixed)(&c).Bump()
		n := MKey(lib.NewMixed(3))
		fmt.Println("09 one exported field beside the hidden one |", m, c, lib.Mixed(m).Priv(), lib.Mixed(c).Priv(), n, m == c)
	})
	run("10 no arrays and no exported field", func() {
		var p PKey
		(*lib.Plain)(&p).Inc()
		c := p
		(*lib.Plain)(&c).Inc()
		q := PKey(lib.NewPlain(7))
		fmt.Println("10 no arrays and no exported field |", lib.Plain(p).N(), lib.Plain(p).Text(), lib.Plain(c).N(), lib.Plain(c).Text(), q, p == c)
	})
	run("11 the array one struct further in", func() {
		var n NKey
		(*lib.Nested)(&n).Set(1, 5)
		c := n
		(*lib.Nested)(&c).Set(2, 6)
		q := NKey(lib.NewNested(3))
		saved := q
		q = c
		(*lib.Nested)(&c).Set(0, 9)
		fmt.Println("11 the array one struct further in |", lib.Nested(n).Get(), lib.Nested(c).Get(), lib.Nested(q).Get(), lib.Nested(saved).Get(), n == c)
	})
	run("12 over a generic struct", func() {
		var g GKey
		(*lib.Gen[int16])(&g).Put(1, 5)
		c := g
		(*lib.Gen[int16])(&c).Put(0, 6)
		q := GKey(lib.NewGen[int16](1, 2))
		fmt.Println("12 over a generic struct |", lib.Gen[int16](g).All(), lib.Gen[int16](c).All(), lib.Gen[int16](q).All(), lib.Gen[int16](c).Count(), g == c)
	})
	run("13 a named array inside", func() {
		var o OKey
		(*lib.OfArr)(&o).Set(5)
		c := o
		(*lib.OfArr)(&c).Set(6)
		q := OKey(lib.NewOfArr(3))
		a1, b1, c1 := lib.OfArr(o).Show()
		a2, b2, c2 := lib.OfArr(c).Show()
		a3, b3, c3 := lib.OfArr(q).Show()
		fmt.Println("13 a named array inside |", a1, b1, c1, a2, b2, c2, a3, b3, c3, o == c)
	})
}
