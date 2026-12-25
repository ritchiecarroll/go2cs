package main

import "fmt"

type Getter interface{ Get() int }

type GI interface {
	Getter
	Inc()
}

type B struct{ n int }

func (b *B) Get() int { return b.n }
func (b *B) Inc()     { b.n++ }

type V struct{ n int }

func (v V) Get() int { return v.n * 2 }

type E struct {
	*B
	tag string
}

type C struct{ A *B }

func main() {
	b := B{n: 3}
	pc := &C{A: &B{n: 4}}
	e := E{B: &B{n: 5}}
	v := V{n: 6}
	fmt.Println("address of a value", Getter.Get(&b))
	fmt.Println("pointer field", Getter.Get(pc.A))
	fmt.Println("embedding struct", GI.Get(e), Getter.Get(e))
	fmt.Println("value receiver", Getter.Get(v), Getter.Get(&v))
	f := Getter.Get
	g := GI.Inc
	g(&b)
	g(e)
	fmt.Println("stored expression", f(&b), f(e), f(v))
	var gi GI = &b
	fmt.Println("interface value", Getter.Get(gi), GI.Get(gi))
}
