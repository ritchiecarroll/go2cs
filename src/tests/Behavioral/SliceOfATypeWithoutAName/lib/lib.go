package lib

import "fmt"

type Namer interface{ Name() string }

type Item struct{ N string }

func (i *Item) Name() string { return i.N }

// plain, small and box are not exported, and a caller has them from Plains, Smalls and Boxes.
type plain struct{ n string }

func (p *plain) Name() string { return p.n }

type small int

func (s small) Name() string { return fmt.Sprint("s", int(s)) }

type box[T any] struct{ v T }

func (b box[T]) Name() string { return fmt.Sprint("b", b.v) }

func Plains(names ...string) (r []*plain) {
	for _, n := range names {
		r = append(r, &plain{n})
	}
	return
}
func Smalls(n int) (r []small) {
	for i := range n {
		r = append(r, small(i+1))
	}
	return
}
func Boxes[T any](vs ...T) (r []box[T]) {
	for _, v := range vs {
		r = append(r, box[T]{v})
	}
	return
}

func Join[T Namer](s []T) (r string) {
	for _, x := range s {
		r += x.Name() + " "
	}
	return
}
func Many[T Namer](s ...T) string { return Join(s) }
func Fill[T Namer](s []T, x T) {
	for i := range s {
		s[i] = x
	}
}

// Loop calls f before it reads each element: what f stores is what it reads.
func Loop[T Namer](s []T, f func(int)) (r string) {
	for i := range s {
		f(i)
		r += s[i].Name() + " "
	}
	return
}
func First[T Namer](s []T) T { return s[0] }
