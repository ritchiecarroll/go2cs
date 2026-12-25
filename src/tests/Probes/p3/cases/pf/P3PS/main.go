package main

import (
	"fmt"

	"P3PS/lib"
)

type S struct {
	lib.Def2
	own int
}

type T struct{ *S }

type U struct {
	lib.PD
	n int
}

type Gen[K any] struct {
	lib.Def2
	Key K
}

func (s *S) rename(x string) { s.Label = x; s.Count *= 2 }
func (s S) label() string    { return s.Label }
func get(s *S) *S            { return s }

func bump(p *int)     { *p += 100 }
func app(p *[]string) { *p = append(*p, "z") }

func main() {
	p := &S{lib.NewDef2("a"), 1}
	p.Label += "b"
	p.Count++
	p.Count += 2
	fmt.Println(1, p.Label, p.Count, p.Def2.Label, p.Mid.Count, p.G.Label)
	bump(&p.Count)
	q := &p.Label
	*q += "!"
	app(&p.Tags)
	p.Tags = append(p.Tags, "t")
	p.Arr[1] = 4
	fmt.Println(2, p.Label, p.Count, p.Tags, p.Arr, len(p.Tags))
	p.rename("r")
	get(p).Count--
	fmt.Println(3, p.label(), p.Count)
	t := T{p}
	t.Label += "T"
	pt := &t
	pt.Count += 1000
	fmt.Println(4, t.Label, pt.Count, p.Count)
	arr := []S{{lib.NewDef2("e0"), 0}, {lib.NewDef2("e1"), 0}}
	for i := range arr {
		e := &arr[i]
		e.Count += i + 10
		e.Label += "+"
	}
	fmt.Println(5, arr[0].Label, arr[0].Count, arr[1].Label, arr[1].Count)
	m := map[string]*S{"k": p}
	m["k"].Label = "m"
	pp := &p
	(*pp).Count = 7
	(**pp).Label += "*"
	fmt.Println(6, p.Label, p.Count)
	u := &U{lib.NewPD("u"), 0}
	u.Label += "U"
	u.Count++
	bump(&u.Count)
	fmt.Println(7, u.Label, u.Count, u.G.Count)
	g := &Gen[int]{lib.NewDef2("g"), 3}
	g.Label += "G"
	g.Count += g.Key
	fn := func() string { g.Count++; return g.Label }
	fmt.Println(8, fn(), g.Count, g.Key)
	var np *S
	func() {
		defer func() { fmt.Println(9, recover() != nil) }()
		fmt.Println(np.Label)
	}()
}
