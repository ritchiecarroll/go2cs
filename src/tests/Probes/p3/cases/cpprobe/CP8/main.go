package main

import "fmt"

type M interface{ Mark() string }

type PtrM[T any] interface {
	*T
	M
}

// A generic type's methodless exact pointer parameter.
type box[P *T, T any] struct{ p P }

func (b box[P, T]) nilp() bool { return b.p == nil }

type thing struct{ n int }

func (t *thing) Mark() string { return fmt.Sprint("t", t.n) }

// A method-carrying pointer parameter used as box's P, from a generic type and a generic function.
type outer[T any, PT PtrM[T]] struct{ b box[PT, T] }

func (o outer[T, PT]) empty() bool { return o.b.nilp() }

func fn[T any, PT PtrM[T]](v PT) string {
	b := box[PT, T]{p: v}
	return v.Mark() + fmt.Sprint(b.nilp())
}

// An approximate pointer parameter and an erased one used as box's P.
func viaApprox[P ~*thing](p P) bool {
	var b box[*thing, thing]
	b.p = (*thing)(p)
	return b.nilp()
}

func viaExact[P *T, T any](p P) bool {
	b := box[P, T]{p: p}
	return b.nilp()
}

type wrapper[P *T, T any] struct{ inner box[P, T] }

func (w wrapper[P, T]) empty() bool { return w.inner.nilp() }

func main() {
	t := &thing{n: 3}
	var o outer[thing, *thing]
	fmt.Println(o.empty(), fn[thing](t), viaApprox(t), viaExact(t))
	o.b.p = t
	var w wrapper[*thing, thing]
	fmt.Println(o.empty(), w.empty())
}
