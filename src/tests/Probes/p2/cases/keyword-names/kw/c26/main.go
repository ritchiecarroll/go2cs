// A GENERIC named func type with a method, converted to a GENERIC interface instantiated at the func
// type's own type arguments. k8s.io/kube-openapi's pkg/cached returns `valueFunc[T](fn)` as `Value[T]`
// from inside a generic function, and the cast site composed `valueFuncᴠValue<T><T>` (CS1526): the
// interface's argument list went into the adapter's name and the delegate's after it.
package main

import "fmt"

type Value[T any] interface {
	lock() T
}

type valueFunc[T any] func() T

func (f valueFunc[T]) lock() T { return f() }

// Func is the kube-openapi shape: an OPEN conversion inside a generic function.
func Func[T any](fn func() T) Value[T] {
	return valueFunc[T](fn)
}

// otherFunc names its type parameter differently from the interface's.
type otherFunc[U any] func() U

func (f otherFunc[U]) lock() U { return f() }

func Other[V any](fn func() V) Value[V] {
	return otherFunc[V](fn)
}

// Pair takes two type arguments, both the func type's own, in order.
type Pair[K comparable, E any] interface {
	event() K
	checked() E
}

type pairFunc[K comparable, E any] func() (K, E)

func (f pairFunc[K, E]) event() K {
	k, _ := f()
	return k
}

func (f pairFunc[K, E]) checked() E {
	_, e := f()
	return e
}

func MakePair[K comparable, E any](fn func() (K, E)) Pair[K, E] {
	return pairFunc[K, E](fn)
}

func main() {
	fmt.Println(Func(func() int { return 42 }).lock())
	fmt.Println(Func(func() string { return "s" }).lock())
	fmt.Println(Other(func() string { return "u" }).lock())

	p := MakePair(func() (string, int) { return "k", 7 })
	fmt.Println(p.event(), p.checked())

	// A CLOSED conversion of the same pair, outside any generic function.
	var closed Value[int] = valueFunc[int](func() int { return 5 })
	fmt.Println(closed.lock())

	// The adapter round-trips through a type assertion back to the func type.
	_, isFunc := closed.(valueFunc[int])
	fmt.Println(isFunc)
}
