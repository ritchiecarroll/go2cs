package main

import "fmt"

type hidden struct{ n int }

type More struct {
	I  []interface{ Get2() int }
	F  func() []struct{ G1 int }
	L  Gen[[]struct{ G2 int }]
	H  []struct{ G3 hidden }
	lo []struct{ G4 int }
	E  []struct{ G5 []interface{ Get2() int } }
}

type more struct{ I2 map[int]interface{ Get3() int } }

type GF[E any] func(E) []struct{ G6 int }

type GM[K comparable] map[K]*struct{ G7 hidden }

type rowser[E any] interface{ Rows2(E) []struct{ G8 int } }

type impl2 struct{}

func (impl2) Rows2(string) []struct{ G8 int } { return []struct{ G8 int }{{8}} }

func (n num) Get2() int { return int(n) + 2 }
func (n num) Get3() int { return int(n) + 3 }

func more1() {
	m := More{I: []interface{ Get2() int }{num(1)}, F: func() []struct{ G1 int } { return []struct{ G1 int }{{1}} },
		H: []struct{ G3 hidden }{{hidden{3}}}, lo: []struct{ G4 int }{{4}}, E: []struct{ G5 []interface{ Get2() int } }{{[]interface{ Get2() int }{num(5)}}}}
	m.L.V = []struct{ G2 int }{{2}}
	kind2(m.I)
	kind2(m.F())
	kind2(m.L.V)
	kind2(m.H)
	kind2(m.lo)
	kind2(m.E)
	kind2(more{map[int]interface{ Get3() int }{0: num(3)}}.I2)
	var f GF[int] = func(int) []struct{ G6 int } { return []struct{ G6 int }{{6}} }
	kind2(f(1))
	kind2((map[string]*struct{ G7 hidden })(GM[string]{"a": {hidden{7}}}))
	var r rowser[string] = impl2{}
	kind2(r.Rows2(""))
	fmt.Println("done")
}
