// The pointer to a defined type that holds a map with an array key is one type, whichever way reflect reaches it:
// from a typed nil, from a variable's address, from PointerTo, or from New.
package main

import (
	"fmt"
	"reflect"
)

type (
	Sum    map[[2]int]string
	Sums   []map[[2]int]string
	One    [1]map[[2]int]string
	Deep   []*map[[3]byte][2]int
	Queue  chan map[[2]int]bool
	Inner  struct{ M Sum }
	Of     []Sum
	Row    [2]int
	ByRow  map[Row]string
	ByName map[string][2]int
)

var registry = map[reflect.Type]string{
	reflect.TypeOf((*Sum)(nil)):    "Sum",
	reflect.TypeOf((*Sums)(nil)):   "Sums",
	reflect.TypeOf((*One)(nil)):    "One",
	reflect.TypeOf((*Deep)(nil)):   "Deep",
	reflect.TypeOf((*Queue)(nil)):  "Queue",
	reflect.TypeOf((*Inner)(nil)):  "Inner",
	reflect.TypeOf((*Of)(nil)):     "Of",
	reflect.TypeOf((*ByRow)(nil)):  "ByRow",
	reflect.TypeOf((*ByName)(nil)): "ByName",
}

func look[T any](label string, v T) {
	t := reflect.TypeOf(v)
	p := reflect.New(t)
	pp := reflect.PointerTo(reflect.PointerTo(t))
	fmt.Println(label, registry[reflect.PointerTo(t)], registry[p.Type()], registry[reflect.TypeOf(&v)],
		registry[reflect.TypeOf(p.Interface())], p.Type().Elem() == t, reflect.TypeOf(&v).Elem() == t,
		pp == reflect.TypeOf((**T)(nil)), reflect.SliceOf(t) == reflect.TypeOf([]T(nil)),
		reflect.SliceOf(t) == reflect.TypeOf([]T{v}), reflect.PointerTo(t))
}

type holder struct {
	P *Sums
	L []Sum
}

func main() {
	look("filled", Sum{{1, 2}: "a"})
	look("empty", Sum{})
	look("nil", Sum(nil))
	look("filled", Sums{{{1, 2}: "a"}})
	look("empty", Sums{})
	look("nil", Sums(nil))
	look("filled", One{{{1, 2}: "a"}})
	look("zero", One{})
	look("filled", Deep{&map[[3]byte][2]int{{1}: {2, 3}}})
	look("nil", Deep(nil))
	look("made", make(Queue, 1))
	look("nil", Queue(nil))
	look("zero", Inner{})
	look("filled", Of{{{1, 2}: "a"}})
	look("nil", Of(nil))
	look("filled", ByRow{{1, 2}: "a"})
	look("nil", ByName(nil))

	h := reflect.TypeOf(holder{})
	fmt.Println(h.Field(0).Type == reflect.PointerTo(reflect.TypeOf(Sums{})), h.Field(1).Type == reflect.SliceOf(reflect.TypeOf(Sum{})))

	// The lengths are still there behind the pointer.
	fmt.Println(reflect.PointerTo(reflect.TypeOf(Sum{})).Elem().Key().Len(), reflect.TypeOf((*Sums)(nil)).Elem().Elem().Key().Len(),
		reflect.New(reflect.TypeOf(One{})).Type().Elem().Elem().Key(), reflect.SliceOf(reflect.TypeOf(Deep{})).Elem().Elem().Elem().Key())

	// A map made through the pointer type takes the program's keys.
	made := reflect.New(reflect.TypeOf(Sum{}))
	made.Elem().Set(reflect.MakeMap(made.Type().Elem()))
	made.Elem().SetMapIndex(reflect.ValueOf([2]int{3, 4}), reflect.ValueOf("b"))
	fmt.Println(*made.Interface().(*Sum), made.Type().AssignableTo(reflect.TypeOf((*Sum)(nil))))

	pointers()
}
