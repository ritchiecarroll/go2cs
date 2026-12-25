// %T of an unnamed struct by what it embeds, and a pointer to an unnamed struct written out, asked in a generic function.
package main

import "fmt"

type base struct{ N int }

type box[T any] struct{ V T }

type alias = base

func local[T any](v T) string {
	type in struct{ L T }
	return fmt.Sprintf("%T", struct{ in }{in{v}})
}

func plainLocal() string {
	type in struct{ L int }
	return fmt.Sprintf("%T", struct{ in }{in{1}})
}

func ask[T any](a any) bool { _, ok := a.(*struct{ X T }); return ok }
func mk[T any](v T) any     { return &struct{ X T }{v} }

func main() {
	fmt.Printf("1 %T\n", struct{ base }{})
	fmt.Printf("2 %T\n", struct{ box[int] }{})
	fmt.Printf("3 %T\n", struct{ *box[string] }{})
	fmt.Printf("4 %T\n", struct{ alias }{})
	fmt.Println(5, local(1), local("s"))
	fmt.Println(6, plainLocal())
	var typedNil *struct{ X int }
	_, okOut := mk(1).(*struct{ X int })
	fmt.Println(7, ask[int](mk(1)), ask[int](&struct{ X int }{1}), ask[int](typedNil), ask[string](&struct{ X int }{1}), okOut)
}
