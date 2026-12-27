package main

import (
	"errors"
	"fmt"
	"runtime"
)

type (
	chanOfArray    chan [3]int
	sliceOfArray   [][3]int
	mapOfArray     map[string][3]int
	mapByArray     map[[3]int]bool
	arrayPointer   *[3]int
	pointerToSlice *[][3]int
	namedArray     [3]int
	structOfArray  struct{ a [3]int }
	funcOfArray    func([3]int)
)

// asOrErr gives a failed assertion as an error. It is used with an unnamed array as well, so it is told its T's lengths, and a
// defined type has none to tell.
func asOrErr[T any](v any) (out T, err error) {
	defer func() {
		if e, ok := recover().(error); ok {
			err = e
		}
	}()
	return v.(T), nil
}

// AsOrErr is the same for another package to call.
func AsOrErr[T any](v any) (out T, err error) {
	defer func() {
		if e, ok := recover().(error); ok {
			err = e
		}
	}()
	return v.(T), nil
}

func report[T any](name string, v any) {
	_, err := asOrErr[T](v)
	_, exported := AsOrErr[T](v)
	var failed *runtime.TypeAssertionError
	fmt.Println(name, err, errors.As(err, &failed), fmt.Sprint(exported) == fmt.Sprint(err))
}

// failures: a failed assertion to a type parameter is a runtime error that names both types, for every kind of T.
func failures() {
	for _, v := range []any{5, nil, chanOfArray(nil), [][2]int{{1, 2}}} {
		report[sliceOfArray]("slice", v)
		report[mapOfArray]("map", v)
		report[mapByArray]("key", v)
		report[arrayPointer]("pointer", v)
		report[pointerToSlice]("pointer to slice", v)
		report[namedArray]("array", v)
		report[structOfArray]("struct", v)
		report[funcOfArray]("func", v)
	}
	report[chanOfArray]("chan", 5)
	report[chanOfArray]("chan", make(chan [3]int))
	report[[2]int]("unnamed", 5)
	report[[2]int]("unnamed", [3]int{})
	report[[2]int]("held", [2]int{})
	report[chanOfArray]("held", chanOfArray(nil))
	report[error]("interface", 5)
}
