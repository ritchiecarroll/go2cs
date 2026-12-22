// An anonymous struct whose fields hold other anonymous structs, or types a C# type does not tell apart, asserted in a
// function or a package that did not write it.
package main

import (
	"fmt"

	"go2cs/AnonStructAssertFieldTypes/lib"
	"go2cs/AnonStructAssertFieldTypes/other"
)

type names []string

type dynamic any

func leaf() any {
	return struct {
		Val  int
		Next *struct{ Val int }
	}{Val: 1}
}

func nils() any {
	return struct {
		N int
		S []struct{ A int }
		M map[string]struct{ A int }
		K map[struct{ A int }]string
		C chan struct{ A int }
		F func(struct{ A int }) struct{ B int }
		P **struct{ A int }
		D [][2]struct{ A int }
	}{N: 2}
}

func grid() any {
	return struct {
		G [2][3]struct{ N int }
		L [2]names
	}{[2][3]struct{ N int }{{{1}, {2}, {3}}, {{4}, {5}, {6}}}, [2]names{{"a"}, {"b"}}}
}

func nilsInside() any {
	return struct {
		A [2]struct {
			N    int
			Next *struct{ N int }
		}
	}{[2]struct {
		N    int
		Next *struct{ N int }
	}{{N: 1}, {N: 2}}}
}

func arrayOfSlices() any { return struct{ A [2][]struct{ N int } }{} }
func keyed() any         { return struct{ M map[[2]int]string }{map[[2]int]string{{1, 2}: "k"}} }
func definedAny() any    { return struct{ V dynamic }{5} }

func main() {
	v, ok := leaf().(struct {
		Val  int
		Next *struct{ Val int }
	})
	fmt.Println("nil pointer", v.Val, v.Next == nil, ok)
	_, ok = leaf().(struct {
		Val  int
		Next *struct{ Other int }
	})
	fmt.Println("nil pointer to another struct", ok)
	_, ok = leaf().(struct {
		Val  int
		Next []struct{ Val int }
	})
	fmt.Println("nil pointer as a slice", ok)

	n, ok := nils().(struct {
		N int
		S []struct{ A int }
		M map[string]struct{ A int }
		K map[struct{ A int }]string
		C chan struct{ A int }
		F func(struct{ A int }) struct{ B int }
		P **struct{ A int }
		D [][2]struct{ A int }
	})
	fmt.Println("nils", n.N, n.S == nil, n.M == nil, n.K == nil, n.C == nil, n.F == nil, n.P == nil, n.D == nil, ok)
	n.S = append(n.S, struct{ A int }{7})
	fmt.Println("appended", n.S, len(n.D))

	held := grid()
	g, ok := held.(struct {
		G [2][3]struct{ N int }
		L [2]names
	})
	fmt.Println("array of arrays", g.G, g.L, ok)
	g.G[1][2].N = 60
	fmt.Println("a copy", g.G, held)
	_, ok = grid().(struct {
		G [3][2]struct{ N int }
		L [2]names
	})
	fmt.Println("other lengths", ok)

	i, ok := nilsInside().(struct {
		A [2]struct {
			N    int
			Next *struct{ N int }
		}
	})
	fmt.Println("nil inside an array", i.A[1].N, i.A[1].Next == nil, ok)
	s, ok := arrayOfSlices().(struct{ A [2][]struct{ N int } })
	fmt.Println("array of nil slices", len(s.A), s.A[0] == nil, ok)

	switch w := leaf().(type) {
	case struct {
		Val  int
		Next *struct{ Other int }
	}:
		fmt.Println("case Other", w.Val)
	case struct {
		Val  int
		Next *struct{ Val int }
	}:
		fmt.Println("case Val", w.Val, w.Next == nil)
	}

	k, ok := keyed().(struct{ M map[[2]int]string })
	fmt.Println("array key", k.M, ok)
	_, ok = keyed().(struct{ M map[[3]int]string })
	fmt.Println("array key of another length", ok)
	d, ok := definedAny().(struct{ V dynamic })
	fmt.Println("defined any", d.V, ok)
	_, ok = definedAny().(struct{ V any })
	fmt.Println("defined any as any", ok)
	_, ok = any(struct{ V any }{5}).(struct{ V dynamic })
	fmt.Println("any as defined any", ok)

	e, ok := lib.Exported().(struct{ X, Y int })
	fmt.Println("another package", e.X, e.Y, ok)
	_, ok = lib.Unexported().(struct{ x, Y int })
	fmt.Println("another package's unexported field", ok)
	fmt.Println(lib.IsUnexported(lib.Unexported()))
	fmt.Println(lib.IsUnexported(struct{ x, Y int }{1, 2}))
	q, ok := lib.NilPointer().(struct {
		Val  int
		Next *struct{ Val int }
	})
	fmt.Println("another package's nil pointer", q.Val, q.Next == nil, ok)
	m, ok := lib.Interface(lib.Stone{Weight: 6}).(struct{ V interface{ Heft() int } })
	fmt.Println("another package's anonymous interface", m.V.Heft(), ok)
	fmt.Println(other.Heft(lib.Interface(lib.Stone{Weight: 7})))
	fmt.Println(other.Heft(lib.Interface(nil)))
	fmt.Println(other.Heft(struct{ V interface{ Heft() string } }{}))
	fmt.Println(other.Signatures(lib.Signatures()))
	fmt.Println(other.Drop(lib.UnexportedMethod()), lib.Drop(lib.UnexportedMethod()))
	_, ok = lib.NilPointerUnexported().(struct {
		Val  int
		Next *struct{ val int }
	})
	fmt.Println("another package's unexported field behind a pointer", ok)
}
