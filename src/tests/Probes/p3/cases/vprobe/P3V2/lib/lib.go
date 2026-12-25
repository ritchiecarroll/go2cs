// Package lib holds generics whose bodies use the type parameter in ways an interface could answer differently.
package lib

import (
	"fmt"
	"reflect"
	"slices"
	"unsafe"

	"go2cs/P3V2/util"
)

type Keyed interface {
	comparable
	String() string
}

func Eq[K Keyed](a, b K) bool { return a == b && a.String() == b.String() }

func Key[K Keyed](k K) any { _ = k.String(); return k }

func ZeroVia[K Keyed](k K) any { _ = k.String(); return util.Zero[K]() }

func TypeVia[K Keyed](k K) string { return k.String() + " " + util.TypeOf(k) }

func SameVia[K Keyed](a, b K) bool { return util.Same(a, b) && a.String() != "" }

func IdentVia[K Keyed](k K) K { _ = k.String(); return util.Ident(k) }

func Size[K Keyed](k K) uintptr { _ = k.String(); return unsafe.Sizeof(k) }

func Kind[K Keyed](k K) string { return k.String() + " " + reflect.TypeOf(k).String() + " " + reflect.ValueOf(k).Kind().String() }

func Contains[K Keyed](k K, ks ...K) bool { _ = k.String(); return slices.Contains(ks, k) }

func IndexVia[K Keyed](k K, ks ...K) int { _ = k.String(); return util.Index(ks, k) }

func Rev[K Keyed](ks ...K) string {
	slices.Reverse(ks)
	return ks[0].String()
}

func First[K Keyed](ks ...K) K { _ = ks[0].String(); ks[0] = ks[len(ks)-1]; return ks[0] }

func Closure[K Keyed](k K) func() any {
	f := func(x K) func() any { return func() any { return x } }
	_ = k.String()
	return f(k)
}

var Last func() string

func Hold[K Keyed](k K) { Last = func() string { return fmt.Sprintf("%v/%T", any(k), k) } }

func Expr[K Keyed](k K) string { f := K.String; return f(k) }

func Assert[K Keyed](k K, v any) bool { _ = k.String(); _, ok := v.(K); return ok }

func Case[K Keyed](k K, v any) string {
	switch v.(type) {
	case K:
		return "K " + k.String()
	}
	return "other " + k.String()
}

func Deferred[K Keyed](k K) (out any) {
	defer func() { out = k }()
	_ = k.String()
	return nil
}

func Go[K Keyed](k K) any {
	c := make(chan any, 1)
	go func(x K) { c <- x }(k)
	_ = k.String()
	return <-c
}

func Pair[K Keyed](a, b K) (K, K, bool) { _ = a.String(); return b, a, a != b }

func Printed[K Keyed](k K) string { return fmt.Sprint(k, " ", k.String()) + fmt.Sprintf(" %v %d", k, any(k)) }

type Two interface {
	String() string
	Nanoseconds() int64
}

func Both[T Two](t T) string { return fmt.Sprint(t.String(), t.Nanoseconds()) }

func BothKey[T interface {
	comparable
	Two
}](a, b T) any {
	if a == b {
		return a
	}
	return b
}
