// The address of an element of a type parameter whose type set holds arrays of several lengths: a write through it reaches
// the array it was taken from, a local's, a field's or the caller's.
package main

import "fmt"

type digest interface{ [4]byte | [8]byte }

type sum4 [4]byte

type block[T digest] struct{ sum T }

func (b *block[T]) at(i int) *byte { return &b.sum[i] }

func wipe[T digest](d *T) {
	p := &(*d)[0]
	*p = 0
}

func local[T digest](d T) (T, byte) {
	p := &d[1]
	*p = 9
	d[1]++
	return d, *p
}

func captured[T ~[4]byte | ~[8]byte](d T) (*byte, func() T) {
	return &d[2], func() T { return d }
}

func reassigned[T digest](d, e T) (byte, T) {
	p := &d[0]
	d = e
	*p += 10
	return *p, e
}

type inner struct{ n int }

type outer struct {
	in inner
	v  [2]int
}

func (i *inner) inc() { i.n++ }

func fields[T ~[2]outer | ~[3]outer](x T) (int, T) {
	p := &x[1].in.n
	*p = 5
	q := &x[0].v[1]
	*q = 6
	r := &x[1]
	r.v[0] = 7
	x[1].in.inc()
	return *p + *q, x
}

func swap[T ~[2]int | ~[3]int](xs []T, i, j int) {
	p, q := &xs[i][0], &xs[j][1]
	*p, *q = *q, *p
}

func main() {
	d := [4]byte{1, 2, 3, 4}
	wipe(&d)
	fmt.Println(d)
	fmt.Println(local(d))
	fmt.Println(d)

	b := block[[8]byte]{sum: [8]byte{5, 6}}
	*b.at(1) = 7
	fmt.Println(b.sum)

	p, get := captured(sum4{1, 2, 3, 4})
	*p = 33
	fmt.Println(get())
	fmt.Println(reassigned([8]byte{1}, [8]byte{2}))

	x := [3]outer{}
	n, y := fields(x)
	fmt.Println(n, x, y)

	xs := [][2]int{{1, 2}, {3, 4}}
	swap(xs, 0, 1)
	fmt.Println(xs)
}
