package main

import (
	"cmp"
	"fmt"
	"strings"

	"GenericDelegateAdapter/fnlib"
)

// A generic named func type with a method is a C# generic delegate, and its conversion to an interface goes through a
// value adapter class. One adapter over the delegate's OPEN definition serves every instantiation (go.uber.org/zap's
// anyFieldC[T] behind `interface{ Any(string, any) Field }`, converted at dozens of type arguments).

type Field struct{ Key, Val string }

type anyFieldC[T any] func(string, T) Field

func (f anyFieldC[T]) Any(key string, val any) Field {
	v, _ := val.(T)
	return f(key, v)
}

// AnyField is a NAMED interface the generic delegate implements at every instantiation.
type AnyField interface{ Any(string, any) Field }

func Bool(key string, v bool) Field        { return Field{key, fmt.Sprint(v)} }
func Int(key string, v int) Field          { return Field{key, fmt.Sprint(v)} }
func Strings(key string, v []string) Field { return Field{key, strings.Join(v, ",")} }
func Object(key string, v fnlib.Marshaler) Field {
	if v == nil {
		return Field{key, "<nil>"}
	}
	return Field{key, v.MarshalLog()}
}

type obj struct{ name string }

func (o obj) MarshalLog() string { return "obj:" + o.name }

// Any is zap's shape: an anonymous interface variable assigned instantiations with an unqualified, a qualified and a
// composite type argument.
func Any(key string, value any) Field {
	var c interface{ Any(string, any) Field }
	switch value.(type) {
	case fnlib.Marshaler:
		c = anyFieldC[fnlib.Marshaler](Object)
	case bool:
		c = anyFieldC[bool](Bool)
	case int:
		c = anyFieldC[int](Int)
	case []string:
		c = anyFieldC[[]string](Strings)
	default:
		return Field{key, "unsupported"}
	}
	return c.Any(key, value)
}

// ordFieldC carries a constraint the adapter must repeat.
type ordFieldC[T cmp.Ordered] func(string, T) Field

func (f ordFieldC[T]) Any(key string, val any) Field {
	v, _ := val.(T)
	return f(key, v)
}

func Max(key string, v int) Field { return Field{key, fmt.Sprint(max(v, 10))} }

// stringer is a method-set constraint the adapter repeats.
type stringer interface{ String() string }

// stringerFieldC carries a method-set constraint.
type stringerFieldC[T stringer] func(string, T) Field

func (f stringerFieldC[T]) Any(key string, val any) Field {
	v, ok := val.(T)
	if !ok {
		return Field{key, "not a stringer"}
	}
	return f(key, v)
}

type level int

func (l level) String() string { return [...]string{"debug", "info", "warn"}[l] }

func Level(key string, v level) Field { return Field{key, v.String()} }

// wrap converts inside a generic function, where the instantiation is a type parameter.
func wrap[T any](f func(string, T) Field) AnyField {
	return anyFieldC[T](f)
}

type handler interface{ Handle(any) string }

// counter's method names its type parameter: converted to an interface over a concrete type, the pair is a
// closed carrier, one adapter for the one instantiation that satisfies it.
type counter[T any] func() T

func (c counter[T]) Next() T { return c() }

func main() {
	for _, v := range []any{true, 42, obj{"a"}, []string{"x", "y"}, 1.5} {
		f := Any("k", v)
		fmt.Println(f.Key, f.Val)
	}

	var named AnyField = anyFieldC[bool](Bool)
	fmt.Println(named.Any("named", false))
	named = anyFieldC[int](Int)
	fmt.Println(named.Any("named", 7))

	var ord AnyField = ordFieldC[int](Max)
	fmt.Println(ord.Any("ord", 3))

	var st AnyField = stringerFieldC[level](Level)
	fmt.Println(st.Any("level", level(2)), st.Any("level", 5))

	w := wrap(Bool)
	fmt.Println(w.Any("wrap", true))
	w = wrap(Int)
	fmt.Println(w.Any("wrap", 9))

	// The interface value's dynamic type is the delegate's instantiation, not the adapter.
	_, isBool := named.(anyFieldC[int])
	_, isInt := named.(anyFieldC[bool])
	fmt.Println(isBool, isInt)

	var h handler = fnlib.Handler[int](func(n int) string { return fmt.Sprint("int ", n*2) })
	fmt.Println(h.Handle(21), h.Handle("x"))
	h = fnlib.Handler[string](strings.ToUpper)
	fmt.Println(h.Handle("shout"))

	n := 0
	var next interface{ Next() int } = counter[int](func() int { n++; return n })
	next.Next()
	fmt.Println(next.Next())

	var get interface{ Get() string } = fnlib.Getter[string](func() string { return "got" })
	fmt.Println(get.Get())
}
