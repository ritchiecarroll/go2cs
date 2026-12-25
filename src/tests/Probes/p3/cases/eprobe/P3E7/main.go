package main

import (
	"fmt"

	"P3E7/impl"
)

type IP = impl.Plain

type Getter interface{ Get() int }

type other struct{ n int }

func (o *other) Get() int { return o.n }

type wrap struct{ other }

type deep struct{ wrap }

// inner has a NAMED pointer field spelled like the alias embed.
type inner struct {
	IP *IP
}

// N4: Get is promoted three levels through deep; inner.IP is a named field two levels down.
type N4 struct {
	inner
	deep
}

// N5: the same with inner embedded by pointer.
type N5 struct {
	*inner
	deep
}

// N6: inner alone; N6 has no Get, a local interface with a different method is satisfied through other.
type N6 struct {
	inner
	*other
}

func main() {
	n4 := &N4{inner: inner{IP: &IP{N: 4}}, deep: deep{wrap{other{n: 40}}}}
	var g4 Getter = n4
	fmt.Println("N4", g4.Get(), n4.IP.N)

	n5 := &N5{inner: &inner{IP: &IP{N: 5}}, deep: deep{wrap{other{n: 50}}}}
	var g5 Getter = n5
	fmt.Println("N5", g5.Get(), n5.IP.N)

	n6 := &N6{inner: inner{IP: &IP{N: 6}}, other: &other{n: 60}}
	var g6 Getter = n6
	fmt.Println("N6", g6.Get(), n6.IP.N)
}
