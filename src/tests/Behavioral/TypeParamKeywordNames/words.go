package main

import (
	"fmt"

	"TypeParamKeywordNames/lib"
)

type not struct{ x int }

type holder struct {
	lib.Not[int]
	*lib.Closed[string]
	from lib.From
	list []lib.Nint[rune]
}

type getter interface{ Get() int }

// words uses types of another package that have renamed names there and are unexported.
func words() {
	h := holder{lib.Not[int]{V: 4}, &lib.Closed[string]{V: "c"}, lib.From{N: 2}, []lib.Nint[rune]{{V: 'x'}}}
	h.Set("d")
	fmt.Println(h.Get(), h.Closed.V, h.from.Next(), h.list, not{3}, getter(h).Get(), lib.NotInt{V: 6})
	first := lib.Froms()[0]
	func() { first.N += 5 }()
	r := lib.Runes()["a"]
	p := &r
	p.N++
	n, f := lib.Pair()
	fmt.Println(first.Next(), r.Do(), n.Get(), f.Next(), append(lib.Froms(), lib.From{N: 7}), lib.Rune{N: 8})
	pick := func() (n lib.Not[string]) { n.V = "p"; return }
	ch := make(chan lib.Not[string], 1)
	ch <- pick()
	fmt.Println((<-ch).Get(), new(lib.Nint[bool]).V, map[lib.From]lib.Not[int]{first: {V: 1}})
	for _, x := range []any{h.Not, n, h.from, r, h.list[0]} {
		switch y := x.(type) {
		case lib.Not[int]:
			fmt.Printf("int %v ", y.Get())
		case lib.Not[string], lib.Nint[rune]:
			fmt.Printf("%v ", y)
		case lib.From:
			fmt.Printf("from %d ", y.Next())
		}
		fmt.Printf("%T\n", x)
	}
}
