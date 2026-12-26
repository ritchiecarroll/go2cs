// One struct or interface literal spelled in several ways, in one package: interface{} and any, byte and uint8, rune and int32, an
// alias and its type. It is one type, also behind a pointer, a slice, a map, a channel and as a type argument.
package main

import (
	"fmt"
	"reflect"
)

type Alias = int

type Set[T any] struct{ vals []T }

func mk() any  { return struct{ V interface{} }{1} }
func mk2() any { return struct{ V any }{1} }

func has[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

func kind(v any) string {
	switch v := v.(type) {
	case []struct{ A any }:
		return fmt.Sprint("slice ", len(v))
	case map[string]struct{ A any }:
		return fmt.Sprint("map ", v["k"].A)
	case *struct{ A any }:
		return fmt.Sprint("pointer ", v.A)
	case []interface{ M(any) }:
		return "interfaces"
	}
	return "other"
}

type mover interface{ M(any) }

type impl struct{}

func (impl) M(v any) { fmt.Println("M", v) }

func main() {
	fmt.Println(mk() == mk2(), has[struct{ V any }](mk()), has[struct{ V interface{} }](mk2()))
	m := map[any]int{struct{ V any }{2}: 1}
	fmt.Println(m[struct{ V interface{} }{2}])

	fmt.Println(kind([]struct{ A interface{} }{{1}, {2}}), kind(map[string]struct{ A interface{} }{"k": {"v"}}), kind(&struct{ A interface{} }{3}))
	fmt.Println(kind([]interface{ M(interface{}) }{impl{}}))

	fmt.Println(has[[]struct{ B uint8 }]([]struct{ B byte }{}), has[[]struct{ R int32 }]([]struct{ R rune }{}), has[[]struct{ N int }]([]struct{ N Alias }{}))
	fmt.Println(has[[]struct{ F func(any) }]([]struct{ F func(interface{}) }{}), has[chan struct{ C []any }](make(chan struct{ C []interface{} })))
	fmt.Println(has[Set[struct{ V any }]](Set[struct{ V interface{} }]{}), has[Set[interface{ M(any) }]](Set[interface{ M(interface{}) }]{}))
	fmt.Println(reflect.TypeOf([]struct{ A interface{} }{}) == reflect.TypeOf([]struct{ A any }{}))
	fmt.Println(has[[]interface{ mover }]([]interface{ mover }{}), has[[]interface{ mover }]([]mover{}))

	// These are different types.
	fmt.Println(has[[]struct{ A any }]([]struct{ B any }{}), has[[]struct{ byte }]([]struct{ uint8 }{}))

	var s []struct{ A any }
	s = append(s, struct{ A interface{} }{4})
	x := []struct{ A interface{} }{{5}}
	s = append(s, x...)
	s = x
	var i interface{ M(any) } = impl{}
	var j interface{ M(interface{}) } = i
	j.M(s[0].A)

	localAliases()
	fmt.Println(firstC() == secondC(), firstC() == thirdC())
	embedSpellings()
	nestedEmbedSpellings()
}
