package main

import "fmt"

type trio [3]int

type bytes4 [4]byte

type holder[T ~[3]int] struct {
	arr T
	n   int
}

// A zero local sliced with variable bounds.
func zeroVar[T ~[3]int](lo int) T {
	var x T
	s := x[lo:]
	s[0] = 9
	t := x[:lo]
	t[0] = 8
	return x
}

// A local whose address is taken, then sliced.
func boxed[T ~[3]int](a T) (T, int) {
	p := &a
	s := a[1:]
	s[0] = 21
	q := (*p)[:2]
	q[0] = 20
	return *p, len(q)
}

// Through a pointer parameter.
func viaPtr[T ~[3]int](p *T, lo int) {
	s := (*p)[lo:]
	s[0] = 31
	u := (*p)[:1]
	u[0] = 30
}

// A field of a generic struct, by value and through a pointer.
func field[T ~[3]int](h holder[T], hp *holder[T]) (T, int) {
	s := h.arr[1:]
	s[0] = 41
	t := hp.arr[:]
	t[2] = 42
	return h.arr, len(s) + cap(t)
}

// An element of a slice of the type parameter.
func elem[T ~[3]int](xs []T, i int) {
	s := xs[i][1:]
	s[1] = 51
	xs[0][:][0] = 50
}

// Range over a slice of it, copy into it, and a slice of a slice.
func more[T ~[3]int](a T) (T, int) {
	sum := 0
	for i, v := range a[1:] {
		sum += i * v
	}
	n := copy(a[:], []int{7, 7})
	a[:][1:][1] = 6
	return a, sum + n
}

// A closure that slices the captured parameter.
func closure[T ~[3]int](a T) T {
	f := func(lo int) { a[lo:][0] = 61 }
	f(0)
	f(2)
	return a
}

// Three-index forms with variable bounds, and append within and past the capacity.
func three[T ~[3]int](a T, lo, hi, max int) (T, []int) {
	s := a[lo:hi:max]
	s = append(s, 71)
	s = append(s, 72)
	s[0] = 70
	return a, s
}

// A byte array core type: slices handed to string and copy.
func bytesOf[T ~[4]byte](a T) (string, T) {
	copy(a[1:], "xy")
	return string(a[:3]), a
}

// An element type that is itself a type parameter.
func gen[T ~[2]E, E any](a T, v E) T {
	s := a[1:]
	s[0] = v
	return a
}

// Passing the slice on.
func bump(s []int) {
	for i := range s {
		s[i]++
	}
}

func pass[T ~[3]int](a T) T {
	bump(a[:])
	bump(a[2:])
	return a
}

func main() {
	fmt.Println(zeroVar[trio](1), zeroVar[[3]int](2))
	fmt.Println(boxed(trio{1, 2, 3}))
	fmt.Println(boxed([3]int{1, 2, 3}))
	t := trio{1, 2, 3}
	viaPtr(&t, 2)
	q := [3]int{4, 5, 6}
	viaPtr(&q, 1)
	fmt.Println(t, q)
	h := holder[trio]{arr: trio{1, 2, 3}}
	var hz holder[[3]int]
	fmt.Println(field(h, &h))
	fmt.Println(h.arr)
	fmt.Println(field(hz, &hz))
	fmt.Println(hz.arr)
	xs := []trio{{1, 2, 3}, {4, 5, 6}}
	elem(xs, 1)
	ys := make([][3]int, 2)
	elem(ys, 0)
	fmt.Println(xs, ys)
	fmt.Println(more(trio{1, 2, 3}))
	fmt.Println(more([3]int{1, 2, 3}))
	fmt.Println(closure(t), closure(q), t, q)
	fmt.Println(three(t, 0, 1, 2))
	fmt.Println(three(q, 1, 2, 3))
	fmt.Println(bytesOf(bytes4{'a', 'b', 'c', 'd'}))
	fmt.Println(bytesOf([4]byte{'a', 'b', 'c', 'd'}))
	fmt.Println(gen([2]string{"a", "b"}, "z"), gen([2]trio{}, trio{1}))
	fmt.Println(pass(t), pass(q), t, q)
}
