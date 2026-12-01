package main

import (
	"fmt"

	"go2cs/probe/lib"
)

type inner struct {
	V [2]int
}

type embeds struct {
	inner
	N int
}

type innerAlias = inner

type viaAlias struct {
	innerAlias
	N int
}

// holder has the array one plain field down.
type holder struct {
	in inner
}

type embedsHolder struct {
	holder
	N int
}

type two struct {
	inner
	lib.Inner
	N int
}

type plain struct{ a, b int }

type embedsPlain struct {
	plain
	N int
}

func zero[T any]() (z T) { return }

func mk() (e embeds) { e.N = 4; return }

func main() {
	// 1: the outer type is another package's
	a := lib.Outer{N: 1}
	a.V[1] = 2
	fmt.Println("foreign outer:", len(a.V), a.V)
	m := lib.Mixed{N: 1}
	m.SetW(0, 3)
	fmt.Println("mixed:", len(m.V), m.W())

	// 2: an unnamed struct type
	u := struct {
		inner
		N int
	}{N: 1}
	u.V[0] = 5
	fmt.Println("unnamed:", len(u.V), u.V)

	// 3: an alias embed, a holder one field down, two embeds
	fmt.Println("alias:", len(viaAlias{N: 1}.V))
	fmt.Println("holder:", len(embedsHolder{N: 1}.in.V))
	t := two{N: 1}
	t.inner.V[0], t.Inner.V[1] = 6, 7
	fmt.Println("two:", t.inner.V, t.Inner.V)

	// 4: empty literal, new, generic zero, named result, array and map of the type
	e := embeds{}
	e.V[0] = 1
	p := new(embeds)
	p.V[1] = 2
	z := zero[embeds]()
	fmt.Println("empty, new, zero:", e.V, p.V, len(z.V))
	r := mk()
	r.V[0] = 8
	fmt.Println("named result:", r.V, r.N)
	var arr [2]embeds
	arr[1].V[1] = 9
	mm := map[string]embeds{}
	fmt.Println("array, map miss:", arr[1].V, len(mm["x"].V))

	// 5: the embed passed as a zero value, and a plain embed
	var in inner
	q := embeds{inner: in, N: 1}
	q.V[0] = 3
	fmt.Println("passed zero:", q.V, in.V)
	fmt.Println("plain:", embedsPlain{N: 1}.a, embedsPlain{plain: plain{}, N: 2}.N)

	// 6: a literal inside a literal, and a pointer to one
	type wrap struct {
		e embeds
		p *embeds
	}
	w := wrap{e: embeds{N: 1}, p: &embeds{N: 2}}
	w.e.V[0], w.p.V[1] = 1, 2
	fmt.Println("nested:", w.e.V, w.p.V)
}
