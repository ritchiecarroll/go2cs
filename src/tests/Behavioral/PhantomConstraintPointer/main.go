package main

import (
	"fmt"

	"go2cs/PhantomConstraintPointer/lib"
)

type listParams interface{ cursorPtr() *string }

// listResult names T in no method: a pointer's methods do not say which listResult it satisfies.
type listResult[T any] interface{ nextCursorPtr() *string }

type params struct{ Cursor string }

func (p *params) cursorPtr() *string { return &p.Cursor }

type result struct {
	Names []string
	Next  string
}

func (r *result) nextCursorPtr() *string { return &r.Next }

type set[T any] struct{ all []T }

func paginateList[P listParams, R listResult[T], T any](s *set[T], size int, p P, res R, fill func(R, []T)) (R, error) {
	from := len(*p.cursorPtr())
	to := min(from+size, len(s.all))
	if from >= len(s.all) {
		var zero R
		return zero, fmt.Errorf("no page at %q", *p.cursorPtr())
	}
	fill(res, s.all[from:to])
	if to < len(s.all) {
		*res.nextCursorPtr() = *p.cursorPtr() + "xx"
	}
	return res, nil
}

// own is main's type for the library's constraint, whose method is exported.
type own struct{ size int }

func (o *own) Size() *int { return &o.size }

// grow forwards its own type parameter as the one the constraint's methods leave open.
func grow[T any](o *own, all ...T) int {
	_, n := lib.Grow(&lib.Holder[*own, T]{}, o, all)
	return n
}

func main() {
	numbers := &set[int]{[]int{7, 8, 9}}
	p := &params{}
	for {
		res, err := paginateList(numbers, 2, p, &result{}, func(r *result, page []int) {
			for _, v := range page {
				r.Names = append(r.Names, fmt.Sprint("n", v))
			}
		})
		fmt.Println(res.Names, res.Next, err)
		if p.Cursor = res.Next; p.Cursor == "" {
			break
		}
	}

	// The same pointer under the constraint at another type argument.
	words := &set[string]{[]string{"a", "b"}}
	res, err := paginateList(words, 1, p, &result{}, func(r *result, page []string) { r.Names = page })
	fmt.Println(res.Names, res.Next, err)
	res, err = paginateList(words, 1, &params{"zzz"}, &result{}, func(r *result, page []string) { r.Names = page })
	fmt.Println(res == nil, err)

	h := lib.NewHolder()
	fmt.Println(h.Add(4), h.Add(5), h.All, h.Item.N)
	var same *lib.Holder[*lib.Res, int] = h
	same.Add(6)
	fmt.Println(h.All, h.Item.N, fmt.Sprintf("%T", any(same)) == fmt.Sprintf("%T", any(h)))
	other := &lib.Holder[*own, string]{Item: &own{10}}
	fmt.Println(other.Add("s"), other.Item.size)

	r, n := lib.Grow(&lib.Holder[*lib.Res, bool]{}, &lib.Res{N: 1}, []bool{true, false})
	fmt.Println(r.N, n, grow(&own{3}, 1.5, 2.5), grow(&own{}, "x"))

	page, err := lib.Ints()
	fmt.Println(page.Names, page.Next, err)
	page, err = lib.Paginate(&lib.Set[string]{All: []string{"q", "r"}}, 1, &lib.Page{}, func(p *lib.Page, all []string) { p.Names = all })
	fmt.Println(page.Names, page.Next, err)
	page, err = lib.Paginate(&lib.Set[string]{}, 1, page, nil)
	fmt.Println(page == nil, err)
}
