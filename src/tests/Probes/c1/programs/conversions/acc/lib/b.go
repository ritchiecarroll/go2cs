package lib

// the same, of other unexported things
type b1 struct {
	F struct{ A, B int }
	G []struct{ C int }
	I interface{ M1() int }
	J map[string]struct{ D [2]int }
	K func(struct{ E int }) struct{ E2 int }
	L struct{ H struct{ N int } }
	P *struct{ Q int }
	R chan struct{ S int }
	T interface{ M2() struct{ U int } }
}

type b2 struct{ V struct{ W int } }

// an unexported struct embedded in an exported one: its exported fields are promoted
type inner struct {
	Pro  struct{ X1 int }
	ProI interface{ M1() int }
}

type c1 struct{ Pro struct{ X1 int } }

type deep struct {
	*inner2
	low struct{ Lo int }
}
type inner2 struct {
	*deep
	De  struct{ X2 int }
	DeL []struct{ X3 int }
}

func (inner2) Meth() struct{ X4 int }        { return struct{ X4 int }{1} }
func (*inner2) MethP(x struct{ X5 int }) int { return x.X5 }

type iface interface{ Im() struct{ X6 int } }
type im int

func (im) Im() struct{ X6 int } { return struct{ X6 int }{6} }

type Deep struct {
	deep
	iface
}

func NewDeep() Deep { return Deep{deep{inner2: &inner2{De: d1.De, DeL: d1.DeL}}, im(1)} }
