package main

import "fmt"

type Namer interface{ Name() string }

type Base struct{ N string }

func (b Base) Name() string { return "base " + b.N }

type Other struct{ N string }

func (o Other) Name() string { return "other " + o.N }

type A1 struct {
	Base
	Namer Namer
}
type E1 struct{ A1 }
type E3 struct{ *A1 }
type E4 struct{ E1 }

type Getter interface{ Get() int }
type Box[T any] struct{ V T }

func (b Box[T]) Get() int { return 1 }

type Far struct{}

func (Far) Get() int { return 2 }

type G1[T any] struct {
	Box[T]
	Getter Getter
}

func call(k string, n Namer) { fmt.Println(k, n.Name()) }

func main() {
	b, o := Base{"b"}, Other{"o"}
	call("A1", A1{b, o})
	call("&A1", &A1{b, o})
	call("E1", E1{A1{b, o}})
	call("&E1", &E1{A1{b, o}})
	call("E3", E3{&A1{b, o}})
	call("&E3", &E3{&A1{b, o}})
	call("E4", E4{E1{A1{b, o}}})
	call("&E4", &E4{E1{A1{b, o}}})
	var g Getter = G1[int]{Box[int]{1}, Far{}}
	fmt.Println("G1", g.Get())
	g = &G1[int]{Box[int]{1}, Far{}}
	fmt.Println("&G1", g.Get())
	fmt.Printf("%T\n", struct {
		Base
		Namer Namer
	}{b, o})
}
