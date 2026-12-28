package main

import "fmt"

// Conversions between a type parameter whose core type is an array and that array, and of a slice parameter to one (issue 153).
// Each result is a copy, with the arrays inside its elements, and has the constraint's length.

type addr [4]byte

type convPair struct{ x, y int }

func toArray[T ~[4]byte](t T) [4]byte { return [4]byte(t) }

func fromArray[T ~[4]byte](a [4]byte) T { return T(a) }

func roundTrip[T ~[4]byte](t T) T {
	a := [4]byte(t)
	a[0]++
	return T(a)
}

func toNamed[T ~[4]byte](t T) addr { return addr(t) }

func fromNamed[T ~[4]byte](a addr) T { return T(a) }

func assign[T ~[4]byte](t T) [4]byte {
	var a [4]byte
	a = [4]byte(t)
	a[3] = 9
	return a
}

func between[T, U ~[4]byte](t T) U { return U(t) }

func convElems[E any, T ~[2]E](t T) [2]E { return [2]E(t) }

func fromSlice[T ~[4]byte](s []byte) T { return T(s) }

func structs[T ~[2]convPair](t T) [2]convPair {
	a := [2]convPair(t)
	a[0].x = 100
	return a
}

type convGrid [2][2]int

type tagged [4]byte

func (t tagged) Tag() string { return fmt.Sprint("tag", t[0]) }

type again addr

func nested[T ~[2][2]int](t T) ([2][2]int, T) {
	a := [2][2]int(t)
	a[0][0] = 100
	b := T(a)
	b[1][1] = 200
	return a, b
}

func withMethod[T interface {
	~[4]byte
	Tag() string
}](t T) (string, [4]byte) {
	a := [4]byte(t)
	a[0] = 9
	return T(a).Tag() + t.Tag(), a
}

func convExact[T [4]byte | addr](t T) [4]byte { return [4]byte(t) }

func fromSliceParam[S ~[]byte](s S) [4]byte { return [4]byte(s) }

func bothParams[T ~[4]byte, S ~[]byte](s S) T { return T(s) }

func namedFromSlice[S ~[]byte](s S) addr { return addr(s) }

func used[T ~[4]byte](t T) int {
	sum := 0
	for _, x := range [4]byte(t) {
		sum += int(x)
	}
	m := map[[4]byte]int{[4]byte(t): sum}
	var i any = [4]byte(t)
	_, ok := i.([4]byte)
	if [4]byte(t) == ([4]byte{1, 2, 3, 4}) && ok {
		return m[[4]byte(t)] + len([4]byte(t))
	}
	return -1
}

type buf []byte

type box[T ~[4]byte] struct{ v T }

func (b *box[T]) set(a [4]byte) { b.v = T(a) }
func (b *box[T]) get() [4]byte  { return [4]byte(b.v) }

func short[T ~[4]byte](s []byte) (r string) {
	defer func() { r = fmt.Sprint(recover()) }()
	return fmt.Sprint(T(s))
}

type vec[E any] [2]E

type convEmpty [0]int

type convHolder struct {
	name string
	bits [2]int
}

func toVec[E any, T ~[2]E](t T) vec[E] { return vec[E](t) }

func fromVec[E any, T ~[2]E](a vec[E]) T { return T(a) }

func zeroLength[T ~[0]int](t T) [0]int { return [0]int(t) }

func store[T ~[2]convHolder](t T, into *[2]convHolder) {
	*into = [2]convHolder(t)
	into[0].bits[0] = 50
}

func assignNested[T ~[2][2]int](t T) ([2][2]int, T) {
	var a [2][2]int
	a = [2][2]int(t)
	a[0][0] = 60
	var u T
	u = T(a)
	u[1][1] = 70
	return a, u
}

func pass[T ~[2]convHolder](t T) string { return change([2]convHolder(t)) }

func change(a [2]convHolder) string { a[1].bits[1] = 80; return fmt.Sprint(a) }

func field[T ~[2]convHolder](t T) struct{ v [2]convHolder } {
	s := struct{ v [2]convHolder }{[2]convHolder(t)}
	s.v[0].bits[1] = 90
	return s
}

func list[T ~[2]convHolder](t T) [][2]convHolder {
	l := [][2]convHolder{[2]convHolder(t)}
	l = append(l, [2]convHolder(t))
	l[0][0].bits[0], l[1][1].bits[0] = 91, 92
	return l
}

func send[T ~[2]convHolder](t T) [2]convHolder {
	c := make(chan [2]convHolder, 1)
	c <- [2]convHolder(t)
	r := <-c
	r[0].bits[0] = 93
	return r
}

func capture[T ~[2]int](t T) func() [2]int {
	a := [2]int(t)
	t[0] = 7
	return func() [2]int { a[1]++; return a }
}

func convIndex[T ~[2]int](t T, i int) int { return [2]int(t)[i] }

func many[T ~[2]int](ts ...T) (r [][2]int) {
	for _, t := range ts {
		r = append(r, [2]int(t))
	}
	return
}

type cell struct{ a [2]int }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics:", r)
		}
	}()
	f()
}

func Asserted[T ~[4]byte](x any) [4]byte {
	v, _ := x.(T)
	return [4]byte(v)
}

func Declared[T ~[4]byte]() [4]byte {
	var v T
	return [4]byte(v)
}

func Missed[T ~[4]byte](m map[string]T) [4]byte { return [4]byte(m["none"]) }

func Received[T ~[4]byte](c chan T) [4]byte { return [4]byte(<-c) }

func Cells[T ~[3]cell](x any) [3]cell {
	v, _ := x.(T)
	return [3]cell(v)
}

func Back[T ~[4]byte]() T {
	var a [4]byte
	return T(a)
}

func conversions() {
	a, b := [4]byte{1, 2, 3, 4}, addr{5, 6, 7, 8}
	x := toArray(a)
	x[0] = 77
	fmt.Println(a, x, toArray(b))
	y := fromArray[addr](a)
	y[1] = 66
	fmt.Println(a, y, fromArray[[4]byte](a))
	fmt.Printf("%T %T\n", fromArray[addr](a), fromArray[[4]byte](a))
	fmt.Println(roundTrip(a), roundTrip(b), a, b)
	fmt.Println(toNamed(a), toNamed(b), fromNamed[addr](b), fromNamed[[4]byte](b))
	fmt.Println(assign(a), assign(b), a, b)
	z := between[[4]byte, addr](a)
	z[2] = 55
	fmt.Println(z, between[addr, [4]byte](b), a)
	fmt.Println(convElems([2]string{"p", "q"}), len(convElems([2]int{1, 2})))
	fmt.Println(fromSlice[addr]([]byte{1, 2, 3, 4, 5}))
	ps := [2]convPair{{1, 2}, {3, 4}}
	fmt.Println(structs(ps), ps)
	var zero addr
	fmt.Println(toArray(zero), len(toArray(zero)))
	g := convGrid{{1, 2}, {3, 4}}
	ga, gb := nested(g)
	fmt.Println(g, ga, gb)
	ha, hb := nested([2][2]int{{5, 6}, {7, 8}})
	fmt.Println(ha, hb)
	fmt.Println(withMethod(tagged{1, 2, 3, 4}))
	fmt.Println(convExact(a), convExact(b))
	bs := buf{1, 2, 3, 4, 5}
	k, l, m := fromSliceParam(bs), bothParams[addr](bs), namedFromSlice(bs)
	bs[0] = 90
	fmt.Println(k, l, m, bs, fromSlice[[4]byte](bs))
	fmt.Println(used(a), used(b), used(addr{1, 2, 3, 4}))
	fmt.Println(toArray(again{4, 3, 2, 1}), fromArray[again](a), toNamed(again{1}))
	c := box[addr]{}
	c.set(a)
	d := c.get()
	d[0] = 200
	fmt.Println(a, c, d, short[addr](nil), short[[4]byte]([]byte{1}))
}

func conversionCopies() {
	fmt.Println(toVec([2]string{"a", "b"}), fromVec[int, [2]int](vec[int]{3, 4}), len(zeroLength(convEmpty{})), zeroLength([0]int{}))
	hs := [2]convHolder{{"p", [2]int{1, 2}}, {"q", [2]int{3, 4}}}
	var into [2]convHolder
	store(hs, &into)
	fmt.Println(hs, into)
	g := [2][2]int{{1, 2}, {3, 4}}
	a, u := assignNested(g)
	fmt.Println(g, a, u)
	fmt.Println(pass(hs), hs)
	fmt.Println(field(hs), hs)
	fmt.Println(list(hs), hs)
	fmt.Println(send(hs), hs)
	p := [2]int{5, 6}
	f := capture(p)
	f()
	fmt.Println(f(), p, convIndex(p, 1), many(p, [2]int{8, 9}))
}

func conversionZeros() {
	c, d := make(chan [4]byte), make(chan addr)
	close(c)
	close(d)
	try("asserted", func() { r := Asserted[[4]byte](1); fmt.Println("asserted", len(r), r) })
	try("asserted named", func() { r := Asserted[addr](1); fmt.Println("asserted named", len(r), r) })
	try("declared", func() { r := Declared[[4]byte](); fmt.Println("declared", len(r), r) })
	try("declared named", func() { r := Declared[addr](); fmt.Println("declared named", len(r), r) })
	try("missed", func() { r := Missed(map[string][4]byte{}); fmt.Println("missed", len(r), r) })
	try("missed named", func() { r := Missed(map[string]addr{}); fmt.Println("missed named", len(r), r) })
	try("received", func() { r := Received(c); fmt.Println("received", len(r), r) })
	try("received named", func() { r := Received(d); fmt.Println("received named", len(r), r) })
	try("cells", func() { r := Cells[[3]cell](1); fmt.Println("cells", len(r), r) })
	try("back", func() { r := Back[[4]byte](); fmt.Println("back", len(r), r, Back[addr]()) })
	try("box", func() { r := (&box[[4]byte]{}).get(); fmt.Println("box", len(r), r) })
}

func arrayConversions() {
	conversions()
	conversionCopies()
	conversionZeros()
}
