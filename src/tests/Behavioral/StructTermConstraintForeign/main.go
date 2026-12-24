// Another package's struct under a generic constraint with one struct term and a method, `interface{ ~struct{ V E }; Get() E }`. C#
// can name the constraint as an interface, which that struct does not list; a function that calls no method through it asks for none.
package main

import (
	"fmt"

	"StructTermConstraintForeign/lib"
)

type valued[E any] interface {
	~struct{ V E }
	Get() E
}

type own[E any] struct{ V E }

func (o own[E]) Get() E { return o.V }

func show[E any, H valued[E]](h H) string        { return fmt.Sprintf("%T %v", h, h) }
func showLib[E any, H lib.Valued[E]](h H) string { return fmt.Sprintf("%T %v", h, h) }
func get[E any, H valued[E]](h H) E              { return h.Get() }
func through[E any, H valued[E]](h H) E          { return get[E](h) }
func mkv[E any, H valued[E]](v E) H              { return H{V: v} }

type keep[E any, H valued[E]] struct{ h H }

func (k keep[E, H]) val() H { return k.h }

// The function's own constraint has the same methods and one more, and hands the value on.
type named interface {
	~struct{ V int }
	Get() int
	Name() string
}

type plain struct{ V int }

func (p plain) Get() int     { return p.V }
func (p plain) Name() string { return "plain" }

func viaNamed[H named](h H) string { return show[int](h) }
func nameOf[H named](h H) string   { return h.Name() + show[int](h) }

func main() {
	fmt.Println(show[int](lib.Holder[int]{V: 3}), showLib[int](lib.Holder[int]{V: 4}), lib.Show[int](lib.Holder[int]{V: 5}))
	fmt.Println(show[int](own[int]{3}), showLib[int](own[int]{4}), lib.Show[int](own[int]{5}))
	fmt.Println(get[int](own[int]{6}), through[int](own[int]{7}), mkv[int, own[int]](8), mkv[string, lib.Holder[string]]("m"))
	fmt.Println(keep[int, lib.Holder[int]]{lib.Holder[int]{V: 9}}.val(), keep[int, own[int]]{own[int]{10}}.val())
	fmt.Println(viaNamed(plain{11}), nameOf(plain{12}))
}
