// P3 probe N6: the pointer parameter first, a selected function beside an unselected type.
package main

import "fmt"

type Namer interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func Call2[P interface {
	*S
	Namer
}, S any](s *S) string {
	return P(s).Name()
}

type Rev[P interface {
	*S
	Namer
}, S any] struct{ s S }

func (r Rev[P, S]) Size() int { return 2 }

func (r *Rev[P, S]) Ptr() P { return P(&r.s) }

func main() { fmt.Println(Call2[*item](&item{"a"})) }
