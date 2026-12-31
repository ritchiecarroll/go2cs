package main

import (
	"bytes"
	"fmt"
	"net/netip"
	"time"

	"SlicesOfPointersToGenerics/lib"
)

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type pt struct{ n int }

func (p *pt) String() string { return fmt.Sprint("pt", p.n) }

// values gives the same functions a value, an interface and a pointer, of this package and of others.
func values() {
	fmt.Println(lib.Has([]time.Duration{1, 2}, 2), lib.At([]time.Duration{1, 2}, 2), lib.At([]time.Month{1}, 2))
	fmt.Println(lib.Join([]time.Month{1, 2}), lib.Strings(time.Second, time.Hour), lib.Upper([]time.Weekday{0}))
	fmt.Println(lib.Join([]own{1}), lib.Strings(own(2)), lib.Has([]own{1}, 1))
	a, b := &pt{1}, &pt{2}
	fmt.Println(lib.Join([]*pt{a, b}), lib.Strings(a), lib.At([]*pt{a, b}, b), lib.Upper([]*pt{b}))
	fmt.Println(lib.Join([]fmt.Stringer{a, own(3), time.Second}), lib.Strings[fmt.Stringer](a, own(4)))
	x := netip.MustParseAddr("1.2.3.4")
	fmt.Println(lib.Join([]netip.Addr{x}), lib.At([]netip.Addr{x}, x), lib.Strings(bytes.NewBufferString("buf")))
	f, g := lib.Join[time.Duration], lib.Strings[*pt]
	fmt.Println(f([]time.Duration{3}), g(a, b), len(lib.Strings[own]()), lib.Join[*pt](nil) == "")
}
