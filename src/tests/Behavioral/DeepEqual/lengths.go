package main

import (
	"fmt"
	"reflect"
)

type rowHolder struct{ F *[3]string }

type listHolder struct {
	L [][3]int
	M map[[2]int][3]int
}

func zeroAny[T any]() any {
	var z T
	return z
}

// sameZero compares the zero value of T that the caller wrote out with the one generic code boxes and the ones reflect reads
// from a struct field, a slice and a map, both ways round.
func sameZero[T any](direct any) bool {
	var z T
	same := reflect.DeepEqual(direct, any(z))
	for _, v := range []reflect.Value{reflect.ValueOf(struct{ F T }{}).Field(0), reflect.ValueOf(make([]T, 1)).Index(0),
		reflect.ValueOf(map[int]T{1: z}).MapIndex(reflect.ValueOf(1))} {
		same = same && reflect.DeepEqual(direct, v.Interface()) && reflect.DeepEqual(v.Interface(), direct)
	}
	return same
}

// unknownLengths compares values of one type of which one reached DeepEqual through reflect or generic code, where nothing
// says how long the array behind a nil is.
func unknownLengths() {
	var none *[3]string
	var h rowHolder
	list := make([]*[3]string, 1)
	table := map[string]*[3]string{"a": nil}

	fmt.Println("nil pointer, field", reflect.DeepEqual(none, reflect.ValueOf(h).Field(0).Interface()))
	fmt.Println("nil pointer, element", reflect.DeepEqual(none, reflect.ValueOf(list).Index(0).Interface()))
	fmt.Println("nil pointer, map", reflect.DeepEqual(none, reflect.ValueOf(table).MapIndex(reflect.ValueOf("a")).Interface()))
	fmt.Println("nil pointer, generic", reflect.DeepEqual(zeroAny[*[3]string](), none))
	fmt.Println("nil pointer, in any", reflect.DeepEqual([]any{none}, []any{zeroAny[*[3]string]()}))
	fmt.Println("nil pointer, set pointer", reflect.DeepEqual(zeroAny[*[3]string](), &[3]string{}))

	var lists listHolder
	made := reflect.New(reflect.TypeOf(lists)).Elem()
	fmt.Println("nil slice", reflect.DeepEqual(lists.L, zeroAny[[][3]int]()), reflect.DeepEqual(made.Field(0).Interface(), lists.L))
	fmt.Println("nil map", reflect.DeepEqual(lists.M, zeroAny[map[[2]int][3]int]()), reflect.DeepEqual(made.Field(1).Interface(), lists.M))
	fmt.Println("nil slice, empty slice", reflect.DeepEqual(zeroAny[[][3]int](), [][3]int{}))

	row := &[3]string{"a"}
	var zero, last [2]*[3]string
	last[1] = row
	fmt.Println("array of pointers", reflect.DeepEqual(zero, [2]*[3]string{none, none}), reflect.DeepEqual(last, [2]*[3]string{none, row}),
		reflect.DeepEqual(last, [2]*[3]string{none, {"a"}}), reflect.DeepEqual(last, [2]*[3]string{none, {"b"}}))
	fmt.Println("array of pointers, one set", reflect.DeepEqual(zero, last), reflect.DeepEqual(zero, [2]*[3]string{row}))

	var four *[4]string
	fmt.Println("other lengths", reflect.DeepEqual(none, four), reflect.DeepEqual([][3]int(nil), [][4]int(nil)),
		reflect.DeepEqual([2]*[3]string{row}, [2]*[4]string{{"a"}}), reflect.DeepEqual(&[3]int{}, &[4]int{}))
	fmt.Println("other types", reflect.DeepEqual(none, zeroAny[*[3]int]()), reflect.DeepEqual(zeroAny[[][3]int](), zeroAny[[][]int]()))

	fmt.Println("pointer to a pointer", sameZero[**[3]int]((**[3]int)(nil)))
	fmt.Println("pointer to a slice", sameZero[*[][3]int]((*[][3]int)(nil)))
	fmt.Println("slice of slices of pointers", sameZero[[][]*[3]int](([][]*[3]int)(nil)))
	fmt.Println("slice of arrays of arrays", sameZero[[][2][3]int](([][2][3]int)(nil)))
	fmt.Println("pointer to a map", sameZero[*map[[2]int]int]((*map[[2]int]int)(nil)))
	fmt.Println("slice of maps", sameZero[[]map[[2]int]int](([]map[[2]int]int)(nil)))
	fmt.Println("map of maps", sameZero[map[string]map[[2]int]int]((map[string]map[[2]int]int)(nil)))
	fmt.Println("map of pointers", sameZero[map[[2][3]int]*[3]int]((map[[2][3]int]*[3]int)(nil)))
	fmt.Println("channel", sameZero[chan [3]int]((chan [3]int)(nil)))
	fmt.Println("pointer to a channel", sameZero[*chan [3]int]((*chan [3]int)(nil)))
	fmt.Println("slice of channels", sameZero[[]chan [3]int](([]chan [3]int)(nil)))
	fmt.Println("map of channels", sameZero[map[[2]int]chan *[3]int]((map[[2]int]chan *[3]int)(nil)))
	fmt.Println("func", sameZero[func([2]int) [3]int]((func([2]int) [3]int)(nil)))
	fmt.Println("pointer to a func", sameZero[*func(*[2]int)]((*func(*[2]int))(nil)))
	fmt.Println("slice of funcs", sameZero[[]func([][2]int)](([]func([][2]int))(nil)))
	fmt.Println("map of funcs", sameZero[map[string]func() [3]int]((map[string]func() [3]int)(nil)))
	fmt.Println("in structs", sameZero[listHolder](listHolder{}), reflect.DeepEqual(&lists, made.Addr().Interface()), reflect.DeepEqual([]any{h}, []any{zeroAny[rowHolder]()}))

	for _, n := range []int{3, 4} {
		row := reflect.ArrayOf(n, reflect.TypeFor[string]())
		pointer := reflect.Zero(reflect.PointerTo(row)).Interface()
		fmt.Println("made by reflect", row, reflect.DeepEqual(none, pointer), reflect.DeepEqual([]any{none}, []any{pointer}),
			reflect.DeepEqual([][3]string(nil), reflect.Zero(reflect.SliceOf(row)).Interface()),
			reflect.DeepEqual(map[[3]string]int(nil), reflect.Zero(reflect.MapOf(row, reflect.TypeFor[int]())).Interface()))
	}
}
