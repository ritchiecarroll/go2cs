package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"t1/lib"
)

type num interface{ ~int | ~float64 }
type myint int
type box[T any] struct{ v T }

func one[T any](v T) any {
	type item struct{ V T }
	return item{v}
}

func nested[T any](v T) any {
	type inner struct{ V T }
	type outer struct {
		In inner
		P  *inner
		M  map[string][]inner
	}
	return outer{In: inner{v}}
}

func argLocal[T any](v T) any {
	type inner struct{ V T }
	return one(inner{v})
}

func boxOfLocal[T any](v T) any {
	type inner struct{ V T }
	return box[inner]{inner{v}}
}

func swapped[A, B any](a A, b B) any {
	type rev struct {
		Y B
		X A
	}
	return rev{b, a}
}

func number[T num](v T) any {
	type item T2[T]
	return item{v}
}

type T2[T any] struct{ V T }

func anon[T any](v T) any {
	type item struct {
		In struct{ V T }
		F  func(T, ...T) (T, error)
		C  <-chan T
	}
	return item{}
}

func shadow[T any](v T) (r []any) {
	type item struct{ V T }
	r = append(r, item{v})
	{
		type item struct {
			V T
			W int
		}
		r = append(r, item{v, 1})
	}
	func() {
		type item []T
		r = append(r, item{v})
	}()
	return
}

type errt[T any] struct{ v T }

func (e *errt[T]) mk() error {
	return nil
}

func plainLocal() any {
	type args struct{ T int }
	return one(args{1})
}

func rec[T any](v T) any {
	type node struct {
		V    T
		Next *node
	}
	return &node{V: v, Next: &node{V: v}}
}

func arr[T any](v T) any {
	type grid [2][3]T
	return grid{}
}

func show(v any) {
	t := reflect.TypeOf(v)
	fmt.Printf("%T | %v | %+v | name=%q str=%q pkg=%q kind=%v\n", v, v, v, t.Name(), t.String(), t.PkgPath(), t.Kind())
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			fmt.Printf("   %s %v\n", t.Field(i).Name, t.Field(i).Type)
		}
	}
}

func main() {
	show(one(1))
	show(one(myint(1)))
	show(one([2]int{1, 2}))
	show(one([]lib.Pub{{1}}))
	show(one(lib.G[myint]{2}))
	show(one(map[string]*lib.G[lib.Pub]{}))
	show(one(struct{ A int }{1}))
	show(one(any(nil)))
	show(one(uint8(1)))
	show(one('x'))
	show(one(3 + 2i))
	show(one(func(int) string { return "" } == nil))
	show(one(one(1)))
	show(nested("a"))
	show(argLocal(1))
	show(boxOfLocal(1))
	show(swapped(1, "b"))
	show(number(1.5))
	show(anon(1))
	for _, v := range shadow("s") {
		show(v)
	}
	show(plainLocal())
	show(arr(int8(1)))
	show(lib.Local(1))
	show(lib.Local(box[int]{1}))
	fmt.Printf("%T %T\n", rec(1), []any{rec("x")}[0])
	fmt.Printf("%#v\n", one(box[int]{1}))
	fmt.Printf("%#v\n", nested(1))

	seen := map[reflect.Type]int{}
	for _, v := range []any{one(1), one(2), one("a"), argLocal(1), argLocal("a"), lib.Local(1)} {
		seen[reflect.TypeOf(v)]++
	}
	fmt.Println(len(seen))
	_, err := json.Marshal(map[string]any{"a": one(make(chan int))})
	var ute *json.UnsupportedTypeError
	fmt.Println(err, errors.As(err, &ute))
	b, _ := json.Marshal(one(1))
	fmt.Println(string(b))
	fmt.Printf("%d %s\n", one("s"), one(1))
	func() {
		defer func() { fmt.Println(recover()) }()
		_ = one(1).(fmt.Stringer)
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		var m = map[any]int{}
		m[one([]int{1})] = 1
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		panic(one(1))
	}()
}
