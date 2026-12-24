package main

import "fmt"

// A copy in generic code whose source, a variable of the same function, is then given another value as a whole.

type bay[E any] struct {
	V E
	n int
}

type twin[E any] struct {
	V E
	n int
}

type rack[E any] struct{ s bay[E] }

type mark struct {
	at   [2]int
	name string
}

func wholeKept[E any](x, y bay[E]) []bay[E] {
	o := x
	x = y
	return []bay[E]{o}
}

func wholeSwapped[E any](x, y bay[E]) []bay[E] {
	o := x
	x, y = y, x
	return []bay[E]{o}
}

func wholeMapped[E any](x, y bay[E]) map[int]bay[E] {
	o := x
	x = y
	return map[int]bay[E]{1: o}
}

func wholeField[E any](x, y bay[E]) []E {
	o := x.V
	x = y
	return []E{o}
}

func wholeInner[E any](x rack[E], y bay[E]) []bay[E] {
	o := x.s
	x.s = y
	return []bay[E]{o}
}

func wholeOuter[E any](x, y rack[E]) []bay[E] {
	o := x.s
	x = y
	return []bay[E]{o}
}

func wholeElement[E any](a, b E) []E {
	x, y := [2]E{a, a}, [2]E{b, b}
	o := x[1]
	x = y
	return []E{o}
}

func wholeElements[E any](a, b bay[E]) []bay[E] {
	x := [2]bay[E]{a, a}
	o := x[1]
	x[1] = b
	return []bay[E]{o, x[1]}
}

func wholeVar[E any](x, y bay[E]) []bay[E] {
	var o = x
	var u bay[E] = x
	x = y
	return []bay[E]{o, u}
}

func wholeTwo[E any](x, y bay[E]) []bay[E] {
	o, n := x, 1
	x = y
	return []bay[E]{o}[:n]
}

func wholeIf[E any](x, y bay[E]) []bay[E] {
	if o := x; y.n > 0 {
		x = y
		return []bay[E]{o}
	}
	return nil
}

func wholeLiteral[E any](x, y bay[E]) []bay[E] {
	return func() []bay[E] {
		o := x
		x = y
		return []bay[E]{o}
	}()
}

func wholeRange[E any](x bay[E], ys []bay[E]) []bay[E] {
	o := x
	for _, x = range ys {
	}
	return []bay[E]{o}
}

func wholeLookup[E any](x bay[E], m map[string]bay[E]) []bay[E] {
	o := x
	x, _ = m["k"]
	return []bay[E]{o}
}

func (x bay[E]) wholeReceiver(y bay[E]) []bay[E] {
	o := x
	x = y
	return []bay[E]{o}
}

func wholeCore[E ~[2]int](x, y E) []E {
	o := x
	x = y
	return []E{o, x}
}

func wholeConverted[E any](x, y bay[E]) []twin[E] {
	o := twin[E](x)
	x = y
	return []twin[E]{o}
}

func wholeTwice[E any](x, y bay[E]) []bay[E] {
	o := twin[E](x)
	b := bay[E](o)
	o = twin[E](y)
	return []bay[E]{b}
}

func wholeAssigns[E any](name string, a, b func() E) {
	s := func(f func() E) bay[E] { return bay[E]{V: f(), n: 1} }
	fmt.Println(name, "kept", wholeKept(s(a), s(b)), wholeSwapped(s(a), s(b)), wholeMapped(s(a), s(b)))
	fmt.Println(name, "part", wholeField(s(a), s(b)), wholeInner(rack[E]{s(a)}, s(b)), wholeOuter(rack[E]{s(a)}, rack[E]{s(b)}))
	fmt.Println(name, "element", wholeElement(a(), b()), wholeElements(s(a), s(b)))
	fmt.Println(name, "declared", wholeVar(s(a), s(b)), wholeTwo(s(a), s(b)), wholeIf(s(a), s(b)), wholeLiteral(s(a), s(b)))
	fmt.Println(name, "written", wholeRange(s(a), []bay[E]{s(b)}), wholeLookup(s(a), map[string]bay[E]{"k": s(b)}), s(a).wholeReceiver(s(b)))
	fmt.Println(name, "converted", wholeConverted(s(a), s(b)), wholeTwice(s(a), s(b)))
}

func laterWrites() {
	wholeAssigns("array", func() [2]int { return [2]int{1, 2} }, func() [2]int { return [2]int{8, 9} })
	wholeAssigns("struct", func() mark { return mark{[2]int{1, 2}, "a"} }, func() mark { return mark{[2]int{8, 9}, "b"} })
	wholeAssigns("int", func() int { return 1 }, func() int { return 8 })
	fmt.Println("core", wholeCore([2]int{1, 2}, [2]int{8, 9}))
}
