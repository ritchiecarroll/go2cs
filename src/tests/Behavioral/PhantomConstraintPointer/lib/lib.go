package lib

import "errors"

// Sized names its type parameter in no method, so a type's methods never say which Sized it satisfies.
type Sized[T any] interface{ Size() *int }

type Res struct{ N int }

func (r *Res) Size() *int { return &r.N }

// Holder is a generic type over such a pair: this package and its importers have to name one C# type for one Go type.
type Holder[R Sized[T], T any] struct {
	Item R
	All  []T
}

func (h *Holder[R, T]) Add(v T) int {
	h.All = append(h.All, v)
	*h.Item.Size() += len(h.All)
	return *h.Item.Size()
}

func NewHolder() *Holder[*Res, int] { return &Holder[*Res, int]{Item: &Res{}} }

func Grow[R Sized[T], T any](h *Holder[R, T], r R, all []T) (R, int) {
	h.Item = r
	*r.Size() += len(all)
	return h.Item, *h.Item.Size()
}

// cursor has an unexported method: only this package's types satisfy it.
type cursor[T any] interface{ next() *string }

type Page struct {
	Names []string
	Next  string
}

func (p *Page) next() *string { return &p.Next }

type Set[T any] struct{ All []T }

func Paginate[R cursor[T], T any](s *Set[T], size int, res R, set func(R, []T)) (R, error) {
	if size > len(s.All) {
		var zero R
		return zero, errors.New("too few")
	}
	set(res, s.All[:size])
	*res.next() = "after " + string(rune('0'+size))
	return res, nil
}

func Ints() (*Page, error) {
	return Paginate(&Set[int]{[]int{7, 8, 9}}, 2, &Page{}, func(p *Page, page []int) {
		for _, v := range page {
			p.Names = append(p.Names, string(rune('0'+v)))
		}
	})
}
