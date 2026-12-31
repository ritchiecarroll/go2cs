package lib

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

// Page holds unnamed types as type arguments, as the key and the value of a map, and in a func type.
type Page struct {
	Rows  []Box[struct{ N int }]
	Index map[struct{ A int }]struct{ B string }
	Two   func(struct{ X int }, struct{ Y []struct{ Z int } }) (struct{ P int }, struct{ Q int })
}

type hidden struct {
	M map[struct{ H int }]struct{ J int }
}

type Table map[struct{ K string }]Box[interface{ String() string }]

type Row = Box[struct{ X int }]

type Rows = map[struct{ K string }]Box[struct{ X int }]

type Funcs map[string]func(int) struct{ Y int }

var Global = map[struct{ G int }]struct{ W int }{{1}: {2}}

func Make(x int) Row { return Row{struct{ X int }{x}} }

func Load(m map[struct{ A int }]struct{ B string }) (Page, map[struct{ L int }]struct{ R int }) {
	h := hidden{M: map[struct{ H int }]struct{ J int }{{1}: {2}}}
	p := Page{Index: m}
	p.Rows = append(p.Rows, Box[struct{ N int }]{struct{ N int }{len(h.M)}})
	p.Two = func(a struct{ X int }, b struct{ Y []struct{ Z int } }) (struct{ P int }, struct{ Q int }) {
		return struct{ P int }{a.X}, struct{ Q int }{b.Y[0].Z}
	}
	return p, map[struct{ L int }]struct{ R int }{{3}: {4}}
}
