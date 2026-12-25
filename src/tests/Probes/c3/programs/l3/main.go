package main

import (
	"errors"
	"fmt"
	"sort"
)

type Holder struct {
	Rows []struct{ N int }
	M    map[string]struct{ N int }
	next *struct{ P int }
}

type inner struct{ v int }

func (h *Holder) All() []struct{ N int } { return h.Rows }
func (h Holder) Each(f func(struct{ N int }) bool) {
	for _, r := range h.Rows {
		if !f(r) {
			return
		}
	}
}

type Source interface {
	Get() struct{ Tag []struct{ K inner } }
}

type src struct{}

func (src) Get() struct{ Tag []struct{ K inner } } {
	return struct{ Tag []struct{ K inner } }{[]struct{ K inner }{{inner{4}}}}
}

func Gen[T any](v T) any { return struct{ W []struct{ Q T } }{[]struct{ Q T }{{v}}} }

func useGen() {
	switch v := Gen(5).(type) {
	case struct{ W []struct{ Q string } }:
		fmt.Println("string", v)
	case struct{ W []struct{ Q int } }:
		fmt.Println("int", v.W[0].Q)
	default:
		fmt.Printf("other %T\n", v)
	}
}

func holder(x any) {
	switch v := x.(type) {
	case struct{ Rows []struct{ N int } }:
		fmt.Println("rows", v.Rows[0].N)
	case *struct{ P []struct{ N int } }:
		v.P[0].N = 11
		fmt.Println("ptr", v.P)
	case struct{ E interface{ Error() string } }:
		fmt.Println("iface", v.E)
	case struct{ F func(struct{ N int }) struct{ N int } }:
		fmt.Println("func", v.F(struct{ N int }{1}).N)
	case struct{ A [2]struct{ N int } }:
		v.A[0].N = 5
		fmt.Println("array", v.A)
	case struct{ C chan struct{ N int } }:
		fmt.Println("chan", (<-v.C).N)
	case struct {
		M map[struct{ K int }]struct{ N int }
	}:
		fmt.Println("map", v.M[struct{ K int }{2}].N)
	case struct{ struct_ struct{ N int } }:
		fmt.Println("value", v.struct_)
	default:
		fmt.Println("none")
	}
}

func main() {
	h := &Holder{Rows: []struct{ N int }{{1}, {2}}, M: map[string]struct{ N int }{"a": {7}}}
	h.next = &struct{ P int }{9}
	h.Each(func(r struct{ N int }) bool { fmt.Println(r.N); return true })
	sort.Slice(h.All(), func(i, j int) bool { return h.All()[i].N > h.All()[j].N })
	var all any = h.All()
	fmt.Println(all.([]struct{ N int }), h.M, h.next.P)
	fmt.Println(Source(src{}).Get().Tag[0].K.v)
	var g any = src{}.Get()
	fmt.Println(g.(struct{ Tag []struct{ K inner } }).Tag)
	useGen()
	holder(struct{ Rows []struct{ N int } }{h.Rows})
	p := &struct{ P []struct{ N int } }{h.All()}
	holder(p)
	fmt.Println(h.Rows)
	holder(struct{ E interface{ Error() string } }{errors.New("e")})
	holder(struct{ F func(struct{ N int }) struct{ N int } }{func(a struct{ N int }) struct{ N int } { a.N++; return a }})
	arr := struct{ A [2]struct{ N int } }{}
	holder(arr)
	fmt.Println(arr)
	c := make(chan struct{ N int }, 1)
	c <- struct{ N int }{6}
	holder(struct{ C chan struct{ N int } }{c})
	holder(struct {
		M map[struct{ K int }]struct{ N int }
	}{map[struct{ K int }]struct{ N int }{{2}: {8}}})
	holder(struct{ struct_ struct{ N int } }{struct{ N int }{12}})
	holder(3)
}
