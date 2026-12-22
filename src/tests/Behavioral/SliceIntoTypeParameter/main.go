// A value of type []E is assigned to a type parameter S ~[]E: Go converts it without a call, at every position that
// assigns, and the two values share their elements.
package main

import (
	"errors"
	"fmt"
)

type source[E any] interface{ Get() []E }

type box[E any] struct{ items []E }

func (b *box[E]) Get() []E { return b.items }

type holder[S ~[]E, E any] struct {
	value S
	byKey map[string]S
}

// apply is urfave/cli's SliceFlag: the destination is written through a pointer, from a closure too.
func apply[T source[E], S ~[]E, E any](target T, destination *S) func() {
	*destination = target.Get()
	return func() { *destination = target.Get() }
}

func positions[S ~[]E, E any](in []E, ch chan S) []S {
	var a S
	a = in
	var b S = in
	h := holder[S, E]{value: in, byKey: map[string]S{"lit": in}}
	h.value = in
	h.byKey["set"] = in
	list := []S{in, 2: in}
	list[1] = in
	list = append(list, in, (in))
	a, b = in, in
	ch <- in
	func() S { return in }()[0] = in[0]
	return append(list, a, b, h.value, h.byKey["lit"], h.byKey["set"], <-ch)
}

func made[S ~[]E, E any](n int, e E) (S, S) { return make([]E, n), []E{e} }

func length[S ~[]E, E any](s S, more ...S) int {
	n := len(s)
	for _, m := range more {
		n += len(m)
	}
	return n
}

func pass[S ~[]E, E any](in []E) int { return length[S](in, in, in) }

func fetch[E any](s source[E], fail bool) ([]E, error) {
	if fail {
		return nil, errors.New("no items")
	}
	return s.Get(), nil
}

func forward[S ~[]E, E any](s source[E], fail bool) (S, error) { return fetch(s, fail) }

func tuples[S ~[]E, E any](s source[E], out *S) (err error) {
	*out, err = fetch(s, false)
	byKey := map[string]S{}
	byKey["k"], err = fetch(s, false)
	var last S
	for i := 0; i < 2; last, err = fetch(s, i == 2) {
		i++
	}
	fmt.Println(byKey, last == nil)
	return err
}

func back[S ~[]E, E any](s S) ([]E, error) { return keep(s) }

func keep[S any](s S) (S, error) { return s, nil }

func convert[S2 ~[]E, S1 ~[]E, E any](s S1) S2 { return S2(s) }

func text[S ~[]byte](s string) S { return S(s) }

func runes[S ~[]rune](s string) S { return S(s) }

func share[S ~[]E, E any](in []E, e E) S {
	var s S = in
	in[0] = e
	return s
}

type ints []int

func (i ints) Sum() (n int) {
	for _, v := range i {
		n += v
	}
	return n
}

type summer interface {
	~[]int
	Sum() int
}

func sum[S summer](in []int) int {
	var s S = in
	return s.Sum()
}

func empty[S ~[]E, E any](s source[E]) bool {
	var v S = s.Get()
	return v == nil
}

func main() {
	var d ints
	b := &box[int]{[]int{1, 2}}
	update := apply(b, &d)
	fmt.Println(d, d.Sum())
	b.items = []int{3, 4, 5}
	update()
	fmt.Println(d, d.Sum())

	all := positions([]int{6, 7}, make(chan ints, 1))
	fmt.Printf("%d %T %v\n", len(all), all[len(all)-1], all)

	zero, one := made[ints](2, 8)
	fmt.Printf("%T %v %T %v\n", zero, zero, one, one)
	fmt.Println(pass[ints]([]int{1, 2}))

	f, err := forward[ints](b, false)
	fmt.Printf("%T %v %v\n", f, f, err)
	f, err = forward[ints](b, true)
	fmt.Println(f == nil, err)
	fmt.Println(tuples(b, &d), d)

	plain, _ := back(d)
	fmt.Printf("%T %v\n", plain, plain)
	fmt.Printf("%T %T\n", convert[[]int](d), convert[ints](plain))
	fmt.Println(string(text[[]byte]("text")), len(runes[[]rune]("héé")))
	fmt.Println(share[ints]([]int{1, 2}, 9), sum[ints]([]int{4, 5}), empty[ints](&box[int]{}), empty[ints](b))
}
