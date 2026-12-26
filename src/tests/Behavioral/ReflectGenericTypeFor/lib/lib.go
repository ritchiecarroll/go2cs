// Package lib holds exported generic functions that read the type of their type argument.
package lib

import (
	"encoding/json"
	"reflect"
)

var names = map[reflect.Type]string{}

// Register files name under the type argument.
func Register[T any](name string) { names[reflect.TypeFor[T]()] = name }

// Lookup answers the name filed under the type argument, by the older spelling of TypeFor.
func Lookup[T any]() string { return names[reflect.TypeOf((*T)(nil)).Elem()] }

// Is reports whether the dynamic type of v is its static type.
func Is[T any](v T) bool { return reflect.TypeOf(v) == reflect.TypeFor[T]() }

// Decode fills a T from doc.
func Decode[T any](doc string) (v T) {
	if err := json.Unmarshal([]byte(doc), &v); err != nil {
		panic(err)
	}
	return v
}

// Of answers the name filed under the dynamic type of v.
func Of(v any) string { return names[reflect.TypeOf(v)] }

// Pair names two type arguments, the second through another generic function.
func Pair[K comparable, V any]() (reflect.Type, reflect.Type) {
	return reflect.TypeFor[K](), typeOf[V]()
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }
