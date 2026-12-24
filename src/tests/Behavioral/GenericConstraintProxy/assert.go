package main

import (
	"fmt"

	"GenericConstraintProxy/lib"
)

// The type parameter asked of an interface value: the pointer that is found there takes the same wrapper as an argument.
func find[T lener](v any) (T, bool) { found, ok := v.(T); return found, ok }

func lenOf[T lener](v any) int {
	if found, ok := find[T](v); ok {
		return found.Len()
	}
	return -1
}

func must[T lener](v any) int { return v.(T).Len() }

func kind[T lener](v any) string {
	switch found := v.(type) {
	case nil:
		return "nil"
	case T:
		return fmt.Sprint("T ", found.Len())
	case lener:
		return fmt.Sprint("lener ", found.Len())
	}
	return "other"
}

func holds[T lener](a T, v any) bool { return a.Len() > 0 && v == any(a) }

// store writes through a pointer to the type parameter that it hands on as an interface.
func store[T lener](a, b T) int {
	set(&a, b)
	return a.Len()
}

func set[T lener](target any, b T) {
	if p, ok := target.(*T); ok {
		*p = b
	}
}

type other struct{ n int }

func (o *other) Len() int { return 10 * o.n }

type length int

func (l length) Len() int { return int(l) }

func attempt(name string, call func() int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, r)
		}
	}()
	fmt.Println(name, call())
}

func asserted() {
	three := &sized{3}
	var asLener lener = three
	o := &other{4}

	fmt.Println(lenOf[*sized](three), lenOf[*sized](asLener), lenOf[*sized](o), lenOf[*sized](3), lenOf[*sized](nil))
	fmt.Println(lenOf[*other](o), lenOf[lener](o), lib.LenOf[*sized](three), lib.LenOf[*sized](o))
	fmt.Println(lenOf[length](length(6)), lenOf[length](three), lenOf[*sized](length(6)), lib.LenOf[length](length(7)))
	fmt.Println(kind[*sized](three), kind[*sized](o), kind[*sized](nil), kind[*sized](3), kind[lener](three))
	fmt.Println(holds(three, three), holds(three, o), holds(three, &sized{3}))
	fmt.Println(store(three, &sized{5}))

	found, ok := find[*sized](three)
	found.n = 4
	fmt.Println(three.n, ok, found == three)

	var none *sized
	attempt("nil pointer found:", func() int { return lenOf[*sized](none) })
	attempt("nil pointer found, by case:", func() int { return len(kind[*sized](none)) })
	attempt("another type:", func() int { return must[*sized](o) })
	attempt("no value:", func() int { return must[*sized](nil) })
}
