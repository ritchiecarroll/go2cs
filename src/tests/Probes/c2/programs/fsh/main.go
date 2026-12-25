package main

import "fmt"

type pt struct{ x, y int }

type lvl int

// gobAlias and gobProps are go-openapi/spec's: one unnamed struct in an exported field of two unexported types.
type gobAlias struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	Empty bool
}

func fill(n int) gobAlias {
	raw := gobAlias{}
	raw.Security = make([]map[string]struct {
		List []string
		Pad  bool
	}, 0, n)
	v := make(map[string]struct {
		List []string
		Pad  bool
	}, n)
	v["k"] = struct {
		List []string
		Pad  bool
	}{List: []string{"a"}}
	raw.Security = append(raw.Security, v)
	return raw
}

type src struct {
	At struct {
		P pt
		L lvl
	}
	Get interface{ Pos() (pt, lvl) }
	in  struct{ N int }
}

var origin struct {
	P pt
	L lvl
}

var count struct{ N int }

func (s src) Pos() (pt, lvl) { return s.At.P, s.At.L }

func main() {
	a := fill(1)
	b := props(a)
	fmt.Println(a, b, len(b.Security))
	origin.P.x, origin.L = 3, 4
	s := src{At: origin}
	s.Get = s
	d := dst{To: s.At, From: s.Get, In: count}
	d.In.N++
	s.in = d.In
	fmt.Println(d.To, s.in, d.To == origin, any(d.To) == any(s.At))
	fmt.Println(d.From.Pos())
	fmt.Printf("%T %T\n", d.To, b.Security)
	h := holder{Nest: struct{ In struct{ N int } }{count}}
	h.Nest.In = d.In
	fmt.Println(h, use(h.Nest.In))
}
