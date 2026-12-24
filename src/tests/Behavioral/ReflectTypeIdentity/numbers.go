package main

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// Types whose names begin with the same characters.
type numbered struct{ A int }
type numberedOne struct{ A int }
type numberedTwo struct{ A int }
type numberedText string
type numberedTexts []string

func (*numbered) Do()    {}
func (*numberedOne) Do() {}

type doer interface{ Do() }

// typeNumbers: a type has a number of its own, which is how a codec keys its table of functions.
func typeNumbers() {
	values := []any{numbered{}, numberedOne{}, numberedTwo{}, numberedText(""), numberedTexts{}, &numbered{}, &numberedOne{}, []numbered{}, []numberedOne{},
		map[string]numbered{}, map[string]numberedOne{}, map[string]int{}, map[string]int8{}, [3]int{}, [4]int{}, [5]int{}, make(chan int), make(<-chan int), make(chan<- int),
		func(numbered) {}, func(numberedOne) {}, struct{ A int }{}, struct{ B int }{}, struct{ A, B int }{}, 0, int8(0), int16(0), int32(0), int64(0), uint(0), "", 0.0, float32(0)}
	table := map[uintptr]string{}
	texts := map[string]bool{}
	pointers := map[unsafe.Pointer]bool{}
	for _, v := range values {
		t := reflect.TypeOf(v)
		table[reflect.ValueOf(t).Pointer()] = t.String()
		texts[fmt.Sprintf("%p", t)] = true
		pointers[reflect.ValueOf(t).UnsafePointer()] = true
	}
	fmt.Println("types with a number of their own:", len(values), len(table), len(texts), len(pointers))
	for _, v := range values {
		if t := reflect.TypeOf(v); table[reflect.ValueOf(t).Pointer()] != t.String() {
			fmt.Println("wrong type for the number of", t)
		}
	}

	// Many types with one beginning, made at run time.
	many := map[uintptr]bool{}
	for i := range 200 {
		many[reflect.ValueOf(reflect.ArrayOf(i, reflect.TypeOf(numbered{}))).Pointer()] = true
		many[reflect.ValueOf(reflect.MapOf(reflect.TypeOf(""), reflect.ArrayOf(i, reflect.TypeOf(0)))).Pointer()] = true
	}
	fmt.Println("made at run time:", len(many))

	// One type has one number, however it is reached.
	one, elem := reflect.TypeOf(numbered{}), reflect.TypeOf((*numbered)(nil)).Elem()
	number := reflect.ValueOf(one).Pointer()
	fmt.Println("one number:", number == reflect.ValueOf(elem).Pointer(), number == reflect.ValueOf(reflect.TypeOf([]numbered{}).Elem()).Pointer(),
		number == uintptr(reflect.ValueOf(one).UnsafePointer()), fmt.Sprintf("%p", one) == fmt.Sprintf("0x%x", number), number != 0)
	fmt.Println("doers:", reflect.ValueOf(reflect.TypeOf(doer(&numbered{}))).Pointer() == reflect.ValueOf(reflect.TypeOf(doer(&numberedOne{}))).Pointer())

	// The keys of one type stand together, and the order does not change from one print to the next.
	keys := map[any]int{}
	for i := range 4 {
		keys[numbered{i}], keys[numberedOne{i}], keys[numberedTwo{i}], keys[numberedText(fmt.Sprint("t", i))] = 1, 2, 3, 4
	}
	first := fmt.Sprint(keys)
	same := true
	for range 40 {
		again := map[any]int{}
		for k, v := range keys {
			again[k] = v
		}
		same = same && fmt.Sprint(again) == first
	}
	runs := 0
	last := ""
	for _, field := range strings.Fields(strings.Trim(first, "map[]")) {
		if kind := field[strings.LastIndex(field, ":")+1:]; kind != last {
			runs, last = runs+1, kind
		}
	}
	fmt.Println("printed:", len(first), "same", same, "groups", runs)
}
