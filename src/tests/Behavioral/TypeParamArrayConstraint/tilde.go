package main

import "fmt"

// Every zero value of a type parameter whose constraint states an array type, `~[4]byte`, and of what holds one, for an unnamed
// array and a defined one. The length is the constraint's: the C# type of an unnamed array has none.

type Quad interface{ ~[4]byte }

type Nested interface{ ~[2][3]int }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANICS", r)
		}
	}()
	fmt.Println(name, f())
}

type cell[T Quad] struct {
	n int
	v T
}

type deep[T Quad] struct {
	c cell[T]
	a [2]T
	p *T
}

type emb[T Quad] struct {
	cell[T]
	k string
}

type grid[T Nested] struct{ g T }

func declared[T Quad]() T { var v T; return v }

func named[T Quad]() (v T, err error) { return }

func newOf[T Quad]() T { return *new(T) }

func missed[T Quad](m map[string]T) T { return m["x"] }

func missedOK[T Quad](m map[string]T) (T, bool) { v, ok := m["x"]; return v, ok }

func closed[T Quad]() T { c := make(chan T); close(c); return <-c }

func asserted[T Quad](x any) T { v, _ := x.(T); return v }

func made[T Quad]() []T { return make([]T, 2) }

func grown[T Quad]() []T { var s []T; s = append(s, make([]T, 2)...); return s[:cap(s)][:2] }

func array[T Quad]() [2]T { var a [2]T; return a }

func literal[T Quad]() cell[T] { return cell[T]{n: 1} }

func empty[T Quad]() cell[T] { return cell[T]{} }

func declaredCell[T Quad]() cell[T] { var c cell[T]; return c }

func newCell[T Quad]() *cell[T] { return new(cell[T]) }

func ptrLiteral[T Quad]() *cell[T] { return &cell[T]{} }

func madeCells[T Quad]() []cell[T] { return make([]cell[T], 1) }

func missedCell[T Quad](m map[int]cell[T]) cell[T] { return m[0] }

func inDeep[T Quad]() deep[T] { var d deep[T]; return d }

func deepLit[T Quad]() deep[T] { return deep[T]{} }

func embedded[T Quad]() emb[T] { return emb[T]{k: "k"} }

func local[T Quad]() any {
	type loc struct {
		v T
		n int
	}
	var l loc
	return l
}

func anon[T Quad]() any { var s struct{ V T }; return s }

func arrOfCells[T Quad]() [2]cell[T] { return [2]cell[T]{} }

func sliceLit[T Quad]() []T { return []T{2: {}} }

func cleared[T Quad](t T) []T { s := []T{t}; clear(s); return s }

func nestedZero[T Nested]() T { var v T; return v }

func nestedCell[T Nested]() grid[T] { return grid[T]{} }

func (c *cell[T]) reset() T { var z T; c.v = z; return c.v }

func (c cell[T]) get() T { return c.v }

func (c *cell[T]) named() (v T) { return }

func (c *cell[T]) missed() T { m := map[int]T{}; return m[1] }

func (c *cell[T]) lit() T { return T{} }

type addr [4]byte

type square [2][3]int

func chans[T Quad]() {
	c := make(chan T, 1)
	r := (<-chan T)(c)
	d := make(chan [2]T, 1)
	close(d)
	fmt.Printf("%T %T %T %v\n", c, r, d, <-d)
	close(c)
	v, ok := <-r
	fmt.Println(v, ok)
	select {
	case w := <-c:
		fmt.Printf("%T %v\n", w, w)
	}
	for x := range c {
		fmt.Println(x)
	}
}

func tildeArms() {
	type Q = [4]byte
	try("declared", func() any { return declared[Q]() })
	try("named", func() any { v, _ := named[Q](); return v })
	try("newOf", func() any { return newOf[Q]() })
	try("missed", func() any { return missed(map[string]Q{}) })
	try("missedOK", func() any { v, _ := missedOK(map[string]Q{}); return v })
	try("missedNil", func() any { return missed[Q](nil) })
	try("closed", func() any { return closed[Q]() })
	try("asserted", func() any { return asserted[Q](1) })
	try("made", func() any { return made[Q]() })
	try("grown", func() any { return grown[Q]() })
	try("array", func() any { return array[Q]() })
	try("literal", func() any { return literal[Q]() })
	try("empty", func() any { return empty[Q]() })
	try("declaredCell", func() any { return declaredCell[Q]() })
	try("newCell", func() any { return *newCell[Q]() })
	try("ptrLiteral", func() any { return *ptrLiteral[Q]() })
	try("madeCells", func() any { return madeCells[Q]() })
	try("missedCell", func() any { return missedCell(map[int]cell[Q]{}) })
	try("inDeep", func() any { d := inDeep[Q](); return fmt.Sprint(d.c, d.a, d.p == nil) })
	try("deepLit", func() any { d := deepLit[Q](); return fmt.Sprint(d.c, d.a) })
	try("embedded", func() any { return embedded[Q]() })
	try("local", func() any { return local[Q]() })
	try("anon", func() any { return anon[Q]() })
	try("arrOfCells", func() any { return arrOfCells[Q]() })
	try("sliceLit", func() any { return sliceLit[Q]() })
	try("cleared", func() any { return cleared(Q{1, 2, 3, 4}) })
	try("nestedZero", func() any { return nestedZero[[2][3]int]() })
	try("nestedCell", func() any { return nestedCell[[2][3]int]() })
	try("outside declared", func() any { var c cell[Q]; return c })
	try("outside literal", func() any { return cell[Q]{n: 2} })
	try("outside get", func() any { return cell[Q]{n: 2}.get() })
	try("outside new", func() any { return *new(cell[Q]) })
	try("outside make", func() any { return make([]cell[Q], 1) })
	try("outside map", func() any { return map[int]cell[Q]{}[1] })
	try("outside emb", func() any { return emb[Q]{} })
	try("outside deep", func() any { d := deep[Q]{}; return fmt.Sprint(d.c, d.a) })
	try("reset", func() any { return (&cell[Q]{}).reset() })
	try("method named", func() any { return (&cell[Q]{}).named() })
	try("method missed", func() any { return (&cell[Q]{}).missed() })
	try("method lit", func() any { return (&cell[Q]{}).lit() })
	try("index", func() any { c := cell[Q]{}; c.v[2] = 7; return c })
	namedArgs()
	chans[Q]()
	chans[addr]()
}

func namedArgs() {
	type Q = addr
	try("declared", func() any { return declared[Q]() })
	try("named", func() any { v, _ := named[Q](); return v })
	try("newOf", func() any { return newOf[Q]() })
	try("missed", func() any { return missed(map[string]Q{}) })
	try("missedOK", func() any { v, _ := missedOK(map[string]Q{}); return v })
	try("missedNil", func() any { return missed[Q](nil) })
	try("closed", func() any { return closed[Q]() })
	try("asserted", func() any { return asserted[Q](1) })
	try("made", func() any { return made[Q]() })
	try("grown", func() any { return grown[Q]() })
	try("array", func() any { return array[Q]() })
	try("literal", func() any { return literal[Q]() })
	try("empty", func() any { return empty[Q]() })
	try("declaredCell", func() any { return declaredCell[Q]() })
	try("newCell", func() any { return *newCell[Q]() })
	try("ptrLiteral", func() any { return *ptrLiteral[Q]() })
	try("madeCells", func() any { return madeCells[Q]() })
	try("missedCell", func() any { return missedCell(map[int]cell[Q]{}) })
	try("inDeep", func() any { d := inDeep[Q](); return fmt.Sprint(d.c, d.a, d.p == nil) })
	try("deepLit", func() any { d := deepLit[Q](); return fmt.Sprint(d.c, d.a) })
	try("embedded", func() any { return embedded[Q]() })
	try("local", func() any { return local[Q]() })
	try("anon", func() any { return anon[Q]() })
	try("arrOfCells", func() any { return arrOfCells[Q]() })
	try("sliceLit", func() any { return sliceLit[Q]() })
	try("cleared", func() any { return cleared(Q{1, 2, 3, 4}) })
	try("nestedZero", func() any { return nestedZero[square]() })
	try("nestedCell", func() any { return nestedCell[square]() })
	try("outside declared", func() any { var c cell[Q]; return c })
	try("outside literal", func() any { return cell[Q]{n: 2} })
	try("outside get", func() any { return cell[Q]{n: 2}.get() })
	try("outside new", func() any { return *new(cell[Q]) })
	try("outside make", func() any { return make([]cell[Q], 1) })
	try("outside map", func() any { return map[int]cell[Q]{}[1] })
	try("outside emb", func() any { return emb[Q]{} })
	try("outside deep", func() any { d := deep[Q]{}; return fmt.Sprint(d.c, d.a) })
	try("reset", func() any { return (&cell[Q]{}).reset() })
	try("method named", func() any { return (&cell[Q]{}).named() })
	try("method missed", func() any { return (&cell[Q]{}).missed() })
	try("method lit", func() any { return (&cell[Q]{}).lit() })
	try("index", func() any { c := cell[Q]{}; c.v[2] = 7; return c })
}
