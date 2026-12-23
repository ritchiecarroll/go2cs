// The empty interface written in place, interface{}, as a type argument: it is any, in an assertion, a type switch, a literal,
// a conversion, make, new and an instantiated function.
package main

import "fmt"

type Set[T any] struct{ vals []T }

func (s Set[T]) Len() int { return len(s.vals) }

type Pair[K comparable, V any] struct {
	k K
	v V
}

type Func[T any] func(T) string

func kind(v any) string {
	switch x := v.(type) {
	case Set[interface{}]:
		return fmt.Sprint("set of any ", x.Len())
	case *Set[interface{}], []Set[interface{}]:
		return "over a set of any"
	case Pair[string, interface{}]:
		return fmt.Sprint("pair ", x.v)
	case Set[int]:
		return "set of int"
	case Func[interface{}]:
		return "func " + x(1)
	}
	return "other"
}

func typeOf[T any](v T) string { return fmt.Sprintf("%T %v", *new(T), v) }

func has[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

type named interface{ Len() int }

func main() {
	var v any = Set[any]{[]any{1, "a"}}
	s, ok := v.(Set[interface{}])
	fmt.Println(ok, s.Len())
	_, ok = v.(Set[any])
	fmt.Println(ok, kind(v), "|", kind(Set[int]{}))

	w := Set[interface{}]{[]interface{}{1}}
	var a any = w
	_, ok = a.(Set[any])
	_, ok2 := a.(*Set[interface{}])
	_, ok3 := any([]Set[interface{}]{}).([]Set[any])
	_, ok4 := any(map[string]Set[any]{}).(map[string]Set[interface{}])
	fmt.Println(ok, ok2, ok3, ok4)
	fmt.Printf("%T %T\n", a, v)

	fmt.Println(kind(&w), kind([]Set[any]{w}), kind(Pair[string, any]{"k", 2}), kind(Func[any](func(x any) string { return fmt.Sprint(x) })))
	p := new(Set[interface{}])
	*p = Set[any]{vals: []any{3}}
	c := make(chan Set[interface{}], 1)
	c <- *p
	m := make(map[string]Pair[int, interface{}])
	m["a"] = Pair[int, any]{1, "x"}
	fmt.Println((<-c).Len(), m["a"].v, kind(Set[any](*p)))
	fmt.Println(typeOf[interface{}](5), has[Set[interface{}]](v), has[interface{}](v), has[Set[interface{}]](Set[int]{}))

	// An interface with methods stays one type wherever it is written.
	var n any = Set[interface{ Len() int }]{[]interface{ Len() int }{w}}
	_, ok = n.(Set[interface{ Len() int }])
	_, ok2 = n.(Set[named])
	_, ok3 = n.(Set[interface{}])
	fmt.Println(ok, ok2, ok3)
}
