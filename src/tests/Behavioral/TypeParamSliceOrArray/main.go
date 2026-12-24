// A type parameter whose type set mixes a slice and an array of one element type: index, assign, len and the address of an
// element. A slice shares its elements with the caller's, an array parameter is a copy.
package main

import "fmt"

type Quad [4]int
type Ints []int
type pair struct{ a, b int }

func write[T interface{ []int | [4]int }](x T) int {
	x[2] = 50
	x[1]++
	x[0] += x[2]
	return x[0]
}

func read[T ~[]int | ~[4]int](x T, i int) int { return x[i] }

func total[T ~[]int | ~[4]int](x T) (n, sum int) {
	for i := 0; i < len(x); i++ {
		n += i
		sum += i * x[i]
	}
	return n + len(x)*100 + cap(x)*1000, sum
}

func address[T ~[]int | ~[4]int](x T) (*int, T) {
	p := &x[1]
	*p = 77
	return p, x
}

func copied[T ~[]int | ~[4]int](x T) (T, T) {
	y := x
	y[0] = -1
	return x, y
}

func named[T interface{ []E | [2]E }, E any](x T, e E) E {
	x[1] = e
	return x[0]
}

func field[T interface{ []pair | [2]pair }](x T) int {
	x[1].b = 9
	return x[0].a + x[1].b
}

func bytesOrText[T ~[3]byte | ~[]byte](x T) byte { return x[len(x)-1] }

type box[T []int | [4]int] struct{ v T }

func (b box[T]) at(i int) int      { return b.v[i] }
func (b *box[T]) set(i, v int)     { b.v[i] = v }
func (b *box[T]) ptr(i int) *int   { return &b.v[i] }
func (b box[T]) lost(i, v int) int { b.v[i] = v; return b.v[i] }

type cell[T ~[]int | ~[4]int] struct {
	val  T
	list []T
}

func (c cell[T]) address() bool { return &c.val[2] != nil }

func assigned[T ~[]int | ~[4]int](x, y T) (T, T) {
	p := &x[0]
	x = y
	y[0] = 8
	*p += 1
	return x, y
}

func elements[T ~[]int | ~[4]int](x T) ([]T, map[string]T, T) {
	xs := []T{x, x}
	xs[0][1] = 90
	p := &xs[1][2]
	*p = 91
	m := map[string]T{"k": x}
	x[3] = 92
	y := m["k"]
	func() { y[0] = 93 }()
	return xs, m, y
}

func zero[T ~[]int | ~[4]int]() (int, T) {
	var x T
	return len(x), x
}

func panics(f func()) {
	defer func() { fmt.Println("panic:", recover()) }()
	f()
}

func main() {
	s, a := []int{1, 2, 3, 4}, [4]int{1, 2, 3, 4}
	fmt.Println(write(s), s, write(a), a)
	fmt.Println(read(Ints{5, 6}, 1), read(Quad{5, 6, 7}, 2))
	fmt.Println(total([]int{1, 2, 3}))
	fmt.Println(total(Quad{1, 2, 3, 4}))

	p, r := address(s)
	*p = 78
	fmt.Println(*p, r, s)
	q, t := address(a)
	*q = 79
	fmt.Println(*q, t, a)

	fmt.Println(copied([]int{1, 2, 3, 4}))
	fmt.Println(copied(Quad{1, 2, 3, 4}))
	words := [2]string{"a", "b"}
	fmt.Println(named(words, "c"), words, named([]string{"x", "y"}, "z"))
	ps := []pair{{1, 2}, {3, 4}}
	fmt.Println(field(ps), ps, field([2]pair{{5, 6}, {7, 8}}))
	fmt.Println(bytesOrText([]byte("abc")), bytesOrText([3]byte{1, 2, 3}))

	bs, ba := box[[]int]{s}, box[[4]int]{a}
	bs.set(0, 100)
	ba.set(0, 200)
	*bs.ptr(1) = 101
	*ba.ptr(1) = 201
	fmt.Println(bs.at(0), bs.at(1), ba.at(0), ba.at(1), s, a)
	fmt.Println(bs.lost(2, 102), bs.at(2), ba.lost(2, 202), ba.at(2))
	bb := ba
	bb.set(3, 5)
	fmt.Println(ba.at(3), bb.at(3))

	var c cell[Quad]
	fmt.Println(&c.val[3] != nil, c.address(), len(c.val), c.val)
	cs := cell[[]int]{val: make([]int, 4)}
	fmt.Println(cs.address(), cs.list == nil)
	fmt.Println(assigned([]int{1, 2, 3, 4}, []int{5, 6, 7, 8}))
	fmt.Println(assigned([4]int{1, 2, 3, 4}, [4]int{5, 6, 7, 8}))
	fmt.Println(elements([]int{1, 2, 3, 4}))
	fmt.Println(elements(Quad{1, 2, 3, 4}))
	fmt.Println(zero[[]int]())
	fmt.Println(zero[[4]int]())
	fmt.Println(zero[Quad]())

	panics(func() { read([]int{1}, 3) })
	panics(func() { read([4]int{}, len(s)+1) })
	panics(func() { write[[]int](nil) })
}
