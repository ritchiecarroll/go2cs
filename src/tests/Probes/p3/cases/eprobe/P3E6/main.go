package main

import (
	"fmt"

	"P3E6/impl"
	"P3E6/mid"
)

type IP = impl.Plain

type Getter interface{ Get() int }
type Setter interface{ Set(int) }
type Valer interface{ Val() int }

type other struct{ n int }

func (o *other) Get() int { return o.n }

type wrap struct{ other }

// N1: a NAMED pointer field spelled like the alias embed; Get is promoted two levels through wrap.
type N1 struct {
	IP *IP
	wrap
}

// N2: the same named field beside an interface embed that supplies Get.
type N2 struct {
	IP *IP
	impl.GI
}

// N3: the same named field beside a pointer embed of a local struct that supplies Get.
type N3 struct {
	IP *IP
	*other
}

func main() {
	// F1: another package's struct embeds its own alias by pointer; converted to interfaces here.
	mw := mid.NewMW(1)
	var s1 Setter = mw
	var g1 Getter = mw
	var v1 Valer = mw
	s1.Set(41)
	fmt.Println("F1", g1.Get(), v1.Val(), mw.N)

	// F2: the same by value.
	mv := &mid.MV{}
	var s2 Setter = mv
	var v2 Valer = *mv
	s2.Set(42)
	var v2p Valer = mv
	fmt.Println("F2", v2.Val(), v2p.Val(), mv.Get())

	// F3, F4: an alias of the declaring package's own struct, pointer and value.
	lw := impl.NewLW(3)
	var s3 Setter = lw
	var g3 Getter = lw
	s3.Set(43)
	fmt.Println("F3", g3.Get(), lw.N)
	lv := &impl.LV{}
	var s4 Setter = lv
	var v4 Valer = *lv
	s4.Set(44)
	fmt.Println("F4", v4.Val(), lv.Get())

	// F5: another package's struct with the named field and an interface embed.
	np := mid.NewNP(5, 50)
	var g5 Getter = np
	fmt.Println("F5", g5.Get(), np.IP.N)

	n1 := &N1{IP: &IP{N: 6}, wrap: wrap{other{n: 60}}}
	var g6 Getter = n1
	fmt.Println("N1", g6.Get(), n1.IP.N)

	n2 := &N2{IP: &IP{N: 7}, GI: &IP{N: 70}}
	var g7 Getter = n2
	fmt.Println("N2", g7.Get(), n2.IP.N)

	n3 := &N3{IP: &IP{N: 8}, other: &other{n: 80}}
	var g8 Getter = n3
	fmt.Println("N3", g8.Get(), n3.IP.N)
}
