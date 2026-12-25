package main

import (
	"bytes"
	"fmt"
	"io"

	"P3E4/impl"
	"P3E4/impl/sub"
	"P3E4/mid"
)

type IP = impl.Plain
type IP2 = IP
type IB = impl.Box[int]
type IB2 = IB
type BB = bytes.Buffer

type Getter interface{ Get() int }
type Setter interface{ Set(int) }
type Valer interface{ Val() int }

// local has the same method shapes in this package.
type local struct{ n int }

func (l *local) Get() int  { return l.n }
func (l *local) Set(n int) { l.n = n }
func (l local) Val() int   { return l.n }

type LA = local

// other supplies Get and Set where a NAMED field is spelled like an alias embed.
type other struct{ n int }

func (o *other) Get() int  { return o.n }
func (o *other) Set(n int) { o.n = n }

type otherV struct{ n int }

func (o otherV) Val() int { return o.n }

type A3 struct{ *LA }    // alias of a local type, pointer
type A4 struct{ LA }     // alias of a local type, value
type A6 struct{ mid.IP } // a third package's alias, value
type A7 struct {         // a NAMED pointer field spelled like the alias embed, beside a real embed
	IP *IP
	other
}
type A8 struct { // a NAMED value field spelled like the alias embed, beside a real embed
	IP IP
	otherV
}
type A9 struct{ mid.Outer }   // two levels: another package's struct embeds through its alias, pointer
type A10 struct{ mid.OuterV } // two levels, value
type A11 struct{ BB }         // alias of a standard root-namespace struct, value

func main() {
	a3 := A3{&LA{n: 3}}
	var s3 Setter = a3
	var g3 Getter = a3
	s3.Set(13)
	fmt.Println("A3", g3.Get(), a3.Val())

	a4 := &A4{}
	var s4 Setter = a4
	var v4 Valer = *a4
	s4.Set(14)
	var v4p Valer = a4
	fmt.Println("A4", v4.Val(), v4p.Val(), a4.Get())

	a6 := &A6{}
	var s6 Setter = a6
	var v6 Valer = *a6
	s6.Set(16)
	var v6p Valer = a6
	fmt.Println("A6", v6.Val(), v6p.Val(), a6.Get())

	a7 := &A7{IP: &IP{N: 7}, other: other{n: 70}}
	var g7 Getter = a7
	var s7 Setter = a7
	s7.Set(71)
	fmt.Println("A7", g7.Get(), a7.IP.N, a7.other.n)

	a8 := A8{IP: IP{N: 8}, otherV: otherV{n: 80}}
	var v8 Valer = a8
	fmt.Println("A8", v8.Val(), a8.IP.N)

	a9 := A9{mid.NewOuter(9)}
	var s9 Setter = a9
	var g9 Getter = a9
	s9.Set(19)
	fmt.Println("A9", g9.Get(), a9.Val(), a9.N)

	a10 := &A10{}
	var s10 Setter = a10
	var v10 Valer = *a10
	s10.Set(20)
	var v10p Valer = a10
	fmt.Println("A10", v10.Val(), v10p.Val(), a10.Get())

	a11 := &A11{}
	var w11 io.Writer = a11
	var st11 fmt.Stringer = a11
	fmt.Fprint(w11, "eleven")
	fmt.Println("A11", st11.String(), a11.Len())

	fmt.Println(sub.Run())
}
