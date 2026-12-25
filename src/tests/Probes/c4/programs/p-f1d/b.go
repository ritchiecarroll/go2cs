package main

type Gen[E any] struct {
	V    E
	Rows []struct{ F6 int }
	I    []interface{ Get() int }
	In   struct{ Deep []struct{ F10 int } }
	N    []struct{ F13 struct{ Y int } }
}

type gen[E any] struct {
	V    E
	Rows []struct{ F7 int }
}

type Plain struct {
	M map[string]struct{ F8 int }
	P *struct{ F9 []struct{ Z int } }
}

type List[E any] []struct{ F11 int }

type GI[E any] interface{ Rows(E) []struct{ F12 int } }

type impl struct{}

func (impl) Rows(int) []struct{ F12 int } { return []struct{ F12 int }{{12}} }

type num int

func (n num) Get() int { return int(n) }

func main() {
	g := Gen[int]{V: 1, Rows: []struct{ F6 int }{{1}}, I: []interface{ Get() int }{num(3)}}
	g.In.Deep = append(g.In.Deep, struct{ F10 int }{10})
	g.N = append(g.N, struct{ F13 struct{ Y int } }{struct{ Y int }{13}})
	kind(g.Rows)
	kind(g.I)
	kind(g.In.Deep)
	kind(g.N)
	h := gen[string]{Rows: []struct{ F7 int }{{2}}}
	kind(h.Rows)
	p := Plain{M: map[string]struct{ F8 int }{"a": {4}}, P: &struct{ F9 []struct{ Z int } }{[]struct{ Z int }{{5}}}}
	kind(p.M)
	kind(p.P)
	kind([]struct{ F11 int }(List[int]{{11}}))
	var gi GI[int] = impl{}
	kind(gi.Rows(1))
	more1()
}
