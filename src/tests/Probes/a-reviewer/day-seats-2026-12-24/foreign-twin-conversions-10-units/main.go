// Conversions between struct types of one name in three packages.
package main

import (
	"fmt"

	"fn4/lib"
	"fn4/mid"
)

type Key struct {
	Code int
	Text string
}

func (k Key) Who() string { return "main.Key" }

type Other struct {
	Code int
	Text string
}

type MyKey Key
type LibKey lib.Key

func (k LibKey) Who() string { return "main.LibKey" }

type Mouse struct{ X, Y int }
type Wheel Mouse

func (w Wheel) Who() string { return "main.Wheel" }

type Num int
type Name string
type file struct{ Path string }
type File file

type Pair[A, B any] struct {
	First  A
	Second B
}

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string {
	k := Key{1, "a"}
	lk := lib.Key(k)
	back := Key(lk)
	return fmt.Sprint(lk, lk.Who(), back, back.Who(), fmt.Sprintf("%T %T", lk, back), back == k)
}

func u0002() string {
	o := Other{2, "b"}
	lk := lib.Key(o)
	mk := mid.Key(lk)
	o2 := Other(mk)
	return fmt.Sprint(lk.Who(), mk.Who(), o2, fmt.Sprintf("%T %T %T", lk, mk, o2))
}

func u0003() string {
	my := MyKey{3, "c"}
	lk := lib.Key(my)
	l2 := LibKey(lib.Key(my))
	l3 := LibKey(lk)
	k := Key(l3)
	return fmt.Sprint(lk.Who(), l2.Who(), l3.Who(), k.Who(), MyKey(lib.Key(l2)), fmt.Sprintf("%T %T", l2, MyKey(lk)))
}

func u0004() string {
	m := Mouse{4, 5}
	lw := lib.Wheel(m)
	w := Wheel(lw)
	lm := lib.Mouse(w)
	c := lib.Click(m)
	return fmt.Sprint(lw, lw.Who(), w, w.Who(), lm.Who(), c, lib.Wheel(c).Who(), Mouse(c), fmt.Sprintf("%T %T %T", lw, w, c))
}

func u0005() string {
	n := Num(6)
	ln := lib.Num(n)
	mn := mid.Num(ln)
	return fmt.Sprint(ln, ln.Who(), Num(mn)+1, lib.Name(Name("x"))+"y", fmt.Sprintf("%T %T %T", ln, mn, Name(lib.Name("z"))))
}

func u0006() string {
	k := Key{7, "p"}
	p := (*lib.Key)(&k)
	p.Code = 8
	q := (*Key)(p)
	q.Text = "q"
	return fmt.Sprint(k, p.Who(), q.Who(), *p == lib.Key(k))
}

func u0007() string {
	s := mid.Stamp(lib.Key{9, "s"})
	return fmt.Sprint(mid.ToLib(mid.Key{1, "m"}).Who(), mid.FromLib(lib.Key{2, "n"}).Who(), s.Who(), lib.Key(s).Who(), Key(s), mid.NumToLib(3), mid.Wheel(lib.Mouse{1, 2}).Who())
}

func u0008() string {
	f := File{"a"}
	lf := lib.File(f)
	g := file(lf)
	return fmt.Sprint(lf, g, File(lf), fmt.Sprintf("%T %T", lf, g))
}

func u0009() string {
	p := Pair[int, string]{1, "a"}
	lp := lib.Pair[int, string](p)
	q := Pair[int, string](lp)
	ks := []lib.Key{lib.Key(Key{1, "x"}), lib.Key(Other{2, "y"})}
	m := map[lib.Key]Key{ks[0]: Key(ks[1])}
	return fmt.Sprint(lp, q == p, fmt.Sprintf("%T", lp), len(ks), m[lib.Key{1, "x"}].Who(), m[lib.Key{1, "x"}])
}

func u0010() string {
	var who interface{ Who() string } = lib.Key(Key{})
	var who2 interface{ Who() string } = Key(lib.Key{})
	_, isLib := who.(lib.Key)
	_, isMain := who.(Key)
	_, isMid := who2.(mid.Key)
	return fmt.Sprint(who.Who(), who2.Who(), isLib, isMain, isMid, struct {
		Code int
		Text string
	}(lib.Key{5, "t"}), lib.Key(struct {
		Code int
		Text string
	}{6, "u"}).Who())
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
}
