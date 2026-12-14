// DefinedTypeOverGenericInterface guards a DEFINED type written over an INSTANTIATED generic interface
// (client-go workqueue's `type RateLimiter TypedRateLimiter[any]`), with one and two type arguments, local and
// cross-package, and one over another package's such type. Such a type has exactly the interface's method set,
// so it is the interface: a value converts to and from the instantiation as an identity, and a type switch and
// reflect sees one type for it, named as the interface (docs/KnownIssues.md#defined-interface-reflect-name).
package main

import (
	"fmt"
	"reflect"

	lib "go/gilib"
)

type Lookup[K comparable, V any] interface {
	Get(k K) (V, bool)
}

// Over a local instantiation with two type arguments.
type Names Lookup[string, int]

// Over an instantiation of another package's generic interface.
type Ints lib.TypedLimiter[int]

// Over another package's defined type over an instantiation.
type Local lib.Limiter

type table map[string]int

func (t table) Get(k string) (int, bool) {
	v, ok := t[k]
	return v, ok
}

func use(l lib.TypedLimiter[any], item any) int { return l.When(item) }

func kind(v any) string {
	switch v.(type) {
	case Names:
		return "names"
	default:
		return "other"
	}
}

func main() {
	l := lib.NewLimiter()
	var key any = "pod/a"
	fmt.Println(l.When(key), l.When(key), use(l, key))
	l.Forget(key)
	fmt.Println(l.When(key))

	var typed lib.TypedLimiter[any] = l
	var back lib.Limiter = typed
	var loc Local = back
	fmt.Println(loc.When(key), back == l, typed != nil)

	ints := Ints(lib.NewCounter[int]())
	fmt.Println(ints.When(7), ints.When(7), ints.When(8))

	var n Names = table{"a": 1}
	v, ok := n.Get("a")
	_, found := n.Get("b")
	fmt.Println(v, ok, found, kind(n), kind(3))

	// reflect agrees with itself about the defined type: TypeFor and a typed nil's Elem name one
	// type, an interface with the method set it names. Its Go NAME is not compared here: the C#
	// alias reflects the interface's name (docs/KnownIssues.md#defined-interface-reflect-name).
	lt := reflect.TypeFor[lib.Limiter]()
	fmt.Println(lt == reflect.TypeOf((*lib.Limiter)(nil)).Elem(), lt.Kind(), lt.NumMethod(), reflect.TypeFor[Names]().NumMethod())
}
