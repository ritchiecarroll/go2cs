// Package lib holds generics whose bodies could tell an interface from the value.
package lib

import (
	"fmt"
	"reflect"
	"slices"
	"time"
	"unsafe"

	"go2cs/P3V4/util"
)

type Keyed interface {
	comparable
	String() string
}

func same[T comparable](a, b T) bool { return a == b }

func ident[T any](x T) T { return x }

func typeOf[T any](x T) string { return fmt.Sprintf("%T", x) }

func SameOwn[K Keyed](a, b K) bool { return same(a, b) && a.String() != "" }

func IdentOwn[K Keyed](k K) K { _ = k.String(); return ident(k) }

func TypeOwn[K Keyed](k K) string { return k.String() + " " + typeOf(k) }

func SameUtil[K Keyed](a, b K) bool { return util.Same(a, b) && a.String() != "" }

func IdentUtil[K Keyed](k K) K { _ = k.String(); return util.Ident(k) }

func TypeUtil[K Keyed](k K) string { return k.String() + " " + util.TypeOf(k) }

func HasStd[K Keyed](k K, ks ...K) bool { _ = k.String(); return slices.Contains(ks, k) }

func IndexStd[K Keyed](k K, ks ...K) int { _ = k.String(); return slices.Index(ks, k) }

func Pad[K Keyed](ks ...K) string {
	out := make([]K, 0, 4)
	out = append(out, ks...)
	out = out[:4]
	return fmt.Sprint(len(out), out[0].String(), out[3].String())
}

func Pad3[K Keyed](ks ...K) string {
	var out []K
	out = append(out, ks...)
	out = append(out, ks...)
	out = append(out, ks...)
	t := out[: len(out)+1 : len(out)+1]
	return fmt.Sprint(len(t), t[len(t)-1].String())
}

func Size[K Keyed](k K) uintptr { _ = k.String(); return unsafe.Sizeof(k) }

func Word[K Keyed](k K) int64 { _ = k.String(); return *(*int64)(unsafe.Pointer(&k)) }

func Other[K Keyed](k K) bool {
	_, ok := any(k).(interface{ Seconds() float64 })
	return ok && k.String() != ""
}

func Verbs[K Keyed](k K) string { return fmt.Sprintf("%v|%d|%#v|%T|%x|%6v|%+v", k, k, k, k, k, k, k) }

func Refl[K Keyed](k K) string {
	v := reflect.ValueOf(k)
	return fmt.Sprint(v.Kind(), v.Type().Name(), v.Type().PkgPath(), v.CanInt(), v.NumMethod(), k.String())
}

func Set[K Keyed](ks ...K) int {
	m := map[K]bool{}
	for _, k := range ks {
		_ = k.String()
		m[k] = true
	}
	return len(m)
}

func Uniq[K Keyed](ks ...K) []K {
	seen := map[K]bool{}
	var out []K
	for _, k := range ks {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	_ = ks[0].String()
	return out
}

func Eq[K Keyed](a, b K) bool { return a == b && a.String() == b.String() }

func Sw[K Keyed](k K) string {
	switch v := any(k).(type) {
	case time.Duration:
		return "dur " + v.String()
	case fmt.Stringer:
		return "stringer " + k.String()
	}
	return "?"
}

func Show[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func All[S fmt.Stringer](ss ...S) []S {
	out := []S{}
	out = append(out, ss...)
	return out
}

func Two[S fmt.Stringer](a, b S) (S, string) {
	xs := make([]S, 2)
	xs[0] = b
	return xs[0], a.String() + xs[1].String()
}

type Box[S fmt.Stringer] struct{ V S }

func (b Box[S]) Label() string { return "[" + b.V.String() + "]" }

func (b *Box[S]) Put(s S) { b.V = s }
