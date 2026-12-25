// One pointer and one value converted to an interface by three packages: the type's own, a third one and main.
package main

import (
	"fmt"
	"reflect"

	"rq1/deep/v2/shapes"
	iface "rq1/go-iface"
	"rq1/impl"
	"rq1/other"
	"rq1/plain"
)

func three[I comparable](tag string, mine, own, third I, show func(I) string, isT func(I) bool) {
	m := map[I]int{mine: 1}
	m[own]++
	m[third]++
	fmt.Println(tag, mine == own, mine == third, own == third, len(m), m[mine], show(mine), show(own), show(third),
		isT(mine), isT(own), isT(third), reflect.TypeOf(mine) == reflect.TypeOf(own), reflect.TypeOf(own) == reflect.TypeOf(third),
		fmt.Sprintf("%T %T %T", mine, own, third), any(mine) == any(own), any(own) == any(third))
}

func main() {
	p := &impl.T{N: 1}
	v := impl.V{N: 2}
	var s1 iface.Shower = p
	three("01 iface ptr ", s1, impl.AsIface(p), other.AsIface(p), iface.Shower.Show, func(i iface.Shower) bool { t, ok := i.(*impl.T); return ok && t == p })
	var s2 plain.Shower = p
	three("02 plain ptr ", s2, impl.AsPlain(p), other.AsPlain(p), plain.Shower.Show, func(i plain.Shower) bool { t, ok := i.(*impl.T); return ok && t == p })
	var s3 shapes.Shower = p
	three("03 shapes ptr", s3, impl.AsShapes(p), other.AsShapes(p), shapes.Shower.Show, func(i shapes.Shower) bool { t, ok := i.(*impl.T); return ok && t == p })
	var s4 iface.Sized[int] = p
	three("04 sized ptr ", s4, impl.AsSized(p), other.AsSized(p), func(i iface.Sized[int]) string { return fmt.Sprint(i.Size()) }, func(i iface.Sized[int]) bool { t, ok := i.(*impl.T); return ok && t == p })
	var s5 iface.Shower = v
	three("05 iface val ", s5, impl.VIface(v), other.VIface(v), iface.Shower.Show, func(i iface.Shower) bool { t, ok := i.(impl.V); return ok && t == v })
	var s6 plain.Shower = v
	three("06 plain val ", s6, impl.VPlain(v), other.VPlain(v), plain.Shower.Show, func(i plain.Shower) bool { t, ok := i.(impl.V); return ok && t == v })
	// across interfaces: the same pointer under two interface types
	fmt.Println("07", any(s1) == any(s2), any(s2) == any(s3), any(impl.AsIface(p)) == any(other.AsPlain(p)), any(s1) == any(p), any(s5) == any(v))
	var x plain.Shower = s1
	var y iface.Shower = other.AsPlain(p)
	fmt.Println("08", x == s2, y == s1, x.(iface.Shower) == impl.AsIface(p), y.(shapes.Shower) == s3)
	q := &impl.T{N: 1}
	fmt.Println("09", s1 == iface.Shower(q), impl.AsIface(q) == other.AsIface(p), impl.AsError(p).String())
	switch t := impl.AsShapes(p).(type) {
	case *impl.T:
		t.N = 5
	}
	fmt.Println("10", s1.Show(), other.AsPlain(p).Show(), p.N)
}
