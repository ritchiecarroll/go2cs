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

func wholeForInit[E any](x, y bay[E]) (out []bay[E]) {
	for o, i := x, 0; i < 2; i++ {
		out = append(out, o)
		x = y
	}
	return
}

func wholeLiteralParam[E any](x, y bay[E]) (out []bay[E]) {
	func(v bay[E]) {
		x = y
		out = append(out, v)
	}(x)
	again := func(v bay[E]) {
		x = bay[E]{V: y.V, n: 5}
		out = append(out, v)
	}
	again(x)
	return
}

func (x bay[E]) shown() string { return fmt.Sprint(x) }

func wholeMethodValue[E any](x, y bay[E]) string {
	f := x.shown
	x = y
	return f()
}

func (x bay[E]) show(out *[]string) { *out = append(*out, x.shown()) }

func wholeDeferred[E any](x, y bay[E]) (out []string) {
	func() {
		defer x.show(&out)
		x = y
	}()
	return
}

func wholeAssigns[E any](name string, a, b func() E) {
	s := func(f func() E) bay[E] { return bay[E]{V: f(), n: 1} }
	fmt.Println(name, "kept", wholeKept(s(a), s(b)), wholeSwapped(s(a), s(b)), wholeMapped(s(a), s(b)))
	fmt.Println(name, "part", wholeField(s(a), s(b)), wholeInner(rack[E]{s(a)}, s(b)), wholeOuter(rack[E]{s(a)}, rack[E]{s(b)}))
	fmt.Println(name, "element", wholeElement(a(), b()), wholeElements(s(a), s(b)))
	fmt.Println(name, "declared", wholeVar(s(a), s(b)), wholeTwo(s(a), s(b)), wholeIf(s(a), s(b)), wholeLiteral(s(a), s(b)))
	fmt.Println(name, "written", wholeRange(s(a), []bay[E]{s(b)}), wholeLookup(s(a), map[string]bay[E]{"k": s(b)}), s(a).wholeReceiver(s(b)))
	fmt.Println(name, "converted", wholeConverted(s(a), s(b)), wholeTwice(s(a), s(b)))
	fmt.Println(name, "later", wholeForInit(s(a), s(b)), wholeLiteralParam(s(a), s(b)), wholeMethodValue(s(a), s(b)), wholeDeferred(s(a), s(b)))
}

// The same with a type parameter that is an array: its struct is written in place, and so is one element of it.

type gate[E ~[2]int] struct {
	V E
	n int
}

func coreKept[E ~[2]int](x, y gate[E]) []gate[E] {
	o := x
	x = y
	return []gate[E]{o, x}
}

func coreField[E ~[2]int](x, y gate[E]) []E {
	o := x.V
	x = y
	return []E{o}
}

func coreSlice[E ~[2]int](x, y gate[E]) ([]int, gate[E]) {
	s := x.V[:]
	x = y
	return s, x
}

func coreElement[E ~[2]int](x gate[E]) []gate[E] {
	o := x
	x.V[0] = 9
	return []gate[E]{o, x}
}

func coreForInit[E ~[2]int](x, y gate[E]) (out []gate[E]) {
	for o, i := x, 0; i < 2; i++ {
		out = append(out, o)
		x = y
	}
	return
}

func coreLiteralParam[E ~[2]int](x, y gate[E]) (out []gate[E]) {
	func(v gate[E]) {
		x = y
		out = append(out, v)
	}(x)
	func(v gate[E]) {
		x.V[1] = 7
		out = append(out, v, x)
	}(x)
	return
}

type point struct{ x, y int }

func coreNested[E ~[2][2]int](x E) []E {
	o := x
	x[0][1] = 77
	return []E{o, x}
}

func coreNestedField[E ~[2]point](x E) []E {
	o := x
	x[1].y = 77
	return []E{o, x}
}

func coreNestedLiteral[E ~[2][2]int](x E) (out []E) {
	func(v E) {
		x[1][0]++
		out = append(out, v)
	}(x)
	return
}

// The caller writes its array and closes the channel while the function ranges over it.
func rangedChannel[E any](v *E, done chan bool) []E {
	o := *v
	for range done {
	}
	return []E{o}
}

func rangedChannelParam[E any](v E, done chan bool) []E {
	for range done {
	}
	return []E{v}
}

func (x gate[E]) shown() string { return fmt.Sprint(x) }

func coreMethodValue[E ~[2]int](x, y gate[E]) (string, string) {
	f := x.shown
	x.V[0] = 9
	g := x.shown
	x = y
	return f(), g()
}

func laterWrites() {
	wholeAssigns("array", func() [2]int { return [2]int{1, 2} }, func() [2]int { return [2]int{8, 9} })
	wholeAssigns("struct", func() mark { return mark{[2]int{1, 2}, "a"} }, func() mark { return mark{[2]int{8, 9}, "b"} })
	wholeAssigns("int", func() int { return 1 }, func() int { return 8 })
	fmt.Println("core", wholeCore([2]int{1, 2}, [2]int{8, 9}))
	x, y := gate[[2]int]{[2]int{1, 2}, 1}, gate[[2]int]{[2]int{8, 9}, 2}
	fmt.Println("core", coreKept(x, y), coreField(x, y), coreElement(x), coreForInit(x, y), coreLiteralParam(x, y))
	fmt.Println(coreSlice(x, y))
	fmt.Println(coreMethodValue(x, y))
	fmt.Println("core arguments", x, y)
	fmt.Println(coreNested([2][2]int{{1, 2}, {3, 4}}), coreNestedField([2]point{{1, 2}, {3, 4}}), coreNestedLiteral([2][2]int{{1, 2}, {3, 4}}))
	later := func(f func(chan bool) [][2]int, buf []int) [][2]int {
		done := make(chan bool)
		started := make(chan bool)
		go func() {
			<-started
			done <- true // the function has bound its copy: it receives now
			buf[0] = 77
			close(done)
		}()
		close(started)
		return f(done)
	}
	buf := [2]int{1, 2}
	fmt.Println(later(func(done chan bool) [][2]int { return rangedChannel(&buf, done) }, buf[:]))
	arg := [2]int{1, 2}
	fmt.Println(later(func(done chan bool) [][2]int { return rangedChannelParam(arg, done) }, arg[:]))
}
