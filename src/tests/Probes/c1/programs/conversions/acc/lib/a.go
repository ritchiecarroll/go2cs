package lib

// first uses: all of unexported things
type a1 struct {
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

var v1 struct{ W int }

type impl int

func (i impl) M1() int             { return int(i) }
func (i impl) M2() struct{ U int } { return struct{ U int }{int(i)} }

type d struct {
	De  struct{ X2 int }
	DeL []struct{ X3 int }
	F   func(struct{ X5 int }) struct{ X4 int }
	G   struct{ X6 int }
	Lo  struct{ Lo int }
}

var d1 = d{DeL: []struct{ X3 int }{{3}}}
