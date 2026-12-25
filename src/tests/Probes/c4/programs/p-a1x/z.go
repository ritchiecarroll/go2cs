package main

type S struct {
	Inner struct{ X int }
	Rows  []struct{ Z int }
}

func Mk() struct {
	A *struct{ X int }
	B map[string]struct{ Y []struct{ Z int } }
	I interface{ Do() struct{ W int } }
	F func(struct{ X int }) struct{ W int }
} {
	return *P()
}

func mk() any { return Mk() }

func P() *struct {
	A *struct{ X int }
	B map[string]struct{ Y []struct{ Z int } }
	I interface{ Do() struct{ W int } }
	F func(struct{ X int }) struct{ W int }
} {
	s := S{Rows: []struct{ Z int }{{3}}}
	return &struct {
		A *struct{ X int }
		B map[string]struct{ Y []struct{ Z int } }
		I interface{ Do() struct{ W int } }
		F func(struct{ X int }) struct{ W int }
	}{&s.Inner, map[string]struct{ Y []struct{ Z int } }{"a": {s.Rows}}, nil, func(a struct{ X int }) struct{ W int } { return struct{ W int }{a.X} }}
}

var V = Mk()
